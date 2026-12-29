// SPDX-License-Identifier: MIT

// Package compat implements the opt-in compatibility harness used to compare
// yoshinon against installed dialog/whiptail binaries.  The harness is only
// active when YOSHINON_COMPAT=1 so the normal test suite and CI stay green on
// systems without reference binaries.
package compat

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// Enabled reports whether the opt-in compatibility tests are enabled.
func Enabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("YOSHINON_COMPAT"))) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

// InputStep is one delayed terminal input write.  WaitFor, when non-empty,
// delays the write until that text appears in the captured terminal output.
type InputStep struct {
	WaitFor string
	Input   string
}

// Invocation describes one widget invocation to run through either
// implementation.
type Invocation struct {
	// Args are the command-line arguments after the executable name.
	Args []string
	// Input is written to the terminal after the first screen output appears.
	Input string
	// WaitFor delays writing Input until this text is visible on the PTY.
	// When empty, the harness waits for a short output quiet period instead.
	WaitFor string
	// Steps, when non-empty, replaces Input and WaitFor with a sequence of
	// delayed writes.  It is used for chained widgets or multi-screen flows.
	Steps []InputStep
	// Stdin, when non-nil, is fed to the process as standard input through a
	// pipe instead of the pseudo-terminal.  It is used by data-pipe widgets
	// such as gauge and progressbox; keyboard input still comes from the PTY.
	Stdin *string
	// Rows and Cols select the pseudo-terminal size; zero means 24x80.
	Rows, Cols uint16
	// Env contains KEY=VALUE overrides added to the process environment.
	Env []string
	// Timeout bounds the run; zero means 10 seconds.
	Timeout time.Duration
	// ResultOnStderr selects the dialog/whiptail stream convention: the UI is
	// attached to the pseudo-terminal on stdout and the result is captured
	// from stderr.  The default (yoshinon) convention captures the result from
	// stdout and attaches stderr to the pseudo-terminal for the UI.
	ResultOnStderr bool
	// BothToTTY attaches both stdout and stderr to the pseudo-terminal.  Use
	// it for widgets without a result stream (infobox, gauge, progressbox) and
	// for --output-fd where dialog draws on stdout while the wrapper draws on
	// stderr.  The result is empty unless OutputFD is also set.
	BothToTTY bool
	// ControllingTTY starts the process in a new session with the PTY slave as
	// its controlling terminal, making /dev/tty available even when Stdin is a
	// pipe (needed by whiptail's gauge).
	ControllingTTY bool
	// OutputFD, when greater than 2, attaches a file to that descriptor and
	// reads the result from it instead of the conventional result stream.
	// The CLI must be told to write there, typically with --output-fd.
	OutputFD int
	// InputFD, when greater than 2, attaches the terminal slave to that
	// descriptor for widgets using --input-fd while Stdin may be a data pipe.
	InputFD int
}

// Result is the observed outcome of one run.  Screen contains terminal UI
// output and is intended for diagnostics only; compatibility comparisons use
// ExitCode and Result.
type Result struct {
	ExitCode int
	Result   string
	Screen   string
	TimedOut bool
}

// Difference describes one mismatch between the reference and yoshinon.
type Difference struct {
	Field string
	Want  string
	Got   string
}

func (d Difference) String() string {
	return fmt.Sprintf("%s: reference %s, yoshinon %s", d.Field, d.Want, d.Got)
}

// Compare checks the exit code and result stream, deliberately ignoring
// terminal screen drawing.  The arguments are reference (dialog/whiptail)
// first and yoshinon second.
func Compare(reference, yoshinon Result) []Difference {
	var diffs []Difference
	if reference.ExitCode != yoshinon.ExitCode {
		diffs = append(diffs, Difference{
			Field: "exit code",
			Want:  fmt.Sprintf("%d", reference.ExitCode),
			Got:   fmt.Sprintf("%d", yoshinon.ExitCode),
		})
	}
	if reference.Result != yoshinon.Result {
		diffs = append(diffs, Difference{
			Field: "result stream",
			Want:  fmt.Sprintf("%q", reference.Result),
			Got:   fmt.Sprintf("%q", yoshinon.Result),
		})
	}
	if reference.TimedOut != yoshinon.TimedOut {
		diffs = append(diffs, Difference{
			Field: "timeout",
			Want:  fmt.Sprintf("%v", reference.TimedOut),
			Got:   fmt.Sprintf("%v", yoshinon.TimedOut),
		})
	}
	return diffs
}

// Run executes binary with inv in a pseudo-terminal.  The result stream and
// the terminal screen stream are captured separately according to inv's
// convention.
func Run(binary string, inv Invocation) (Result, error) {
	rows, cols := inv.Rows, inv.Cols
	if rows == 0 {
		rows = 24
	}
	if cols == 0 {
		cols = 80
	}
	timeout := inv.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	master, slave, err := openPTY(rows, cols)
	if err != nil {
		return Result{}, err
	}
	defer master.Close()

	cmd := exec.Command(binary, inv.Args...)
	cmd.Env = withDefaultTerm(mergeEnv(os.Environ(), inv.Env))
	if inv.Stdin != nil {
		cmd.Stdin = strings.NewReader(*inv.Stdin)
	} else {
		cmd.Stdin = slave
	}
	var extraFiles []*os.File
	var outputFile *os.File
	extraForFD := make(map[int]*os.File)
	if inv.OutputFD > 2 {
		outputFile, err = os.CreateTemp("", "yoshinon-compat-output-*")
		if err != nil {
			slave.Close()
			return Result{}, fmt.Errorf("create output fd capture: %w", err)
		}
		extraForFD[inv.OutputFD] = outputFile
	}
	if inv.InputFD > 2 {
		extraForFD[inv.InputFD] = slave
	}
	if inv.ControllingTTY {
		ttyFD := 3
		for extraForFD[ttyFD] != nil {
			ttyFD++
		}
		extraForFD[ttyFD] = slave
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: ttyFD}
	}
	if len(extraForFD) > 0 {
		maxFD := 2
		for fd := range extraForFD {
			if fd > maxFD {
				maxFD = fd
			}
		}
		extraFiles = make([]*os.File, maxFD-2)
		for fd := 3; fd <= maxFD; fd++ {
			file := extraForFD[fd]
			if file == nil {
				file, err = os.OpenFile(os.DevNull, os.O_RDWR, 0)
				if err != nil {
					if outputFile != nil {
						outputFile.Close()
						os.Remove(outputFile.Name())
					}
					slave.Close()
					return Result{}, fmt.Errorf("open extra fd placeholder: %w", err)
				}
				extraFiles[fd-3] = file
			} else {
				extraFiles[fd-3] = file
			}
		}
		cmd.ExtraFiles = extraFiles
	}
	defer func() {
		for _, file := range extraFiles {
			if file != nil && file != outputFile && file != slave {
				file.Close()
			}
		}
		if outputFile != nil {
			outputFile.Close()
			os.Remove(outputFile.Name())
		}
	}()
	var resultRead, resultWrite *os.File
	if inv.BothToTTY {
		cmd.Stdout = slave
		cmd.Stderr = slave
	} else {
		// Use an explicit pipe instead of StdoutPipe/StderrPipe so Wait
		// cannot close the read end before the result has been drained.
		resultRead, resultWrite, err = os.Pipe()
		if err != nil {
			slave.Close()
			return Result{}, fmt.Errorf("create result pipe: %w", err)
		}
		if inv.ResultOnStderr {
			cmd.Stdout = slave
			cmd.Stderr = resultWrite
		} else {
			cmd.Stderr = slave
			cmd.Stdout = resultWrite
		}
	}
	if err := cmd.Start(); err != nil {
		if resultRead != nil {
			resultRead.Close()
			resultWrite.Close()
		}
		slave.Close()
		return Result{}, fmt.Errorf("start %s: %w", binary, err)
	}
	_ = slave.Close()
	if resultWrite != nil {
		_ = resultWrite.Close()
	}

	var resultBuf bytes.Buffer
	resultDone := make(chan error, 1)
	if resultRead == nil {
		resultDone <- nil
	} else {
		go func() {
			_, copyErr := io.Copy(&resultBuf, resultRead)
			_ = resultRead.Close()
			resultDone <- copyErr
		}()
	}

	screen := &ptySink{ready: make(chan struct{})}
	screenDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(screen, master)
		close(screenDone)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	waitCh := make(chan error, 1)
	processDone := make(chan struct{})
	go func() {
		waitCh <- cmd.Wait()
		close(processDone)
	}()

	steps := inv.Steps
	if len(steps) == 0 && inv.Input != "" {
		steps = []InputStep{{WaitFor: inv.WaitFor, Input: inv.Input}}
	}
	if len(steps) != 0 {
		select {
		case <-screen.ready:
			for _, step := range steps {
				if step.WaitFor != "" {
					screen.waitContains(step.WaitFor, 2*time.Second)
					screen.waitQuiet(20 * time.Millisecond)
				} else {
					// Wait until the initial terminal setup stops drawing so the
					// keystrokes are not lost while the UI is still initializing.
					screen.waitQuiet(50 * time.Millisecond)
				}
				_, _ = io.WriteString(master, step.Input)
			}
		case <-processDone:
		case <-ctx.Done():
		}
	}

	var waitErr error
	timedOut := false
	select {
	case waitErr = <-waitCh:
	case <-ctx.Done():
		timedOut = true
		_ = cmd.Process.Kill()
		waitErr = <-waitCh
	}
	<-screenDone
	resultErr := <-resultDone

	resultText := resultBuf.String()
	if outputFile != nil {
		if data, readErr := os.ReadFile(outputFile.Name()); readErr == nil {
			resultText = string(data)
		} else if !timedOut {
			return Result{}, fmt.Errorf("read output fd capture: %w", readErr)
		}
	}
	result := Result{
		Result:   resultText,
		Screen:   screen.String(),
		TimedOut: timedOut,
	}
	if waitErr == nil {
		result.ExitCode = 0
	} else {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			result.ExitCode = exitErr.ExitCode()
		} else if timedOut {
			result.ExitCode = -1
		} else {
			return result, fmt.Errorf("wait for %s: %w", binary, waitErr)
		}
	}
	if resultErr != nil && !errors.Is(resultErr, os.ErrClosed) && !timedOut {
		return result, fmt.Errorf("read result stream: %w", resultErr)
	}
	return result, nil
}

// FindReference locates an installed reference implementation (dialog or
// whiptail).  It skips symlinks and scripts belonging to the yoshinon
// compatibility wrapper, and honours YOSHINON_COMPAT_DIALOG and
// YOSHINON_COMPAT_WHIPTAIL as explicit path overrides.
func FindReference(name string) (string, bool) {
	override := os.Getenv("YOSHINON_COMPAT_" + strings.ToUpper(name))
	if override != "" {
		if isExecutable(override) && !isYoshinonWrapper(override) {
			return override, true
		}
		return "", false
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			dir = "."
		}
		path := filepath.Join(dir, name)
		if !isExecutable(path) || isYoshinonWrapper(path) {
			continue
		}
		return path, true
	}
	return "", false
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0
}

func isYoshinonWrapper(path string) bool {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		base := strings.ToLower(filepath.Base(resolved))
		if strings.Contains(base, "yoshinon") {
			return true
		}
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	buf := make([]byte, 4096)
	n, _ := file.Read(buf)
	head := string(buf[:n])
	return strings.Contains(head, "yoshinon-wrapper") || strings.Contains(head, "YOSHINON=")
}

// withDefaultTerm ensures a curses-based reference implementation has a usable
// terminal type even when the calling environment (for example a CI container)
// leaves TERM unset.  Explicit non-empty TERM values are preserved.
func withDefaultTerm(env []string) []string {
	for _, entry := range env {
		if value, ok := strings.CutPrefix(entry, "TERM="); ok && value != "" {
			return env
		}
	}
	return mergeEnv(env, []string{"TERM=xterm"})
}

func mergeEnv(base, overrides []string) []string {
	if len(overrides) == 0 {
		return append([]string(nil), base...)
	}
	keys := make(map[string]bool, len(overrides))
	for _, entry := range overrides {
		if key, _, ok := strings.Cut(entry, "="); ok {
			keys[key] = true
		}
	}
	merged := make([]string, 0, len(base)+len(overrides))
	for _, entry := range base {
		if key, _, ok := strings.Cut(entry, "="); ok && keys[key] {
			continue
		}
		merged = append(merged, entry)
	}
	return append(merged, overrides...)
}

type ptySink struct {
	buf       bytes.Buffer
	mu        sync.Mutex
	once      sync.Once
	ready     chan struct{}
	lastWrite time.Time
}

func (s *ptySink) Write(p []byte) (int, error) {
	s.once.Do(func() { close(s.ready) })
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastWrite = time.Now()
	return s.buf.Write(p)
}

// waitContains waits until the captured output contains want, or the timeout
// expires.  It is used to wait for the initial widget render before typing.
func (s *ptySink) waitContains(want string, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		found := strings.Contains(s.buf.String(), want)
		s.mu.Unlock()
		if found {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// waitQuiet waits until no output has arrived for quiet, or two seconds have
// elapsed.  It is used to let a curses UI settle before sending input.
func (s *ptySink) waitQuiet(quiet time.Duration) {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		last := s.lastWrite
		s.mu.Unlock()
		if !last.IsZero() && time.Since(last) >= quiet {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (s *ptySink) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

// Syscall hooks are variables so tests can exercise openPTY error paths.
var (
	ioctlSetPointerInt = unix.IoctlSetPointerInt
	ioctlGetInt        = unix.IoctlGetInt
	ioctlSetWinsize    = unix.IoctlSetWinsize
)

func openPTY(rows, cols uint16) (*os.File, *os.File, error) {
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("open /dev/ptmx: %w", err)
	}
	fd := int(master.Fd())
	if err := ioctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
		master.Close()
		return nil, nil, fmt.Errorf("unlock pty: %w", err)
	}
	number, err := ioctlGetInt(fd, unix.TIOCGPTN)
	if err != nil {
		master.Close()
		return nil, nil, fmt.Errorf("get pty number: %w", err)
	}
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", number), os.O_RDWR, 0)
	if err != nil {
		master.Close()
		return nil, nil, fmt.Errorf("open pty slave: %w", err)
	}
	if err := ioctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: rows, Col: cols}); err != nil {
		slave.Close()
		master.Close()
		return nil, nil, fmt.Errorf("set pty size: %w", err)
	}
	return master, slave, nil
}

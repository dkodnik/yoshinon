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

// Invocation describes one widget invocation to run through either
// implementation.
type Invocation struct {
	// Args are the command-line arguments after the executable name.
	Args []string
	// Input is written to the terminal after the first screen output appears.
	Input string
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
	cmd.Env = mergeEnv(os.Environ(), inv.Env)
	cmd.Stdin = slave
	var resultPipe io.ReadCloser
	if inv.ResultOnStderr {
		cmd.Stdout = slave
		resultPipe, err = cmd.StderrPipe()
	} else {
		cmd.Stderr = slave
		resultPipe, err = cmd.StdoutPipe()
	}
	if err != nil {
		slave.Close()
		return Result{}, fmt.Errorf("capture result stream: %w", err)
	}
	if err := cmd.Start(); err != nil {
		slave.Close()
		return Result{}, fmt.Errorf("start %s: %w", binary, err)
	}
	_ = slave.Close()

	var resultBuf bytes.Buffer
	resultDone := make(chan error, 1)
	go func() {
		_, copyErr := io.Copy(&resultBuf, resultPipe)
		resultDone <- copyErr
	}()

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

	if inv.Input != "" {
		select {
		case <-screen.ready:
			// Give the UI a moment to finish its initial terminal setup.
			time.Sleep(20 * time.Millisecond)
			_, _ = io.WriteString(master, inv.Input)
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

	result := Result{
		Result:   resultBuf.String(),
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
	buf   bytes.Buffer
	mu    sync.Mutex
	once  sync.Once
	ready chan struct{}
}

func (s *ptySink) Write(p []byte) (int, error) {
	s.once.Do(func() { close(s.ready) })
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *ptySink) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

func openPTY(rows, cols uint16) (*os.File, *os.File, error) {
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("open /dev/ptmx: %w", err)
	}
	fd := int(master.Fd())
	if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
		master.Close()
		return nil, nil, fmt.Errorf("unlock pty: %w", err)
	}
	number, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if err != nil {
		master.Close()
		return nil, nil, fmt.Errorf("get pty number: %w", err)
	}
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", number), os.O_RDWR, 0)
	if err != nil {
		master.Close()
		return nil, nil, fmt.Errorf("open pty slave: %w", err)
	}
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: rows, Col: cols}); err != nil {
		slave.Close()
		master.Close()
		return nil, nil, fmt.Errorf("set pty size: %w", err)
	}
	return master, slave, nil
}

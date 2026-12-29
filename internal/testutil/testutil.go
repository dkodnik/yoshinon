// SPDX-License-Identifier: MIT

// Package testutil contains small helpers shared by the tests.  It is only
// imported by _test.go files and is not part of the yoshinon binary.
package testutil

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/sys/unix"
)

// outputSignal wraps a buffer and closes ready the first time data is
// written to it.  PTY tests wait for the initial render before sending
// keystrokes, so the input is not swallowed while the terminal is still in
// canonical mode.
type outputSignal struct {
	buf   bytes.Buffer
	once  sync.Once
	ready chan struct{}
}

func newOutputSignal() *outputSignal {
	return &outputSignal{ready: make(chan struct{})}
}

func (w *outputSignal) Write(p []byte) (int, error) {
	w.once.Do(func() { close(w.ready) })
	return w.buf.Write(p)
}

func (w *outputSignal) String() string {
	return w.buf.String()
}

// markerSignal buffers terminal output and closes found as soon as the
// accumulated text contains marker. It is used by PTY tests that must wait
// for a View-rendered marker instead of the first raw write.
type markerSignal struct {
	mu     sync.Mutex
	buf    bytes.Buffer
	marker string
	once   sync.Once
	found  chan struct{}
}

func newMarkerSignal(marker string) *markerSignal {
	return &markerSignal{marker: marker, found: make(chan struct{})}
}

func (w *markerSignal) Write(p []byte) (int, error) {
	w.mu.Lock()
	n, err := w.buf.Write(p)
	hit := w.marker == "" || strings.Contains(w.buf.String(), w.marker)
	w.mu.Unlock()
	if hit {
		w.once.Do(func() { close(w.found) })
	}
	return n, err
}

func (w *markerSignal) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}

// waitForOutput waits until the command has produced its first output (which
// means it has entered raw mode and drawn its UI) or the fallback timeout
// expires.
func waitForOutput(ready <-chan struct{}) {
	select {
	case <-ready:
		// Give the application a moment to finish reading its initial
		// terminal query responses before we send keystrokes.
		time.Sleep(20 * time.Millisecond)
	case <-time.After(20 * time.Second):
	}
}

// waitForMarker waits until marker is rendered or abort is closed. It gives
// the application a moment to finish terminal query handling before input is
// sent. It returns false when aborted or when the fallback timeout expires.
func waitForMarker(found, abort <-chan struct{}) bool {
	select {
	case <-found:
		time.Sleep(20 * time.Millisecond)
		return true
	case <-abort:
		return false
	case <-time.After(20 * time.Second):
		return false
	}
}

// OpenPTY opens a pseudo-terminal with the requested window size.
func OpenPTY(t testing.TB, rows, cols uint16) (*os.File, *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("open /dev/ptmx: %v", err)
	}
	fd := int(master.Fd())
	if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
		master.Close()
		t.Fatalf("unlock pty: %v", err)
	}
	number, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	if err != nil {
		master.Close()
		t.Fatalf("get pty number: %v", err)
	}
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", number), os.O_RDWR, 0)
	if err != nil {
		master.Close()
		t.Fatalf("open pty slave: %v", err)
	}
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: rows, Col: cols}); err != nil {
		slave.Close()
		master.Close()
		t.Fatalf("set pty size: %v", err)
	}
	return master, slave
}

// CaptureStderr runs fn with file descriptor 2 (the descriptor used by the
// UI) attached to a pseudo-terminal of the requested size and returns what
// was written to it.  The real stderr is restored afterwards.
func CaptureStderr(t testing.TB, rows, cols uint16, fn func()) (out string) {
	t.Helper()
	master, slave := OpenPTY(t, rows, cols)

	saved, err := unix.Dup(int(os.Stderr.Fd()))
	if err != nil {
		slave.Close()
		master.Close()
		t.Fatalf("dup stderr: %v", err)
	}
	if err := unix.Dup2(int(slave.Fd()), int(os.Stderr.Fd())); err != nil {
		unix.Close(saved)
		slave.Close()
		master.Close()
		t.Fatalf("redirect stderr: %v", err)
	}

	oldStderr := os.Stderr
	os.Stderr = slave
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, master)
		close(done)
	}()

	defer func() {
		os.Stderr = oldStderr
		_ = unix.Dup2(saved, int(oldStderr.Fd()))
		_ = unix.Close(saved)
		_ = slave.Close()
		<-done
		_ = master.Close()
		out = buf.String()
	}()

	fn()
	return ""
}

// CaptureStdout runs fn with os.Stdout redirected to a pipe and returns the
// captured output.
func CaptureStdout(t testing.TB, fn func()) (out string) {
	t.Helper()
	oldStdout := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("create stdout pipe: %v", err)
	}
	os.Stdout = writer
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, reader)
		close(done)
	}()

	defer func() {
		os.Stdout = oldStdout
		_ = writer.Close()
		<-done
		_ = reader.Close()
		out = buf.String()
	}()

	fn()
	return ""
}

// CaptureStderrPlain is CaptureStdout for stderr, for code that does not need
// a terminal (for example error messages).
func CaptureStderrPlain(t testing.TB, fn func()) (out string) {
	t.Helper()
	oldStderr := os.Stderr
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("create stderr pipe: %v", err)
	}
	os.Stderr = writer
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, reader)
		close(done)
	}()

	defer func() {
		os.Stderr = oldStderr
		_ = writer.Close()
		<-done
		_ = reader.Close()
		out = buf.String()
	}()

	fn()
	return ""
}

// RunCommandPTY starts cmd with stdout and stderr attached to a pseudo-terminal
// of the requested size.  If stdinPTY is true, stdin is attached to the same
// terminal and input is written to it after the command starts.  Otherwise
// stdin is a pipe containing input.  The combined terminal output is returned.
func RunCommandPTY(t testing.TB, cmd *exec.Cmd, rows, cols uint16, input string, stdinPTY bool) (string, error) {
	t.Helper()
	master, slave := OpenPTY(t, rows, cols)
	cmd.Stdout = slave
	cmd.Stderr = slave
	if stdinPTY {
		cmd.Stdin = slave
	} else {
		cmd.Stdin = strings.NewReader(input)
	}
	if err := cmd.Start(); err != nil {
		slave.Close()
		master.Close()
		return "", err
	}
	_ = slave.Close()
	signal := newOutputSignal()
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(signal, master)
		close(done)
	}()
	if stdinPTY && input != "" {
		waitForOutput(signal.ready)
		_, _ = master.WriteString(input)
	}
	err := cmd.Wait()
	<-done
	_ = master.Close()
	return signal.String(), err
}

// RunCommand runs cmd with captured stdout and stderr and returns both.
func RunCommand(t testing.TB, cmd *exec.Cmd, stdin string) (stdout, stderr string, err error) {
	t.Helper()
	cmd.Stdin = strings.NewReader(stdin)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err = cmd.Run()
	return out.String(), errOut.String(), err
}

// RunWithPTY runs fn with stdin and stderr attached to the same
// pseudo-terminal.  Keystrokes in input are written after a short delay so
// that Bubble Tea has time to switch the terminal into raw mode.  The
// combined terminal output is returned.
func RunWithPTY(t testing.TB, rows, cols uint16, input string, fn func()) (out string) {
	t.Helper()
	master, slave := OpenPTY(t, rows, cols)

	savedStdin, err := unix.Dup(0)
	if err != nil {
		slave.Close()
		master.Close()
		t.Fatalf("dup stdin: %v", err)
	}
	savedStderr, err := unix.Dup(2)
	if err != nil {
		unix.Close(savedStdin)
		slave.Close()
		master.Close()
		t.Fatalf("dup stderr: %v", err)
	}
	if err := unix.Dup2(int(slave.Fd()), 0); err != nil {
		unix.Close(savedStdin)
		unix.Close(savedStderr)
		slave.Close()
		master.Close()
		t.Fatalf("redirect stdin: %v", err)
	}
	if err := unix.Dup2(int(slave.Fd()), 2); err != nil {
		unix.Close(savedStdin)
		unix.Close(savedStderr)
		slave.Close()
		master.Close()
		t.Fatalf("redirect stderr: %v", err)
	}

	oldStdin, oldStderr := os.Stdin, os.Stderr
	os.Stdin, os.Stderr = slave, slave

	signal := newOutputSignal()
	readDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(signal, master)
		close(readDone)
	}()

	writeDone := make(chan struct{})
	if input != "" {
		go func() {
			defer close(writeDone)
			waitForOutput(signal.ready)
			_, _ = master.WriteString(input)
		}()
	} else {
		close(writeDone)
	}

	defer func() {
		os.Stdin, os.Stderr = oldStdin, oldStderr
		_ = unix.Dup2(savedStdin, 0)
		_ = unix.Dup2(savedStderr, 2)
		_ = unix.Close(savedStdin)
		_ = unix.Close(savedStderr)
		_ = slave.Close()
		<-writeDone
		<-readDone
		_ = master.Close()
		out = signal.String()
	}()

	fn()
	return ""
}

// RunWithPTYMarker runs fn with stdin and stderr attached to the same
// pseudo-terminal, like RunWithPTY, but waits for marker to appear in the
// rendered output before writing input. This avoids sending keys before a
// Bubble Tea View has actually been rendered.
func RunWithPTYMarker(t testing.TB, rows, cols uint16, marker, input string, fn func()) (out string) {
	t.Helper()
	master, slave := OpenPTY(t, rows, cols)

	savedStdin, err := unix.Dup(0)
	if err != nil {
		slave.Close()
		master.Close()
		t.Fatalf("dup stdin: %v", err)
	}
	savedStderr, err := unix.Dup(2)
	if err != nil {
		unix.Close(savedStdin)
		slave.Close()
		master.Close()
		t.Fatalf("dup stderr: %v", err)
	}
	if err := unix.Dup2(int(slave.Fd()), 0); err != nil {
		unix.Close(savedStdin)
		unix.Close(savedStderr)
		slave.Close()
		master.Close()
		t.Fatalf("redirect stdin: %v", err)
	}
	if err := unix.Dup2(int(slave.Fd()), 2); err != nil {
		unix.Close(savedStdin)
		unix.Close(savedStderr)
		slave.Close()
		master.Close()
		t.Fatalf("redirect stderr: %v", err)
	}

	oldStdin, oldStderr := os.Stdin, os.Stderr
	os.Stdin, os.Stderr = slave, slave

	signal := newMarkerSignal(marker)
	readDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(signal, master)
		close(readDone)
	}()

	writeDone := make(chan struct{})
	abort := make(chan struct{})
	if input != "" {
		go func() {
			defer close(writeDone)
			if waitForMarker(signal.found, abort) {
				_, _ = master.WriteString(input)
			}
		}()
	} else {
		close(writeDone)
	}

	defer func() {
		close(abort)
		os.Stdin, os.Stderr = oldStdin, oldStderr
		_ = unix.Dup2(savedStdin, 0)
		_ = unix.Dup2(savedStderr, 2)
		_ = unix.Close(savedStdin)
		_ = unix.Close(savedStderr)
		_ = slave.Close()
		<-writeDone
		<-readDone
		_ = master.Close()
		out = signal.String()
	}()

	fn()
	return ""
}

// WithoutTerminal redirects stderr to /dev/null for the duration of fn and
// returns the value recovered from a panic.  It is used to cover code paths
// that panic when the UI descriptors are not attached to a terminal.
func WithoutTerminal(fn func()) (panicked any) {
	saved, _ := unix.Dup(2)
	devnull, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	_ = unix.Dup2(int(devnull.Fd()), 2)
	defer func() {
		_ = unix.Dup2(saved, 2)
		_ = unix.Close(saved)
		_ = devnull.Close()
		panicked = recover()
	}()
	fn()
	return nil
}

// Key returns a key-press message for a special key such as tea.KeyEnter.
func Key(code rune) tea.KeyMsg {
	return tea.KeyPressMsg{Code: code}
}

// KeyText returns a key-press message containing printable text.
func KeyText(text string) tea.KeyMsg {
	runes := []rune(text)
	var code rune
	if len(runes) > 0 {
		code = runes[0]
	}
	return tea.KeyPressMsg{Code: code, Text: text}
}

// CtrlKey returns a key-press message with the Ctrl modifier.
func CtrlKey(code rune) tea.KeyMsg {
	return tea.KeyPressMsg{Code: code, Mod: tea.ModCtrl}
}

// ShiftTabKey returns a Shift+Tab key-press message.
func ShiftTabKey() tea.KeyMsg {
	return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
}

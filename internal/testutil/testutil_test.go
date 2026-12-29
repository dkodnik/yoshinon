// SPDX-License-Identifier: MIT
package testutil

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/sys/unix"
)

func TestOpenPTYSize(t *testing.T) {
	master, slave := OpenPTY(t, 33, 101)
	defer master.Close()
	defer slave.Close()
	size, err := unix.IoctlGetWinsize(int(slave.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		t.Fatal(err)
	}
	if size.Row != 33 || size.Col != 101 {
		t.Errorf("pty size = %dx%d, want 33x101", size.Row, size.Col)
	}
}

func TestCaptureStdout(t *testing.T) {
	out := CaptureStdout(t, func() {
		fmt.Print("captured stdout")
	})
	if out != "captured stdout" {
		t.Errorf("CaptureStdout = %q", out)
	}
	// The real stdout must be restored.
	if os.Stdout == nil {
		t.Error("stdout was not restored")
	}
}

func TestCaptureStderrPlain(t *testing.T) {
	out := CaptureStderrPlain(t, func() {
		fmt.Fprint(os.Stderr, "captured stderr")
	})
	if out != "captured stderr" {
		t.Errorf("CaptureStderrPlain = %q", out)
	}
}

func TestCaptureStderr(t *testing.T) {
	out := CaptureStderr(t, 24, 80, func() {
		fmt.Fprint(os.Stderr, "terminal stderr")
		size, err := unix.IoctlGetWinsize(int(os.Stderr.Fd()), unix.TIOCGWINSZ)
		if err != nil || size.Row != 24 || size.Col != 80 {
			t.Errorf("stderr is not the test pty: %v %+v", err, size)
		}
	})
	if !strings.Contains(out, "terminal stderr") {
		t.Errorf("CaptureStderr = %q", out)
	}
}

func TestRunWithPTY(t *testing.T) {
	out := RunWithPTY(t, 24, 80, "x\n", func() {
		buf := make([]byte, 2)
		if _, err := os.Stdin.Read(buf); err != nil {
			t.Errorf("read stdin: %v", err)
		}
		fmt.Fprintf(os.Stderr, "read:%s", buf)
	})
	if !strings.Contains(out, "read:x") {
		t.Errorf("RunWithPTY output = %q", out)
	}
}

func TestRunCommand(t *testing.T) {
	stdout, stderr, err := RunCommand(t, exec.Command("sh", "-c", "cat; echo err >&2"), "piped")
	if err != nil {
		t.Fatal(err)
	}
	if stdout != "piped" {
		t.Errorf("stdout = %q", stdout)
	}
	if stderr != "err\n" {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestRunCommandPTY(t *testing.T) {
	out, err := RunCommandPTY(t, exec.Command("sh", "-c", "echo hi; read line; echo got:$line"), 24, 80, "yes\n", true)
	if err != nil {
		t.Fatalf("command failed: %v\n%s", err, out)
	}
	for _, want := range []string{"hi", "got:yes"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q: %q", want, out)
		}
	}
}

func TestRunCommandPTYPipeStdin(t *testing.T) {
	out, err := RunCommandPTY(t, exec.Command("sh", "-c", "cat; echo err >&2"), 24, 80, "piped", false)
	if err != nil {
		t.Fatalf("command failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "piped") || !strings.Contains(out, "err") {
		t.Errorf("output = %q", out)
	}
}

func TestRunCommandPTYExitError(t *testing.T) {
	out, err := RunCommandPTY(t, exec.Command("sh", "-c", "echo bye; exit 3"), 24, 80, "", true)
	if err == nil {
		t.Fatal("expected an exit error")
	}
	if !strings.Contains(out, "bye") {
		t.Errorf("output = %q", out)
	}
}

func TestRunCommandPTYStartError(t *testing.T) {
	_, err := RunCommandPTY(t, exec.Command("/definitely/missing"), 24, 80, "", true)
	if err == nil {
		t.Fatal("expected a start error")
	}
}

func TestKeyHelpers(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.KeyMsg
		want string
	}{
		{"special key", Key(tea.KeyEnter), "enter"},
		{"text", KeyText("j"), "j"},
		{"ctrl", CtrlKey('c'), "ctrl+c"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.msg.String(); got != test.want {
				t.Errorf("String() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestWithoutTerminalRecoversPanic(t *testing.T) {
	if panicked := WithoutTerminal(func() {}); panicked != nil {
		t.Errorf("WithoutTerminal non-panicking fn = %v, want nil", panicked)
	}
	if panicked := WithoutTerminal(func() { panic("boom") }); panicked == nil {
		t.Error("WithoutTerminal did not recover a panic")
	}
}

func TestShiftTabKeyAndEmptyPTYInput(t *testing.T) {
	if got := ShiftTabKey().String(); got != "shift+tab" {
		t.Errorf("ShiftTabKey().String() = %q", got)
	}
	out := RunWithPTY(t, 24, 80, "", func() {
		fmt.Fprint(os.Stderr, "empty-input")
	})
	if !strings.Contains(out, "empty-input") {
		t.Errorf("RunWithPTY empty input output = %q", out)
	}
}

type goexitTB struct {
	testing.TB
	msg string
}

func (*goexitTB) Helper() {}

func (tb *goexitTB) Fatalf(format string, args ...any) {
	tb.msg = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func withFreeFDs(t *testing.T, want int, fn func()) {
	t.Helper()
	var old unix.Rlimit
	if err := unix.Getrlimit(unix.RLIMIT_NOFILE, &old); err != nil {
		t.Fatalf("getrlimit: %v", err)
	}
	var cur uint64
	if want > 0 {
		found := 0
		for fd := 0; fd < 4096; fd++ {
			if _, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0); err != nil {
				found++
				if found == want {
					cur = uint64(fd + 1)
					break
				}
			}
		}
		if cur == 0 {
			t.Fatalf("could not locate %d free file descriptors", want)
		}
	}
	lim := old
	lim.Cur = cur
	if err := unix.Setrlimit(unix.RLIMIT_NOFILE, &lim); err != nil {
		t.Fatalf("setrlimit: %v", err)
	}
	defer func() {
		if err := unix.Setrlimit(unix.RLIMIT_NOFILE, &old); err != nil {
			t.Errorf("restore rlimit: %v", err)
		}
	}()
	fn()
}

func runFatalHelper(t *testing.T, fn func(testing.TB)) string {
	t.Helper()
	tb := &goexitTB{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn(tb)
	}()
	<-done
	return tb.msg
}

func TestHelperErrorBranches(t *testing.T) {
	t.Run("open pty", func(t *testing.T) {
		var msg string
		withFreeFDs(t, 0, func() {
			msg = runFatalHelper(t, func(tb testing.TB) { OpenPTY(tb, 24, 80) })
		})
		if !strings.Contains(msg, "open /dev/ptmx") {
			t.Errorf("fatal message = %q", msg)
		}
	})
	t.Run("open pty slave", func(t *testing.T) {
		var msg string
		withFreeFDs(t, 1, func() {
			msg = runFatalHelper(t, func(tb testing.TB) { OpenPTY(tb, 24, 80) })
		})
		if !strings.Contains(msg, "open pty slave") {
			t.Errorf("fatal message = %q", msg)
		}
	})
	t.Run("capture stderr dup", func(t *testing.T) {
		var msg string
		withFreeFDs(t, 2, func() {
			msg = runFatalHelper(t, func(tb testing.TB) {
				CaptureStderr(tb, 24, 80, func() {})
			})
		})
		if !strings.Contains(msg, "dup stderr") {
			t.Errorf("fatal message = %q", msg)
		}
	})
	t.Run("capture stdout pipe", func(t *testing.T) {
		var msg string
		withFreeFDs(t, 0, func() {
			msg = runFatalHelper(t, func(tb testing.TB) {
				CaptureStdout(tb, func() {})
			})
		})
		if !strings.Contains(msg, "create stdout pipe") {
			t.Errorf("fatal message = %q", msg)
		}
	})
	t.Run("capture stderr plain pipe", func(t *testing.T) {
		var msg string
		withFreeFDs(t, 0, func() {
			msg = runFatalHelper(t, func(tb testing.TB) {
				CaptureStderrPlain(tb, func() {})
			})
		})
		if !strings.Contains(msg, "create stderr pipe") {
			t.Errorf("fatal message = %q", msg)
		}
	})
	t.Run("pty dup stdin", func(t *testing.T) {
		var msg string
		withFreeFDs(t, 2, func() {
			msg = runFatalHelper(t, func(tb testing.TB) {
				RunWithPTY(tb, 24, 80, "", func() {})
			})
		})
		if !strings.Contains(msg, "dup stdin") {
			t.Errorf("fatal message = %q", msg)
		}
	})
	t.Run("pty dup stderr", func(t *testing.T) {
		var msg string
		withFreeFDs(t, 3, func() {
			msg = runFatalHelper(t, func(tb testing.TB) {
				RunWithPTY(tb, 24, 80, "", func() {})
			})
		})
		if !strings.Contains(msg, "dup stderr") {
			t.Errorf("fatal message = %q", msg)
		}
	})
}

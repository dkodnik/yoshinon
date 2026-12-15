// SPDX-License-Identifier: MIT
package testutil

import (
	"fmt"
	"os"
	"os/exec"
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

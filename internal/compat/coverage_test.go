// SPDX-License-Identifier: MIT
package compat

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestRunOutputFDTempDirError(t *testing.T) {
	sh := shellPath(t)
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	if _, err := Run(sh, Invocation{Args: []string{"-c", "true"}, OutputFD: 3}); err == nil {
		t.Error("Run with unusable TMPDIR and OutputFD succeeded")
	}
}

func TestRunInputStepWithoutScreenOutput(t *testing.T) {
	sh := shellPath(t)
	res, err := Run(sh, Invocation{Args: []string{"-c", "exit 0"}, Input: "ignored\n"})
	if err != nil {
		t.Fatalf("Run silent command: %v", err)
	}
	if res.ExitCode != 0 || res.TimedOut {
		t.Errorf("silent command result = %+v", res)
	}

	res, err = Run(sh, Invocation{
		Args:    []string{"-c", "exec sleep 5"},
		Input:   "ignored\n",
		Timeout: 100 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("Run silent timeout: %v", err)
	}
	if !res.TimedOut {
		t.Errorf("silent timeout TimedOut = false: %+v", res)
	}
}

func TestFindReferenceEmptyPathComponent(t *testing.T) {
	t.Setenv("YOSHINON_COMPAT_DIALOG", "")
	t.Setenv("PATH", string(os.PathListSeparator))
	if got, ok := FindReference("dialog"); ok {
		t.Errorf("FindReference with empty PATH entries found %q", got)
	}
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

func TestRunFileDescriptorErrors(t *testing.T) {
	sh := shellPath(t)

	t.Run("pty master", func(t *testing.T) {
		withFreeFDs(t, 0, func() {
			if _, err := Run(sh, Invocation{Args: []string{"-c", "true"}}); err == nil {
				t.Error("Run with no free fds succeeded")
			}
		})
	})
	t.Run("pty slave", func(t *testing.T) {
		withFreeFDs(t, 1, func() {
			if _, err := Run(sh, Invocation{Args: []string{"-c", "true"}}); err == nil {
				t.Error("Run with one free fd succeeded")
			}
		})
	})
	t.Run("result pipe", func(t *testing.T) {
		withFreeFDs(t, 3, func() {
			if _, err := Run(sh, Invocation{Args: []string{"-c", "true"}}); err == nil {
				t.Error("Run with exhausted fds for result pipe succeeded")
			}
		})
	})
	t.Run("extra placeholder", func(t *testing.T) {
		withFreeFDs(t, 3, func() {
			if _, err := Run(sh, Invocation{
				Args:           []string{"-c", "printf out >&5"},
				OutputFD:       5,
				ControllingTTY: true,
			}); err == nil {
				t.Error("Run with no free fd for /dev/null placeholder succeeded")
			}
		})
	})
	t.Run("output capture removed", func(t *testing.T) {
		if _, err := exec.LookPath("readlink"); err != nil {
			t.Skip("readlink is not available")
		}
		res, err := Run(sh, Invocation{
			Args:     []string{"-c", `p=$(readlink /proc/self/fd/3); rm -f "$p"`},
			OutputFD: 3,
		})
		if err == nil {
			t.Fatalf("Run with removed output capture succeeded: %+v", res)
		}
	})
}

func TestOpenPTYIoctlErrors(t *testing.T) {
	t.Run("unlock", func(t *testing.T) {
		old := ioctlSetPointerInt
		ioctlSetPointerInt = func(int, uint, int) error { return unix.EIO }
		t.Cleanup(func() { ioctlSetPointerInt = old })
		if _, _, err := openPTY(24, 80); err == nil {
			t.Error("openPTY unlock error = nil")
		}
	})
	t.Run("number", func(t *testing.T) {
		old := ioctlGetInt
		ioctlGetInt = func(int, uint) (int, error) { return -1, unix.EIO }
		t.Cleanup(func() { ioctlGetInt = old })
		if _, _, err := openPTY(24, 80); err == nil {
			t.Error("openPTY get number error = nil")
		}
	})
	t.Run("winsize", func(t *testing.T) {
		old := ioctlSetWinsize
		ioctlSetWinsize = func(int, uint, *unix.Winsize) error { return unix.EIO }
		t.Cleanup(func() { ioctlSetWinsize = old })
		if _, _, err := openPTY(24, 80); err == nil {
			t.Error("openPTY set winsize error = nil")
		}
	})
}

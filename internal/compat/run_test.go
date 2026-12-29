// SPDX-License-Identifier: MIT
package compat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func shellPath(t *testing.T) string {
	t.Helper()
	const sh = "/bin/sh"
	if info, err := os.Stat(sh); err != nil || info.IsDir() {
		t.Skip("/bin/sh is not available")
	}
	return sh
}

func TestRunResultStreamsAndExitCode(t *testing.T) {
	sh := shellPath(t)
	res, err := Run(sh, Invocation{Args: []string{"-c", "printf screen >&2; printf hello; exit 7"}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.ExitCode != 7 {
		t.Errorf("exit code = %d, want 7", res.ExitCode)
	}
	if res.Result != "hello" {
		t.Errorf("result = %q, want hello", res.Result)
	}
	if !strings.Contains(res.Screen, "screen") {
		t.Errorf("screen = %q, want screen output", res.Screen)
	}
	if res.TimedOut {
		t.Error("unexpected timeout")
	}

	res, err = Run(sh, Invocation{
		Args:           []string{"-c", "printf ui >&2; printf result; exit 0"},
		ResultOnStderr: true,
	})
	if err != nil {
		t.Fatalf("Run ResultOnStderr: %v", err)
	}
	if res.ExitCode != 0 || res.Result != "ui" || !strings.Contains(res.Screen, "result") {
		t.Errorf("ResultOnStderr result = %+v", res)
	}

	res, err = Run(sh, Invocation{
		Args:      []string{"-c", "printf both; exit 0"},
		BothToTTY: true,
	})
	if err != nil {
		t.Fatalf("Run BothToTTY: %v", err)
	}
	if res.ExitCode != 0 || res.Result != "" || !strings.Contains(res.Screen, "both") {
		t.Errorf("BothToTTY result = %+v", res)
	}
}

func TestRunStdinAndSteps(t *testing.T) {
	sh := shellPath(t)
	stdin := "from-pipe\n"
	res, err := Run(sh, Invocation{Args: []string{"-c", "cat"}, Stdin: &stdin})
	if err != nil {
		t.Fatalf("Run with stdin: %v", err)
	}
	if res.Result != stdin {
		t.Errorf("stdin result = %q, want %q", res.Result, stdin)
	}

	res, err = Run(sh, Invocation{
		Args:  []string{"-c", "printf ready >&2; read x; printf 'got:%s' \"$x\""},
		Input: "hello\n",
	})
	if err != nil {
		t.Fatalf("Run with input: %v", err)
	}
	if !strings.Contains(res.Screen, "ready") {
		t.Errorf("screen missing ready: %q", res.Screen)
	}
	if !strings.HasPrefix(res.Result, "got:hello") {
		t.Errorf("input result = %q, want got:hello", res.Result)
	}

	res, err = Run(sh, Invocation{
		Args:  []string{"-c", "printf WAITMARK >&2; read x; printf 'step:%s' \"$x\""},
		Steps: []InputStep{{WaitFor: "WAITMARK", Input: "abc\n"}},
	})
	if err != nil {
		t.Fatalf("Run with steps: %v", err)
	}
	if !strings.HasPrefix(res.Result, "step:abc") {
		t.Errorf("steps result = %q, want step:abc", res.Result)
	}
}

func TestRunTimeout(t *testing.T) {
	sh := shellPath(t)
	start := time.Now()
	res, err := Run(sh, Invocation{
		Args:    []string{"-c", "exec sleep 5"},
		Timeout: 100 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("Run timeout: %v", err)
	}
	if !res.TimedOut {
		t.Errorf("TimedOut = false, result = %+v", res)
	}
	if res.ExitCode != -1 {
		t.Errorf("timeout exit code = %d, want -1", res.ExitCode)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("timeout took %v", elapsed)
	}
}

func TestRunOutputFDAndInputFD(t *testing.T) {
	sh := shellPath(t)
	res, err := Run(sh, Invocation{
		Args:     []string{"-c", "printf fdresult >&3; printf ui >&2"},
		OutputFD: 3,
	})
	if err != nil {
		t.Fatalf("Run OutputFD: %v", err)
	}
	if res.Result != "fdresult" {
		t.Errorf("OutputFD result = %q, want fdresult", res.Result)
	}
	if !strings.Contains(res.Screen, "ui") {
		t.Errorf("OutputFD screen = %q", res.Screen)
	}

	res, err = Run(sh, Invocation{
		Args:    []string{"-c", "printf READYFD >&2; read x <&4; printf 'fd:%s' \"$x\""},
		InputFD: 4,
		Input:   "from-fd\n",
	})
	if err != nil {
		t.Fatalf("Run InputFD: %v", err)
	}
	if !strings.HasPrefix(res.Result, "fd:from-fd") {
		t.Errorf("InputFD result = %q, want fd:from-fd", res.Result)
	}

	// ControllingTTY with OutputFD 3 moves the controlling tty to 4.
	res, err = Run(sh, Invocation{
		Args:           []string{"-c", "printf ctl >&3"},
		OutputFD:       3,
		ControllingTTY: true,
	})
	if err != nil {
		t.Fatalf("Run ControllingTTY collision: %v", err)
	}
	if res.Result != "ctl" {
		t.Errorf("ControllingTTY collision result = %q", res.Result)
	}

	// OutputFD 5 with ControllingTTY leaves fd 4 as a /dev/null placeholder.
	res, err = Run(sh, Invocation{
		Args:           []string{"-c", "printf gap >&5"},
		OutputFD:       5,
		ControllingTTY: true,
	})
	if err != nil {
		t.Fatalf("Run ControllingTTY gap: %v", err)
	}
	if res.Result != "gap" {
		t.Errorf("ControllingTTY gap result = %q", res.Result)
	}
}

func TestRunStartError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	if _, err := Run(missing, Invocation{}); err == nil {
		t.Error("Run accepted a missing binary")
	}
	if _, err := Run(missing, Invocation{OutputFD: 3}); err == nil {
		t.Error("Run accepted a missing binary with OutputFD")
	}
	if _, err := Run(missing, Invocation{ResultOnStderr: true, OutputFD: 3}); err == nil {
		t.Error("Run accepted a missing binary with ResultOnStderr")
	}
}

func TestOpenPTY(t *testing.T) {
	master, slave, err := openPTY(24, 80)
	if err != nil {
		t.Fatalf("openPTY: %v", err)
	}
	if master == nil || slave == nil {
		t.Fatal("openPTY returned nil files")
	}
	_ = master.Close()
	_ = slave.Close()
}

func TestPtySinkHelpers(t *testing.T) {
	s := &ptySink{ready: make(chan struct{})}
	select {
	case <-s.ready:
		t.Fatal("ready closed before write")
	default:
	}
	if n, err := s.Write([]byte("hello")); err != nil || n != 5 {
		t.Fatalf("Write = (%d, %v)", n, err)
	}
	select {
	case <-s.ready:
	default:
		t.Fatal("ready not closed after write")
	}
	if got := s.String(); got != "hello" {
		t.Errorf("String = %q", got)
	}
	s.waitContains("ell", 100*time.Millisecond)
	start := time.Now()
	s.waitContains("missing", 15*time.Millisecond)
	if time.Since(start) < 10*time.Millisecond {
		t.Error("waitContains returned before timeout")
	}
	s.waitQuiet(time.Millisecond)
	s.waitQuiet(50 * time.Millisecond)
}

func TestFindReferenceMoreCases(t *testing.T) {
	dir := t.TempDir()
	// A valid executable override is returned.
	reference := filepath.Join(dir, "dialog")
	if err := os.WriteFile(reference, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YOSHINON_COMPAT_DIALOG", reference)
	if got, ok := FindReference("dialog"); !ok || got != reference {
		t.Fatalf("FindReference override = (%q, %v)", got, ok)
	}

	// A non-executable override is rejected.
	notExec := filepath.Join(dir, "not-exec")
	if err := os.WriteFile(notExec, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YOSHINON_COMPAT_DIALOG", notExec)
	if got, ok := FindReference("dialog"); ok {
		t.Fatalf("FindReference accepted non-executable override %q", got)
	}

	// Search PATH, skipping non-executable files, directories, and wrappers.
	dirSearch := filepath.Join(dir, "bin")
	if err := os.Mkdir(dirSearch, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirSearch, "whiptail"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dirSearch, "whiptail2"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "sub"), filepath.Join(dir, "whiptail-dir")); err != nil {
		t.Fatal(err)
	}
	realDir := filepath.Join(dir, "ref")
	if err := os.Mkdir(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// A symlink whose resolved basename contains "yoshinon" is skipped even
	// if its contents are not a wrapper script.
	yoshLinkTarget := filepath.Join(dir, "yoshinon-real")
	if err := os.WriteFile(yoshLinkTarget, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(yoshLinkTarget, filepath.Join(dirSearch, "dialog")); err != nil {
		t.Fatal(err)
	}
	realDialog := filepath.Join(realDir, "dialog")
	if err := os.WriteFile(realDialog, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirSearch, "cat"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YOSHINON_COMPAT_DIALOG", "")
	t.Setenv("PATH", dirSearch+string(os.PathListSeparator)+realDir)
	got, ok := FindReference("dialog")
	if !ok || got != realDialog {
		t.Fatalf("FindReference dialog = (%q, %v), want %q", got, ok, realDialog)
	}
	// Non-wrapper executable non-symlink is accepted.
	if got, ok := FindReference("cat"); !ok || got != filepath.Join(dirSearch, "cat") {
		t.Fatalf("FindReference cat = (%q, %v)", got, ok)
	}
	// Missing name is not found.
	if got, ok := FindReference("missing-tool"); ok {
		t.Fatalf("FindReference found unexpected %q", got)
	}
	if isExecutable(filepath.Join(dir, "sub")) {
		t.Error("isExecutable accepted a directory")
	}
	if isExecutable(filepath.Join(dir, "missing")) {
		t.Error("isExecutable accepted a missing file")
	}
	if isYoshinonWrapper(filepath.Join(dir, "missing")) {
		t.Error("isYoshinonWrapper accepted a missing file")
	}
	if isYoshinonWrapper(reference) {
		t.Errorf("isYoshinonWrapper rejected ordinary script %q", reference)
	}
}

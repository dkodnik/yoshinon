// SPDX-License-Identifier: MIT
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
	"yoshinon/internal/testutil"
)

const stressProcessTimeout = 20 * time.Second

// stressTestHelperCommand builds a TestMainHelper child command whose argument
// list is stored in a temporary JSON file.  The file avoids the per-variable
// environment-size limit when a stress test passes thousands of list items.
func stressTestHelperCommand(t *testing.T, ctx context.Context, args []string) *exec.Cmd {
	t.Helper()
	data, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	argsPath := filepath.Join(home, "args.json")
	if err := os.WriteFile(argsPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMainHelper$")
	cmd.Env = append(os.Environ(),
		"YOSHINON_MAIN_HELPER=1",
		"YOSHINON_MAIN_ARGS_FILE="+argsPath,
		"HOME="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, "config"),
		"YOSHINON_LANG=en",
		"YOSHINON_THEME=default",
		"YOSHINON_I18N_AUTO=0",
		"LC_ALL=C",
		"LC_MESSAGES=",
		"LANGUAGE=",
		"LANG=C",
	)
	return cmd
}

type stressSession struct {
	t        *testing.T
	cmd      *exec.Cmd
	master   *os.File
	tty      *lockedBuffer
	stdout   bytes.Buffer
	ctx      context.Context
	cancel   context.CancelFunc
	readDone chan struct{}
	waitDone chan struct{}
	waitErr  error
	waited   bool
}

// startStressSession starts a child process with stdout captured separately
// and stderr/stdin (or just stderr when stdinData is non-nil) on a PTY.  All
// waits are bounded by stressProcessTimeout, so a hang fails instead of
// blocking the test binary.
func startStressSession(t *testing.T, args []string, rows, cols uint16, stdinData *string) *stressSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), stressProcessTimeout)
	master, slave := testutil.OpenPTY(t, rows, cols)
	cmd := stressTestHelperCommand(t, ctx, args)
	cmd.Stderr = slave
	if stdinData != nil {
		cmd.Stdin = strings.NewReader(*stdinData)
	} else {
		cmd.Stdin = slave
	}
	s := &stressSession{
		t:        t,
		cmd:      cmd,
		master:   master,
		tty:      &lockedBuffer{},
		ctx:      ctx,
		cancel:   cancel,
		readDone: make(chan struct{}),
		waitDone: make(chan struct{}),
	}
	cmd.Stdout = &s.stdout
	if err := cmd.Start(); err != nil {
		_ = slave.Close()
		_ = master.Close()
		cancel()
		t.Fatalf("start stress command: %v", err)
	}
	_ = slave.Close()
	go func() {
		_, _ = io.Copy(s.tty, master)
		close(s.readDone)
	}()
	go func() {
		s.waitErr = cmd.Wait()
		close(s.waitDone)
	}()
	t.Cleanup(func() {
		s.cancel()
		if !s.waited {
			_ = s.cmd.Process.Kill()
		}
		_ = s.master.Close()
		<-s.waitDone
		<-s.readDone
	})
	return s
}

// waitForOutput waits until the PTY has produced some output and then gives
// Bubble Tea a short moment to finish entering raw mode and reading terminal
// query responses, like the existing PTY test helpers.
func (s *stressSession) waitForOutput() {
	s.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for s.tty.String() == "" {
		if time.Now().After(deadline) {
			s.t.Fatalf("timed out waiting for initial PTY output")
		}
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)
}

func (s *stressSession) waitFor(substr string, timeout time.Duration) {
	s.t.Helper()
	deadline := time.Now().Add(timeout)
	for !s.tty.Contains(substr) {
		select {
		case <-s.waitDone:
			time.Sleep(30 * time.Millisecond)
			if !s.tty.Contains(substr) {
				s.t.Fatalf("process exited before %q appeared in output:\n%s", substr, s.tty.String())
			}
			return
		default:
		}
		if time.Now().After(deadline) {
			s.t.Fatalf("timed out waiting for %q in output:\n%s", substr, s.tty.String())
		}
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)
}

func (s *stressSession) write(input string) {
	s.t.Helper()
	done := make(chan error, 1)
	go func() {
		_, err := s.master.WriteString(input)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			s.t.Fatalf("write stress PTY input: %v", err)
		}
	case <-s.ctx.Done():
		s.t.Fatalf("timed out writing stress PTY input (%d bytes)", len(input))
	}
}

func (s *stressSession) resize(rows, cols uint16) {
	s.t.Helper()
	if err := unix.IoctlSetWinsize(int(s.master.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: rows, Col: cols}); err != nil {
		s.t.Fatalf("set stress PTY size %dx%d: %v", rows, cols, err)
	}
	if err := s.cmd.Process.Signal(syscall.SIGWINCH); err != nil {
		s.t.Fatalf("signal SIGWINCH: %v", err)
	}
}

func (s *stressSession) wait() (code int, tty, stdout string) {
	s.t.Helper()
	<-s.waitDone
	s.waited = true
	_ = s.master.Close()
	<-s.readDone
	if s.ctx.Err() != nil {
		s.t.Fatalf("process hung and was killed after %s:\n%s", stressProcessTimeout, s.tty.String())
	}
	return exitCode(s.t, s.waitErr), s.tty.String(), s.stdout.String()
}

var conventionalExitCodes = map[int]bool{0: true, 1: true, 2: true, 3: true, 255: true}

func assertNoStressPanic(t *testing.T, tty, stdout string) {
	t.Helper()
	for _, output := range []string{tty, stdout} {
		lower := strings.ToLower(output)
		if strings.Contains(lower, "panic:") || strings.Contains(lower, "fatal error:") || strings.Contains(lower, "stack trace") {
			t.Fatalf("process panicked or crashed:\n%s", output)
		}
	}
}

func assertStressExit(t *testing.T, code int, want []int, tty, stdout string) {
	t.Helper()
	assertNoStressPanic(t, tty, stdout)
	if !conventionalExitCodes[code] {
		t.Fatalf("exit code %d is outside the dialog convention {0,1,2,3,255}\n%s", code, tty)
	}
	for _, allowed := range want {
		if code == allowed {
			return
		}
	}
	t.Fatalf("exit code = %d, want %v\n%s", code, want, tty)
}

func stressListArgs(box string, count int) []string {
	args := []string{box, "Pick", "12", "50", "10"}
	for i := 0; i < count; i++ {
		tag := fmt.Sprintf("t%05d", i)
		item := fmt.Sprintf("Item %05d", i)
		if box == "--menu" {
			args = append(args, tag, item)
			continue
		}
		status := "OFF"
		if i == count-1 {
			status = "ON"
		}
		args = append(args, tag, item, status)
	}
	return args
}

func TestStressLargeLists(t *testing.T) {
	const items = 10000
	for _, box := range []string{"--menu", "--checklist", "--radiolist"} {
		t.Run(box, func(t *testing.T) {
			s := startStressSession(t, stressListArgs(box, items), 24, 80, nil)
			s.waitFor("Item 00000", 10*time.Second)
			// Jump to the last row (End) and accept it.
			s.write("\x1b[F\r")
			code, tty, stdout := s.wait()
			assertStressExit(t, code, []int{0}, tty, stdout)
			if stdout != "t09999" {
				t.Errorf("result = %q, want t09999", stdout)
			}
		})
	}
}

func TestStressLargeTextbox(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.txt")
	var content strings.Builder
	for i := 0; i < 50000; i++ {
		fmt.Fprintf(&content, "line %06d %s\n", i, strings.Repeat("x", 60))
	}
	if err := os.WriteFile(path, []byte(content.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	s := startStressSession(t, boxFirst("--scrollbar", "--textbox", path, "24", "80"), 24, 80, nil)
	s.waitFor("line 000000", 10*time.Second)
	s.write("\x1b[6~\x1b[6~\x1b[F\r")
	code, tty, stdout := s.wait()
	assertStressExit(t, code, []int{0}, tty, stdout)
	if stdout != "" {
		t.Errorf("textbox stdout = %q, want empty", stdout)
	}
}

func TestStressMinimumTerminal(t *testing.T) {
	dir := t.TempDir()
	textPath := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(textPath, []byte("hello minimum"), 0o600); err != nil {
		t.Fatal(err)
	}
	gaugeInput := "50\n100\n"
	progressInput := "line one\nline two\n"
	tests := []struct {
		name      string
		args      []string
		input     string
		stdinData *string
	}{
		{"msgbox", []string{"--msgbox", "Hello", "20", "80"}, "\r", nil},
		{"infobox", []string{"--infobox", "Info", "20", "80"}, "", nil},
		{"yesno", []string{"--yesno", "Continue?", "20", "80"}, "\r", nil},
		{"inputbox", []string{"--inputbox", "Type", "20", "80", "abc"}, "\r", nil},
		{"passwordbox", []string{"--passwordbox", "Secret", "20", "80"}, "pw\r", nil},
		{"menu", []string{"--menu", "Pick", "20", "80", "10", "a", "Alpha", "b", "Bravo"}, "\r", nil},
		{"checklist", []string{"--checklist", "Pick", "20", "80", "10", "a", "Alpha", "on", "b", "Bravo", "off"}, "\r", nil},
		{"radiolist", []string{"--radiolist", "Pick", "20", "80", "10", "a", "Alpha", "on", "b", "Bravo", "off"}, "\r", nil},
		{"gauge", []string{"--gauge", "Load", "20", "80"}, "", &gaugeInput},
		{"textbox", []string{"--scrollbar", "--textbox", textPath, "20", "80"}, "\r", nil},
		{"form", []string{"--form", "Fill", "20", "80", "3", "Name:", "1", "1", "abc", "1", "10", "8", "8"}, "\r", nil},
		{"fselect", []string{"--fselect", dir, "20", "80"}, "\r", nil},
		{"dselect", []string{"--dselect", dir, "20", "80"}, "\r", nil},
		{"calendar", []string{"--calendar", "Pick", "20", "80", "1", "1", "2026"}, "\r", nil},
		{"timebox", []string{"--timebox", "Pick", "20", "80", "1", "2", "3"}, "\r", nil},
		{"pause", []string{"--pause", "Wait", "20", "80", "5"}, "\r", nil},
		{"progressbox", []string{"--progressbox", "20", "80"}, "", &progressInput},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := startStressSession(t, boxFirst(tc.args...), 9, 20, tc.stdinData)
			if tc.input != "" {
				s.waitForOutput()
				s.write(tc.input)
			}
			code, tty, stdout := s.wait()
			assertStressExit(t, code, []int{0}, tty, stdout)
		})
	}
}

func TestStressRapidKeys(t *testing.T) {
	t.Run("menu navigation burst", func(t *testing.T) {
		s := startStressSession(t, stressListArgs("--menu", 200), 24, 80, nil)
		s.waitFor("Item 00000", 10*time.Second)
		const sequence = "\x1b[Bj\x1b[A\x1b[6~\x1b[5~\x1b[F\x1b[H"
		s.write(strings.Repeat(sequence, 250) + "\r")
		code, tty, stdout := s.wait()
		assertStressExit(t, code, []int{0}, tty, stdout)
		if stdout != "t00000" {
			t.Errorf("result after rapid navigation = %q, want t00000", stdout)
		}
	})
	t.Run("inputbox typing burst", func(t *testing.T) {
		s := startStressSession(t, []string{"--max-input", "32", "--inputbox", "Type", "8", "40"}, 24, 80, nil)
		s.waitForOutput()
		s.write(strings.Repeat("x", 1000) + "\r")
		code, tty, stdout := s.wait()
		assertStressExit(t, code, []int{0}, tty, stdout)
		if want := strings.Repeat("x", 32); stdout != want {
			t.Errorf("inputbox result length = %d, want %d", len(stdout), len(want))
		}
	})
}

func TestStressWindowResizes(t *testing.T) {
	t.Run("menu rapid resizes", func(t *testing.T) {
		s := startStressSession(t, stressListArgs("--menu", 100), 24, 80, nil)
		s.waitFor("Item 00000", 10*time.Second)
		sizes := [][2]uint16{{9, 20}, {40, 120}, {24, 80}, {12, 30}, {60, 200}, {9, 20}, {24, 80}}
		for i := 0; i < 28; i++ {
			size := sizes[i%len(sizes)]
			s.resize(size[0], size[1])
			s.write("\x1b[B")
			time.Sleep(2 * time.Millisecond)
		}
		s.resize(24, 80)
		s.write("\x1b[H\r")
		code, tty, stdout := s.wait()
		assertStressExit(t, code, []int{0}, tty, stdout)
		if stdout != "t00000" {
			t.Errorf("result after resizes = %q, want t00000", stdout)
		}
	})
	t.Run("textbox with scrollbar", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "resize.txt")
		var content strings.Builder
		for i := 0; i < 500; i++ {
			fmt.Fprintf(&content, "row %04d %s\n", i, strings.Repeat("y", 30))
		}
		if err := os.WriteFile(path, []byte(content.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		s := startStressSession(t, boxFirst("--scrollbar", "--textbox", path, "12", "40"), 24, 80, nil)
		s.waitFor("row 0000", 10*time.Second)
		for i := 0; i < 12; i++ {
			if i%2 == 0 {
				s.resize(9, 20)
			} else {
				s.resize(30, 100)
			}
			s.write("\x1b[B")
		}
		s.resize(24, 80)
		s.write("\r")
		code, tty, stdout := s.wait()
		assertStressExit(t, code, []int{0}, tty, stdout)
		if stdout != "" {
			t.Errorf("textbox stdout = %q, want empty", stdout)
		}
	})
}

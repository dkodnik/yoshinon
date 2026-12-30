// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestStage203PTYExitAndResultCodes(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		input  string
		code   int
		stdout string
	}{
		{"inputbox enter", []string{"--inputbox", "Value", "8", "40", "seed"}, "\r", 0, "seed"},
		{"inputbox typed", []string{"--inputbox", "Value", "8", "40"}, "typed\r", 0, "typed"},
		{"inputbox cancel", []string{"--defaultno", "--inputbox", "Value", "8", "40", "seed"}, "\r", 1, ""},
		{"inputbox defaultno ignores typing", []string{"--defaultno", "--quoted", "--inputbox", "Value", "8", "40"}, "x\r", 1, ""},
		{"inputbox defaultno tab types", []string{"--defaultno", "--inputbox", "Value", "8", "40"}, "x\tx\r", 0, "x"},
		{"inputbox extra", []string{"--extra-button", "--inputbox", "Value", "8", "40", "seed"}, "\t\t\r", 3, "seed"},
		{"inputbox extra value", []string{"--extra-button", "--inputbox", "Value", "8", "40"}, "val\t\t\r", 3, "val"},
		{"inputbox escape", []string{"--inputbox", "Value", "8", "40"}, "\x1b", 255, ""},
		{"inputbox ctrl-c", []string{"--inputbox", "Value", "8", "40"}, "\x03", 255, ""},
		{"inputbox nook extra", []string{"--nook", "--extra-button", "--inputbox", "Value", "8", "40", "seed"}, "\t\r", 3, "seed"},
		{"inputbox nook cancel", []string{"--nook", "--inputbox", "Value", "8", "40", "seed"}, "\t\r", 1, ""},
		{"passwordbox enter", []string{"--passwordbox", "Secret", "8", "40"}, "secret\r", 0, "secret"},
		{"passwordbox cancel", []string{"--defaultno", "--passwordbox", "Secret", "8", "40"}, "\r", 1, ""},
		{"passwordbox extra", []string{"--extra-button", "--passwordbox", "Secret", "8", "40"}, "pw\t\t\r", 3, "pw"},
		{"passwordbox escape", []string{"--passwordbox", "Secret", "8", "40"}, "\x1b", 255, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, tc.input)
			if got := exitCode(t, err); got != tc.code {
				t.Fatalf("exit = %d, want %d\n%s", got, tc.code, ttyOut)
			}
			if stdout != tc.stdout {
				t.Errorf("stdout = %q, want %q\n%s", stdout, tc.stdout, ttyOut)
			}
		})
	}
}

func TestStage203PasteUnicodeAndMaxInput(t *testing.T) {
	t.Run("bracketed paste into inputbox", func(t *testing.T) {
		ttyOut, stdout, err := runCommandPTYCaptured(t,
			helperCommand(t, boxFirst("--inputbox", "Name", "8", "40")...), 24, 80,
			"\x1b[200~hello world\x1b[201~\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "hello world" {
			t.Errorf("pasted stdout = %q, want hello world\n%s", stdout, ttyOut)
		}
	})

	t.Run("paste respects max input", func(t *testing.T) {
		ttyOut, stdout, err := runCommandPTYCaptured(t,
			helperCommand(t, boxFirst("--max-input", "5", "--inputbox", "Name", "8", "40")...), 24, 80,
			"\x1b[200~abcdefgh\x1b[201~\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "abcde" {
			t.Errorf("max-input paste stdout = %q, want abcde\n%s", stdout, ttyOut)
		}
	})

	t.Run("bracketed paste into passwordbox is masked", func(t *testing.T) {
		ttyOut, stdout, err := runCommandPTYCaptured(t,
			helperCommand(t, boxFirst("--passwordbox", "Secret", "8", "40")...), 24, 80,
			"\x1b[200~topsecret\x1b[201~\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "topsecret" {
			t.Errorf("password paste stdout = %q, want topsecret", stdout)
		}
		if strings.Contains(ttyOut, "topsecret") {
			t.Errorf("password paste leaked into terminal output:\n%s", ttyOut)
		}
	})

	t.Run("unicode and CJK input", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			args []string
		}{
			{"inputbox", []string{"--inputbox", "Name", "8", "40"}},
			{"passwordbox", []string{"--passwordbox", "Secret", "8", "40"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, "你好\r")
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
				}
				if stdout != "你好" {
					t.Errorf("CJK stdout = %q, want 你好\n%s", stdout, ttyOut)
				}
				if tc.name == "passwordbox" && strings.Contains(ttyOut, "你好") {
					t.Errorf("passwordbox leaked CJK password:\n%s", ttyOut)
				}
			})
		}
	})

	t.Run("max input truncates typing", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			args  []string
			input string
			want  string
		}{
			{"inputbox", []string{"--max-input", "3", "--inputbox", "Name", "8", "40"}, "abcdef\r", "abc"},
			{"passwordbox", []string{"--max-input", "2", "--passwordbox", "Secret", "8", "40"}, "secret\r", "se"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, tc.input)
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
				}
				if stdout != tc.want {
					t.Errorf("stdout = %q, want %q\n%s", stdout, tc.want, ttyOut)
				}
			})
		}
	})
}

func TestStage203MouseFieldAndButtonFocus(t *testing.T) {
	click := func(col, row int) string {
		return fmt.Sprintf("\x1b[<0;%d;%dM\x1b[<0;%d;%dm", col, row, col, row)
	}
	// 8x40 inputbox on 24x80: field at 1-based row 14, column 23; Cancel
	// button at row 16. Start on a button (defaultno), click the field, then
	// type and confirm with Enter.
	ttyOut, stdout, err := runCommandPTYCaptured(t,
		helperCommand(t, boxFirst("--defaultno", "--inputbox", "Name", "8", "40")...), 24, 80,
		click(25, 14)+"hi\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("field click exit = %d, want 0\n%s", got, ttyOut)
	}
	if stdout != "hi" {
		t.Errorf("field click stdout = %q, want hi\n%s", stdout, ttyOut)
	}

	// Clicking Cancel from the field then Enter cancels.
	ttyOut, stdout, err = runCommandPTYCaptured(t,
		helperCommand(t, boxFirst("--inputbox", "Name", "8", "40")...), 24, 80,
		click(55, 16)+"\r")
	if got := exitCode(t, err); got != 1 {
		t.Fatalf("cancel click exit = %d, want 1\n%s", got, ttyOut)
	}
	if stdout != "" {
		t.Errorf("cancel click stdout = %q, want empty\n%s", stdout, ttyOut)
	}

	// The same field click focuses a passwordbox field for typing.
	ttyOut, stdout, err = runCommandPTYCaptured(t,
		helperCommand(t, boxFirst("--defaultno", "--passwordbox", "Pass", "8", "40")...), 24, 80,
		click(25, 14)+"pw\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("password field click exit = %d, want 0\n%s", got, ttyOut)
	}
	if stdout != "pw" || strings.Contains(ttyOut, "pw") {
		t.Errorf("password field click stdout=%q tty leaked=%v", stdout, strings.Contains(ttyOut, "pw"))
	}

	// --no-mouse ignores the same field click, leaving defaultno on Cancel.
	ttyOut, _, err = runCommandPTYCaptured(t,
		helperCommand(t, boxFirst("--no-mouse", "--defaultno", "--inputbox", "Name", "8", "40")...), 24, 80,
		click(25, 14)+"hi\r")
	if got := exitCode(t, err); got != 1 {
		t.Fatalf("no-mouse field click exit = %d, want 1\n%s", got, ttyOut)
	}
}

func TestStage203CursorVisibilityAndNoColor(t *testing.T) {
	ttyOut, _, err := runCommandPTYCaptured(t,
		helperCommand(t, boxFirst("--cursorcolor", "7;8;9", "--inputbox", "Name", "8", "40", "abc")...), 24, 80, "\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
	}
	if !strings.Contains(ttyOut, "\x1b[?25h") {
		t.Errorf("inputbox did not show the terminal cursor:\n%q", ttyOut)
	}
	if !strings.Contains(ttyOut, "#070809") {
		t.Errorf("inputbox did not apply the theme cursor color:\n%q", ttyOut)
	}

	noColor, _, err := runCommandPTYCaptured(t,
		noColorCommand(t, boxFirst("--inputbox", "Name", "8", "40", "abc")...), 24, 80, "\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("NO_COLOR exit = %d, want 0\n%s", got, noColor)
	}
	if colors := colorSGRs(noColor); len(colors) > 0 {
		t.Errorf("NO_COLOR inputbox emitted color SGRs: %q", colors)
	}
	if strings.Contains(noColor, "]12;#") {
		t.Errorf("NO_COLOR inputbox set an explicit cursor color:\n%q", noColor)
	}
}

func TestStage203TimeoutResetsOnTyping(t *testing.T) {
	s := startStressSession(t, boxFirst("--timeout", "2", "--inputbox", "Timeout input", "8", "40"), 24, 80, nil)
	s.waitFor("Timeout input", 5*time.Second)
	time.Sleep(1200 * time.Millisecond)
	s.write("a")
	time.Sleep(1200 * time.Millisecond)
	select {
	case <-s.waitDone:
		code, tty, _ := s.wait()
		t.Fatalf("dialog exited with %d before the reset timeout:\n%s", code, tty)
	default:
	}
	s.write("\r")
	code, tty, stdout := s.wait()
	if code != 0 || stdout != "a" {
		t.Fatalf("exit after reset timeout = %d stdout=%q, want 0 and a\n%s", code, stdout, tty)
	}
}

func TestStage203StartupTooSmall(t *testing.T) {
	for _, name := range []string{"inputbox", "passwordbox"} {
		t.Run(name, func(t *testing.T) {
			args := []string{"--" + name, "Message", "20", "80"}
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 8, 20, "")
			if got := exitCode(t, err); got != 1 {
				t.Fatalf("exit = %d, want 1\n%s", got, ttyOut)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			if !strings.Contains(strings.ToLower(ttyOut), "small") {
				t.Errorf("too-small error missing:\n%s", ttyOut)
			}
		})
	}
}

func TestStage203RuntimeResizeShrinkAndRestore(t *testing.T) {
	s := startStressSession(t, boxFirst("--inputbox", "Resize input", "8", "40", "seed"), 24, 80, nil)
	s.waitFor("Resize input", 5*time.Second)
	s.resize(8, 19)
	s.waitFor("small!", 5*time.Second)
	// Clicks at the old Cancel button location must be ignored while small.
	s.write("\x1b[<0;58;16M\x1b[<0;58;16m")
	time.Sleep(80 * time.Millisecond)
	offset := lockedLen(s.tty)
	s.resize(24, 80)
	s.waitForAfter(offset, "Resize input", 5*time.Second)
	s.write("\r")
	code, tty, stdout := s.wait()
	if code != 0 || stdout != "seed" {
		t.Fatalf("exit after resize = %d stdout=%q, want 0 and seed\n%s", code, stdout, tty)
	}
}

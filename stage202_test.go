// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"
	"time"
)

func lockedLen(b *lockedBuffer) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Len()
}

func lockedSince(b *lockedBuffer, offset int) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.buf.String()
	if offset < 0 || offset > len(s) {
		offset = 0
	}
	return s[offset:]
}

func (s *stressSession) waitForAfter(offset int, substr string, timeout time.Duration) {
	s.t.Helper()
	deadline := time.Now().Add(timeout)
	for !strings.Contains(lockedSince(s.tty, offset), substr) {
		select {
		case <-s.waitDone:
			time.Sleep(30 * time.Millisecond)
			if !strings.Contains(lockedSince(s.tty, offset), substr) {
				s.t.Fatalf("process exited before new output contained %q:\n%s", substr, lockedSince(s.tty, offset))
			}
			return
		default:
		}
		if time.Now().After(deadline) {
			s.t.Fatalf("timed out waiting for new output containing %q:\n%s", substr, lockedSince(s.tty, offset))
		}
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)
}

func TestStage202PTYExitCodes(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		input string
		want  int
	}{
		{"msgbox ok", []string{"--msgbox", "Message", "8", "40"}, "\r", 0},
		{"msgbox escape", []string{"--msgbox", "Message", "8", "40"}, "\x1b", 255},
		{"msgbox extra", []string{"--extra-button", "--msgbox", "Message", "8", "40"}, "\t\r", 3},
		{"yesno yes", []string{"--yesno", "Question?", "8", "40"}, "\r", 0},
		{"yesno no", []string{"--yesno", "Question?", "8", "40"}, "\t\r", 1},
		{"yesno extra", []string{"--extra-button", "--yesno", "Question?", "8", "40"}, "\t\r", 3},
		{"yesno escape", []string{"--yesno", "Question?", "8", "40"}, "\x1b", 255},
		{"pause ok", []string{"--pause", "Wait", "8", "40", "5"}, "\r", 0},
		{"pause cancel", []string{"--pause", "Wait", "8", "40", "5"}, "\t\r", 1},
		{"pause escape", []string{"--pause", "Wait", "8", "40", "5"}, "\x1b", 255},
		{"infobox", []string{"--infobox", "Info message", "8", "40"}, "", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := startStressSession(t, tc.args, 24, 80, nil)
			if tc.input != "" {
				s.waitForOutput()
				time.Sleep(500 * time.Millisecond)
				s.write(tc.input)
			}
			code, tty, stdout := s.wait()
			if code != tc.want {
				t.Fatalf("exit = %d, want %d\n%s", code, tc.want, tty)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
		})
	}
}

func TestStage202InfoboxIsNonBlockingAndNonInteractive(t *testing.T) {
	start := time.Now()
	s := startStressSession(t, []string{"--infobox", "Info message", "8", "40"}, 24, 80, nil)
	code, tty, stdout := s.wait()
	if code != 0 {
		t.Fatalf("infobox exit = %d, want 0\n%s", code, tty)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("infobox took %v, want immediate return", elapsed)
	}
	for _, want := range []string{"Info message", "\x1b[?1049h"} {
		if !strings.Contains(tty, want) {
			t.Errorf("infobox output does not contain %q:\n%q", want, tty)
		}
	}
	if strings.Contains(tty, "<OK>") || strings.Contains(tty, "\x1b[?1002h") {
		t.Errorf("infobox rendered buttons or enabled mouse tracking:\n%q", tty)
	}
	if stdout != "" {
		t.Errorf("infobox stdout = %q, want empty", stdout)
	}
}

func TestStage202RuntimeResizeShrinkAndRestore(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		marker string
	}{
		{"msgbox", []string{"--extra-button", "--msgbox", "Resize message", "8", "40"}, "Resize message"},
		{"yesno", []string{"--yesno", "Resize question?", "8", "40"}, "Resize question?"},
		{"pause", []string{"--pause", "Resize wait", "8", "40", "10"}, "Resize wait"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := startStressSession(t, tc.args, 24, 80, nil)
			s.waitFor(tc.marker, 5*time.Second)

			s.resize(8, 19)
			s.waitFor("small!", 5*time.Second)

			// A click at the old Cancel/Extra button position must be ignored
			// while the terminal is below 9x20.
			s.write("\x1b[<0;58;16M\x1b[<0;58;16m")
			time.Sleep(80 * time.Millisecond)

			growOffset := lockedLen(s.tty)
			s.resize(24, 80)
			s.waitForAfter(growOffset, tc.marker, 5*time.Second)

			s.write("\r")
			code, tty, _ := s.wait()
			if code != 0 {
				t.Fatalf("exit after shrink/grow = %d, want 0\n%s", code, tty)
			}
		})
	}
}

func TestStage202TimeoutResetsOnKeyPress(t *testing.T) {
	s := startStressSession(t, boxFirst("--timeout", "2", "--msgbox", "Timeout reset", "8", "40"), 24, 80, nil)
	s.waitFor("Timeout reset", 5*time.Second)
	time.Sleep(1200 * time.Millisecond)
	s.write("x")
	time.Sleep(1200 * time.Millisecond)
	select {
	case <-s.waitDone:
		code, tty, _ := s.wait()
		t.Fatalf("dialog exited with %d before the reset timeout:\n%s", code, tty)
	default:
	}
	s.write("\r")
	code, tty, _ := s.wait()
	if code != 0 {
		t.Fatalf("exit after reset timeout = %d, want 0\n%s", code, tty)
	}
}

func TestStage202MouseMetadataAndNoMouse(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		input string
		alt   bool
		mouse bool
	}{
		{"msgbox", []string{"--msgbox", "M", "8", "40"}, "\r", true, true},
		{"yesno", []string{"--yesno", "Q", "8", "40"}, "\r", true, true},
		{"pause", []string{"--pause", "Wait", "8", "40", "5"}, "\r", true, true},
		{"infobox", []string{"--infobox", "Info", "8", "40"}, "", true, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, _, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, tc.input)
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("default %s exit = %d, want 0\n%s", tc.name, got, out)
			}
			if tc.alt && !strings.Contains(out, "\x1b[?1049h") {
				t.Errorf("%s did not enter the alternate screen", tc.name)
			}
			if tc.mouse {
				for _, seq := range []string{"\x1b[?1002h", "\x1b[?1006h", "\x1b[?1002l", "\x1b[?1006l"} {
					if !strings.Contains(out, seq) {
						t.Errorf("default %s output lacks mouse sequence %q", tc.name, seq)
					}
				}
			}
			if !tc.mouse && strings.Contains(out, "\x1b[?1002") {
				t.Errorf("%s enabled mouse tracking", tc.name)
			}

			if tc.mouse {
				noMouseArgs := append([]string{"--no-mouse"}, tc.args...)
				noMouse, _, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(noMouseArgs...)...), 24, 80, tc.input)
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("--no-mouse %s exit = %d, want 0\n%s", tc.name, got, noMouse)
				}
				for _, seq := range []string{"\x1b[?1002", "\x1b[?1003", "\x1b[?1006"} {
					if strings.Contains(noMouse, seq) {
						t.Errorf("--no-mouse %s output contains tracking sequence %q", tc.name, seq)
					}
				}
			}
		})
	}
}

func TestStage202NoColor(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		input       string
		focusMarker string
	}{
		{"msgbox", []string{"--msgbox", "Hello", "8", "40"}, "\r", "\x1b[7m<OK>"},
		{"yesno", []string{"--yesno", "Continue?", "8", "40"}, "\r", "\x1b[7m<Yes>"},
		{"pause", []string{"--pause", "Wait", "8", "40", "5"}, "\r", "\x1b[7m<OK>"},
		{"infobox", []string{"--infobox", "Info", "8", "40"}, "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, _, err := runCommandPTYCaptured(t, noColorCommand(t, boxFirst(tc.args...)...), 24, 80, tc.input)
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("NO_COLOR %s exit = %d, want 0\n%s", tc.name, got, out)
			}
			if colors := colorSGRs(out); len(colors) > 0 {
				t.Errorf("NO_COLOR %s emitted color SGRs %q", tc.name, colors)
			}
			if tc.focusMarker != "" && !strings.Contains(out, tc.focusMarker) {
				t.Errorf("NO_COLOR %s missing focus marker %q", tc.name, tc.focusMarker)
			}
		})
	}
}

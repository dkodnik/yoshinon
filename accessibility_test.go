// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func noColorCommand(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	cmd := helperCommand(t, args...)
	cmd.Env = append(cmd.Env, "NO_COLOR=1")
	return cmd
}

var sgrRe = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

// colorSGRs returns SGR sequences that select a foreground or background
// color.  Reset, bold, underline and reverse-video attributes are allowed
// when NO_COLOR is active.
func colorSGRs(out string) []string {
	var found []string
	for _, match := range sgrRe.FindAllStringSubmatch(out, -1) {
		for _, part := range strings.Split(match[1], ";") {
			if part == "" {
				continue
			}
			n, err := strconv.Atoi(part)
			if err != nil {
				found = append(found, match[0])
				break
			}
			// 30-37/38/39 and 90-97 are foreground colors, 40-47/48/49
			// and 100-107 are background colors.
			if (n >= 30 && n <= 39) || (n >= 40 && n <= 49) ||
				(n >= 90 && n <= 97) || (n >= 100 && n <= 107) {
				found = append(found, match[0])
				break
			}
		}
	}
	return found
}

func TestNoColorMetaOutput(t *testing.T) {
	t.Run("help", func(t *testing.T) {
		stdout, stderr, err := testutil.RunCommand(t, noColorCommand(t, "--help"), "")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("--help exit = %d, want 0 (%s)", got, stderr)
		}
		out := stdout + stderr
		if strings.Contains(out, "\x1b") {
			t.Errorf("--help emitted ANSI escapes with NO_COLOR:\n%q", out)
		}
		for _, want := range []string{"Box options:", "--msgbox", "--version"} {
			if !strings.Contains(out, want) {
				t.Errorf("--help with NO_COLOR does not contain %q", want)
			}
		}
	})

	t.Run("version", func(t *testing.T) {
		stdout, stderr, err := testutil.RunCommand(t, noColorCommand(t, "--version"), "")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("--version exit = %d, want 0 (%s)", got, stderr)
		}
		out := stdout + stderr
		if strings.Contains(out, "\x1b") {
			t.Errorf("--version emitted ANSI escapes with NO_COLOR:\n%q", out)
		}
		for _, want := range []string{"yoshinon :", "Commit ID :"} {
			if !strings.Contains(out, want) {
				t.Errorf("--version with NO_COLOR does not contain %q", want)
			}
		}
	})

	t.Run("errors", func(t *testing.T) {
		stdout, stderr, err := testutil.RunCommand(t, noColorCommand(t, "--not-a-box"), "")
		if got := exitCode(t, err); got != 1 {
			t.Fatalf("invalid box exit = %d, want 1", got)
		}
		out := stdout + stderr
		if strings.Contains(out, "\x1b") {
			t.Errorf("error output emitted ANSI escapes with NO_COLOR:\n%q", out)
		}
		if !strings.Contains(out, "--not-a-box") {
			t.Errorf("error output does not name the invalid argument:\n%s", out)
		}
	})
}

func TestNoColorAllBoxes(t *testing.T) {
	dir := t.TempDir()
	textFile := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(textFile, []byte("first line\nsecond line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	selectDir := filepath.Join(dir, "select")
	if err := os.MkdirAll(filepath.Join(selectDir, "child"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(selectDir, "note.txt"), []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	selectFile := filepath.Join(selectDir, "note.txt")

	common := []string{
		"--theme", "hacker",
		"--bgcolor", "1;2;3",
		"--boxcolor", "4;5;6",
		"--cursorcolor", "7;8;9",
	}
	tests := []struct {
		name  string
		args  []string
		input string
		stdin bool // feed input on stdin instead of the PTY
	}{
		{"msgbox", []string{"--msgbox", "Hello", "8", "40"}, "\r", false},
		{"yesno", []string{"--yesno", "Continue?", "8", "40"}, "\r", false},
		{"infobox", []string{"--infobox", "Info", "8", "40"}, "", false},
		{"inputbox", []string{"--inputbox", "Type", "8", "40", "init"}, "hi\r", false},
		{"passwordbox", []string{"--passwordbox", "Secret", "8", "40"}, "pw\r", false},
		{"menu", []string{"--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"}, "\r", false},
		{"checklist", []string{"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off"}, "\r", false},
		{"radiolist", []string{"--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off"}, "\r", false},
		{"gauge", []string{"--gauge", "Loading", "8", "40"}, "50\n100\n", true},
		{"textbox", []string{"--textbox", textFile, "8", "40"}, "\r", false},
		{"form", []string{"--form", "Profile", "12", "50", "2",
			"Name:", "1", "1", "Alice", "1", "10", "5", "5"}, "\r", false},
		{"fselect", []string{"--fselect", selectFile, "12", "50"}, "\r", false},
		{"dselect", []string{"--dselect", selectDir, "12", "50"}, "\r", false},
		{"calendar", []string{"--calendar", "Pick date", "12", "50", "15", "6", "2026"}, "\r", false},
		{"timebox", []string{"--timebox", "Pick time", "12", "50", "12", "34", "56"}, "\r", false},
		{"pause", []string{"--pause", "Wait", "8", "40", "5"}, "\r", false},
		{"progressbox", []string{"--progressbox", "Working", "8", "40"}, "alpha\nbeta\n", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			args := boxFirst(append(append([]string{}, common...), test.args...)...)
			cmd := noColorCommand(t, args...)
			var out string
			var err error
			if test.stdin {
				out, err = testutil.RunCommandPTY(t, cmd, 24, 80, test.input, false)
			} else {
				out, _, err = runCommandPTYCaptured(t, cmd, 24, 80, test.input)
			}
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0\n%s", got, out)
			}
			if colors := colorSGRs(out); len(colors) > 0 {
				t.Errorf("output contains color SGRs with NO_COLOR: %q\n%s", colors, out)
			}
		})
	}

	t.Run("focus stays visible", func(t *testing.T) {
		msgboxOut, _, err := runCommandPTYCaptured(t, noColorCommand(t,
			boxFirst(append(append([]string{}, common...), "--msgbox", "Hello", "8", "40")...)...),
			24, 80, "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("msgbox exit = %d, want 0", got)
		}
		if !strings.Contains(msgboxOut, "\033[7m<OK>") {
			t.Errorf("focused OK button is not reverse video with NO_COLOR:\n%q", msgboxOut)
		}

		menuArgs := append(append([]string{}, common...),
			"--item-help", "--scrollbar",
			"--menu", "Pick", "10", "50", "3",
			"a", "Alpha", "Hint Alpha",
			"b", "Bravo", "Hint Bravo",
			"c", "Charlie", "Hint Charlie",
			"d", "Delta", "Hint Delta",
			"e", "Echo", "Hint Echo",
		)
		menuOut, _, err := runCommandPTYCaptured(t, noColorCommand(t,
			boxFirst(menuArgs...)...), 24, 80, "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("menu exit = %d, want 0", got)
		}
		for _, want := range []string{"\033[7m", "\033[1m Hint Alpha", "█"} {
			if !strings.Contains(menuOut, want) {
				t.Errorf("menu NO_COLOR output does not contain %q:\n%q", want, menuOut)
			}
		}
		if colors := colorSGRs(menuOut); len(colors) > 0 {
			t.Errorf("menu output contains color SGRs with NO_COLOR: %q", colors)
		}

		gaugeOutput, err := testutil.RunCommandPTY(t, noColorCommand(t,
			boxFirst(append(append([]string{}, common...), "--gauge", "Loading", "8", "40")...)...),
			24, 80, "50\n100\n", false)
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("gauge exit = %d, want 0\n%s", got, gaugeOutput)
		}
		if !strings.Contains(gaugeOutput, "\033[7m█") {
			t.Errorf("gauge bar is not reverse video with NO_COLOR:\n%q", gaugeOutput)
		}
	})
}

func TestEmptyNoColorStillUsesColor(t *testing.T) {
	cmd := helperCommand(t, boxFirst("--msgbox", "Hello", "8", "40")...)
	out, _, err := runCommandPTYCaptured(t, cmd, 24, 80, "\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("msgbox exit = %d, want 0", got)
	}
	if !strings.Contains(out, "48;2;100;149;237") {
		t.Errorf("empty NO_COLOR unexpectedly disabled theme colors:\n%q", out)
	}
}

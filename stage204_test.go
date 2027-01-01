// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"yoshinon/internal/tui"
)

func TestStage204PTYExitAndResultCodes(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		input  string
		code   int
		stdout string
	}{
		{
			"menu ok",
			[]string{"--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"},
			"j\r", 0, "b",
		},
		{
			"menu cancel",
			[]string{"--defaultno", "--menu", "Pick", "10", "50", "3", "a", "Alpha"},
			"\r", 1, "",
		},
		{
			"menu extra",
			[]string{"--extra-button", "--default-button", "extra", "--menu", "Pick", "10", "50", "3", "a", "Alpha"},
			"\r", 3, "a",
		},
		{
			"menu item help",
			[]string{"--item-help", "--help-button", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "Hint A"},
			"\t\t\t\r", 2, "HELP Hint A",
		},
		{
			"menu escape",
			[]string{"--menu", "Pick", "10", "50", "3", "a", "Alpha"},
			"\x1b", 255, "",
		},
		{
			"checklist ok toggled",
			[]string{"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off"},
			"j \r", 0, "a b",
		},
		{
			"checklist cancel",
			[]string{"--defaultno", "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on"},
			"\r", 1, "",
		},
		{
			"checklist extra",
			[]string{"--extra-button", "--default-button", "extra", "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on"},
			"\r", 3, "a",
		},
		{
			"checklist item help",
			[]string{"--item-help", "--help-button", "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on", "Hint A"},
			"\t\t\t\r", 2, "HELP Hint A",
		},
		{
			"radiolist selects row",
			[]string{"--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off"},
			"j \r", 0, "b",
		},
		{
			"radiolist cancel",
			[]string{"--defaultno", "--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "on"},
			"\r", 1, "",
		},
		{
			"radiolist extra",
			[]string{"--extra-button", "--default-button", "extra", "--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "on"},
			"\r", 3, "a",
		},
		{
			"radiolist item help",
			[]string{"--item-help", "--help-button", "--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "on", "Hint A"},
			"\t\t\t\r", 2, "HELP Hint A",
		},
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

func TestStage204LongAndCJKRows(t *testing.T) {
	long := strings.Repeat("abcdefghijklmnopqrstuvwxyz", 3)
	cjk := strings.Repeat("日本語", 30)
	boxes := []struct {
		name  string
		box   string
		extra []string
		input string
	}{
		{"menu", "--menu", nil, "j\r"},
		{"checklist", "--checklist", []string{"off"}, "j \r"},
		{"radiolist", "--radiolist", []string{"off"}, "j \r"},
	}
	for _, tc := range boxes {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{tc.box, "Pick", "10", "50", "3", "a", long}
			if tc.extra != nil {
				args = append(args, tc.extra...)
			}
			args = append(args, "b", cjk)
			if tc.extra != nil {
				args = append(args, tc.extra...)
			}
			args = append(args, "c", "Short")
			if tc.extra != nil {
				args = append(args, tc.extra...)
			}
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, tc.input)
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
			}
			if stdout != "b" {
				t.Errorf("stdout = %q, want b", stdout)
			}
			if strings.Contains(ttyOut, long) {
				t.Errorf("long row was not clipped:\n%s", ttyOut)
			}
			if strings.Contains(ttyOut, cjk) {
				t.Errorf("CJK row was not clipped:\n%s", ttyOut)
			}
		})
	}

	t.Run("minimum terminal clips CJK and accepts selection", func(t *testing.T) {
		args := []string{"--menu", "Pick", "20", "80", "10", "a", long, "b", cjk}
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 9, 20, "j\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "b" {
			t.Errorf("stdout = %q, want b\n%s", stdout, ttyOut)
		}
		if strings.Contains(ttyOut, long) || strings.Contains(ttyOut, cjk) {
			t.Errorf("minimum terminal rendered an unclipped row:\n%s", ttyOut)
		}
		wantClipped := tui.Clip("b "+cjk, 13)
		if !strings.Contains(ttyOut, wantClipped) {
			t.Errorf("minimum terminal output missing clipped CJK row %q:\n%s", wantClipped, ttyOut)
		}
	})
}

func stage204ClickCell(x, y int) string {
	return fmt.Sprintf("\x1b[<0;%d;%dM\x1b[<0;%d;%dm", x+1, y+1, x+1, y+1)
}

func stage204ButtonCell(t *testing.T, rows, cols, height, width int, labels []string, want string) (int, int) {
	t.Helper()
	frame, ok := tui.NewFrame(tui.Size{Width: cols, Height: rows}, height, width, "rounded")
	if !ok {
		t.Fatal("frame does not fit")
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, labels)
	for _, label := range row.Labels {
		if label.Label == want {
			return label.Rect.X, label.Rect.Y
		}
	}
	t.Fatalf("button %q not in layout %+v", want, labels)
	return 0, 0
}

func TestStage204ListMouseButtonsAndWheel(t *testing.T) {
	menuArgs := []string{
		"--menu", "Pick", "10", "50", "3",
		"a", "Alpha", "b", "Bravo", "c", "Charlie", "d", "Delta", "e", "Echo",
	}
	cancelX, cancelY := stage204ButtonCell(t, 24, 80, 10, 50, []string{"<OK>", "<Cancel>"}, "<Cancel>")
	okX, okY := stage204ButtonCell(t, 24, 80, 10, 50, []string{"<OK>", "<Cancel>"}, "<OK>")

	for _, tc := range []struct {
		name    string
		args    []string
		input   string
		code    int
		wantOut string
		button  string
		double  bool
	}{
		{"menu cancel click", menuArgs, "", 1, "", "<Cancel>", false},
		{"menu cancel double-click", menuArgs, "", 1, "", "<Cancel>", true},
		{"menu ok double-click", menuArgs, "", 0, "a", "<OK>", true},
		{
			"checklist cancel click",
			[]string{"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off"},
			"", 1, "", "<Cancel>", false,
		},
		{
			"radiolist cancel click",
			[]string{"--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off"},
			"", 1, "", "<Cancel>", false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, y := cancelX, cancelY
			if tc.button == "<OK>" {
				x, y = okX, okY
			}
			input := stage204ClickCell(x, y)
			if tc.double {
				input += stage204ClickCell(x, y)
			} else {
				input += "\r"
			}
			if tc.input != "" {
				input += tc.input
			}
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, input)
			if got := exitCode(t, err); got != tc.code {
				t.Fatalf("exit = %d, want %d\n%s", got, tc.code, ttyOut)
			}
			if stdout != tc.wantOut {
				t.Errorf("stdout = %q, want %q\n%s", stdout, tc.wantOut, ttyOut)
			}
		})
	}

	wheel := func(up bool) string {
		button := 65
		if up {
			button = 64
		}
		return fmt.Sprintf("\x1b[<%d;40;14M", button)
	}
	t.Run("wheel scrolls checklist and radiolist", func(t *testing.T) {
		checkArgs := []string{
			"--checklist", "Pick", "10", "50", "3",
			"a", "Alpha", "off", "b", "Bravo", "off", "c", "Charlie", "off",
			"d", "Delta", "off", "e", "Echo", "off",
		}
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(checkArgs...)...), 24, 80,
			wheel(false)+wheel(false)+" \r")
		if got := exitCode(t, err); got != 0 || stdout != "c" {
			t.Errorf("checklist wheel = code %d stdout %q, want 0/c\n%s", got, stdout, ttyOut)
		}
		radioArgs := []string{
			"--radiolist", "Pick", "10", "50", "3",
			"a", "Alpha", "on", "b", "Bravo", "off", "c", "Charlie", "off",
			"d", "Delta", "off", "e", "Echo", "off",
		}
		ttyOut, stdout, err = runCommandPTYCaptured(t, helperCommand(t, boxFirst(radioArgs...)...), 24, 80,
			wheel(false)+wheel(false)+" \r")
		if got := exitCode(t, err); got != 0 || stdout != "c" {
			t.Errorf("radiolist wheel = code %d stdout %q, want 0/c\n%s", got, stdout, ttyOut)
		}
	})
}

func TestStage204RuntimeResizeShrinkAndRestore(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		marker string
		input  string
		stdout string
	}{
		{
			"menu",
			[]string{"--menu", "Resize list", "10", "50", "3", "a", "Alpha", "b", "Bravo", "c", "Charlie"},
			"Resize list", "\x1b[B\r", "b",
		},
		{
			"checklist",
			[]string{"--checklist", "Resize list", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off", "c", "Charlie", "off"},
			"Resize list", "\x1b[B \r", "a b",
		},
		{
			"radiolist",
			[]string{"--radiolist", "Resize list", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off", "c", "Charlie", "off"},
			"Resize list", "\x1b[B \r", "b",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := startStressSession(t, tc.args, 24, 80, nil)
			s.waitFor(tc.marker, 5*time.Second)
			s.resize(8, 19)
			s.waitFor("small!", 5*time.Second)

			// A click at the old Cancel button location must be ignored while
			// the terminal is below 9x20.
			s.write("\x1b[<0;58;17M\x1b[<0;58;17m")
			time.Sleep(80 * time.Millisecond)

			offset := lockedLen(s.tty)
			s.resize(24, 80)
			s.waitForAfter(offset, tc.marker, 5*time.Second)
			s.write(tc.input)
			code, tty, stdout := s.wait()
			if code != 0 || stdout != tc.stdout {
				t.Fatalf("exit after resize = %d stdout=%q, want 0 and %q\n%s", code, stdout, tc.stdout, tty)
			}
		})
	}
}

func TestStage204AllThemes(t *testing.T) {
	themes := map[string]struct {
		border string
		color  string
	}{
		"default": {"╭", "48;2;254;228;208"},
		"dark":    {"╭", "48;2;40;40;40"},
		"light":   {"╭", "48;2;255;255;255"},
		"hacker":  {"┌", "48;2;0;160;0"},
	}
	boxes := []struct {
		name string
		args []string
	}{
		{"menu", []string{"--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"}},
		{"checklist", []string{"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off"}},
		{"radiolist", []string{"--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off"}},
	}
	for themeName, want := range themes {
		for _, box := range boxes {
			t.Run(themeName+"/"+box.name, func(t *testing.T) {
				args := append([]string{"--theme", themeName}, box.args...)
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\r")
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
				}
				if stdout != "a" {
					t.Errorf("stdout = %q, want a", stdout)
				}
				if !strings.Contains(ttyOut, want.border) {
					t.Errorf("theme %s output missing border %q:\n%s", themeName, want.border, ttyOut)
				}
				if !strings.Contains(ttyOut, want.color) {
					t.Errorf("theme %s output missing colour %q:\n%s", themeName, want.color, ttyOut)
				}
			})
		}
	}
}

func TestStage204ChecklistRadiolistResultParity(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		input  string
		code   int
		stdout string
	}{
		{
			"checklist toggle multiple on",
			[]string{"--checklist", "Pick", "10", "50", "3",
				"a", "Alpha", "on", "b", "Bravo", "off", "c", "Charlie", "on"},
			"j \r", 0, "a b c",
		},
		{
			"checklist toggle off and on",
			[]string{"--checklist", "Pick", "10", "50", "3",
				"a", "Alpha", "on", "b", "Bravo", "off", "c", "Charlie", "on"},
			" j j \r", 0, "b",
		},
		{
			"checklist extra preserves selection",
			[]string{"--extra-button", "--default-button", "extra",
				"--checklist", "Pick", "10", "50", "3",
				"a", "Alpha", "on", "b", "Bravo", "off", "c", "Charlie", "on"},
			"\r", 3, "a c",
		},
		{
			"checklist empty selection",
			[]string{"--checklist", "Pick", "10", "50", "3",
				"a", "Alpha", "off", "b", "Bravo", "off"},
			"\r", 0, "",
		},
		{
			"radiolist replaces selection",
			[]string{"--radiolist", "Pick", "10", "50", "3",
				"a", "Alpha", "on", "b", "Bravo", "off", "c", "Charlie", "off"},
			"j \r", 0, "b",
		},
		{
			"radiolist cursor move keeps selection",
			[]string{"--radiolist", "Pick", "10", "50", "3",
				"a", "Alpha", "on", "b", "Bravo", "off", "c", "Charlie", "off"},
			"jj\r", 0, "a",
		},
		{
			"radiolist no initial selection then select",
			[]string{"--radiolist", "Pick", "10", "50", "3",
				"a", "Alpha", "off", "b", "Bravo", "off", "c", "Charlie", "off"},
			"jj \r", 0, "c",
		},
		{
			"radiolist extra preserves selection",
			[]string{"--extra-button", "--default-button", "extra",
				"--radiolist", "Pick", "10", "50", "3",
				"a", "Alpha", "on", "b", "Bravo", "off"},
			"\r", 3, "a",
		},
		{
			"radiolist help-status keeps selected state",
			[]string{"--item-help", "--help-button", "--help-status",
				"--radiolist", "Pick", "10", "50", "3",
				"a", "Alpha", "on", "Hint Alpha", "b", "Bravo", "off", "Hint Bravo"},
			"j\t\t\t\r", 2, "HELP Hint Bravo a",
		},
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

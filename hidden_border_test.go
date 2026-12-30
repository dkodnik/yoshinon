// SPDX-License-Identifier: MIT

package main

import (
	"os/exec"
	"strings"
	"testing"
)

const borderGlyphs = "╭╮╰╯─│┌┐└┘┏┓┗┛━┃╔╗╚╝═║"

func runHiddenBorder(t *testing.T, cmd *exec.Cmd, input string) string {
	t.Helper()
	out, _, err := runCommandPTYCaptured(t, cmd, 24, 80, input)
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("exit = %d, want 0\n%s", got, out)
	}
	if strings.ContainsAny(out, borderGlyphs) {
		t.Errorf("--border hidden emitted visible border glyphs:\n%q", out)
	}
	return out
}

func TestHiddenBorderReadableAcrossThemes(t *testing.T) {
	// The hidden frame still paints the box rectangle; these are the resolved
	// box-style SGR fragments emitted for each built-in theme.
	boxStyles := map[string]string{
		"default": "48;2;254;228;208",
		"dark":    "48;2;40;40;40",
		"light":   "48;2;255;255;255",
		"hacker":  "38;2;51;255;51",
	}
	for _, theme := range []string{"default", "dark", "light", "hacker"} {
		t.Run(theme, func(t *testing.T) {
			out := runHiddenBorder(t, helperCommand(t,
				boxFirst("--border", "hidden", "--theme", theme, "--title", "Hidden title",
					"--msgbox", "Hidden border message", "8", "40")...), "\r")
			for _, want := range []string{
				"Hidden title",
				"Hidden border message",
				"<OK>",
				boxStyles[theme],
			} {
				if !strings.Contains(out, want) {
					t.Errorf("hidden-border %s output does not contain %q:\n%q", theme, want, out)
				}
			}
		})
	}
}

func TestHiddenBorderKeepsWidgetContentReadable(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "yesno",
			args: []string{"--border", "hidden", "--title", "Question", "--yesno", "Continue?", "8", "40"},
			want: []string{"Question", "Continue?", "<Yes>", "<No>"},
		},
		{
			name: "menu",
			args: []string{"--border", "hidden", "--title", "Pick", "--menu", "Choose one", "10", "50", "3",
				"a", "Alpha", "b", "Bravo", "c", "Charlie"},
			want: []string{"Pick", "Choose one", "Alpha", "Bravo", "Charlie", "<OK>", "<Cancel>"},
		},
		{
			name: "inputbox",
			args: []string{"--border", "hidden", "--title", "Edit", "--inputbox", "Name", "8", "40", "Alice"},
			want: []string{"Edit", "Name", "Alice", "<OK>", "<Cancel>"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out := runHiddenBorder(t, helperCommand(t, boxFirst(test.args...)...), "\r")
			for _, want := range test.want {
				if !strings.Contains(out, want) {
					t.Errorf("hidden-border %s output does not contain %q:\n%q", test.name, want, out)
				}
			}
		})
	}
}

func TestHiddenBorderNoColorReadable(t *testing.T) {
	cmd := noColorCommand(t,
		boxFirst("--border", "hidden", "--title", "Hidden title", "--msgbox", "Hidden border message", "8", "40")...)
	out := runHiddenBorder(t, cmd, "\r")
	for _, want := range []string{
		"Hidden title",
		"Hidden border message",
		"\033[7m<OK>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("hidden-border NO_COLOR output does not contain %q:\n%q", want, out)
		}
	}
	if colors := colorSGRs(out); len(colors) > 0 {
		t.Errorf("hidden-border NO_COLOR output contains color SGRs: %q", colors)
	}
}

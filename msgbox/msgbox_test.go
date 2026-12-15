// SPDX-License-Identifier: MIT
package msgbox

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"yoshinon/internal/testutil"
)

func setGlobals() {
	height = 10
	width = 40
	message = "Hello, world"
	title = "Title"
	border = "rounded"
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		name      string
		key       tea.KeyMsg
		cancelled bool
		quit      bool
	}{
		{"enter", tea.KeyMsg{Type: tea.KeyEnter}, false, true},
		{"escape", tea.KeyMsg{Type: tea.KeyEsc}, true, true},
		{"ctrl+c", tea.KeyMsg{Type: tea.KeyCtrlC}, true, true},
		{"other key", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")}, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			updated, cmd := model{}.Update(test.key)
			got := updated.(model)
			if got.cancelled != test.cancelled {
				t.Errorf("cancelled = %v, want %v", got.cancelled, test.cancelled)
			}
			if (cmd != nil) != test.quit {
				t.Errorf("quit command = %v, want %v", cmd != nil, test.quit)
			}
		})
	}
}

func TestInit(t *testing.T) {
	setGlobals()
	out := testutil.CaptureStderr(t, 24, 80, func() {
		if cmd := (model{}).Init(); cmd != nil {
			t.Errorf("Init returned a command: %v", cmd)
		}
	})
	if !strings.Contains(out, "╭") {
		t.Errorf("Init did not draw a rounded border: %q", out)
	}
}

func TestView(t *testing.T) {
	setGlobals()
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{}).View()
	})
	for _, want := range []string{"Hello, world", "Title", "<OK>", "48;2;4;5;6"} {
		if !strings.Contains(out, want) {
			t.Errorf("View output does not contain %q", want)
		}
	}
}

func TestInfobox(t *testing.T) {
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Infobox(Msgbox_config{
			Height:  8,
			Width:   40,
			Message: "Info message",
			Title:   "Info",
			Border:  "double",
		})
	})
	for _, want := range []string{"Info message", "Info", "╔", "\033[?25h"} {
		if !strings.Contains(out, want) {
			t.Errorf("Infobox output does not contain %q", want)
		}
	}
}

func TestInfoboxCustomColors(t *testing.T) {
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Infobox(Msgbox_config{
			Height:      8,
			Width:       40,
			Message:     "Colored",
			Bgcolor:     "\033[1;48;2;20;21;22m",
			Boxcolor:    "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m",
		})
	})
	for _, want := range []string{"20;21;22", "23;24;25"} {
		if !strings.Contains(out, want) {
			t.Errorf("Infobox output does not contain color %q", want)
		}
	}
}

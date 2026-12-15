// SPDX-License-Identifier: MIT
package yesno

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"yoshinon/internal/testutil"
)

func setGlobals() {
	height = 10
	width = 40
	message = "Continue?"
	title = "Question"
	border = "rounded"
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestUpdateStatus(t *testing.T) {
	tests := []struct {
		name   string
		start  int
		key    tea.KeyMsg
		status int
	}{
		{"right", 0, tea.KeyMsg{Type: tea.KeyRight}, 1},
		{"right at end", 1, tea.KeyMsg{Type: tea.KeyRight}, 1},
		{"left", 1, tea.KeyMsg{Type: tea.KeyLeft}, 0},
		{"left at start", 0, tea.KeyMsg{Type: tea.KeyLeft}, 0},
		{"tab", 0, tea.KeyMsg{Type: tea.KeyTab}, 1},
		{"tab back", 1, tea.KeyMsg{Type: tea.KeyTab}, 0},
		{"other", 0, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			updated, cmd := (model{status: test.start}).Update(test.key)
			if got := updated.(model); got.status != test.status {
				t.Errorf("status = %d, want %d", got.status, test.status)
			}
			if cmd != nil {
				t.Errorf("unexpected command: %v", cmd)
			}
		})
	}
}

func TestUpdateQuit(t *testing.T) {
	for _, test := range []struct {
		name      string
		key       tea.KeyMsg
		cancelled bool
	}{
		{"enter", tea.KeyMsg{Type: tea.KeyEnter}, false},
		{"escape", tea.KeyMsg{Type: tea.KeyEsc}, true},
		{"ctrl+c", tea.KeyMsg{Type: tea.KeyCtrlC}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			updated, cmd := (model{}).Update(test.key)
			got := updated.(model)
			if cmd == nil {
				t.Error("expected quit command")
			}
			if got.cancelled != test.cancelled {
				t.Errorf("cancelled = %v, want %v", got.cancelled, test.cancelled)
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
		t.Errorf("Init did not draw a border")
	}
}

func TestView(t *testing.T) {
	setGlobals()
	for _, status := range []int{0, 1, 2, 3} {
		out := testutil.CaptureStderr(t, 24, 80, func() {
			(model{status: status}).View()
		})
		for _, want := range []string{"Continue?", "Question", "<OK>", "<Cancel>"} {
			if !strings.Contains(out, want) {
				t.Errorf("status %d: View output does not contain %q", status, want)
			}
		}
	}
}

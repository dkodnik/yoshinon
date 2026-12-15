// SPDX-License-Identifier: MIT
package inputbox

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"yoshinon/internal/testutil"
)

func setGlobals() {
	height = 10
	width = 40
	listheight = 1
	message = "Enter a value"
	title = "Input"
	border = "rounded"
	_init = ""
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestInitialModel(t *testing.T) {
	setGlobals()
	m := initialModel()
	if m.textInput.Value() != "" {
		t.Errorf("unexpected initial value %q", m.textInput.Value())
	}
	if m.yesno != 0 {
		t.Errorf("yesno = %d, want 0", m.yesno)
	}
	if m.textInput.CharLimit != width-4 {
		t.Errorf("CharLimit = %d, want %d", m.textInput.CharLimit, width-4)
	}
	_init = "preset"
	defer func() { _init = "" }()
	m = initialModel()
	if m.textInput.Value() != "preset" {
		t.Errorf("initial value = %q, want preset", m.textInput.Value())
	}
}

func TestUpdate(t *testing.T) {
	setGlobals()
	tests := []struct {
		name  string
		start int
		key   tea.KeyMsg
		want  int
	}{
		{"tab", 0, tea.KeyMsg{Type: tea.KeyTab}, 1},
		{"tab again", 1, tea.KeyMsg{Type: tea.KeyTab}, 2},
		{"tab to 3", 2, tea.KeyMsg{Type: tea.KeyTab}, 3},
		{"tab wraps", 3, tea.KeyMsg{Type: tea.KeyTab}, 1},
		{"left", 1, tea.KeyMsg{Type: tea.KeyLeft}, 1},
		{"right", 1, tea.KeyMsg{Type: tea.KeyRight}, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			updated, _ := (model{yesno: test.start, textInput: initialModel().textInput}).Update(test.key)
			if got := updated.(model); got.yesno != test.want {
				t.Errorf("yesno = %d, want %d", got.yesno, test.want)
			}
		})
	}
}

func TestUpdateTextAndQuit(t *testing.T) {
	setGlobals()
	updated, _ := (model{textInput: initialModel().textInput}).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("hello")})
	if got := updated.(model); !strings.Contains(got.textInput.Value(), "hello") {
		t.Errorf("typed text was lost: %q", got.textInput.Value())
	}
	for _, test := range []struct {
		name      string
		key       tea.KeyMsg
		cancelled bool
	}{
		{"enter", tea.KeyMsg{Type: tea.KeyEnter}, false},
		{"escape", tea.KeyMsg{Type: tea.KeyEsc}, true},
		{"ctrl+c", tea.KeyMsg{Type: tea.KeyCtrlC}, true},
	} {
		updated, cmd := (model{textInput: initialModel().textInput}).Update(test.key)
		if cmd == nil {
			t.Errorf("%s: expected quit command", test.name)
		}
		if got := updated.(model); got.cancelled != test.cancelled {
			t.Errorf("%s: cancelled = %v, want %v", test.name, got.cancelled, test.cancelled)
		}
	}
}

func TestInitAndView(t *testing.T) {
	setGlobals()
	out := testutil.CaptureStderr(t, 24, 80, func() {
		m := initialModel()
		if cmd := m.Init(); cmd == nil {
			t.Error("Init returned no blink command")
		}
	})
	if !strings.Contains(out, "╭") {
		t.Errorf("Init did not draw a border")
	}

	for _, value := range []string{"abc", "你好"} {
		m := initialModel()
		m.textInput.SetValue(value)
		out := testutil.CaptureStderr(t, 24, 80, func() {
			m.View()
		})
		for _, want := range []string{value, "<OK>", "<Cancel>", "Enter a value", "Input"} {
			if !strings.Contains(out, want) {
				t.Errorf("value %q: View output does not contain %q", value, want)
			}
		}
	}
}

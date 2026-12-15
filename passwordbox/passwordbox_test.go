// SPDX-License-Identifier: MIT
package passwordbox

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
	message = "Enter password"
	title = "Password"
	border = "rounded"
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
	if m.textInput.CharLimit != width-4 {
		t.Errorf("CharLimit = %d, want %d", m.textInput.CharLimit, width-4)
	}
}

func TestUpdate(t *testing.T) {
	setGlobals()
	updated, _ := (model{textInput: initialModel().textInput}).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("secret")})
	if got := updated.(model); !strings.Contains(got.textInput.Value(), "secret") {
		t.Errorf("typed password was lost: %q", got.textInput.Value())
	}
	for _, test := range []struct {
		name      string
		start     int
		key       tea.KeyMsg
		yesno     int
		cancelled bool
		quit      bool
	}{
		{"tab", 0, tea.KeyMsg{Type: tea.KeyTab}, 1, false, false},
		{"tab again", 1, tea.KeyMsg{Type: tea.KeyTab}, 2, false, false},
		{"tab to 3", 2, tea.KeyMsg{Type: tea.KeyTab}, 3, false, false},
		{"tab wraps", 3, tea.KeyMsg{Type: tea.KeyTab}, 1, false, false},
		{"enter", 0, tea.KeyMsg{Type: tea.KeyEnter}, 0, false, true},
		{"escape", 0, tea.KeyMsg{Type: tea.KeyEsc}, 0, true, true},
		{"ctrl+c", 0, tea.KeyMsg{Type: tea.KeyCtrlC}, 0, true, true},
		{"left", 1, tea.KeyMsg{Type: tea.KeyLeft}, 1, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			updated, cmd := (model{yesno: test.start, textInput: initialModel().textInput}).Update(test.key)
			got := updated.(model)
			if got.yesno != test.yesno {
				t.Errorf("yesno = %d, want %d", got.yesno, test.yesno)
			}
			if got.cancelled != test.cancelled {
				t.Errorf("cancelled = %v, want %v", got.cancelled, test.cancelled)
			}
			if (cmd != nil) != test.quit {
				t.Errorf("quit command = %v, want %v", cmd != nil, test.quit)
			}
		})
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

	for _, test := range []struct {
		value string
		mask  string
	}{
		{"abc", "***"},
		{"你好", "**"},
	} {
		m := initialModel()
		m.textInput.SetValue(test.value)
		out := testutil.CaptureStderr(t, 24, 80, func() {
			m.View()
		})
		if !strings.Contains(out, test.mask) {
			t.Errorf("value %q: mask %q not found", test.value, test.mask)
		}
		if strings.Contains(out, test.value) && test.value != "" {
			t.Errorf("value %q leaked into output", test.value)
		}
		for _, want := range []string{"<OK>", "<Cancel>", "Enter password", "Password"} {
			if !strings.Contains(out, want) {
				t.Errorf("View output does not contain %q", want)
			}
		}
	}
}

// SPDX-License-Identifier: MIT
package pause

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
)

func setGlobals() {
	height = 8
	width = 40
	message = "Wait"
	title = "Pause"
	border = "rounded"
	ok_label = ""
	cancel_label = ""
	no_cancel = false
	default_no = false
	default_button = ""
	seconds_orig = 5
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestBar(t *testing.T) {
	if got := bar(5, 5, 5); got != "█████" {
		t.Errorf("bar full = %q", got)
	}
	if got := bar(5, 0, 5); got != "░░░░░" {
		t.Errorf("bar empty = %q", got)
	}
	if got := bar(4, 2, 4); got != "██░░" {
		t.Errorf("bar half = %q", got)
	}
	if got := bar(0, 1, 1); got != "" {
		t.Errorf("zero width bar = %q", got)
	}
}

func TestUpdateAndView(t *testing.T) {
	setGlobals()
	m := model{remaining: 2}
	updated, cmd := m.Update(tickMsg{})
	if got := updated.(model); got.remaining != 1 || cmd == nil {
		t.Errorf("tick did not count down: %+v", got)
	}
	updated, cmd = updated.(model).Update(tickMsg{})
	if got := updated.(model); got.remaining != 0 || cmd == nil {
		t.Errorf("last tick did not finish: %+v", got)
	}
	m = model{remaining: 5}
	updated, _ = m.Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); got.button != 1 {
		t.Errorf("tab button = %d, want 1", got.button)
	}
	updated, cmd = updated.(model).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.cancelled || got.cancelCode != 1 || cmd == nil {
		t.Errorf("cancel enter = %+v", got)
	}
	updated, _ = (model{remaining: 5}).Update(testutil.Key(tea.KeyEsc))
	if got := updated.(model); !got.cancelled || got.cancelCode != 255 {
		t.Errorf("esc = %+v", got)
	}
	updated, cmd = (model{remaining: 5}).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); got.cancelled || cmd == nil {
		t.Errorf("ok enter = %+v", got)
	}
	// Tab with no_cancel is ignored.
	no_cancel = true
	updated, _ = (model{remaining: 5}).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); got.button != 0 {
		t.Errorf("tab with no_cancel changed button: %+v", got)
	}
	no_cancel = false
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{remaining: 3}).View()
		(model{remaining: 3, button: 1}).View()
		(model{remaining: 3}).Init()
	})
	for _, want := range []string{"Wait", "Pause", "<OK>", "<Cancel>", "3", "█"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
}

func TestDefaultButtonIndex(t *testing.T) {
	tests := []struct {
		name  string
		setup func()
		want  int
	}{
		{"ok", func() { default_button = "ok" }, 0},
		{"yes", func() { default_button = "yes" }, 0},
		{"no", func() { default_button = "no" }, 1},
		{"cancel", func() { default_button = "cancel" }, 1},
		{"extra without button", func() { default_button = "extra" }, 0},
		{"help without button", func() { default_button = "help" }, 0},
		{"cancel no-cancel", func() { default_button = "cancel"; no_cancel = true }, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setGlobals()
			test.setup()
			if got := defaultButtonIndex(); got != test.want {
				t.Errorf("defaultButtonIndex = %d, want %d", got, test.want)
			}
		})
	}
}

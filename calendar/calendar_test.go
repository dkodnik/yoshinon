// SPDX-License-Identifier: MIT
package calendar

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	i18n "yoshinon/i18n"
	"yoshinon/internal/testutil"
	. "yoshinon/ui"
)

func setGlobals() {
	height = 12
	width = 50
	message = "Pick date"
	title = "Calendar"
	border = "rounded"
	ok_label = ""
	cancel_label = ""
	no_cancel = false
	default_no = false
	default_button = ""
	date_format = ""
	timeout_secs = 0
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestDateHelpers(t *testing.T) {
	if got := daysInMonth(2024, time.February); got != 29 {
		t.Errorf("leap February = %d", got)
	}
	if got := daysInMonth(2026, time.February); got != 28 {
		t.Errorf("February = %d", got)
	}
	m := model{date: time.Date(2026, time.January, 31, 0, 0, 0, 0, time.Local)}
	m.focus = 1
	m.adjust(1)
	if m.date.Month() != time.February || m.date.Day() != 28 {
		t.Errorf("month shift did not clamp: %v", m.date)
	}
	m.date = time.Date(2024, time.February, 29, 0, 0, 0, 0, time.Local)
	m.focus = 2
	m.adjust(1)
	if m.date.Year() != 2025 || m.date.Month() != time.February || m.date.Day() != 28 {
		t.Errorf("year shift did not clamp: %v", m.date)
	}
	m = model{date: time.Date(2026, time.June, 15, 0, 0, 0, 0, time.Local)}
	m.focus = 0
	m.adjust(1)
	if m.date.Day() != 16 {
		t.Errorf("day adjust = %v", m.date)
	}
	m.focus = 1
	m.adjust(1)
	if m.date.Month() != time.July {
		t.Errorf("month adjust = %v", m.date)
	}
	m.focus = 2
	m.adjust(-1)
	if m.date.Year() != 2025 {
		t.Errorf("year adjust = %v", m.date)
	}
}

func TestUpdateAndView(t *testing.T) {
	setGlobals()
	if err := i18n.Init(i18n.Options{Lang: "en"}); err != nil {
		t.Fatal(err)
	}
	m := model{date: time.Date(2026, time.June, 15, 0, 0, 0, 0, time.Local)}
	updated, _ := m.Update(testutil.Key(tea.KeyRight))
	if got := updated.(model); got.date.Day() != 16 {
		t.Errorf("right did not advance day: %v", got.date)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); got.focus != 1 {
		t.Errorf("tab focus = %d", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.date.Month() != time.May {
		t.Errorf("month up = %v", got.date)
	}
	for _, key := range []tea.KeyMsg{
		testutil.Key(tea.KeyDown), testutil.Key(tea.KeyLeft), testutil.Key(tea.KeyPgDown),
		testutil.Key(tea.KeyPgUp), tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift},
	} {
		updated, _ = updated.(model).Update(key)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	updated, cmd := updated.(model).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); got.focus != 3 || !got.chosen || cmd == nil || got.cancel {
		t.Errorf("enter on OK = %+v", got)
	}
	// Cancel button via tab.
	m.focus = 3
	updated, _ = m.Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); got.focus != 4 {
		t.Errorf("tab to cancel = %+v", got)
	}
	updated, cmd = updated.(model).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.cancel || got.cancelCode != 1 || cmd == nil {
		t.Errorf("cancel enter = %+v", got)
	}
	updated, _ = m.Update(testutil.Key(tea.KeyEsc))
	if got := updated.(model); !got.cancel || got.cancelCode != 255 {
		t.Errorf("esc = %+v", got)
	}
	timeout_secs = 1
	updated, _ = m.Update(testutil.KeyText("x"))
	seq := updated.(model).timeoutSeq
	updated, _ = updated.(model).Update(TimeoutMsg{Seq: seq})
	if got := updated.(model); !got.cancel || got.cancelCode != 255 {
		t.Errorf("timeout = %+v", got)
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		m.View()
		m.Init()
		m.focus = 1
		m.View()
		m.focus = 2
		m.View()
	})
	for _, want := range []string{"Pick date", "Calendar", "June", "2026", "Sun", "15", "<OK>", "<Cancel>"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}

func TestDefaultFocusState(t *testing.T) {
	tests := []struct {
		name  string
		setup func()
		want  int
	}{
		{"ok", func() { default_button = "ok" }, 3},
		{"yes", func() { default_button = "yes" }, 3},
		{"no", func() { default_button = "no" }, 4},
		{"cancel", func() { default_button = "cancel" }, 4},
		{"extra without button", func() { default_button = "extra" }, 3},
		{"help without button", func() { default_button = "help" }, 3},
		{"cancel no-cancel", func() { default_button = "cancel"; no_cancel = true }, 3},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setGlobals()
			test.setup()
			if got := defaultFocusState(); got != test.want {
				t.Errorf("defaultFocusState = %d, want %d", got, test.want)
			}
		})
	}
}

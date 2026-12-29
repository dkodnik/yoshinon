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

func TestHelpersAndViewEdgeCases(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	if got := dateWithClamp(2026, time.June, 0); got.Day() != 1 {
		t.Errorf("dateWithClamp day 0 = %v", got)
	}
	day := time.Date(2026, time.June, 15, 0, 0, 0, 0, time.Local)
	if got := clampDate(day); !got.Equal(day) {
		t.Errorf("clampDate = %v, want %v", got, day)
	}
	if got := padCenter("abc", 0); got != "" {
		t.Errorf("padCenter width 0 = %q", got)
	}
	if got := padCenter("abcdef", 4); got != "abcd" {
		t.Errorf("padCenter clipped = %q, want abcd", got)
	}
	m := model{date: day, focus: 3}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		m.View()
		m.focus = 4
		m.View()
		m.focus = 0
		no_cancel = true
		m.View()
	})
	for _, want := range []string{"<OK>", "<Cancel>"} {
		if !strings.Contains(out, want) {
			t.Errorf("View output missing %q", want)
		}
	}
	// Tiny terminal clamps inner columns/widths.
	width, height = 50, 12
	out = testutil.CaptureStderr(t, 9, 20, func() {
		m.focus = 0
		m.View()
	})
	if out == "" {
		t.Error("tiny View produced no output")
	}
}

func TestUpdateKeysMouseAndTimeoutEdgeCases(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	base := model{date: time.Date(2026, time.June, 15, 0, 0, 0, 0, time.Local), timeoutSeq: 2}
	if updated, cmd := base.Update(TimeoutMsg{Seq: 1}); cmd != nil || updated.(model).cancel {
		t.Errorf("stale timeout changed model: %+v cmd=%v", updated, cmd)
	}
	keys := []tea.KeyMsg{
		testutil.KeyText("h"),
		testutil.KeyText("l"),
		testutil.KeyText("k"),
		testutil.KeyText("j"),
		testutil.Key(tea.KeyPgUp),
		testutil.Key(tea.KeyPgDown),
		testutil.Key(tea.KeyLeft),
		testutil.Key(tea.KeyRight),
		testutil.Key(tea.KeyUp),
		testutil.Key(tea.KeyDown),
	}
	m := base
	for _, key := range keys {
		updated, _ := m.Update(key)
		m = updated.(model)
	}
	// Focus navigation around buttons.
	m = base
	m.focus = 4
	updated, _ := m.Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("left from cancel focus = %d, want 3", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != 2 {
		t.Errorf("left from OK focus = %d, want 2", got.focus)
	}
	m = base
	m.focus = 3
	updated, _ = m.Update(testutil.Key(tea.KeyRight))
	if got := updated.(model); got.focus != 4 {
		t.Errorf("right to cancel focus = %d, want 4", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyRight))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("right from cancel wraps = %d, want 0", got.focus)
	}
	// Tab wraps at max focus and shift-tab wraps at zero.
	m = base
	m.focus = 4
	updated, _ = m.Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("tab wrap = %d, want 0", got.focus)
	}
	updated, _ = updated.(model).Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if got := updated.(model); got.focus != 4 {
		t.Errorf("shift-tab wrap = %d, want 4", got.focus)
	}
	// Up/down focus on buttons.
	m.focus = 3
	updated, _ = m.Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.focus != 2 {
		t.Errorf("up from OK = %d, want 2", got.focus)
	}
	m.focus = 3
	updated, _ = m.Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 4 {
		t.Errorf("down from OK = %d, want 4", got.focus)
	}
	m.focus = 4
	updated, _ = m.Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("down from cancel wraps = %d, want 0", got.focus)
	}
	// No-cancel max focus is 3.
	no_cancel = true
	m = base
	m.focus = 2
	updated, _ = m.Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("no-cancel tab to OK = %d, want 3", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.chosen || got.cancel {
		t.Errorf("no-cancel enter at focus 4 should choose: %+v", got)
	}
	no_cancel = false

	// Mouse events.
	with := func(fn func(model)) {
		testutil.CaptureStderr(t, 24, 80, func() { fn(base) })
	}
	with(func(m model) {
		no_mouse = true
		if updated, cmd := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1}); cmd != nil {
			t.Errorf("no-mouse click returned cmd")
		} else if updated.(model).focus != m.focus {
			t.Errorf("no-mouse click changed focus")
		}
		no_mouse = false
		if updated, cmd := m.Update(tea.MouseClickMsg{Button: tea.MouseRight, X: 1, Y: 1}); cmd != nil {
			t.Errorf("right click returned cmd")
		} else if updated.(model).focus != m.focus {
			t.Errorf("right click changed focus")
		}
		// Click OK button (row 18, col 18..21 1-based), then double-click it.
		var updated tea.Model
		updated, _ = m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 18, Y: 17})
		if got := updated.(model); got.focus != 3 || got.clicks.X != 18 {
			t.Errorf("click OK = %+v", got)
		}
		updated, cmd := updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 18, Y: 17})
		if got := updated.(model); !got.chosen || cmd == nil {
			t.Errorf("double click OK = %+v cmd=%v", got, cmd)
		}
		// Click month header and year header.
		updated, _ = m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 9})
		if got := updated.(model); got.focus != 1 {
			t.Errorf("click month = %d, want 1", got.focus)
		}
		updated, _ = m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 36, Y: 9})
		if got := updated.(model); got.focus != 2 {
			t.Errorf("click year = %d, want 2", got.focus)
		}
		// Click a valid day cell in the calendar grid.
		updated, _ = m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 31, Y: 11})
		cur := updated.(model)
		if cur.focus != 0 || cur.date.Day() != 1 {
			t.Errorf("click day = %+v", cur)
		}
		// Click outside and on an out-of-month cell.
		updated, _ = cur.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("outside click changed focus = %+v", got)
		}
		updated, _ = cur.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 52, Y: 21})
		if got := updated.(model); got.date.Day() != 1 {
			t.Errorf("out-of-month click changed date = %+v", got)
		}
	})
}

func TestRunCalendarAndWrapper(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	run := func(cfg Calendar_config, input string) (string, int) {
		var out string
		var code int
		testutil.RunWithPTY(t, 30, 100, input, func() {
			out, code = RunCalendar(cfg)
		})
		return out, code
	}
	cfg := Calendar_config{Message: "Date", Height: 12, Width: 50, Day: 15, Month: 6, Year: 2026}
	got, code := run(cfg, "\r")
	if code != 0 || got != "15/06/2026" {
		t.Errorf("RunCalendar default format = (%q, %d)", got, code)
	}
	cfg.DateFormat = "%Y-%m-%d"
	got, code = run(cfg, "\r")
	if code != 0 || got != "2026-06-15" {
		t.Errorf("RunCalendar format = (%q, %d)", got, code)
	}
	// Invalid day clamps to the end of the month.
	cfg = Calendar_config{Message: "Date", Height: 12, Width: 50, Day: 31, Month: 2, Year: 2026, DateFormat: "%Y-%m-%d"}
	got, code = run(cfg, "\r")
	if code != 0 || got != "2026-02-28" {
		t.Errorf("RunCalendar clamped = (%q, %d)", got, code)
	}
	// Zero values default to now.
	cfg = Calendar_config{Message: "Date", Height: 12, Width: 50}
	if got, code = run(cfg, "\r"); code != 0 || got == "" {
		t.Errorf("RunCalendar now = (%q, %d)", got, code)
	}
	// Cancel, escape, and default buttons.
	cfg = Calendar_config{Message: "Date", Height: 12, Width: 50, DefaultNo: true}
	if got, code = run(cfg, "\r"); code != 1 || got != "" {
		t.Errorf("RunCalendar cancel = (%q, %d)", got, code)
	}
	cfg.DefaultNo = false
	cfg.DefaultButton = "cancel"
	if got, code = run(cfg, "\r"); code != 1 || got != "" {
		t.Errorf("RunCalendar default cancel = (%q, %d)", got, code)
	}
	cfg = Calendar_config{Message: "Date", Height: 12, Width: 50}
	if got, code = run(cfg, "\x1b"); code != 255 || got != "" {
		t.Errorf("RunCalendar esc = (%q, %d)", got, code)
	}
	// Wrapper success path.
	var wrapper string
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		wrapper = Calendar(Calendar_config{Message: "Date", Height: 12, Width: 50, Day: 1, Month: 1, Year: 2026})
	})
	if wrapper != "01/01/2026" {
		t.Errorf("Calendar wrapper = %q", wrapper)
	}
}

// SPDX-License-Identifier: MIT

package pickerdlg

import (
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	i18n "yoshinon/i18n"
	"yoshinon/internal/testutil"
	"yoshinon/internal/tui"
)

var sgrPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plain(s string) string { return sgrPattern.ReplaceAllString(s, "") }

func sized(t *testing.T, cfg Config) Model {
	t.Helper()
	m := NewModel(cfg)
	updated, _ := step(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	return updated
}

func step(m Model, msg tea.Msg) (Model, tea.Cmd) {
	u, c := m.Update(msg)
	return u.(Model), c
}

func key(s string) tea.Msg {
	if s == "enter" {
		return testutil.Key(tea.KeyEnter)
	}
	if s == "esc" {
		return testutil.Key(tea.KeyEsc)
	}
	if s == "tab" {
		return testutil.Key(tea.KeyTab)
	}
	if s == "shift+tab" {
		return testutil.ShiftTabKey()
	}
	if s == "pgup" {
		return testutil.Key(tea.KeyPgUp)
	}
	if s == "pgdown" {
		return testutil.Key(tea.KeyPgDown)
	}
	return testutil.KeyText(s)
}

func TestCalendarDefaultsAndHelpers(t *testing.T) {
	if err := i18n.Init(i18n.Options{Lang: "en"}); err != nil {
		t.Fatal(err)
	}
	if daysInMonth(2024, time.February) != 29 || daysInMonth(2026, time.February) != 28 {
		t.Error("leap-year daysInMonth is wrong")
	}
	if got := dateWithClamp(2026, time.June, 0); got.Day() != 1 {
		t.Errorf("dateWithClamp day 0 = %v", got)
	}
	if got := dateWithClamp(2024, time.February, 31); got.Day() != 29 {
		t.Errorf("dateWithClamp leap clamp = %v", got)
	}
	day := time.Date(2026, time.June, 15, 0, 0, 0, 0, time.Local)
	if got := clampDate(day); !got.Equal(day) {
		t.Errorf("clampDate = %v", got)
	}
	if wrap(24, 24) != 0 || wrap(-1, 60) != 59 || wrap(5, 0) != 0 {
		t.Error("wrap is wrong")
	}

	now := time.Date(2026, time.January, 31, 12, 0, 0, 0, time.Local)
	m := NewModel(Config{Kind: Calendar, Width: 50, Height: 12, Month: 2, Day: 0, Now: now})
	if m.Date() != time.Date(2026, time.February, 28, 0, 0, 0, 0, time.Local) {
		t.Errorf("default day clamp = %v", m.Date())
	}
	m = NewModel(Config{Kind: Calendar, Width: 50, Height: 12, Day: 31, Month: 2, Year: 2026, Now: now})
	if m.Date().Day() != 28 {
		t.Errorf("explicit invalid day = %v", m.Date())
	}
	m = NewModel(Config{Kind: Calendar, Width: 50, Height: 12, Month: 13, Year: 0, Day: 31, Now: now})
	if m.Date().Year() != 2026 || m.Date().Month() != time.January || m.Date().Day() != 31 {
		t.Errorf("invalid month/year defaults = %v", m.Date())
	}
	m = NewModel(Config{Kind: Calendar, Width: 50, Height: 12, Year: 2026, Month: 6, Day: 15, DateFormat: "%Y-%m-%d", Now: now})
	m.focus = 0
	m, _ = step(m, key("enter"))
	if got := m.Value(); got != "2026-06-15" {
		t.Errorf("formatted calendar value = %q", got)
	}
	m = NewModel(Config{Kind: Calendar, Width: 50, Height: 12, Year: 2026, Month: 6, Day: 15, Now: now})
	m, _ = step(m, key("enter"))
	if got := m.Value(); got != "15/06/2026" {
		t.Errorf("default calendar value = %q", got)
	}
}

func TestCalendarNavigationAndCancel(t *testing.T) {
	m := sized(t, Config{Kind: Calendar, Width: 50, Height: 12, Day: 31, Month: 1, Year: 2026})
	m, _ = step(m, key("right"))
	if m.Date().Day() != 1 || m.Date().Month() != time.February {
		t.Errorf("right day rollover = %v", m.Date())
	}
	m.focus = 1
	m, _ = step(m, key("right"))
	if m.Date().Month() != time.March || m.Date().Day() != 1 {
		t.Errorf("month rollover = %v", m.Date())
	}
	m.focus = 2
	m, _ = step(m, key("left"))
	if m.Date().Year() != 2025 {
		t.Errorf("year rollover = %v", m.Date())
	}
	m.date = time.Date(2024, time.February, 29, 0, 0, 0, 0, time.Local)
	m.focus = 2
	m, _ = step(m, key("right"))
	if m.Date() != time.Date(2025, time.February, 28, 0, 0, 0, 0, time.Local) {
		t.Errorf("leap year clamp = %v", m.Date())
	}
	m.date = time.Date(2026, time.June, 15, 0, 0, 0, 0, time.Local)
	m.focus = 0
	m, _ = step(m, key("up"))
	if m.Date().Day() != 8 {
		t.Errorf("up week = %v", m.Date())
	}
	m, _ = step(m, key("down"))
	if m.Date().Day() != 15 {
		t.Errorf("down week = %v", m.Date())
	}
	m, _ = step(m, key("pgup"))
	if m.Date().Month() != time.May {
		t.Errorf("pgup = %v", m.Date())
	}
	m, _ = step(m, key("pgdown"))
	if m.Date().Month() != time.June {
		t.Errorf("pgdown = %v", m.Date())
	}
	// Focus traversal around grid cells and buttons.
	m.focus = 0
	m, _ = step(m, key("shift+tab"))
	if m.focus != 4 {
		t.Errorf("shift+tab wrap = %d", m.focus)
	}
	m, _ = step(m, key("tab"))
	if m.focus != 0 {
		t.Errorf("tab wrap = %d", m.focus)
	}
	m.focus = 3
	m, _ = step(m, key("left"))
	if m.focus != 2 {
		t.Errorf("left from OK = %d", m.focus)
	}
	m.focus = 4
	m, _ = step(m, key("left"))
	if m.focus != 3 {
		t.Errorf("left from cancel = %d", m.focus)
	}
	m.focus = 4
	m, _ = step(m, key("right"))
	if m.focus != 0 {
		t.Errorf("right from cancel wraps = %d", m.focus)
	}
	m.focus = 4
	m, _ = step(m, key("up"))
	if m.focus != 3 {
		t.Errorf("up from cancel = %d", m.focus)
	}
	m.focus = 3
	m, _ = step(m, key("down"))
	if m.focus != 4 {
		t.Errorf("down from OK = %d", m.focus)
	}
	m.focus = 4
	m, _ = step(m, key("down"))
	if m.focus != 0 {
		t.Errorf("down from cancel wraps = %d", m.focus)
	}
	m.focus = 3
	updated, cmd := step(m, key("enter"))
	if got := updated; !got.chosen || cmd == nil || got.ExitCode() != 0 {
		t.Errorf("OK enter = %+v", got)
	}
	updated, _ = step(m, key("esc"))
	if got := updated; !got.cancelled || !got.Cancelled() || got.ExitCode() != 255 || got.Value() != "" {
		t.Errorf("esc = %+v", got)
	}
	m.focus = 4
	updated, _ = step(m, key("enter"))
	if got := updated; got.ExitCode() != 1 || !got.Cancelled() || got.Value() != "" {
		t.Errorf("cancel enter = %+v", got)
	}
	// no-cancel cannot focus Cancel.
	noCancel := sized(t, Config{Kind: Calendar, Width: 50, Height: 12, NoCancel: true})
	noCancel.focus = 3
	noCancel, _ = step(noCancel, key("tab"))
	if noCancel.focus != 0 {
		t.Errorf("no-cancel tab = %d", noCancel.focus)
	}
	noCancel, _ = step(noCancel, key("shift+tab"))
	if noCancel.focus != 3 {
		t.Errorf("no-cancel shift-tab = %d", noCancel.focus)
	}
	noCancel, _ = step(noCancel, key("right"))
	if noCancel.focus != 0 {
		t.Errorf("no-cancel right wraps = %d", noCancel.focus)
	}
	// Default focus resolution.
	for _, tc := range []struct {
		name string
		cfg  Config
		want int
	}{
		{"ok", Config{DefaultButton: "ok"}, 3},
		{"no", Config{DefaultButton: "no"}, 4},
		{"cancel", Config{DefaultButton: "cancel"}, 4},
		{"missing", Config{DefaultButton: "extra"}, 3},
		{"cancel no-cancel", Config{DefaultButton: "cancel", NoCancel: true}, 3},
		{"defaultno", Config{DefaultNo: true}, 4},
		{"defaultno no-cancel", Config{DefaultNo: true, NoCancel: true}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.cfg.Kind = Calendar
			if got := NewModel(tc.cfg).focus; got != tc.want {
				t.Errorf("focus = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestTimeboxDefaultsAndNavigation(t *testing.T) {
	now := time.Date(2026, time.July, 4, 12, 34, 56, 0, time.Local)
	m := NewModel(Config{Kind: Timebox, Width: 50, Height: 10, Hour: -1, Minute: -1, Second: -1, Now: now})
	if h, mi, s := m.HourMinuteSecond(); h != 12 || mi != 34 || s != 56 {
		t.Errorf("default time = %d:%d:%d", h, mi, s)
	}
	m = NewModel(Config{Kind: Timebox, Width: 50, Height: 10, Hour: 25, Minute: 70, Second: 70, TimeFormat: "%Y-%m-%d %H-%M", Now: now})
	if h, mi, se := m.HourMinuteSecond(); h != 1 || mi != 10 || se != 10 {
		t.Errorf("wrapped time = %d:%d:%d", h, mi, se)
	}
	m, _ = step(m, key("enter"))
	if got := m.Value(); got != "2026-07-04 01-10" {
		t.Errorf("formatted time = %q", got)
	}
	// Navigation wraps fields and buttons.
	m = sized(t, Config{Kind: Timebox, Width: 50, Height: 10, Hour: 12, Minute: 34, Second: 56})
	m, _ = step(m, key("right"))
	if m.hour != 13 {
		t.Errorf("right hour = %d", m.hour)
	}
	m, _ = step(m, key("tab"))
	m, _ = step(m, key("up"))
	if m.minute != 35 {
		t.Errorf("up minute = %d", m.minute)
	}
	m, _ = step(m, key("down"))
	m, _ = step(m, key("left"))
	if m.minute != 33 {
		t.Errorf("left minute = %d", m.minute)
	}
	m, _ = step(m, key("shift+tab"))
	m, _ = step(m, key("-"))
	if m.hour != 12 {
		t.Errorf("minus hour = %d", m.hour)
	}
	m.focus = 2
	m, _ = step(m, key("+"))
	if m.second != 57 {
		t.Errorf("plus second = %d", m.second)
	}
	m.focus = 3
	m, _ = step(m, key("left"))
	if m.focus != 2 {
		t.Errorf("left from OK = %d", m.focus)
	}
	m.focus = 4
	m, _ = step(m, key("left"))
	if m.focus != 3 {
		t.Errorf("left from cancel = %d", m.focus)
	}
	m.focus = 4
	m, _ = step(m, key("right"))
	if m.focus != 0 {
		t.Errorf("right from cancel wraps = %d", m.focus)
	}
	m.focus = 3
	m, _ = step(m, key("right"))
	if m.focus != 4 {
		t.Errorf("right from OK = %d", m.focus)
	}
	m.focus = 0
	m, _ = step(m, key("down"))
	if m.hour != 11 {
		t.Errorf("down decrements hour = %d", m.hour)
	}
	noCancel := sized(t, Config{Kind: Timebox, Width: 50, Height: 10, Hour: 1, Minute: 2, Second: 3, NoCancel: true})
	noCancel.focus = 3
	noCancel, _ = step(noCancel, key("tab"))
	if noCancel.focus != 0 {
		t.Errorf("no-cancel tab = %d", noCancel.focus)
	}
	noCancel, _ = step(noCancel, key("shift+tab"))
	if noCancel.focus != 3 {
		t.Errorf("no-cancel shift-tab = %d", noCancel.focus)
	}
	noCancel.focus = 3
	updated, _ := step(noCancel, key("enter"))
	if got := updated; !got.chosen || got.ExitCode() != 0 {
		t.Errorf("no-cancel enter = %+v", got)
	}
	m.focus = 4
	updated, _ = step(m, key("enter"))
	if got := updated; got.ExitCode() != 1 || got.Value() != "" {
		t.Errorf("cancel enter = %+v", got)
	}
	m = sized(t, Config{Kind: Timebox, Width: 50, Height: 10, Hour: 1, Minute: 2, Second: 3, TimeFormat: "%H-%M"})
	m, _ = step(m, key("enter"))
	if m.Value() != "01-02" {
		t.Errorf("time format = %q", m.Value())
	}
}

func TestPickerMouseResizeTimeoutAndView(t *testing.T) {
	now := time.Date(2026, time.June, 15, 12, 0, 0, 0, time.Local)
	base := sized(t, Config{Kind: Calendar, Width: 50, Height: 12, Day: 15, Month: 6, Year: 2026, Timeout: 1, Now: now})
	if base.Init() == nil || base.Cancelled() {
		t.Errorf("initial picker init=%v cancelled=%v", base.Init(), base.Cancelled())
	}
	// Calendar header month/year hits.
	updated, _ := step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 9})
	if got := updated; got.focus != 1 {
		t.Errorf("click month focus = %d", got.focus)
	}
	updated, _ = step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 36, Y: 9})
	if got := updated; got.focus != 2 {
		t.Errorf("click year focus = %d", got.focus)
	}
	// Day grid: June 2026 starts Monday; day 1 is row 0 col 1.
	updated, _ = step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 31, Y: 11})
	if got := updated; got.date.Day() != 1 || got.focus != 0 {
		t.Errorf("click day = %+v", got)
	}
	// Outside and out-of-month clicks do nothing.
	updated, _ = step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1})
	if got := updated; got.focus != 0 || got.date.Day() != 15 {
		t.Errorf("outside click = %+v", got)
	}
	updated, _ = step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 27, Y: 11})
	if got := updated; got.date.Day() != 15 {
		t.Errorf("out-of-month click = %+v", got)
	}
	// Clicking OK then double-click activates.
	updated, _ = step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 18, Y: 17})
	if got := updated; got.focus != 3 {
		t.Errorf("click OK = %d", got.focus)
	}
	updated, cmd := step(updated, tea.MouseClickMsg{Button: tea.MouseLeft, X: 18, Y: 17})
	if got := updated; !got.chosen || cmd == nil || got.ExitCode() != 0 {
		t.Errorf("double click OK = %+v cmd=%v", got, cmd)
	}
	// No-mouse and non-left clicks are ignored.
	noMouse := sized(t, Config{Kind: Calendar, Width: 50, Height: 12, Month: 6, Year: 2026, Day: 15, NoMouse: true, Now: now})
	if updated, cmd := step(noMouse, tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 9}); cmd != nil || updated.focus != 0 {
		t.Errorf("no-mouse click changed model: %+v", updated)
	}
	if updated, cmd := step(base, tea.MouseClickMsg{Button: tea.MouseRight, X: 20, Y: 9}); cmd != nil || updated.focus != 0 {
		t.Errorf("right click changed model: %+v", updated)
	}
	// Timebox button and field clicks.
	tm := sized(t, Config{Kind: Timebox, Width: 50, Height: 10, Hour: 12, Minute: 34, Second: 56, Now: now})
	updated, _ = step(tm, tea.MouseClickMsg{Button: tea.MouseLeft, X: 18, Y: 16})
	if got := updated; got.focus != 3 {
		t.Errorf("timebox click OK = %d", got.focus)
	}
	updated, _ = step(updated, tea.MouseClickMsg{Button: tea.MouseLeft, X: 18, Y: 16})
	if got := updated; !got.chosen || got.ExitCode() != 0 {
		t.Errorf("timebox double click OK = %+v", got)
	}
	for _, tc := range []struct {
		x, want int
	}{{33, 0}, {38, 1}, {43, 2}, {70, 0}} {
		updated, _ = step(tm, tea.MouseClickMsg{Button: tea.MouseLeft, X: tc.x, Y: 11})
		if got := updated; got.focus != tc.want {
			t.Errorf("timebox click x=%d focus=%d, want %d", tc.x, got.focus, tc.want)
		}
	}
	// Timeout sequence and stale timers.
	updated, _ = step(base, key("x"))
	seq := updated.timeoutSeq
	if updated, cmd := step(updated, tui.TimeoutMsg{Seq: seq - 1}); cmd != nil || updated.cancelled {
		t.Errorf("stale timeout changed model")
	}
	updated, cmd = step(updated, tui.TimeoutMsg{Seq: seq})
	if got := updated; !got.cancelled || got.ExitCode() != 255 || cmd == nil {
		t.Errorf("timeout = %+v cmd=%v", got, cmd)
	}
	// Key release ignored.
	before := base
	updated, _ = step(base, tea.KeyReleaseMsg{Code: tea.KeyEnter})
	if got := updated; got.focus != before.focus || got.chosen || got.timeoutSeq != before.timeoutSeq {
		t.Errorf("key release changed model: %+v", got)
	}
	// Startup too small.
	small := NewModel(Config{Kind: Calendar, Width: 50, Height: 12, Now: now})
	updated, cmd = step(small, tea.WindowSizeMsg{Width: 19, Height: 9})
	if got := updated; !got.StartupTooSmall() || cmd == nil {
		t.Errorf("startup small = %+v cmd=%v", got, cmd)
	}
	if !strings.Contains(plain(updated.View().Content), "window") {
		t.Errorf("small view missing notice")
	}
	// Runtime shrink then restore.
	shrunk, _ := step(base, tea.WindowSizeMsg{Width: 19, Height: 9})
	if shrunk.screen.ScreenTooSmall() == false || !strings.Contains(plain(shrunk.View().Content), "window") {
		t.Errorf("runtime shrink not shown")
	}
	if updated, _ := step(shrunk, tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 9}); updated.focus != base.focus {
		t.Errorf("mouse click accepted while too small")
	}
	restored, _ := step(shrunk, tea.WindowSizeMsg{Width: 80, Height: 24})
	if !strings.Contains(plain(restored.View().Content), "June") {
		t.Errorf("restored view missing calendar")
	}
	// View content and metadata.
	v := base.View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeCellMotion {
		t.Errorf("view metadata = alt %v mouse %v", v.AltScreen, v.MouseMode)
	}
	text := plain(v.Content)
	for _, want := range []string{"June", "2026", "Sun", "15", "<OK>", "<Cancel>"} {
		if !strings.Contains(text, want) {
			t.Errorf("view missing %q:\n%s", want, text)
		}
	}
	// Focused month/year rows render cursor style.
	for _, focus := range []int{1, 2, 0} {
		fm := base
		fm.focus = focus
		if fm.View().Content == "" {
			t.Errorf("focus %d produced empty view", focus)
		}
	}
	// Tiny size still renders a view.
	tiny := base
	tiny.screen = tui.Size{Width: 20, Height: 9}
	if tiny.View().Content == "" {
		t.Errorf("minimum-size view empty")
	}
	// Timebox view.
	tv := tm.View()
	ttext := plain(tv.Content)
	for _, want := range []string{"12", "34", "56", "<OK>", "<Cancel>"} {
		if !strings.Contains(ttext, want) {
			t.Errorf("timebox view missing %q:\n%s", want, ttext)
		}
	}
	// NO_COLOR has no color SGRs.
	t.Setenv("NO_COLOR", "1")
	nc := NewModel(Config{Kind: Calendar, Width: 50, Height: 12, Year: 2026, Month: 6, Day: 15, Now: now})
	ncUpdated, _ := step(nc, tea.WindowSizeMsg{Width: 80, Height: 24})
	nc = ncUpdated
	if strings.Contains(nc.View().Content, "38;2;") || strings.Contains(nc.View().Content, "48;2;") {
		t.Errorf("NO_COLOR view contains true-color SGR")
	}
}

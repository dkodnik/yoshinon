// SPDX-License-Identifier: MIT
package timebox

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
	. "yoshinon/ui"
)

func setGlobals() {
	height = 10
	width = 50
	message = "Pick time"
	title = "Time"
	border = "rounded"
	ok_label = ""
	cancel_label = ""
	no_cancel = false
	default_no = false
	default_button = ""
	time_format = ""
	timeout_secs = 0
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestWrap(t *testing.T) {
	if got := wrap(24, 24); got != 0 {
		t.Errorf("wrap(24,24) = %d", got)
	}
	if got := wrap(-1, 60); got != 59 {
		t.Errorf("wrap(-1,60) = %d", got)
	}
	if got := wrap(5, 0); got != 0 {
		t.Errorf("wrap max 0 = %d", got)
	}
}

func TestUpdateAndView(t *testing.T) {
	setGlobals()
	m := model{hour: 12, minute: 34, second: 56}
	updated, _ := m.Update(testutil.Key(tea.KeyRight))
	if got := updated.(model); got.hour != 13 {
		t.Errorf("right did not increment hour: %+v", got)
	}
	updated, _ = m.Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); got.focus != 1 {
		t.Errorf("tab focus = %d", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.minute != 35 {
		t.Errorf("minute up = %+v", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyDown))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyLeft))
	updated, _ = updated.(model).Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	updated, _ = updated.(model).Update(testutil.KeyText("-"))
	if got := updated.(model); got.hour != 11 {
		t.Errorf("minus = %+v", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.chosen || got.focus != 3 {
		t.Errorf("enter on OK = %+v", got)
	}
	m.focus = 3
	updated, _ = m.Update(testutil.Key(tea.KeyTab))
	updated, cmd := updated.(model).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.cancel || got.cancelCode != 1 || cmd == nil {
		t.Errorf("cancel = %+v", got)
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
	})
	for _, want := range []string{"Pick time", "Time", "12", "34", "56", "<OK>", "<Cancel>"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q", want)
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

func TestUpdateEdgeCasesAndMouse(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	m := model{hour: 12, minute: 34, second: 56, timeoutSeq: 2}
	if updated, cmd := m.Update(TimeoutMsg{Seq: 1}); cmd != nil || updated.(model).cancel {
		t.Errorf("stale timeout changed model: %+v cmd=%v", updated, cmd)
	}
	m.focus = 2
	m.adjust(1)
	if m.second != 57 {
		t.Errorf("second adjust = %d", m.second)
	}
	// Wrap focus navigation with no-cancel.
	no_cancel = true
	base := model{hour: 12, minute: 34, second: 56}
	base.focus = 3
	updated, _ := base.Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("no-cancel tab wrap = %d", got.focus)
	}
	base.focus = 0
	updated, _ = base.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if got := updated.(model); got.focus != 3 {
		t.Errorf("no-cancel shift-tab wrap = %d", got.focus)
	}
	updated, _ = (model{focus: 4}).Update(testutil.Key(tea.KeyRight))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("right from cancel wraps = %d", got.focus)
	}
	updated, _ = (model{focus: 3}).Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != 2 {
		t.Errorf("left from OK = %d", got.focus)
	}
	updated, _ = (model{focus: 4}).Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("left from cancel = %d", got.focus)
	}
	updated, _ = (model{focus: 0}).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.hour != 23 {
		t.Errorf("down/h wrap hour = %d, want 23", got.hour)
	}
	no_cancel = false
	updated, _ = (model{focus: 3}).Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.focus != 4 {
		t.Errorf("up from OK = %d", got.focus)
	}

	// View with cancel focused and no-cancel.
	out := testutil.CaptureStderr(t, 24, 80, func() {
		vm := model{hour: 1, minute: 2, second: 3, focus: 3}
		vm.View()
		vm.focus = 4
		vm.View()
	})
	if !strings.Contains(out, "<OK>") || !strings.Contains(out, "<Cancel>") {
		t.Errorf("View missing buttons: %q", out)
	}

	// Mouse clicks on buttons and time fields.
	testutil.CaptureStderr(t, 24, 80, func() {
		base := model{hour: 12, minute: 34, second: 56}
		no_mouse = true
		if updated, cmd := base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1}); cmd != nil {
			t.Error("no-mouse click returned cmd")
		} else if updated.(model).focus != 0 {
			t.Error("no-mouse click changed focus")
		}
		no_mouse = false
		if updated, cmd := base.Update(tea.MouseClickMsg{Button: tea.MouseRight, X: 18, Y: 16}); cmd != nil {
			t.Error("right click returned cmd")
		} else if updated.(model).focus != 0 {
			t.Error("right click changed focus")
		}
		// Button OK and cancel; click then double-click.
		updated, _ := base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 18, Y: 16})
		if got := updated.(model); got.focus != 3 {
			t.Errorf("click OK focus = %d", got.focus)
		}
		updated, cmd := updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 18, Y: 16})
		if got := updated.(model); !got.chosen || cmd == nil {
			t.Errorf("double click OK = %+v cmd=%v", got, cmd)
		}
		updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 58, Y: 16})
		if got := updated.(model); got.focus != 4 {
			t.Errorf("click cancel focus = %d", got.focus)
		}
		updated, _ = updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 58, Y: 16})
		if got := updated.(model); !got.cancel || got.cancelCode != 1 {
			t.Errorf("double click cancel = %+v", got)
		}
		// Click time fields: hour, minute, second, and empty area.
		for _, tc := range []struct {
			x, want int
		}{{33, 0}, {38, 1}, {43, 2}, {70, 0}} {
			updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: tc.x, Y: 11})
			if got := updated.(model); got.focus != tc.want {
				t.Errorf("click time x=%d focus=%d, want %d", tc.x, got.focus, tc.want)
			}
		}
	})
}

func TestRunTimeboxAndWrapper(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	run := func(cfg Timebox_config, input string) (string, int) {
		var out string
		var code int
		testutil.RunWithPTY(t, 30, 100, input, func() {
			out, code = RunTimebox(cfg)
		})
		return out, code
	}
	cfg := Timebox_config{Message: "Time", Height: 12, Width: 50, Hour: 12, Minute: 34, Second: 56}
	got, code := run(cfg, "\r")
	if code != 0 || got != "12:34:56" {
		t.Errorf("RunTimebox default format = (%q, %d)", got, code)
	}
	cfg.TimeFormat = "%H:%M:%S"
	got, code = run(cfg, "\r")
	if code != 0 || got != "12:34:56" {
		t.Errorf("RunTimebox format = (%q, %d)", got, code)
	}
	cfg = Timebox_config{Message: "Time", Height: 12, Width: 50, Hour: 25, Minute: 70, Second: 70}
	if got, code = run(cfg, "\r"); code != 0 || got != "01:10:10" {
		t.Errorf("RunTimebox wrap = (%q, %d)", got, code)
	}
	cfg = Timebox_config{Message: "Time", Height: 12, Width: 50, Hour: -1, Minute: -1, Second: -1}
	if got, code = run(cfg, "\r"); code != 0 || len(got) != 8 {
		t.Errorf("RunTimebox now = (%q, %d)", got, code)
	}
	cfg = Timebox_config{Message: "Time", Height: 12, Width: 50, DefaultNo: true}
	if got, code = run(cfg, "\r"); code != 1 || got != "" {
		t.Errorf("RunTimebox defaultno = (%q, %d)", got, code)
	}
	cfg = Timebox_config{Message: "Time", Height: 12, Width: 50, DefaultButton: "cancel"}
	if got, code = run(cfg, "\r"); code != 1 || got != "" {
		t.Errorf("RunTimebox default cancel = (%q, %d)", got, code)
	}
	cfg = Timebox_config{Message: "Time", Height: 12, Width: 50}
	if got, code = run(cfg, "\x1b"); code != 255 || got != "" {
		t.Errorf("RunTimebox esc = (%q, %d)", got, code)
	}
	var wrapper string
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		wrapper = Timebox(Timebox_config{Message: "Time", Height: 12, Width: 50, Hour: 1, Minute: 2, Second: 3})
	})
	if wrapper != "01:02:03" {
		t.Errorf("Timebox wrapper = %q", wrapper)
	}
}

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

func TestBarAndUpdateEdgeBranches(t *testing.T) {
	setGlobals()
	t.Cleanup(func() { setGlobals(); no_mouse = false })
	if got := bar(5, 2, 0); got != "░░░░░" {
		t.Errorf("bar total 0 = %q", got)
	}
	if got := bar(5, -1, 5); got != "░░░░░" {
		t.Errorf("bar negative = %q", got)
	}
	if got := bar(5, 10, 5); got != "█████" {
		t.Errorf("bar overfull = %q", got)
	}
	// Tick at remaining 1 finishes immediately.
	updated, cmd := (model{remaining: 1}).Update(tickMsg{})
	if got := updated.(model); got.remaining != 0 || cmd == nil {
		t.Errorf("tick last = %+v cmd=%v", got, cmd)
	}
	// Tick at remaining 0 also finishes.
	updated, _ = (model{remaining: 0}).Update(tickMsg{})
	if got := updated.(model); got.remaining != 0 {
		t.Errorf("tick zero remaining = %+v", got)
	}
	// Every navigation key toggles the button, including from cancel to OK.
	for _, key := range []tea.KeyMsg{
		testutil.Key(tea.KeyTab),
		testutil.Key(tea.KeyLeft),
		testutil.Key(tea.KeyRight),
		testutil.Key(tea.KeyUp),
		testutil.Key(tea.KeyDown),
	} {
		updated, _ = (model{remaining: 5}).Update(key)
		if got := updated.(model); got.button != 1 {
			t.Errorf("nav key %v button = %d, want 1", key, got.button)
		}
	}
	updated, _ = (model{remaining: 5, button: 1}).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); got.button != 0 {
		t.Errorf("tab from cancel button = %d, want 0", got.button)
	}
	// Ctrl+C cancels with 255.
	updated, cmd = (model{remaining: 5}).Update(testutil.Key(tea.KeyEscape))
	if got := updated.(model); !got.cancelled || got.cancelCode != 255 || cmd == nil {
		t.Errorf("escape = %+v cmd=%v", got, cmd)
	}
	updated, cmd = (model{remaining: 5}).Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if got := updated.(model); !got.cancelled || got.cancelCode != 255 || cmd == nil {
		t.Errorf("ctrl+c = %+v cmd=%v", got, cmd)
	}
	// Tick with remaining 2 schedules another tick.
	updated, cmd = (model{remaining: 2}).Update(tickMsg{})
	if got := updated.(model); got.remaining != 1 || cmd == nil {
		t.Errorf("tick countdown = %+v cmd=%v", got, cmd)
	}
}

func TestPauseMouseAndViewEdges(t *testing.T) {
	setGlobals()
	t.Cleanup(func() { setGlobals(); no_mouse = false })
	testutil.CaptureStderr(t, 24, 80, func() {
		setGlobals()
		no_mouse = false
		base := model{remaining: 5}
		no_mouse = true
		if updated, cmd := base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 55, Y: 15}); cmd != nil {
			t.Error("no-mouse click returned cmd")
		} else if updated.(model).button != 0 {
			t.Error("no-mouse click changed button")
		}
		no_mouse = false
		if updated, cmd := base.Update(tea.MouseClickMsg{Button: tea.MouseRight, X: 55, Y: 15}); cmd != nil {
			t.Error("right click returned cmd")
		} else if updated.(model).button != 0 {
			t.Error("right click changed button")
		}
		// Single and double click Cancel.
		updated, _ := base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 55, Y: 15})
		if got := updated.(model); got.button != 1 {
			t.Errorf("click cancel button = %d, want 1", got.button)
		}
		updated, cmd := updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 55, Y: 15})
		if got := updated.(model); !got.cancelled || got.cancelCode != 1 || cmd == nil {
			t.Errorf("double click cancel = %+v cmd=%v", got, cmd)
		}
		// Single and double click OK.
		updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 22, Y: 15})
		if got := updated.(model); got.button != 0 {
			t.Errorf("click OK button = %d, want 0", got.button)
		}
		updated, cmd = updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 22, Y: 15})
		if got := updated.(model); got.cancelled || cmd == nil {
			t.Errorf("double click OK = %+v cmd=%v", got, cmd)
		}
		// Click outside buttons.
		updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1})
		if got := updated.(model); got.button != 0 {
			t.Errorf("outside click changed button = %d", got.button)
		}
	})
	// View with no_cancel and cancel button selected clamps active index.
	no_cancel = true
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{remaining: 3, button: 1}).View()
	})
	if !strings.Contains(out, "<OK>") || strings.Contains(out, "<Cancel>") {
		t.Errorf("no-cancel view = %q", out)
	}
	no_cancel = false
	// Tiny/narrow layout clamps innerWidth, barWidth, and row.
	width, height = 4, 1
	out = testutil.CaptureStderr(t, 3, 20, func() {
		(model{remaining: 1}).View()
	})
	if out == "" {
		t.Fatal("tiny view produced no output")
	}
}

func TestRunPauseAndWrapper(t *testing.T) {
	t.Cleanup(func() { setGlobals(); no_mouse = false })
	run := func(cfg Pause_config, input string) int {
		var code int
		testutil.RunWithPTY(t, 30, 100, input, func() {
			code = RunPause(cfg)
		})
		return code
	}
	cfg := Pause_config{
		Message: "Wait", Title: "Pause", Height: 8, Width: 40, Seconds: 5,
		Bgcolor:     "\033[1;48;2;1;2;3m",
		Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor: "\033[1;48;2;10;11;12m",
		Border:      "thick", OKLabel: "Yep", CancelLabel: "Nope",
	}
	if code := run(cfg, "\r"); code != 0 {
		t.Errorf("RunPause OK = %d", code)
	}
	if code := run(cfg, "\t\r"); code != 1 {
		t.Errorf("RunPause cancel = %d", code)
	}
	if code := run(cfg, "\x1b"); code != 255 {
		t.Errorf("RunPause esc = %d", code)
	}
	// Zero/negative seconds becomes 1.
	zeroCfg := cfg
	zeroCfg.Seconds = 0
	if code := run(zeroCfg, "\r"); code != 0 {
		t.Errorf("RunPause zero seconds = %d", code)
	}
	negCfg := cfg
	negCfg.Seconds = -3
	if code := run(negCfg, "\r"); code != 0 {
		t.Errorf("RunPause negative seconds = %d", code)
	}
	// DefaultNo focuses Cancel and Enter activates it.
	noCfg := cfg
	noCfg.DefaultNo = true
	if code := run(noCfg, "\r"); code != 1 {
		t.Errorf("RunPause defaultno = %d", code)
	}
	// DefaultButton cancel is equivalent.
	buttonCfg := cfg
	buttonCfg.DefaultButton = "cancel"
	if code := run(buttonCfg, "\r"); code != 1 {
		t.Errorf("RunPause default cancel = %d", code)
	}
	// NoCancel + DefaultNo starts on OK.
	noCancelCfg := cfg
	noCancelCfg.NoCancel = true
	noCancelCfg.DefaultNo = true
	if code := run(noCancelCfg, "\r"); code != 0 {
		t.Errorf("RunPause no-cancel defaultno = %d", code)
	}
	// NoMouse can be set from config.
	mouseCfg := cfg
	mouseCfg.NoMouse = true
	if code := run(mouseCfg, "\r"); code != 0 {
		t.Errorf("RunPause no-mouse = %d", code)
	}
	// Pause wrapper success path.
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		Pause(Pause_config{Message: "Wait", Height: 8, Width: 40, Seconds: 5})
	})
}

// SPDX-License-Identifier: MIT
package msgbox

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"yoshinon/internal/testutil"
	"yoshinon/ui"
)

func setGlobals() {
	height = 10
	width = 40
	message = "Hello, world"
	title = "Title"
	border = "rounded"
	ok_label = ""
	extra_label = ""
	extra_button = false
	default_no = false
	default_button = ""
	timeout_secs = 0
	no_mouse = false
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestUpdate(t *testing.T) {
	setGlobals()
	tests := []struct {
		name      string
		key       tea.KeyMsg
		cancelled bool
		quit      bool
	}{
		{"enter", testutil.Key(tea.KeyEnter), false, true},
		{"escape", testutil.Key(tea.KeyEsc), true, true},
		{"ctrl+c", testutil.CtrlKey('c'), true, true},
		{"other key", testutil.KeyText("x"), false, false},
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

func TestTimeoutAndCustomLabel(t *testing.T) {
	setGlobals()
	ok_label = "Got it"
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{}).View()
	})
	if !strings.Contains(out, "<Got it>") {
		t.Errorf("custom OK label missing: %q", out)
	}
	updated, cmd := (model{}).Update(ui.TimeoutMsg{Seq: 0})
	if !updated.(model).cancelled || cmd == nil {
		t.Error("timeout did not cancel and quit")
	}
	updated, _ = (model{}).Update(testutil.KeyText("x"))
	if got := updated.(model); got.timeoutSeq != 1 {
		t.Errorf("timeoutSeq = %d, want 1", got.timeoutSeq)
	}
	updated, cmd = updated.(model).Update(ui.TimeoutMsg{Seq: 0})
	if got := updated.(model); got.cancelled || cmd != nil {
		t.Errorf("stale timeout should be ignored: %+v, cmd %v", got, cmd)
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

func TestUpdateStatusWithExtraButton(t *testing.T) {
	setGlobals()
	extra_button = true
	tests := []struct {
		name   string
		start  int
		key    tea.KeyMsg
		status int
	}{
		{"right", 0, testutil.Key(tea.KeyRight), 1},
		{"right at end", 1, testutil.Key(tea.KeyRight), 1},
		{"left", 1, testutil.Key(tea.KeyLeft), 0},
		{"left at start", 0, testutil.Key(tea.KeyLeft), 0},
		{"tab", 0, testutil.Key(tea.KeyTab), 1},
		{"tab wraps", 1, testutil.Key(tea.KeyTab), 0},
		{"shift+tab", 0, testutil.ShiftTabKey(), 1},
		{"down", 0, testutil.Key(tea.KeyDown), 1},
		{"up", 1, testutil.Key(tea.KeyUp), 0},
		{"other", 0, testutil.KeyText("x"), 0},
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

func TestExitCode(t *testing.T) {
	setGlobals()
	if got := (model{}).exitCode(); got != 0 {
		t.Errorf("OK exitCode = %d, want 0", got)
	}
	extra_button = true
	for status, want := range map[int]int{0: 0, 1: 3, 2: 3} {
		if got := (model{status: status}).exitCode(); got != want {
			t.Errorf("status %d: exitCode = %d, want %d", status, got, want)
		}
	}
}

func TestExtraButtonView(t *testing.T) {
	setGlobals()
	extra_button = true
	extra_label = "More"
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{status: 1}).View()
	})
	for _, want := range []string{"<OK>", "<More>"} {
		if !strings.Contains(out, want) {
			t.Errorf("View output does not contain %q", want)
		}
	}
}

func TestExtraLabelIgnoredWithoutExtraButton(t *testing.T) {
	setGlobals()
	extra_label = "More"
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{}).View()
	})
	if strings.Contains(out, "<More>") {
		t.Errorf("extra label rendered without --extra-button")
	}
}

func TestDefaultButtonStatus(t *testing.T) {
	tests := []struct {
		name  string
		setup func()
		want  int
	}{
		{"default", func() {}, 0},
		{"defaultno", func() { default_no = true }, 0},
		{"ok", func() { default_button = "ok" }, 0},
		{"yes", func() { default_button = "yes" }, 0},
		{"cancel without button", func() { default_button = "cancel" }, 0},
		{"no without button", func() { default_button = "no" }, 0},
		{"extra without button", func() { default_button = "extra" }, 0},
		{"extra with button", func() { default_button = "extra"; extra_button = true }, 1},
		{"help without button", func() { default_button = "help" }, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setGlobals()
			test.setup()
			if got := initialStatus(); got != test.want {
				t.Errorf("initialStatus = %d, want %d", got, test.want)
			}
		})
	}
}

func TestMouseClick(t *testing.T) {
	setGlobals()
	extra_button = true
	extra_label = "More"
	// Terminal 24x80, box 10x40: buttons at row 17, column 23; OK covers
	// columns 23..26 and Extra columns 55..60.
	clickExtra := tea.MouseClickMsg{Button: tea.MouseLeft, X: 55, Y: 16}
	clickOK := tea.MouseClickMsg{Button: tea.MouseLeft, X: 23, Y: 16}
	testutil.CaptureStderr(t, 24, 80, func() {
		updated, cmd := (model{status: 0}).Update(clickExtra)
		got := updated.(model)
		if got.status != 1 || cmd != nil {
			t.Errorf("click Extra = status %d cmd %v, want 1 nil", got.status, cmd)
		}
		updated, cmd = (model{status: 0}).Update(tea.MouseClickMsg{Button: tea.MouseRight, X: 55, Y: 16})
		if got := updated.(model); got.status != 0 || cmd != nil {
			t.Errorf("right click changed status: %+v cmd=%v", got, cmd)
		}
		updated, cmd = (model{status: 1}).Update(clickOK)
		if got := updated.(model); got.status != 0 || cmd != nil {
			t.Errorf("click OK = status %d cmd %v, want 0 nil", got.status, cmd)
		}
		first, cmd := (model{status: 0}).Update(clickExtra)
		if got := first.(model); got.status != 1 || cmd != nil {
			t.Errorf("first click Extra = status %d cmd %v, want 1 nil", got.status, cmd)
		}
		_, cmd = first.(model).Update(clickExtra)
		if cmd == nil {
			t.Error("double click Extra did not quit")
		}
	})
	no_mouse = true
	testutil.CaptureStderr(t, 24, 80, func() {
		updated, cmd := (model{status: 0}).Update(clickExtra)
		if got := updated.(model); got.status != 0 || cmd != nil {
			t.Errorf("no-mouse click changed model: %+v cmd=%v", got, cmd)
		}
	})
	no_mouse = false
}

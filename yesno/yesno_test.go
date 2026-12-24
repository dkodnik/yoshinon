// SPDX-License-Identifier: MIT
package yesno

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
	message = "Continue?"
	title = "Question"
	border = "rounded"
	yes_label = ""
	no_label = ""
	extra_label = ""
	extra_button = false
	default_no = false
	default_button = ""
	timeout_secs = 0
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestUpdateStatus(t *testing.T) {
	setGlobals()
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
		{"tab back", 1, testutil.Key(tea.KeyTab), 0},
		{"shift+tab", 0, testutil.ShiftTabKey(), 1},
		{"up at start", 0, testutil.Key(tea.KeyUp), 0},
		{"down", 0, testutil.Key(tea.KeyDown), 1},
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

func TestUpdateQuit(t *testing.T) {
	for _, test := range []struct {
		name      string
		key       tea.KeyMsg
		cancelled bool
	}{
		{"enter", testutil.Key(tea.KeyEnter), false},
		{"escape", testutil.Key(tea.KeyEsc), true},
		{"ctrl+c", testutil.CtrlKey('c'), true},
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

func TestDefaultNoAndCustomLabels(t *testing.T) {
	setGlobals()
	yes_label = "Sure"
	no_label = "Nope"
	for _, status := range []int{0, 1} {
		out := testutil.CaptureStderr(t, 24, 80, func() {
			(model{status: status}).View()
		})
		for _, want := range []string{"<Sure>", "<Nope>"} {
			if !strings.Contains(out, want) {
				t.Errorf("status %d: View output does not contain %q", status, want)
			}
		}
	}
}

func TestTimeoutUpdate(t *testing.T) {
	setGlobals()
	updated, cmd := (model{}).Update(ui.TimeoutMsg{Seq: 0})
	if !updated.(model).cancelled || cmd == nil {
		t.Error("timeout did not cancel and quit")
	}
	// A key press advances the timer generation, so a stale timeout is ignored.
	updated, cmd = (model{}).Update(testutil.KeyText("x"))
	if got := updated.(model); got.timeoutSeq != 1 || got.cancelled || cmd != nil {
		t.Errorf("key did not advance timer without a timeout: %+v, cmd=%v", got, cmd)
	}
	updated, cmd = updated.(model).Update(ui.TimeoutMsg{Seq: 0})
	if got := updated.(model); got.cancelled || cmd != nil {
		t.Errorf("stale timeout should be ignored: %+v, cmd=%v", got, cmd)
	}
	updated, cmd = updated.(model).Update(ui.TimeoutMsg{Seq: 1})
	if !updated.(model).cancelled || cmd == nil {
		t.Error("current timeout did not cancel and quit")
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
		for _, want := range []string{"Continue?", "Question", "<Yes>", "<No>"} {
			if !strings.Contains(out, want) {
				t.Errorf("status %d: View output does not contain %q", status, want)
			}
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
		{"right to no", 1, testutil.Key(tea.KeyRight), 2},
		{"right at end", 2, testutil.Key(tea.KeyRight), 2},
		{"left", 2, testutil.Key(tea.KeyLeft), 1},
		{"left at start", 0, testutil.Key(tea.KeyLeft), 0},
		{"tab", 0, testutil.Key(tea.KeyTab), 1},
		{"tab to no", 1, testutil.Key(tea.KeyTab), 2},
		{"tab wraps", 2, testutil.Key(tea.KeyTab), 0},
		{"shift+tab wraps", 0, testutil.ShiftTabKey(), 2},
		{"shift+tab", 2, testutil.ShiftTabKey(), 1},
		{"down", 0, testutil.Key(tea.KeyDown), 1},
		{"up at start", 0, testutil.Key(tea.KeyUp), 0},
		{"other", 1, testutil.KeyText("x"), 1},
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
	for status, want := range map[int]int{0: 0, 1: 1, 2: 1} {
		if got := (model{status: status}).exitCode(); got != want {
			t.Errorf("two buttons status %d: exitCode = %d, want %d", status, got, want)
		}
	}
	extra_button = true
	for status, want := range map[int]int{0: 0, 1: 3, 2: 1, 3: 1} {
		if got := (model{status: status}).exitCode(); got != want {
			t.Errorf("extra button status %d: exitCode = %d, want %d", status, got, want)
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
	for _, want := range []string{"<Yes>", "<More>", "<No>"} {
		if !strings.Contains(out, want) {
			t.Errorf("View output does not contain %q", want)
		}
	}
	if !strings.Contains(out, "<More>") {
		t.Fatalf("missing custom extra label")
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
		{"defaultno", func() { default_no = true }, 1},
		{"defaultno extra", func() { default_no = true; extra_button = true }, 2},
		{"ok", func() { default_button = "ok" }, 0},
		{"yes", func() { default_button = "yes" }, 0},
		{"no", func() { default_button = "no" }, 1},
		{"cancel", func() { default_button = "cancel" }, 1},
		{"cancel extra", func() { default_button = "cancel"; extra_button = true }, 2},
		{"extra without button", func() { default_button = "extra" }, 0},
		{"extra with button", func() { default_button = "extra"; extra_button = true }, 1},
		{"help without button", func() { default_button = "help" }, 0},
		{"defaultno overridden by ok", func() { default_no = true; default_button = "ok" }, 0},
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
	no_mouse = false
	// Terminal 24x80, box 10x40: buttons at row 17, column 23.
	clickNo := tea.MouseClickMsg{Button: tea.MouseLeft, X: 56, Y: 16}
	clickYes := tea.MouseClickMsg{Button: tea.MouseLeft, X: 22, Y: 16}
	var updated tea.Model
	var cmd tea.Cmd
	testutil.CaptureStderr(t, 24, 80, func() {
		updated, cmd = (model{status: 0}).Update(clickNo)
	})
	if got := updated.(model); got.status != 1 {
		t.Errorf("click No status = %d, want 1", got.status)
	}
	if cmd != nil {
		t.Errorf("single click returned a command: %v", cmd)
	}
	// The second click at the same spot is a double click and activates.
	testutil.CaptureStderr(t, 24, 80, func() {
		updated, cmd = updated.(model).Update(clickNo)
	})
	if got := updated.(model); got.status != 1 || cmd == nil {
		t.Errorf("double click No: status=%d cmd=%v, want 1 and quit", got.status, cmd)
	}
	testutil.CaptureStderr(t, 24, 80, func() {
		updated, cmd = (model{status: 1}).Update(clickYes)
	})
	if got := updated.(model); got.status != 0 || cmd != nil {
		t.Errorf("click Yes: status=%d cmd=%v, want 0 and nil", got.status, cmd)
	}
	// Right clicks are ignored.
	testutil.CaptureStderr(t, 24, 80, func() {
		updated, cmd = (model{status: 0}).Update(tea.MouseClickMsg{Button: tea.MouseRight, X: 56, Y: 16})
	})
	if got := updated.(model); got.status != 0 || cmd != nil {
		t.Errorf("right click changed status: %+v cmd=%v", got, cmd)
	}
	// --no-mouse ignores even a left click.
	no_mouse = true
	out := testutil.CaptureStderr(t, 24, 80, func() {
		updated, cmd = (model{status: 0}).Update(clickNo)
	})
	if got := updated.(model); got.status != 0 || cmd != nil {
		t.Errorf("no-mouse click changed status: %+v cmd=%v", got, cmd)
	}
	if strings.Contains(out, "\033[?1002") {
		t.Errorf("no-mouse Update emitted tracking sequences: %q", out)
	}
	no_mouse = false
}

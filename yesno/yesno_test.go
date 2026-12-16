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
	timeout_secs = 0
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestUpdateStatus(t *testing.T) {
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

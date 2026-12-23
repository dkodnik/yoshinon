// SPDX-License-Identifier: MIT
package passwordbox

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
	listheight = 1
	message = "Enter password"
	title = "Password"
	border = "rounded"
	ok_label = ""
	cancel_label = ""
	extra_label = ""
	no_cancel = false
	extra_button = false
	default_no = false
	default_button = ""
	max_input = 0
	timeout_secs = 0
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestInitialModelOptions(t *testing.T) {
	setGlobals()
	max_input = 2
	if got := initialModel().textInput.CharLimit; got != 2 {
		t.Errorf("CharLimit = %d, want 2", got)
	}
	setGlobals()
	default_no = true
	if got := initialModel().yesno; got != 3 {
		t.Errorf("defaultno initial yesno = %d, want 3 (Cancel)", got)
	}
	setGlobals()
	no_cancel = true
	default_no = true
	if got := initialModel().yesno; got != 2 {
		t.Errorf("defaultno + no-cancel initial yesno = %d, want 2 (OK)", got)
	}
}

func TestTimeoutUpdate(t *testing.T) {
	setGlobals()
	m := initialModel()
	updated, cmd := m.Update(ui.TimeoutMsg{Seq: 0})
	if !updated.(model).cancelled || cmd == nil {
		t.Error("timeout did not cancel and quit")
	}
	updated, _ = m.Update(testutil.KeyText("x"))
	if got := updated.(model); got.timeoutSeq != 1 {
		t.Errorf("timeoutSeq = %d, want 1", got.timeoutSeq)
	}
	updated, cmd = updated.(model).Update(ui.TimeoutMsg{Seq: 0})
	if got := updated.(model); got.cancelled || cmd != nil {
		t.Errorf("stale timeout should be ignored: %+v, cmd=%v", got, cmd)
	}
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
	updated, _ := (model{yesno: 1, textInput: initialModel().textInput}).Update(testutil.KeyText("secret"))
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
		{"tab", 0, testutil.Key(tea.KeyTab), 1, false, false},
		{"tab again", 1, testutil.Key(tea.KeyTab), 2, false, false},
		{"tab to 3", 2, testutil.Key(tea.KeyTab), 3, false, false},
		{"tab wraps", 3, testutil.Key(tea.KeyTab), 1, false, false},
		{"enter", 0, testutil.Key(tea.KeyEnter), 0, false, true},
		{"escape", 0, testutil.Key(tea.KeyEsc), 0, true, true},
		{"ctrl+c", 0, testutil.CtrlKey('c'), 0, true, true},
		{"left", 1, testutil.Key(tea.KeyLeft), 1, false, false},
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

func TestExtraButtonOptionsAndView(t *testing.T) {
	setGlobals()
	extra_button = true
	extra_label = "More"
	m := initialModel()
	for _, want := range []int{2, 3, 4, 1} {
		updated, _ := m.Update(testutil.Key(tea.KeyTab))
		m = updated.(model)
		if m.yesno != want {
			t.Errorf("tab = %d, want %d", m.yesno, want)
		}
	}
	updated, _ := (model{yesno: 1, textInput: initialModel().textInput}).Update(testutil.ShiftTabKey())
	if got := updated.(model).yesno; got != 4 {
		t.Errorf("shift+tab wrap = %d, want 4", got)
	}
	updated, _ = (model{yesno: 2, textInput: initialModel().textInput}).Update(testutil.Key(tea.KeyRight))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("right to Extra = %d, want 3", got)
	}
	updated, _ = (model{yesno: 3, textInput: initialModel().textInput}).Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model).yesno; got != 2 {
		t.Errorf("left to OK = %d, want 2", got)
	}
	setGlobals()
	extra_button = true
	extra_label = "More"
	default_no = true
	if got := initialModel().yesno; got != 4 {
		t.Errorf("defaultno extra initial = %d, want 4", got)
	}
	no_cancel = true
	if got := initialModel().yesno; got != 2 {
		t.Errorf("defaultno extra no-cancel initial = %d, want 2", got)
	}
	m = initialModel()
	for _, want := range []int{3, 1} {
		updated, _ := m.Update(testutil.Key(tea.KeyTab))
		m = updated.(model)
		if m.yesno != want {
			t.Errorf("no-cancel tab = %d, want %d", m.yesno, want)
		}
	}
	m.yesno = 3
	out := testutil.CaptureStderr(t, 24, 80, func() {
		m.View()
	})
	for _, want := range []string{"<OK>", "<More>"} {
		if !strings.Contains(out, want) {
			t.Errorf("no-cancel View output does not contain %q", want)
		}
	}
	if strings.Contains(out, "<Cancel>") {
		t.Errorf("no-cancel View rendered Cancel")
	}
	setGlobals()
	extra_button = true
	extra_label = "More"
	m = initialModel()
	m.yesno = 3
	out = testutil.CaptureStderr(t, 24, 80, func() { m.View() })
	for _, want := range []string{"<OK>", "<More>", "<Cancel>"} {
		if !strings.Contains(out, want) {
			t.Errorf("View output does not contain %q", want)
		}
	}
}

func TestExtraLabelIgnoredWithoutExtraButton(t *testing.T) {
	setGlobals()
	extra_label = "More"
	m := initialModel()
	out := testutil.CaptureStderr(t, 24, 80, func() { m.View() })
	if strings.Contains(out, "<More>") {
		t.Errorf("extra label rendered without extra button")
	}
}

func TestDefaultButtonInitialModel(t *testing.T) {
	tests := []struct {
		name  string
		setup func()
		want  int
	}{
		{"default", func() {}, 1},
		{"defaultno", func() { default_no = true }, 3},
		{"defaultno no-cancel", func() { default_no = true; no_cancel = true }, 2},
		{"ok", func() { default_button = "ok" }, 2},
		{"yes", func() { default_button = "yes" }, 2},
		{"no", func() { default_button = "no" }, 3},
		{"cancel", func() { default_button = "cancel" }, 3},
		{"cancel extra", func() { default_button = "cancel"; extra_button = true }, 4},
		{"extra without button", func() { default_button = "extra" }, 2},
		{"extra with button", func() { default_button = "extra"; extra_button = true }, 3},
		{"help without button", func() { default_button = "help" }, 2},
		{"cancel no-cancel", func() { default_button = "cancel"; no_cancel = true }, 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setGlobals()
			test.setup()
			if got := initialModel().yesno; got != test.want {
				t.Errorf("initial yesno = %d, want %d", got, test.want)
			}
		})
	}
}

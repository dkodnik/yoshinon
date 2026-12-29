// SPDX-License-Identifier: MIT
package passwordbox

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"yoshinon/i18n"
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

func TestFocusHelpersAndKeyEdges(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	if got := moveButtonFocus(1, "left"); got != 1 {
		t.Errorf("moveButtonFocus content = %d, want 1", got)
	}
	if got := moveButtonFocus(10, "right"); got != 10 {
		t.Errorf("moveButtonFocus out of range = %d, want 10", got)
	}
	no_cancel = true
	if got := lastFocusState(); got != 2 {
		t.Errorf("no-cancel lastFocusState = %d, want 2", got)
	}
	if got := cancelFocusState(); got != 3 {
		t.Errorf("cancelFocusState = %d, want 3", got)
	}
	setGlobals()
	extra_button = true
	for _, tc := range []struct {
		start int
		key   tea.KeyMsg
		want  int
	}{
		{2, testutil.Key(tea.KeyRight), 3},
		{2, testutil.Key(tea.KeyDown), 3},
		{3, testutil.Key(tea.KeyLeft), 2},
		{3, testutil.Key(tea.KeyUp), 2},
	} {
		updated, _ := (model{yesno: tc.start, textInput: initialModel().textInput}).Update(tc.key)
		if got := updated.(model).yesno; got != tc.want {
			t.Errorf("extra key %v from %d = %d, want %d", tc.key, tc.start, got, tc.want)
		}
	}
	updated, _ := (model{yesno: 1, textInput: initialModel().textInput}).Update(testutil.Key(tea.KeyUp))
	if got := updated.(model).yesno; got != 1 {
		t.Errorf("up on content changed yesno to %d", got)
	}
}

func TestMouseClick(t *testing.T) {
	setGlobals()
	no_mouse = false
	t.Cleanup(func() { setGlobals(); no_mouse = false })
	testutil.CaptureStderr(t, 24, 80, func() { initialModel().Init() })
	const wsrow, wscol = 24, 80
	buttonRow := (wsrow-height)/2 + height
	buttonCol := (wscol-width)/2 + 3
	fieldRow := ((wsrow / 2) - (listheight / 2)) + 2
	fieldCol := ((wscol - width) / 2) + 3
	findButtonX := func(labels []string, want int) int {
		for x := 0; x < wscol; x++ {
			if ui.HitButton(width, labels, buttonRow, buttonCol, x, buttonRow-1) == want {
				return x
			}
		}
		t.Fatalf("button %d not found in %v", want, labels)
		return -1
	}
	labelsFor := func() []string {
		labels := []string{i18n.Label(ok_label, i18n.MsgOK)}
		if extra_button {
			labels = append(labels, i18n.Label(extra_label, i18n.MsgExtra))
		}
		if !no_cancel {
			labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
		}
		return labels
	}
	testutil.CaptureStderr(t, wsrow, wscol, func() {
		no_mouse = true
		updated, cmd := (model{yesno: 1, textInput: initialModel().textInput}).Update(
			tea.MouseClickMsg{Button: tea.MouseLeft, X: 22, Y: buttonRow - 1})
		if got := updated.(model); got.yesno != 1 || cmd != nil {
			t.Errorf("no-mouse click = %+v cmd=%v", got, cmd)
		}
		no_mouse = false
		updated, cmd = (model{yesno: 1, textInput: initialModel().textInput}).Update(
			tea.MouseClickMsg{Button: tea.MouseRight, X: 22, Y: buttonRow - 1})
		if got := updated.(model); got.yesno != 1 || cmd != nil {
			t.Errorf("right click = %+v cmd=%v", got, cmd)
		}
		updated, _ = (model{yesno: 2, textInput: initialModel().textInput}).Update(
			tea.MouseClickMsg{Button: tea.MouseLeft, X: fieldCol - 1, Y: fieldRow - 1})
		if got := updated.(model); got.yesno != 1 {
			t.Errorf("field click yesno = %d, want 1", got.yesno)
		}
		updated, _ = (model{yesno: 2, textInput: initialModel().textInput}).Update(
			tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
		if got := updated.(model); got.yesno != 2 {
			t.Errorf("outside click yesno = %d, want 2", got.yesno)
		}
		labels := labelsFor()
		cancelX := findButtonX(labels, 1)
		click := tea.MouseClickMsg{Button: tea.MouseLeft, X: cancelX, Y: buttonRow - 1}
		updated, _ = (model{yesno: 1, textInput: initialModel().textInput}).Update(click)
		got := updated.(model)
		if got.yesno != 3 {
			t.Errorf("cancel click yesno = %d, want 3", got.yesno)
		}
		_, cmd = got.Update(click)
		if cmd == nil {
			t.Error("double click cancel did not quit")
		}
		setGlobals()
		extra_button = true
		extra_label = "More"
		labels = labelsFor()
		extraX := findButtonX(labels, 1)
		updated, _ = (model{yesno: 1, textInput: initialModel().textInput}).Update(
			tea.MouseClickMsg{Button: tea.MouseLeft, X: extraX, Y: buttonRow - 1})
		if got := updated.(model); got.yesno != 3 {
			t.Errorf("extra click yesno = %d, want 3", got.yesno)
		}
		no_cancel = true
		labels = labelsFor()
		okX := findButtonX(labels, 0)
		updated, _ = (model{yesno: 1, textInput: initialModel().textInput}).Update(
			tea.MouseClickMsg{Button: tea.MouseLeft, X: okX, Y: buttonRow - 1})
		if got := updated.(model); got.yesno != 2 {
			t.Errorf("no-cancel OK click yesno = %d, want 2", got.yesno)
		}
	})
	setGlobals()
}

func TestRunPasswordbox(t *testing.T) {
	t.Cleanup(setGlobals)
	base := Passwordbox_config{
		Width: 40, Height: 10, Listheight: 1, Message: "Enter", Title: "Run",
		Bgcolor: "\033[1;48;2;1;2;3m", Cursorcolor: "\033[1;48;2;10;11;12m",
		Boxcolor: "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Border:   "thick", OKLabel: "Yep", CancelLabel: "Nope", MaxInput: 20,
	}
	run := func(cfg Passwordbox_config, input string) (string, int) {
		var value string
		var code int
		testutil.RunWithPTY(t, 30, 100, input, func() {
			value, code = RunPasswordbox(cfg)
		})
		return value, code
	}
	if value, code := run(Passwordbox_config{Width: 40, Height: 10, Listheight: 1}, "secret\r"); code != 0 || value != "secret" {
		t.Errorf("RunPasswordbox typed = %q %d", value, code)
	}
	if value, code := run(base, "\x1b"); code != 255 || value != "" {
		t.Errorf("RunPasswordbox esc = %q %d", value, code)
	}
	cancel := base
	cancel.DefaultButton = "cancel"
	if value, code := run(cancel, "\r"); code != 1 || value != "" {
		t.Errorf("RunPasswordbox cancel = %q %d", value, code)
	}
	extra := base
	extra.ExtraButton = true
	extra.ExtraLabel = "More"
	extra.DefaultButton = "extra"
	if value, code := run(extra, "\r"); code != 3 || value != "" {
		t.Errorf("RunPasswordbox extra = %q %d", value, code)
	}
	noMouse := base
	noMouse.NoMouse = true
	if value, code := run(noMouse, "\r"); code != 0 || value != "" {
		t.Errorf("RunPasswordbox no-mouse = %q %d", value, code)
	}
	var wrapped string
	testutil.RunWithPTY(t, 30, 100, "pw\r", func() {
		wrapped = Passwordbox(Passwordbox_config{Width: 40, Height: 10, Listheight: 1})
	})
	if wrapped != "pw" {
		t.Errorf("Passwordbox wrapper = %q, want pw", wrapped)
	}
}

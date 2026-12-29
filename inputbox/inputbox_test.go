// SPDX-License-Identifier: MIT
package inputbox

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
	message = "Enter a value"
	title = "Input"
	border = "rounded"
	_init = ""
	ok_label = ""
	cancel_label = ""
	extra_label = ""
	no_cancel = false
	no_ok = false
	extra_button = false
	default_no = false
	default_button = ""
	max_input = 0
	timeout_secs = 0
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestInitialModel(t *testing.T) {
	setGlobals()
	m := initialModel()
	if m.textInput.Value() != "" {
		t.Errorf("unexpected initial value %q", m.textInput.Value())
	}
	if m.yesno != 1 {
		t.Errorf("yesno = %d, want 1", m.yesno)
	}
	if m.textInput.CharLimit != width-4 {
		t.Errorf("CharLimit = %d, want %d", m.textInput.CharLimit, width-4)
	}
	_init = "preset"
	defer func() { _init = "" }()
	m = initialModel()
	if m.textInput.Value() != "preset" {
		t.Errorf("initial value = %q, want preset", m.textInput.Value())
	}
}

func TestInitialStateOptions(t *testing.T) {
	setGlobals()
	max_input = 3
	m := initialModel()
	if m.textInput.CharLimit != 3 {
		t.Errorf("CharLimit = %d, want 3", m.textInput.CharLimit)
	}
	setGlobals()
	default_no = true
	if got := initialModel().yesno; got != 3 {
		t.Errorf("defaultno initial yesno = %d, want 3 (Cancel)", got)
	}
	no_cancel = true
	if got := initialModel().yesno; got != 2 {
		t.Errorf("defaultno + no-cancel initial yesno = %d, want 2 (OK)", got)
	}
}

func TestNoCancelNavigationAndLabels(t *testing.T) {
	setGlobals()
	no_cancel = true
	ok_label = "Save"
	m := initialModel()
	updated, _ := m.Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 2 {
		t.Errorf("tab with no-cancel = %d, want 2", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 1 {
		t.Errorf("second tab with no-cancel = %d, want 1", got)
	}
	m.yesno = 2
	out := testutil.CaptureStderr(t, 24, 80, func() { m.View() })
	if !strings.Contains(out, "<Save>") {
		t.Errorf("custom OK label missing: %q", out)
	}
	if strings.Contains(out, "<Cancel>") {
		t.Errorf("hidden Cancel label is still rendered: %q", out)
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
	if got := updated.(model); got.timeoutSeq != 1 || got.cancelled {
		t.Errorf("key did not reset timeout: %+v", got)
	}
	updated, cmd = updated.(model).Update(ui.TimeoutMsg{Seq: 0})
	if got := updated.(model); got.cancelled || cmd != nil {
		t.Errorf("stale timeout should be ignored: %+v, cmd=%v", got, cmd)
	}
}

func TestUpdate(t *testing.T) {
	setGlobals()
	tests := []struct {
		name  string
		start int
		key   tea.KeyMsg
		want  int
	}{
		{"tab", 0, testutil.Key(tea.KeyTab), 1},
		{"tab again", 1, testutil.Key(tea.KeyTab), 2},
		{"tab to 3", 2, testutil.Key(tea.KeyTab), 3},
		{"tab wraps", 3, testutil.Key(tea.KeyTab), 1},
		{"left", 1, testutil.Key(tea.KeyLeft), 1},
		{"right", 1, testutil.Key(tea.KeyRight), 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			updated, _ := (model{yesno: test.start, textInput: initialModel().textInput}).Update(test.key)
			if got := updated.(model); got.yesno != test.want {
				t.Errorf("yesno = %d, want %d", got.yesno, test.want)
			}
		})
	}
}

func TestUpdateIgnoresTypingOutsideContent(t *testing.T) {
	setGlobals()
	for _, start := range []int{2, 3} {
		m := initialModel()
		m.yesno = start
		updated, _ := m.Update(testutil.KeyText("x"))
		if got := updated.(model).textInput.Value(); got != "" {
			t.Errorf("yesno %d accepted text %q", start, got)
		}
	}
}

func TestUpdateTextAndQuit(t *testing.T) {
	setGlobals()
	updated, _ := (model{yesno: 1, textInput: initialModel().textInput}).Update(testutil.KeyText("hello"))
	if got := updated.(model); !strings.Contains(got.textInput.Value(), "hello") {
		t.Errorf("typed text was lost: %q", got.textInput.Value())
	}
	for _, test := range []struct {
		name      string
		key       tea.KeyMsg
		cancelled bool
	}{
		{"enter", testutil.Key(tea.KeyEnter), false},
		{"escape", testutil.Key(tea.KeyEsc), true},
		{"ctrl+c", testutil.CtrlKey('c'), true},
	} {
		updated, cmd := (model{yesno: 1, textInput: initialModel().textInput}).Update(test.key)
		if cmd == nil {
			t.Errorf("%s: expected quit command", test.name)
		}
		if got := updated.(model); got.cancelled != test.cancelled {
			t.Errorf("%s: cancelled = %v, want %v", test.name, got.cancelled, test.cancelled)
		}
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

	for _, value := range []string{"abc", "你好"} {
		m := initialModel()
		m.textInput.SetValue(value)
		out := testutil.CaptureStderr(t, 24, 80, func() {
			m.View()
		})
		for _, want := range []string{value, "<OK>", "<Cancel>", "Enter a value", "Input"} {
			if !strings.Contains(out, want) {
				t.Errorf("value %q: View output does not contain %q", value, want)
			}
		}
	}
}

func TestNoOKButton(t *testing.T) {
	setGlobals()
	no_ok = true
	if lastFocusState() != 2 {
		t.Errorf("lastFocusState = %d, want 2 (Cancel)", lastFocusState())
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(initialModel()).View()
	})
	if strings.Contains(out, "<OK>") {
		t.Errorf("OK button rendered with --nook")
	}
	if !strings.Contains(out, "<Cancel>") {
		t.Errorf("Cancel button missing with --nook")
	}
	extra_button = true
	if extraFocusState() != 2 || cancelFocusState() != 3 || lastFocusState() != 3 {
		t.Errorf("nook focus states extra=%d cancel=%d last=%d, want 2/3/3", extraFocusState(), cancelFocusState(), lastFocusState())
	}
	extra_button = false
	no_cancel = true
	if !okShown() || lastFocusState() != 2 {
		t.Errorf("--nook without other buttons should keep OK: shown=%v last=%d", okShown(), lastFocusState())
	}
	out = testutil.CaptureStderr(t, 24, 80, func() {
		(initialModel()).View()
	})
	if !strings.Contains(out, "<OK>") {
		t.Errorf("OK button was hidden while it is the only button")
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
		{"nook ok falls back to cancel", func() { default_button = "ok"; no_ok = true }, 2},
		{"nook ok falls back to extra", func() { default_button = "ok"; no_ok = true; extra_button = true }, 2},
		{"nook no-cancel keeps ok", func() { default_button = "ok"; no_ok = true; no_cancel = true }, 2},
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
	// Up/down on the content are passed through to the text input.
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
		labels := []string{}
		if okShown() {
			labels = append(labels, i18n.Label(ok_label, i18n.MsgOK))
		}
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
		// Clicking the text field focuses it.
		updated, _ = (model{yesno: 2, textInput: initialModel().textInput}).Update(
			tea.MouseClickMsg{Button: tea.MouseLeft, X: fieldCol - 1, Y: fieldRow - 1})
		if got := updated.(model); got.yesno != 1 {
			t.Errorf("field click yesno = %d, want 1", got.yesno)
		}
		// Click outside field and buttons.
		updated, _ = (model{yesno: 2, textInput: initialModel().textInput}).Update(
			tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
		if got := updated.(model); got.yesno != 2 {
			t.Errorf("outside click yesno = %d, want 2", got.yesno)
		}
		// Single click focuses Cancel, double click activates it.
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
		// Labels include Extra and omit Cancel when configured.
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
		// --nook without other buttons still shows OK; with Cancel hides OK.
		setGlobals()
		no_ok = true
		labels = labelsFor()
		cancelX = findButtonX(labels, 0)
		updated, _ = (model{yesno: 1, textInput: initialModel().textInput}).Update(
			tea.MouseClickMsg{Button: tea.MouseLeft, X: cancelX, Y: buttonRow - 1})
		if got := updated.(model); got.yesno != 2 {
			t.Errorf("nook cancel click yesno = %d, want 2", got.yesno)
		}
	})
	setGlobals()
}

func TestRunInputbox(t *testing.T) {
	t.Cleanup(setGlobals)
	base := Inputbox_config{
		Init: "preset", Width: 40, Height: 10, Listheight: 1,
		Message: "Enter", Title: "Run", Bgcolor: "\033[1;48;2;1;2;3m",
		Cursorcolor: "\033[1;48;2;10;11;12m",
		Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Border:      "thick", OKLabel: "Yep", CancelLabel: "Nope", MaxInput: 20,
	}
	run := func(cfg Inputbox_config, input string) (string, int) {
		var value string
		var code int
		testutil.RunWithPTY(t, 30, 100, input, func() {
			value, code = RunInputbox(cfg)
		})
		return value, code
	}
	if value, code := run(base, "\r"); code != 0 || value != "preset" {
		t.Errorf("RunInputbox OK = %q %d", value, code)
	}
	// Interactive typing updates the returned value.
	if value, code := run(Inputbox_config{Width: 40, Height: 10, Listheight: 1}, "abc\r"); code != 0 || value != "abc" {
		t.Errorf("RunInputbox typed = %q %d", value, code)
	}
	if value, code := run(base, "\x1b"); code != 255 || value != "" {
		t.Errorf("RunInputbox esc = %q %d", value, code)
	}
	cancel := base
	cancel.DefaultButton = "cancel"
	if value, code := run(cancel, "\r"); code != 1 || value != "" {
		t.Errorf("RunInputbox cancel = %q %d", value, code)
	}
	extra := base
	extra.ExtraButton = true
	extra.ExtraLabel = "More"
	extra.DefaultButton = "extra"
	if value, code := run(extra, "\r"); code != 3 || value != "preset" {
		t.Errorf("RunInputbox extra = %q %d", value, code)
	}
	noMouse := base
	noMouse.NoMouse = true
	if value, code := run(noMouse, "\r"); code != 0 || value != "preset" {
		t.Errorf("RunInputbox no-mouse = %q %d", value, code)
	}
	var wrapped string
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		wrapped = Inputbox(Inputbox_config{
			Init: "ok", Width: 40, Height: 10, Listheight: 1,
		})
	})
	if wrapped != "ok" {
		t.Errorf("Inputbox wrapper = %q, want ok", wrapped)
	}
}

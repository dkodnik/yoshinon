// SPDX-License-Identifier: MIT
package form

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
	. "yoshinon/ui"
)

func setGlobals() {
	height = 12
	width = 50
	message = "Fill"
	title = "Form"
	border = "rounded"
	ok_label = ""
	cancel_label = ""
	extra_label = ""
	help_label = ""
	help_button = false
	item_help = false
	help_tags = false
	no_cancel = false
	extra_button = false
	default_no = false
	default_button = ""
	visit_items = false
	timeout_secs = 0
	scrollbar = false
	formheight = 0
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
	helpbgcolor = "\033[1;48;2;13;14;15m"
	helpcolor = "\033[1;48;2;16;17;18m\033[1;38;2;19;20;21m"
	scrollbarthumbcolor = "\033[1;48;2;22;23;24m\033[1;38;2;25;26;27m"
	scrollbartrackcolor = "\033[1;48;2;28;29;30m\033[1;38;2;31;32;33m"
}

func sampleItems() []Item {
	return []Item{
		{Label: "Name:", LabelY: 1, LabelX: 1, Value: "Alice", ItemY: 1, ItemX: 10, FieldLen: 10, InputLen: 10},
		{Label: "Info:", LabelY: 2, LabelX: 1, Value: "fixed", ItemY: 2, ItemX: 10, FieldLen: 0},
		{Label: "Age:", LabelY: 3, LabelX: 1, Value: "30", ItemY: 3, ItemX: 10, FieldLen: 5, InputLen: 5},
	}
}

func TestHelpers(t *testing.T) {
	if ordinate(0) != 0 || ordinate(-2) != 0 || ordinate(1) != 0 || ordinate(3) != 2 {
		t.Error("ordinate is wrong")
	}
	if displayWidth(Item{FieldLen: 4}) != 4 || displayWidth(Item{FieldLen: -3}) != 3 || displayWidth(Item{Value: "abc"}) != 3 {
		t.Error("displayWidth is wrong")
	}
	if editable(Item{FieldLen: 0}) || editable(Item{FieldLen: -1}) || !editable(Item{FieldLen: 1}) {
		t.Error("editable is wrong")
	}
}

func TestUpdateAndView(t *testing.T) {
	setGlobals()
	m := initialModel(sampleItems())
	if m.focus != 0 {
		t.Fatalf("initial focus = %d", m.focus)
	}
	updated, _ := m.Update(testutil.KeyText(" "))
	updated, _ = updated.(model).Update(testutil.KeyText("B"))
	m = updated.(model)
	if got := m.inputs[0].Value(); got != "Alice B" {
		t.Errorf("typed value = %q", got)
	}
	// Read-only field is skipped by down/tab.
	updated, _ = m.Update(testutil.Key(tea.KeyDown))
	m = updated.(model)
	if m.focus != 2 {
		t.Errorf("down focus = %d, want 2 (skip read-only)", m.focus)
	}
	updated, _ = m.Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); got.focus != len(sampleItems()) {
		t.Errorf("tab to OK focus = %d", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	updated, cmd := updated.(model).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.cancel || got.cancelCode != 1 || cmd == nil {
		t.Errorf("cancel button = %+v", got)
	}
	// Enter while editing accepts the form.
	updated, cmd = (model{items: sampleItems(), inputs: m.inputs, focus: 0}).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.chosen || cmd == nil {
		t.Errorf("enter edits = %+v", got)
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
	// Up/down and button traversal.
	m = initialModel(sampleItems())
	updated, _ = m.Update(testutil.Key(tea.KeyDown))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != len(sampleItems()) {
		t.Errorf("last field down should move to OK: %d", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != len(sampleItems())+1 {
		t.Errorf("OK down should move to Cancel: %d", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.focus != len(sampleItems()) {
		t.Errorf("Cancel up should move to OK: %d", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.focus != 2 {
		t.Errorf("OK up should move to last field: %d", got.focus)
	}
	var out string
	out = testutil.CaptureStderr(t, 24, 80, func() {
		(m.Init())
		m.View()
		// Render focused buttons too.
		bm := m
		bm.focus = len(bm.items)
		bm.View()
		bm.focus = len(bm.items) + 1
		bm.View()
	})
	for _, want := range []string{"Fill", "Form", "Name:", "Alice", "Age:", "30", "<OK>", "<Cancel>"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
}

func TestScrollbarView(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	items := sampleItems()
	scrollbar = true
	formheight = 2
	m := initialModel(items)
	m.focus = 2
	out := testutil.CaptureStderr(t, 24, 80, func() {
		m.View()
	})
	if !strings.Contains(out, ScrollbarThumbCell) || !strings.Contains(out, ScrollbarTrackCell) {
		t.Errorf("overflowing form did not draw a scrollbar:\n%q", out)
	}
	scrollbar = false
	out = testutil.CaptureStderr(t, 24, 80, func() {
		m.View()
	})
	if strings.Contains(out, ScrollbarThumbCell) || strings.Contains(out, ScrollbarTrackCell) {
		t.Errorf("form drew a scrollbar without --scrollbar:\n%q", out)
	}
	scrollbar = true
	formheight = 8
	out = testutil.CaptureStderr(t, 24, 80, func() {
		m.View()
	})
	if strings.Contains(out, ScrollbarThumbCell) || strings.Contains(out, ScrollbarTrackCell) {
		t.Errorf("fitting form drew a scrollbar:\n%q", out)
	}
}

func TestHelpButtonAndItemHelp(t *testing.T) {
	setGlobals()
	help_button = true
	help_label = "Details"
	item_help = true
	items := sampleItems()
	items[0].Help = "Hint Name"
	items[2].Help = "Hint Age"
	m := initialModel(items)
	if got := m.buttonCount(); got != 3 {
		t.Errorf("buttonCount = %d, want 3", got)
	}
	if got := m.helpIndex(); got != len(items)+2 {
		t.Errorf("helpIndex = %d, want %d", got, len(items)+2)
	}
	if got := helpResult(m); got != "Hint Name" {
		t.Errorf("helpResult = %q, want Hint Name", got)
	}
	help_tags = true
	if got := helpResult(m); got != "Name:" {
		t.Errorf("helpResult with --help-tags = %q, want Name:", got)
	}
	help_tags = false
	// Tab from the first field through OK and Cancel to Help.
	updated, _ := m.Update(testutil.Key(tea.KeyTab))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); !got.isHelpFocus() {
		t.Fatalf("tab focus = %d, want Help index %d", got.focus, m.helpIndex())
	}
	updated, cmd := updated.(model).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.help || !got.chosen || cmd == nil {
		t.Errorf("help enter = %+v", got)
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		m.View()
	})
	for _, want := range []string{"<Details>", "Hint Name"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
	item_help = false
	out = testutil.CaptureStderr(t, 24, 80, func() {
		m.View()
	})
	if strings.Contains(out, "Hint Name") {
		t.Errorf("item help rendered without --item-help")
	}
}

func TestExtraButtonNavigationAndView(t *testing.T) {
	setGlobals()
	extra_button = true
	extra_label = "More"
	m := initialModel(sampleItems())
	if got := m.buttonCount(); got != 3 {
		t.Errorf("buttonCount = %d, want 3", got)
	}
	// Fields 0 and 2 are editable; field 1 is read-only. Buttons are 3=OK,
	// 4=Extra, 5=Cancel.
	for _, want := range []int{2, 3, 4, 5, 0} {
		updated, _ := m.Update(testutil.Key(tea.KeyTab))
		m = updated.(model)
		if m.focus != want {
			t.Errorf("tab focus = %d, want %d", m.focus, want)
		}
	}
	m.focus = 4
	updated, _ := m.Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.chosen || !got.extra || got.cancel {
		t.Errorf("enter on Extra = %+v", got)
	}
	m.focus = 5
	updated, _ = m.Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.cancel || got.cancelCode != 1 {
		t.Errorf("enter on Cancel = %+v", got)
	}
	m.focus = 4
	updated, _ = m.Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("up from Extra = %d, want OK index 3", got.focus)
	}
	m.focus = 3
	updated, _ = m.Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 4 {
		t.Errorf("down from OK = %d, want Extra index 4", got.focus)
	}
	m.focus = 4
	updated, _ = m.Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 5 {
		t.Errorf("down from Extra = %d, want Cancel index 5", got.focus)
	}
	m.focus = 3
	updated, _ = m.Update(testutil.Key(tea.KeyRight))
	if got := updated.(model); got.focus != 4 {
		t.Errorf("right from OK = %d, want Extra index 4", got.focus)
	}
	m.focus = 4
	updated, _ = m.Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("left from Extra = %d, want OK index 3", got.focus)
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		m.focus = 4
		m.View()
	})
	for _, want := range []string{"<OK>", "<More>", "<Cancel>"} {
		if !strings.Contains(out, want) {
			t.Errorf("View output does not contain %q", want)
		}
	}
}

func TestExtraButtonNoCancelAndDefaultNo(t *testing.T) {
	setGlobals()
	extra_button = true
	no_cancel = true
	m := initialModel(sampleItems())
	if got := m.buttonCount(); got != 2 {
		t.Errorf("no-cancel buttonCount = %d, want 2", got)
	}
	for _, want := range []int{2, 3, 4, 0} {
		updated, _ := m.Update(testutil.Key(tea.KeyTab))
		m = updated.(model)
		if m.focus != want {
			t.Errorf("no-cancel tab focus = %d, want %d", m.focus, want)
		}
	}
	// Down from OK visits Extra even when Cancel is hidden, then wraps to
	// the first editable field.
	m.focus = 3
	updated, _ := m.Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 4 {
		t.Errorf("no-cancel down from OK = %d, want Extra index 4", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("no-cancel down from Extra = %d, want first field 0", got.focus)
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		m.focus = 4
		m.View()
	})
	for _, want := range []string{"<OK>", "<Extra>"} {
		if !strings.Contains(out, want) {
			t.Errorf("no-cancel View output does not contain %q", want)
		}
	}
	if strings.Contains(out, "<Cancel>") {
		t.Errorf("no-cancel View rendered Cancel")
	}
	setGlobals()
	extra_button = true
	default_no = true
	m = initialModel(sampleItems())
	m.focusField(m.cancelIndex())
	if m.focus != 5 {
		t.Errorf("defaultno focus = %d, want 5", m.focus)
	}
	updated, _ = m.Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.cancel || got.cancelCode != 1 {
		t.Errorf("defaultno enter = %+v", got)
	}
}

func TestExtraLabelIgnoredWithoutExtraButton(t *testing.T) {
	setGlobals()
	extra_label = "More"
	m := initialModel(sampleItems())
	out := testutil.CaptureStderr(t, 24, 80, func() { m.View() })
	if strings.Contains(out, "<More>") {
		t.Errorf("extra label rendered without extra button")
	}
}

func TestDefaultButtonFocus(t *testing.T) {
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
		{"extra with button", func() { default_button = "extra"; extra_button = true }, 4},
		{"cancel with extra", func() { default_button = "cancel"; extra_button = true }, 5},
		{"help with help button", func() { default_button = "help"; help_button = true }, 5},
		{"help with extra and help", func() { default_button = "help"; extra_button = true; help_button = true }, 6},
		{"cancel no-cancel", func() { default_button = "cancel"; no_cancel = true }, 3},
		{"extra with extra and no-cancel", func() { default_button = "extra"; extra_button = true; no_cancel = true }, 4},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setGlobals()
			test.setup()
			m := model{items: sampleItems()}
			if got := m.defaultButtonFocus(); got != test.want {
				t.Errorf("defaultButtonFocus = %d, want %d", got, test.want)
			}
		})
	}
}

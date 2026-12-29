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

func TestFormHelpersAndLayoutEdgeCases(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	if got := displayWidth(Item{}); got != 1 {
		t.Errorf("displayWidth empty = %d, want 1", got)
	}
	if got := displayWidth(Item{Value: "hi"}); got != 2 {
		t.Errorf("displayWidth value = %d, want 2", got)
	}
	height = 3
	if got := formVisibleRows(); got != 1 {
		t.Errorf("formVisibleRows small height = %d, want 1", got)
	}
	height = 12
	formheight = 100
	if got := formVisibleRows(); got != 8 {
		t.Errorf("formVisibleRows clamped = %d, want 8", got)
	}
	formheight = 3
	if got := formVisibleRows(); got != 3 {
		t.Errorf("formVisibleRows explicit = %d, want 3", got)
	}
	formheight = 0
	if got := formVisibleRows(); got != 8 {
		t.Errorf("formVisibleRows default = %d, want 8", got)
	}

	items := []Item{
		{Label: "A", LabelY: 2, ItemY: 1},
		{Label: "B", LabelY: 5, ItemY: 3},
		{Label: "C", LabelY: 0, ItemY: 0, FieldLen: 3},
		{Label: "D", LabelY: 0, ItemY: 4, FieldLen: 3},
	}
	if got := formContentRows(model{items: items}); got != 5 {
		t.Errorf("formContentRows = %d, want 5", got)
	}
	formheight = 20
	if got := formScrollOffset(model{items: items, focus: 3}); got != 0 {
		t.Errorf("formScrollOffset fitting = %d, want 0", got)
	}
	formheight = 2
	if got := formScrollOffset(model{items: items, focus: 0}); got != 0 {
		t.Errorf("formScrollOffset top = %d, want 0", got)
	}
	if got := formScrollOffset(model{items: items, focus: 2}); got != 0 {
		t.Errorf("formScrollOffset focus row0 = %d, want 0", got)
	}
	if got := formScrollOffset(model{items: items, focus: 3}); got != 2 {
		t.Errorf("formScrollOffset bottom = %d, want 2", got)
	}
	if got := formScrollOffset(model{items: items, focus: len(items)}); got != 3 {
		t.Errorf("formScrollOffset button focus = %d, want 3", got)
	}
	// No items and negative focus fallback.
	if got := formScrollOffset(model{items: nil, focus: 0}); got != 0 {
		t.Errorf("formScrollOffset empty = %d, want 0", got)
	}

	// Initial focus skips read-only items; all read-only leaves focus past end.
	skipItems := []Item{
		{Label: "ro", FieldLen: 0},
		{Label: "ed", FieldLen: 4},
	}
	m := initialModel(skipItems)
	if m.focus != 1 || m.choice != 1 {
		t.Errorf("initialModel skip = focus %d choice %d", m.focus, m.choice)
	}
	allRO := initialModel([]Item{{Label: "ro", FieldLen: 0}, {Label: "neg", FieldLen: -2}})
	if allRO.focus != 2 || allRO.choice != 0 {
		t.Errorf("initialModel all read-only = focus %d choice %d", allRO.focus, allRO.choice)
	}
	// Negative FieldLen and InputLen fall back branch in initialModel.
	widthItems := []Item{
		{Label: "neg", FieldLen: -5},
		{Label: "input", FieldLen: 6, InputLen: 0},
		{Label: "limit", FieldLen: 4, InputLen: 2},
	}
	wm := initialModel(widthItems)
	if wm.inputs[0].Width() != 5 || wm.inputs[1].CharLimit != 6 || wm.inputs[2].CharLimit != 2 {
		t.Errorf("initialModel widths/limits = %d %d %d", wm.inputs[0].Width(), wm.inputs[1].CharLimit, wm.inputs[2].CharLimit)
	}

	m = initialModel(sampleItems())
	m.focusField(-1)
	m.focusField(len(m.items) + m.buttonCount())
	if m.focus != 0 {
		t.Errorf("focusField out of range changed focus to %d", m.focus)
	}
	m.focusField(len(m.items))
	if m.focus != len(m.items) || m.choice != 0 {
		t.Errorf("focusField button = focus %d choice %d", m.focus, m.choice)
	}
	if got := m.cancelIndex(); got != len(m.items)+1 {
		t.Errorf("cancelIndex = %d", got)
	}
	no_cancel = true
	if got := m.cancelIndex(); got != -1 {
		t.Errorf("cancelIndex no-cancel = %d, want -1", got)
	}
	if got := m.helpIndex(); got != -1 {
		t.Errorf("helpIndex no help = %d, want -1", got)
	}
	no_cancel = false
	help_button = true
	extra_button = true
	if got := m.helpIndex(); got != len(m.items)+3 {
		t.Errorf("helpIndex = %d", got)
	}
	if got := m.buttonCount(); got != 4 {
		t.Errorf("buttonCount = %d, want 4", got)
	}

	// itemHelpText and helpResult edge cases.
	helpItems := []Item{
		{Label: "One", FieldLen: 4, Help: "Hint one"},
		{Label: "Two", FieldLen: 4, Help: ""},
	}
	item_help = false
	if got := itemHelpText(model{items: helpItems, choice: 0}); got != "" {
		t.Errorf("itemHelpText disabled = %q", got)
	}
	item_help = true
	if got := itemHelpText(model{items: helpItems, choice: -1}); got != "" {
		t.Errorf("itemHelpText negative choice = %q", got)
	}
	if got := itemHelpText(model{items: helpItems, choice: 2}); got != "" {
		t.Errorf("itemHelpText out of range = %q", got)
	}
	if got := itemHelpText(model{items: helpItems, choice: 0}); got != "Hint one" {
		t.Errorf("itemHelpText = %q", got)
	}
	if got := helpResult(model{items: helpItems, choice: -1}); got != "" {
		t.Errorf("helpResult invalid choice = %q", got)
	}
	if got := helpResult(model{items: helpItems, choice: 0}); got != "Hint one" {
		t.Errorf("helpResult item help = %q", got)
	}
	help_tags = true
	if got := helpResult(model{items: helpItems, choice: 0}); got != "One" {
		t.Errorf("helpResult help-tags = %q", got)
	}
	item_help = false
	help_tags = false
	if got := helpResult(model{items: helpItems, choice: 0}); got != "One" {
		t.Errorf("helpResult label = %q, want One", got)
	}
}

func TestFormUpdateBranches(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	m := initialModel(sampleItems())
	// Stale timeout is ignored.
	if updated, cmd := m.Update(TimeoutMsg{Seq: 99}); cmd != nil || updated.(model).cancel {
		t.Errorf("stale timeout changed model: %+v cmd=%v", updated, cmd)
	}
	// Up from first field wraps to OK button.
	updated, _ := m.Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.focus != len(m.items) {
		t.Errorf("up from first field = %d, want %d", got.focus, len(m.items))
	}
	// Ctrl+P aliases up; from OK goes to last editable field.
	updated, _ = updated.(model).Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	if got := updated.(model); got.focus != 2 {
		t.Errorf("ctrl+p from OK = %d, want 2", got.focus)
	}
	// Ctrl+N aliases down.
	updated, _ = updated.(model).Update(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	if got := updated.(model); got.focus != len(m.items) {
		t.Errorf("ctrl+n last field = %d, want %d", got.focus, len(m.items))
	}
	updated, _ = updated.(model).Update(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	if got := updated.(model); got.focus != len(m.items)+1 {
		t.Errorf("ctrl+n OK = %d, want %d", got.focus, len(m.items)+1)
	}
	updated, _ = updated.(model).Update(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	if got := updated.(model); got.focus != 0 {
		t.Errorf("ctrl+n last button wraps = %d, want 0", got.focus)
	}
	// Up from field 2 skips the read-only field 1 back to field 0.
	m.focusField(2)
	updated, _ = m.Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("up skipping read-only = %d, want 0", got.focus)
	}
	// Down from field 0 skips read-only to field 2.
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 2 {
		t.Errorf("down skipping read-only = %d, want 2", got.focus)
	}
	// Down past trailing read-only fields goes to OK.
	roTail := []Item{
		{Label: "ed", FieldLen: 4},
		{Label: "ro", FieldLen: 0},
	}
	tm := initialModel(roTail)
	updated, _ = tm.Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != len(roTail) {
		t.Errorf("down past trailing read-only = %d, want %d", got.focus, len(roTail))
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != len(roTail)+1 {
		t.Errorf("down from OK with cancel = %d, want %d", got.focus, len(roTail)+1)
	}
	no_cancel = true
	updated, _ = tm.Update(testutil.Key(tea.KeyDown))
	updated, _ = updated.(model).Update(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	if got := updated.(model); got.focus != 0 {
		t.Errorf("down from only OK wraps = %d, want 0", got.focus)
	}
	no_cancel = false

	// Left/right on a field edits the text input and returns timer only.
	m.focusField(0)
	m.timeoutSeq = 0
	updated, _ = m.Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("left on field changed focus to %d", got.focus)
	}
	// Unknown key while on a button returns timer without changes.
	timeout_secs = 1
	bm := initialModel(sampleItems())
	bm.focus = len(bm.items)
	updated, cmd := bm.Update(testutil.KeyText("x"))
	if got := updated.(model); got.focus != len(bm.items) || cmd == nil {
		t.Errorf("key on button = focus %d cmd %v", got.focus, cmd)
	}
	// Unknown key while focused on read-only field also returns timer.
	bm.focus = 1
	updated, cmd = bm.Update(testutil.KeyText("x"))
	if got := updated.(model); got.focus != 1 || cmd == nil {
		t.Errorf("key on read-only = focus %d cmd %v", got.focus, cmd)
	}
	timeout_secs = 0

	// left/right on buttons navigates only when extra or help exists.
	m = initialModel(sampleItems())
	m.focus = len(m.items)
	updated, _ = m.Update(testutil.Key(tea.KeyRight))
	if got := updated.(model); got.focus != len(m.items) {
		t.Errorf("right without extra/help changed focus to %d", got.focus)
	}
	extra_button = true
	m.focus = len(m.items)
	updated, _ = m.Update(testutil.Key(tea.KeyRight))
	if got := updated.(model); got.focus != len(m.items)+1 {
		t.Errorf("right to extra = %d", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != len(m.items) {
		t.Errorf("left back to OK = %d", got.focus)
	}
	// Help focus activate; no-cancel fallback activate.
	help_button = true
	m = initialModel(sampleItems())
	m.focus = m.helpIndex()
	updated, cmd = m.Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.help || !got.chosen || cmd == nil {
		t.Errorf("enter on help = %+v", got)
	}
	no_cancel = true
	m = initialModel(sampleItems())
	m.focus = 99
	updated, cmd = m.Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.chosen || cmd == nil {
		t.Errorf("no-cancel fallback activate = %+v", got)
	}

	// Mouse interactions: disabled, wrong button, buttons, double-click, items.
	testutil.CaptureStderr(t, 24, 80, func() {
		setGlobals()
		base := initialModel(sampleItems())
		no_mouse = true
		if updated, cmd := base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 17}); cmd != nil {
			t.Error("no-mouse click returned cmd")
		} else if updated.(model).focus != 0 {
			t.Error("no-mouse click changed focus")
		}
		no_mouse = false
		if updated, cmd := base.Update(tea.MouseClickMsg{Button: tea.MouseRight, X: 17, Y: 17}); cmd != nil {
			t.Error("right click returned cmd")
		} else if updated.(model).focus != 0 {
			t.Error("right click changed focus")
		}
		// Single click OK then double click to activate.
		updated, _ := base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 17})
		if got := updated.(model); got.focus != len(base.items) {
			t.Errorf("click OK focus = %d, want %d", got.focus, len(base.items))
		}
		updated, cmd := updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 17})
		if got := updated.(model); !got.chosen || cmd == nil {
			t.Errorf("double click OK = %+v cmd=%v", got, cmd)
		}
		// Click an editable field.
		updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 25, Y: 9})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("click field focus = %d, want 0", got.focus)
		}
		// Click read-only field does nothing.
		updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 25, Y: 10})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("click read-only changed focus to %d", got.focus)
		}
		// Click outside any widget.
		updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("outside click changed focus to %d", got.focus)
		}
	})

	// Buttons with extra and help via labels and mouse double-clicks.
	testutil.CaptureStderr(t, 24, 80, func() {
		setGlobals()
		extra_button = true
		extra_label = "More"
		help_button = true
		help_label = "Docs"
		base := initialModel(sampleItems())
		// Second row is OK; label starts at col 18 (x=17). Layout:
		// <OK> gap <More> gap <Cancel> gap <Docs>.
		updated, _ := base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 29, Y: 17})
		if got := updated.(model); got.focus != base.extraIndex() {
			t.Errorf("click Extra focus = %d, want %d", got.focus, base.extraIndex())
		}
		updated, cmd := updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 29, Y: 17})
		if got := updated.(model); !got.extra || !got.chosen || cmd == nil {
			t.Errorf("double click Extra = %+v cmd=%v", got, cmd)
		}
		updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 59, Y: 17})
		if got := updated.(model); got.focus != base.helpIndex() {
			t.Errorf("click Help focus = %d, want %d", got.focus, base.helpIndex())
		}
		updated, cmd = updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 59, Y: 17})
		if got := updated.(model); !got.help || !got.chosen || cmd == nil {
			t.Errorf("double click Help = %+v cmd=%v", got, cmd)
		}
		updated, cmd = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 43, Y: 17})
		if got := updated.(model); got.focus != base.cancelIndex() {
			t.Errorf("click Cancel focus = %d, want %d", got.focus, base.cancelIndex())
		}
		updated, _ = updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 43, Y: 17})
		if got := updated.(model); !got.cancel || got.cancelCode != 1 {
			t.Errorf("double click Cancel = %+v", got)
		}
	})
}

func TestFormViewEdgeBranches(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	items := []Item{
		{Label: "", LabelY: 1, LabelX: 1, ItemY: 1, ItemX: 1, Value: "v", FieldLen: 0},
		{Label: "Offscreen", LabelY: 100, LabelX: 1, ItemY: 100, ItemX: 1, Value: "x", FieldLen: 4},
		{Label: "Right", LabelY: 2, LabelX: 200, ItemY: 2, ItemX: 200, Value: "x", FieldLen: 100},
		{Label: "Neg", LabelY: -5, LabelX: -5, ItemY: -5, ItemX: -5, Value: "x", FieldLen: -3},
	}
	extra_button = true
	extra_label = "More"
	help_button = true
	help_label = "Docs"
	scrollbar = true
	formheight = 2
	item_help = true
	m := initialModel(items)
	m.focus = len(items) + 2
	m.choice = len(items)
	out := testutil.CaptureStderr(t, 24, 80, func() {
		m.View()
	})
	if out == "" {
		t.Fatal("View produced no output")
	}
	// Tiny terminal clamps inner column/width and render bounds.
	width, height = 50, 12
	out = testutil.CaptureStderr(t, 9, 20, func() {
		m.focus = 0
		m.View()
	})
	if out == "" {
		t.Fatal("tiny View produced no output")
	}
	// Unfocused small field width and clipping.
	width = 10
	height = 8
	out = testutil.CaptureStderr(t, 24, 80, func() {
		small := model{items: []Item{{ItemX: 0, ItemY: 0, FieldLen: 100, Value: "abcdefghij"}, {ItemX: 20, ItemY: 0, FieldLen: 4, Value: "x"}}, inputs: nil, focus: 0}
		small.View()
	})
	if out == "" {
		t.Fatal("clipped View produced no output")
	}
}

func TestRunFormStateAndWrappers(t *testing.T) {
	t.Cleanup(setGlobals)
	items := []Item{
		{Label: "Name:", LabelY: 1, LabelX: 1, Value: "Alice", ItemY: 1, ItemX: 10, FieldLen: 10, InputLen: 10, Help: "Hint Name"},
		{Label: "Info:", LabelY: 2, LabelX: 1, Value: "fixed", ItemY: 2, ItemX: 10, FieldLen: 0},
		{Label: "Age:", LabelY: 3, LabelX: 1, Value: "30", ItemY: 3, ItemX: 10, FieldLen: 5, InputLen: 5, Help: "Hint Age"},
	}
	runState := func(cfg Form_config, input string) ([]string, string, []string, int) {
		var values []string
		var help string
		var state []string
		var code int
		testutil.RunWithPTY(t, 30, 100, input, func() {
			values, help, state, code = RunFormState(cfg)
		})
		return values, help, state, code
	}
	cfg := Form_config{
		Message: "Fill", Title: "Form", Height: 12, Width: 50, Items: items,
		Bgcolor: "\033[1;48;2;1;2;3m", Boxcolor: "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor: "\033[1;48;2;10;11;12m", Helpbgcolor: "\033[1;48;2;13;14;15m",
		Helpcolor:           "\033[1;48;2;16;17;18m\033[1;38;2;19;20;21m",
		Scrollbarthumbcolor: "\033[1;48;2;22;23;24m\033[1;38;2;25;26;27m",
		Scrollbartrackcolor: "\033[1;48;2;28;29;30m\033[1;38;2;31;32;33m",
		Border:              "thick", OKLabel: "Yep", CancelLabel: "Nope",
		ExtraButton: true, ExtraLabel: "More", HelpButton: true, HelpLabel: "Docs",
		ItemHelp: true, Scrollbar: true, FormHeight: 2,
	}
	values, help, state, code := runState(cfg, "\r")
	if code != 0 || help != "" || state != nil || len(values) != 2 || values[0] != "Alice" || values[1] != "30" {
		t.Errorf("RunFormState ok = (%v, %q, %v, %d)", values, help, state, code)
	}
	// RunForm wrapper success.
	var wrapped []string
	var wrappedCode int
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		wrapped, wrappedCode = RunForm(Form_config{Message: "Fill", Height: 12, Width: 50, Items: items})
	})
	if wrappedCode != 0 || len(wrapped) != 2 || wrapped[0] != "Alice" {
		t.Errorf("RunForm = (%v, %d)", wrapped, wrappedCode)
	}
	// Form wrapper success path.
	var formValues []string
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		formValues = Form(Form_config{Message: "Fill", Height: 12, Width: 50, Items: items})
	})
	if len(formValues) != 2 || formValues[0] != "Alice" || formValues[1] != "30" {
		t.Errorf("Form = %v", formValues)
	}
	// Default no cancels.
	cfg.DefaultNo = true
	values, help, state, code = runState(cfg, "\r")
	if code != 1 || values != nil || help != "" || state != nil {
		t.Errorf("RunFormState defaultno = (%v, %q, %v, %d)", values, help, state, code)
	}
	cfg.DefaultNo = false
	// Default cancel button.
	cfg.DefaultButton = "cancel"
	values, _, _, code = runState(cfg, "\r")
	if code != 1 || values != nil {
		t.Errorf("RunFormState default cancel = (%v, %d)", values, code)
	}
	// Default extra button.
	cfg.DefaultButton = "extra"
	values, help, state, code = runState(cfg, "\r")
	if code != 3 || len(values) != 2 || help != "" || state != nil {
		t.Errorf("RunFormState default extra = (%v, %q, %v, %d)", values, help, state, code)
	}
	// Default help button with item help text.
	cfg.DefaultButton = "help"
	values, help, state, code = runState(cfg, "\r")
	if code != 2 || values != nil || help != "Hint Name" || len(state) != 2 {
		t.Errorf("RunFormState help item = (%v, %q, %v, %d)", values, help, state, code)
	}
	// Help tags takes precedence over item help.
	cfg.HelpTags = true
	values, help, state, code = runState(cfg, "\r")
	if code != 2 || help != "Name:" || len(state) != 2 || values != nil {
		t.Errorf("RunFormState help tags = (%v, %q, %v, %d)", values, help, state, code)
	}
	// Help without item help falls back to label.
	cfg.HelpTags = false
	cfg.ItemHelp = false
	values, help, state, code = runState(cfg, "\r")
	if code != 2 || help != "Name:" || len(state) != 2 || values != nil {
		t.Errorf("RunFormState help label = (%v, %q, %v, %d)", values, help, state, code)
	}
	// Visit items overrides default button focus and accepts on Enter.
	cfg.VisitItems = true
	values, help, state, code = runState(cfg, "\r")
	if code != 0 || help != "" || state != nil || len(values) != 2 {
		t.Errorf("RunFormState visit-items = (%v, %q, %v, %d)", values, help, state, code)
	}
	cfg.VisitItems = false
	cfg.DefaultButton = ""
	// Escape returns 255.
	values, help, state, code = runState(cfg, "\x1b")
	if code != 255 || values != nil || help != "" || state != nil {
		t.Errorf("RunFormState esc = (%v, %q, %v, %d)", values, help, state, code)
	}
	// NoCancel + default no does not focus cancel and accepts values.
	cfg.NoCancel = true
	cfg.DefaultNo = true
	values, _, _, code = runState(cfg, "\r")
	if code != 0 || len(values) != 2 {
		t.Errorf("RunFormState no-cancel defaultno = (%v, %d)", values, code)
	}
	// All read-only items produce an empty non-nil value slice.
	roCfg := Form_config{Message: "RO", Height: 12, Width: 50, Items: []Item{{Label: "Only", Value: "fixed"}}}
	values, help, state, code = runState(roCfg, "\r")
	if code != 0 || values == nil || len(values) != 0 || help != "" || state != nil {
		t.Errorf("RunFormState read-only = (%#v, %q, %v, %d)", values, help, state, code)
	}
}

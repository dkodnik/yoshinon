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
	no_cancel = false
	default_no = false
	timeout_secs = 0
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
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

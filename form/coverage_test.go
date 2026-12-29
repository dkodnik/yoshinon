// SPDX-License-Identifier: MIT
package form

import (
	"os"
	"testing"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
)

func TestCoverageRemaining(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)

	if got := formContentRows(model{items: []Item{{LabelY: 1, ItemY: 5, FieldLen: 1}}}); got != 5 {
		t.Errorf("formContentRows ItemY = %d, want 5", got)
	}
	if got := displayWidth(Item{}); got != 1 {
		t.Errorf("displayWidth empty = %d, want 1", got)
	}

	// Shift+Tab wraps to the previous focusable element.
	m := initialModel(sampleItems())
	updated, _ := m.Update(testutil.ShiftTabKey())
	if got := updated.(model); got.focus == 0 {
		t.Errorf("shift+tab did not move focus: %d", got.focus)
	}
	// Down from the last button wraps to the first editable field.
	m = initialModel(sampleItems())
	m.focusField(len(sampleItems()) + m.buttonCount() - 1)
	updated, _ = m.Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("down wrap focus = %d, want 0", got.focus)
	}

	// Narrow terminal clamps the inner column in mouse handling.
	width, height = 50, 12
	m = initialModel(sampleItems())
	testutil.CaptureStderr(t, 10, 4, func() {
		updated, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("narrow mouse focus = %d, want 0", got.focus)
		}
	})

	if p := testutil.WithoutTerminal(func() { (model{}).View() }); p == nil {
		t.Error("View did not panic without a terminal")
	}
	// Narrow width clamps innerWidth in View.
	width, height = 2, 12
	out := testutil.CaptureStderr(t, 24, 80, func() { m.View() })
	if out == "" {
		t.Fatal("narrow View produced no output")
	}

	if p := testutil.WithoutTerminal(func() {
		RunFormState(Form_config{Height: 12, Width: 50, Items: sampleItems()})
	}); p == nil {
		t.Error("RunFormState did not panic without a terminal")
	}

	// A closed input descriptor exits with the fallback cancel code.
	setGlobals()
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	var values []string
	var help string
	var state []string
	var code int
	testutil.CaptureStderr(t, 24, 80, func() {
		values, help, state, code = RunFormState(Form_config{
			Height: 12, Width: 50, Items: sampleItems(), Input: f,
		})
	})
	if code != 255 || values != nil || help != "" || state != nil {
		t.Errorf("RunFormState closed input = (%v, %q, %v, %d)", values, help, state, code)
	}
}

func TestDownWrapSkipsReadOnlyItems(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	items := []Item{
		{Label: "Read only", FieldLen: 0},
		{Label: "Name:", Value: "Alice", FieldLen: 8, InputLen: 8},
	}
	m := initialModel(items)
	m.focusField(len(items) + m.buttonCount() - 1)
	updated, _ := m.Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 1 {
		t.Errorf("down wrap focus = %d, want 1", got.focus)
	}
}

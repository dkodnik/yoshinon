// SPDX-License-Identifier: MIT
package fselect

import (
	"os"
	"testing"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
)

func TestCoverageRemaining(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	dir := makeTree(t)

	if p := testutil.WithoutTerminal(func() { (model{}).View() }); p == nil {
		t.Error("View did not panic without a terminal")
	}
	if p := testutil.WithoutTerminal(func() {
		RunFselect(Fselect_config{Path: dir + "/", Height: 12, Width: 50})
	}); p == nil {
		t.Error("RunFselect did not panic without a terminal")
	}

	// Narrow terminal clamps the inner column in mouse handling.
	m := initialModel(dir + "/")
	width, height = 50, 10
	testutil.CaptureStderr(t, 10, 4, func() {
		updated, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("narrow click focus = %d, want 0", got.focus)
		}
	})
	// Very small width clamps the inner width.
	width, height = 2, 10
	testutil.CaptureStderr(t, 10, 80, func() {
		updated, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("small-width click focus = %d, want 0", got.focus)
		}
	})
	// Tiny terminal height clamps rows to at least one in mouse handling.
	width, height = 50, 10
	testutil.CaptureStderr(t, 2, 80, func() {
		updated, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("small-height click focus = %d, want 0", got.focus)
		}
	})
	// Wheel up at the first entry clamps selection to zero.
	setGlobals()
	m = initialModel(dir + "/")
	updated, _ := m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if got := updated.(model); got.selected != 0 {
		t.Errorf("wheel up selected = %d, want 0", got.selected)
	}
	// A selector that exits without a chosen value or a cancel code (for
	// example when the input descriptor fails) falls back to exit code 255.
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	var got string
	var code int
	testutil.CaptureStderr(t, 24, 80, func() {
		got, code = RunFselect(Fselect_config{Path: dir + "/", Height: 12, Width: 50, Input: f})
	})
	if got != "" || code != 255 {
		t.Errorf("RunFselect closed input = (%q, %d), want (\"\", 255)", got, code)
	}
}

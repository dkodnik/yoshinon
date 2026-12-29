// SPDX-License-Identifier: MIT
package timebox

import (
	"os"
	"testing"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
)

func TestCoverageRemaining(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	m := model{hour: 12, minute: 34, second: 56}

	// Narrow terminal clamps the inner column in mouse handling.
	width, height = 50, 10
	testutil.CaptureStderr(t, 10, 4, func() {
		updated, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("narrow mouse focus = %d, want 0", got.focus)
		}
	})
	// Narrow width clamps innerWidth in mouse handling.
	width, height = 2, 10
	testutil.CaptureStderr(t, 10, 80, func() {
		updated, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("narrow-width mouse focus = %d, want 0", got.focus)
		}
	})

	if p := testutil.WithoutTerminal(func() { (model{}).View() }); p == nil {
		t.Error("View did not panic without a terminal")
	}
	// Narrow terminal column in View.
	setGlobals()
	out := testutil.CaptureStderr(t, 10, 4, func() { m.View() })
	if out == "" {
		t.Fatal("narrow View produced no output")
	}
	// Narrow width clamps innerWidth and the padding in View.
	width, height = 2, 10
	out = testutil.CaptureStderr(t, 24, 80, func() { m.View() })
	if out == "" {
		t.Fatal("small-width View produced no output")
	}

	if p := testutil.WithoutTerminal(func() {
		RunTimebox(Timebox_config{Height: 10, Width: 50, Hour: 1, Minute: 2, Second: 3})
	}); p == nil {
		t.Error("RunTimebox did not panic without a terminal")
	}

	// Color overrides in RunTimebox.
	var result string
	var code int
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		result, code = RunTimebox(Timebox_config{
			Height: 10, Width: 50, Hour: 1, Minute: 2, Second: 3,
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m",
		})
	})
	if code != 0 || result != "01:02:03" {
		t.Errorf("RunTimebox colored = (%q, %d)", result, code)
	}
	// A closed input descriptor exits with the fallback cancel code.
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	testutil.CaptureStderr(t, 24, 80, func() {
		result, code = RunTimebox(Timebox_config{Height: 10, Width: 50, Input: f})
	})
	if result != "" || code != 255 {
		t.Errorf("RunTimebox closed input = (%q, %d), want (\"\", 255)", result, code)
	}
}

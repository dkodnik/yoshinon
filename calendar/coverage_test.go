// SPDX-License-Identifier: MIT
package calendar

import (
	"os"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
)

func TestCoverageRemaining(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	date := time.Date(2026, time.June, 15, 0, 0, 0, 0, time.Local)
	m := model{date: date}

	// Narrow terminal clamps the inner column in mouse handling.
	width, height = 50, 12
	testutil.CaptureStderr(t, 10, 4, func() {
		updated, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("narrow mouse focus = %d, want 0", got.focus)
		}
	})
	// Narrow width clamps innerWidth and gridWidth in mouse handling.
	width, height = 2, 12
	testutil.CaptureStderr(t, 10, 80, func() {
		updated, _ := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("narrow-width mouse focus = %d, want 0", got.focus)
		}
	})

	if p := testutil.WithoutTerminal(func() { (model{}).View() }); p == nil {
		t.Error("View did not panic without a terminal")
	}
	// Narrow width in View clamps innerWidth and gridWidth.
	width, height = 2, 12
	out := testutil.CaptureStderr(t, 24, 80, func() { m.View() })
	if out == "" {
		t.Fatal("narrow View produced no output")
	}

	if p := testutil.WithoutTerminal(func() {
		RunCalendar(Calendar_config{Height: 12, Width: 50, Day: 1, Month: 1, Year: 2026})
	}); p == nil {
		t.Error("RunCalendar did not panic without a terminal")
	}

	// Color overrides in RunCalendar.
	var result string
	var code int
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		result, code = RunCalendar(Calendar_config{
			Height: 12, Width: 50, Day: 1, Month: 1, Year: 2026,
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m",
		})
	})
	if code != 0 || result != "01/01/2026" {
		t.Errorf("RunCalendar colored = (%q, %d)", result, code)
	}

	// A closed input descriptor exits with the fallback cancel code.
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	testutil.CaptureStderr(t, 24, 80, func() {
		result, code = RunCalendar(Calendar_config{Height: 12, Width: 50, Input: f})
	})
	if result != "" || code != 255 {
		t.Errorf("RunCalendar closed input = (%q, %d), want (\"\", 255)", result, code)
	}
}

func TestCalendarDefaultDayClampsToMonth(t *testing.T) {
	oldNow := nowFunc
	nowFunc = func() time.Time { return time.Date(2026, time.January, 31, 12, 0, 0, 0, time.Local) }
	t.Cleanup(func() { nowFunc = oldNow })

	var result string
	var code int
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		result, code = RunCalendar(Calendar_config{Height: 12, Width: 50, Month: 2, Day: 0})
	})
	if code != 0 || result != "28/02/2026" {
		t.Errorf("RunCalendar default day = (%q, %d), want (\"28/02/2026\", 0)", result, code)
	}
}

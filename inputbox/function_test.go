// SPDX-License-Identifier: MIT
package inputbox

import (
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestInputboxFunction(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 24, 80, "typed value\r", func() {
		got = Inputbox(Inputbox_config{Height: 8, Width: 40, Message: "Type", Title: "Input"})
	})
	if got != "typed value" {
		t.Errorf("Inputbox = %q, want typed value", got)
	}
	if !strings.Contains(out, "Input") {
		t.Errorf("Inputbox output does not contain the title:\n%s", out)
	}
}

func TestInputboxInitialValue(t *testing.T) {
	setGlobals()
	var got string
	testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Inputbox(Inputbox_config{Height: 8, Width: 40, Message: "Type", Title: "Input", Init: "initial"})
	})
	if got != "initial" {
		t.Errorf("Inputbox initial value = %q, want initial", got)
	}
}

func TestInputboxFunctionColors(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Inputbox(Inputbox_config{
			Height:      8,
			Width:       40,
			Message:     "Colored",
			Title:       "Colors",
			Bgcolor:     "\033[1;48;2;20;21;22m",
			Boxcolor:    "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m",
			Border:      "normal",
		})
	})
	if got != "" {
		t.Errorf("Inputbox = %q, want empty", got)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "26;27;28", "┌"} {
		if !strings.Contains(out, want) {
			t.Errorf("Inputbox with colors does not contain %q", want)
		}
	}
}

func TestInputboxViewButtons(t *testing.T) {
	setGlobals()
	for _, yesno := range []int{0, 1, 2, 3} {
		m := initialModel()
		m.yesno = yesno
		out := testutil.CaptureStderr(t, 24, 80, func() {
			m.View()
		})
		for _, want := range []string{"<OK>", "<Cancel>"} {
			if !strings.Contains(out, want) {
				t.Errorf("yesno %d: View output does not contain %q", yesno, want)
			}
		}
	}
}

func TestInputboxFunctionAutoFitsSmallTerminal(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 10, 20, "abc\r", func() {
		got = Inputbox(Inputbox_config{Height: 20, Width: 80, Message: "Type", Title: "Input"})
	})
	if got != "abc" {
		t.Errorf("Inputbox = %q, want abc", got)
	}
	if height != 6 || width != 16 {
		t.Errorf("fitted size = %dx%d, want 6x16", height, width)
	}
	if !strings.Contains(out, "Input") {
		t.Errorf("Inputbox output does not contain the title")
	}
}

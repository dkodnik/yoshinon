// SPDX-License-Identifier: MIT
package msgbox

import (
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestMsgboxFunction(t *testing.T) {
	setGlobals()
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		Msgbox(Msgbox_config{
			Height:  8,
			Width:   40,
			Message: "Function message",
			Title:   "Function title",
		})
	})
	for _, want := range []string{"Function message", "Function title", "<OK>", "\033[?25h"} {
		if !strings.Contains(out, want) {
			t.Errorf("Msgbox output does not contain %q", want)
		}
	}
}

func TestInfoboxFunction(t *testing.T) {
	setGlobals()
	out := testutil.RunWithPTY(t, 24, 80, "", func() {
		Infobox(Msgbox_config{Height: 8, Width: 40, Message: "Info function", Title: "Info"})
	})
	for _, want := range []string{"Info function", "Info", "\033[?25h"} {
		if !strings.Contains(out, want) {
			t.Errorf("Infobox output does not contain %q", want)
		}
	}
}

func TestMsgboxFunctionColors(t *testing.T) {
	setGlobals()
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		Msgbox(Msgbox_config{
			Height:      8,
			Width:       40,
			Message:     "Colored",
			Title:       "Colors",
			Bgcolor:     "\033[1;48;2;20;21;22m",
			Boxcolor:    "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m",
			Border:      "double",
		})
	})
	for _, want := range []string{"20;21;22", "23;24;25", "26;27;28", "╔"} {
		if !strings.Contains(out, want) {
			t.Errorf("Msgbox with colors does not contain %q", want)
		}
	}
}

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

func TestMsgboxFunctionAutoFitsSmallTerminal(t *testing.T) {
	setGlobals()
	out := testutil.RunWithPTY(t, 10, 20, "\r", func() {
		Msgbox(Msgbox_config{Height: 20, Width: 80, Message: "Tiny", Title: "Fit"})
	})
	if height != 6 || width != 16 {
		t.Errorf("fitted size = %dx%d, want 6x16", height, width)
	}
	for _, want := range []string{"Tiny", "Fit", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Msgbox output does not contain %q", want)
		}
	}
}

func TestInfoboxFunctionAutoFitsSmallTerminal(t *testing.T) {
	setGlobals()
	out := testutil.RunWithPTY(t, 10, 20, "", func() {
		Infobox(Msgbox_config{Height: 20, Width: 80, Message: "InfoTiny", Title: "Fit"})
	})
	if height != 6 || width != 16 {
		t.Errorf("fitted size = %dx%d, want 6x16", height, width)
	}
	if !strings.Contains(out, "InfoTiny") {
		t.Errorf("Infobox output does not contain the message")
	}
}

func TestMsgboxFunctionExtraButton(t *testing.T) {
	setGlobals()
	var got int
	out := testutil.RunWithPTY(t, 24, 80, "\t\r", func() {
		got = RunMsgbox(Msgbox_config{
			Height: 8, Width: 40, Message: "Extra?", Title: "Msgbox",
			ExtraButton: true, ExtraLabel: "More",
		})
	})
	if got != 3 {
		t.Errorf("RunMsgbox = %d, want 3", got)
	}
	for _, want := range []string{"<OK>", "<More>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Msgbox output does not contain %q", want)
		}
	}
}

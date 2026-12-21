// SPDX-License-Identifier: MIT
package yesno

import (
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestYesnoFunction(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"ok", "\r", 0},
		{"cancel", "\x1b", 255},
		{"tab then ok", "\t\r", 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setGlobals()
			var got int
			out := testutil.RunWithPTY(t, 24, 80, test.input, func() {
				got = Yesno(Yesno_config{Height: 8, Width: 40, Message: "Function?", Title: "Yesno"})
			})
			if got != test.want {
				t.Errorf("Yesno = %d, want %d", got, test.want)
			}
			if !strings.Contains(out, "Function?") {
				t.Errorf("Yesno output does not contain the message:\n%s", out)
			}
		})
	}
}

func TestYesnoFunctionColors(t *testing.T) {
	setGlobals()
	var got int
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Yesno(Yesno_config{
			Height:      8,
			Width:       40,
			Message:     "Colored?",
			Title:       "Colors",
			Bgcolor:     "\033[1;48;2;20;21;22m",
			Boxcolor:    "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m",
			Border:      "thick",
		})
	})
	if got != 0 {
		t.Errorf("Yesno = %d, want 0", got)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "26;27;28", "┏"} {
		if !strings.Contains(out, want) {
			t.Errorf("Yesno with colors does not contain %q", want)
		}
	}
}

func TestYesnoFunctionAutoFitsSmallTerminal(t *testing.T) {
	setGlobals()
	var got int
	out := testutil.RunWithPTY(t, 10, 20, "\r", func() {
		got = Yesno(Yesno_config{Height: 20, Width: 80, Message: "Small?", Title: "Fit"})
	})
	if got != 0 {
		t.Errorf("Yesno = %d, want 0", got)
	}
	if height != 6 || width != 16 {
		t.Errorf("fitted size = %dx%d, want 6x16", height, width)
	}
	for _, want := range []string{"Small?", "Fit", "<Yes>", "<No>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Yesno output does not contain %q", want)
		}
	}
}

func TestYesnoFunctionExtraButton(t *testing.T) {
	setGlobals()
	var got int
	out := testutil.RunWithPTY(t, 24, 80, "\t\r", func() {
		got = Yesno(Yesno_config{
			Height: 8, Width: 40, Message: "Extra?", Title: "Yesno",
			ExtraButton: true, ExtraLabel: "More",
		})
	})
	if got != 3 {
		t.Errorf("Yesno = %d, want 3", got)
	}
	for _, want := range []string{"<Yes>", "<More>", "<No>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Yesno output does not contain %q", want)
		}
	}
}

func TestYesnoFunctionExtraButtonDefaultNo(t *testing.T) {
	setGlobals()
	var got int
	testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Yesno(Yesno_config{
			Height: 8, Width: 40, Message: "Extra?", Title: "Yesno",
			ExtraButton: true, DefaultNo: true,
		})
	})
	if got != 1 {
		t.Errorf("Yesno defaultno = %d, want 1", got)
	}
}

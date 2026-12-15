// SPDX-License-Identifier: MIT
package menu

import (
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestMenuFunction(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Menu(Menu_config{Height: 10, Width: 40, Listheight: 3, Message: "Choose", Title: "Menu", Items: items, Tags: tags})
	})
	if got != "a" {
		t.Errorf("Menu = %q, want a", got)
	}
	for _, want := range []string{"Choose", "Alpha", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Menu output does not contain %q", want)
		}
	}
}

func TestMenuFunctionNavigation(t *testing.T) {
	setGlobals()
	var got string
	testutil.RunWithPTY(t, 24, 80, "j\r", func() {
		got = Menu(Menu_config{Height: 10, Width: 40, Listheight: 3, Message: "Choose", Title: "Menu", Items: items, Tags: tags})
	})
	if got != "b" {
		t.Errorf("Menu after down = %q, want b", got)
	}
}

func TestMenuFunctionColors(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Menu(Menu_config{
			Height: 10, Width: 40, Listheight: 3,
			Message: "Colored", Title: "Colors",
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m", Border: "double",
			Items: items, Tags: tags,
		})
	})
	if got != "a" {
		t.Errorf("Menu = %q, want a", got)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "26;27;28", "╔"} {
		if !strings.Contains(out, want) {
			t.Errorf("Menu with colors does not contain %q", want)
		}
	}
}

func TestMenuFunctionAutoFitsSmallTerminal(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 10, 20, "\r", func() {
		got = Menu(Menu_config{
			Height: 20, Width: 80, Listheight: 10,
			Message: "Pick", Title: "Menu",
			Items: []string{"AlphaLongName", "Bravo", "Charlie"},
			Tags:  []string{"a", "b", "c"},
		})
	})
	if got != "a" {
		t.Errorf("Menu = %q, want a", got)
	}
	if height != 6 || width != 16 {
		t.Errorf("fitted size = %dx%d, want 6x16", height, width)
	}
	if listheight != 2 {
		t.Errorf("listheight = %d, want 2", listheight)
	}
	if listwidth > width-2 {
		t.Errorf("listwidth = %d, want at most %d", listwidth, width-2)
	}
	if strings.Contains(out, "AlphaLongName") {
		t.Errorf("long item was not clipped")
	}
	for _, want := range []string{"Pick", "a AlphaLon", "Bravo", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Menu output does not contain %q", want)
		}
	}
}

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

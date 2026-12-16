// SPDX-License-Identifier: MIT
package checklist

import (
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestChecklistFunction(t *testing.T) {
	setGlobals()
	var got []string
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Checklist(Checklist_config{Height: 10, Width: 40, Listheight: 3, Message: "Choose", Title: "Checklist", Items: items, Tags: tags, Status: status})
	})
	if strings.Join(got, ",") != "a" {
		t.Errorf("Checklist = %v, want [a]", got)
	}
	for _, want := range []string{"Choose", "Alpha", "[x]", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Checklist output does not contain %q", want)
		}
	}
}

func TestChecklistFunctionSpace(t *testing.T) {
	setGlobals()
	var got []string
	testutil.RunWithPTY(t, 24, 80, "j \r", func() {
		got = Checklist(Checklist_config{Height: 10, Width: 40, Listheight: 3, Message: "Choose", Title: "Checklist", Items: items, Tags: tags, Status: []int{1, 0, 0}})
	})
	if strings.Join(got, ",") != "a,b" {
		t.Errorf("Checklist after selecting b = %v, want [a b]", got)
	}
}

func TestChecklistFunctionColors(t *testing.T) {
	setGlobals()
	var got []string
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Checklist(Checklist_config{
			Height: 10, Width: 40, Listheight: 3,
			Message: "Colored", Title: "Colors",
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m", Border: "double",
			Items: items, Tags: tags, Status: status,
		})
	})
	if strings.Join(got, ",") != "a" {
		t.Errorf("Checklist = %v, want [a]", got)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "26;27;28", "╔"} {
		if !strings.Contains(out, want) {
			t.Errorf("Checklist with colors does not contain %q", want)
		}
	}
}

func TestChecklistFunctionAutoFitsSmallTerminal(t *testing.T) {
	setGlobals()
	var got []string
	out := testutil.RunWithPTY(t, 10, 20, "\r", func() {
		got = Checklist(Checklist_config{
			Height: 20, Width: 80, Listheight: 10,
			Message: "Pick", Title: "Checklist",
			Items:  []string{"AlphaLongNameLong", "Bravo", "Charlie"},
			Tags:   []string{"a", "b", "c"},
			Status: []int{1, 0, 0},
		})
	})
	if strings.Join(got, ",") != "a" {
		t.Errorf("Checklist = %v, want [a]", got)
	}
	if height != 6 || width != 16 {
		t.Errorf("fitted size = %dx%d, want 6x16", height, width)
	}
	if listheight != 2 {
		t.Errorf("listheight = %d, want 2", listheight)
	}
	if listwidth > width-5 {
		t.Errorf("listwidth = %d, want at most %d", listwidth, width-5)
	}
	if strings.Contains(out, "AlphaLongNameLong") {
		t.Errorf("long item was not clipped")
	}
	for _, want := range []string{"Pick", "[x]", "AlphaLon", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Checklist output does not contain %q", want)
		}
	}
}

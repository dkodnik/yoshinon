// SPDX-License-Identifier: MIT
package checklist

import (
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestChecklistFunction(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Checklist(Checklist_config{Height: 10, Width: 40, Listheight: 3, Message: "Choose", Title: "Checklist", Items: items, Tags: tags, Status: status})
	})
	if got != "\"a\" " {
		t.Errorf("Checklist = %q, want quoted tag a", got)
	}
	for _, want := range []string{"Choose", "Alpha", "[x]", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Checklist output does not contain %q", want)
		}
	}
}

func TestChecklistFunctionSpace(t *testing.T) {
	setGlobals()
	var got string
	testutil.RunWithPTY(t, 24, 80, "j \r", func() {
		got = Checklist(Checklist_config{Height: 10, Width: 40, Listheight: 3, Message: "Choose", Title: "Checklist", Items: items, Tags: tags, Status: []int{1, 0, 0}})
	})
	if got != "\"a\" \"b\" " {
		t.Errorf("Checklist after selecting b = %q, want quoted tags a and b", got)
	}
}

func TestChecklistFunctionColors(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Checklist(Checklist_config{
			Height: 10, Width: 40, Listheight: 3,
			Message: "Colored", Title: "Colors",
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m", Border: "double",
			Items: items, Tags: tags, Status: status,
		})
	})
	if got != "\"a\" " {
		t.Errorf("Checklist = %q, want quoted tag a", got)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "26;27;28", "╔"} {
		if !strings.Contains(out, want) {
			t.Errorf("Checklist with colors does not contain %q", want)
		}
	}
}

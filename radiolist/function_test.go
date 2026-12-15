// SPDX-License-Identifier: MIT
package radiolist

import (
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestRadiolistFunction(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Radiolist(Radiolist_config{Height: 10, Width: 40, Listheight: 3, Message: "Choose", Title: "Radiolist", Items: items, Tags: tags, Status: status})
	})
	if got != "\"a\"" {
		t.Errorf("Radiolist = %q, want quoted tag a", got)
	}
	for _, want := range []string{"Choose", "Alpha", "(*)", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Radiolist output does not contain %q", want)
		}
	}
}

func TestRadiolistFunctionSelect(t *testing.T) {
	setGlobals()
	var got string
	testutil.RunWithPTY(t, 24, 80, "j \r", func() {
		got = Radiolist(Radiolist_config{Height: 10, Width: 40, Listheight: 3, Message: "Choose", Title: "Radiolist", Items: items, Tags: tags, Status: []int{1, 0, 0}})
	})
	if got != "\"b\"" {
		t.Errorf("Radiolist after selecting b = %q, want quoted tag b", got)
	}
}

func TestRadiolistFunctionColors(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Radiolist(Radiolist_config{
			Height: 10, Width: 40, Listheight: 3,
			Message: "Colored", Title: "Colors",
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m", Border: "double",
			Items: items, Tags: tags, Status: status,
		})
	})
	if got != "\"a\"" {
		t.Errorf("Radiolist = %q, want quoted tag a", got)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "26;27;28", "╔"} {
		if !strings.Contains(out, want) {
			t.Errorf("Radiolist with colors does not contain %q", want)
		}
	}
}

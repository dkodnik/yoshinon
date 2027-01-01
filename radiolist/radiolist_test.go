// SPDX-License-Identifier: MIT
package radiolist

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"yoshinon/internal/listdlg"
	"yoshinon/internal/testutil"
)

func TestModelConfigAndView(t *testing.T) {
	cfg := Radiolist_config{
		Tags: []string{"a", "b", "c"}, Items: []string{"Alpha", "Bravo", "Charlie"},
		Status: []int{0, 1, 0}, Width: 40, Height: 10, Listheight: 3,
		Message: "Pick", Title: "Radiolist",
		Bgcolor: "\033[1;48;2;1;2;3m", Boxcolor: "\033[1;48;2;4;5;6m",
		Cursorcolor: "\033[1;48;2;10;11;12m", Border: "double",
		OKLabel: "Save", CancelLabel: "Back", ExtraButton: true, ExtraLabel: "More",
		ItemHelp: true, HelpTexts: []string{"hint a", "hint b", "hint c"}, NoMouse: true,
	}
	m := model(cfg)
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if cmd != nil {
		t.Fatalf("WindowSizeMsg cmd = %v", cmd)
	}
	m = updated.(listdlg.Model)
	v := m.View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeNone || !v.KeyboardEnhancements.ReportEventTypes {
		t.Errorf("view metadata = alt:%v mouse:%v", v.AltScreen, v.MouseMode)
	}
	for _, want := range []string{"Pick", "Radiolist", "(*)", "( )", "Alpha", "Bravo", "<Save>", "<More>", "<Back>", "hint a"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("content missing %q:\n%s", want, v.Content)
		}
	}
	if got := strings.Join(m.Selected(), ","); got != "b" {
		t.Errorf("initial selected = %q, want b", got)
	}
}

func TestRunRadiolistStateAndWrapper(t *testing.T) {
	base := Radiolist_config{
		Tags: []string{"a", "b", "c"}, Items: []string{"Alpha", "Bravo", "Charlie"},
		Status: []int{1, 0, 0}, Width: 40, Height: 10, Listheight: 2,
		Message: "Pick", Title: "Run",
	}
	run := func(t *testing.T, cfg Radiolist_config, input string) (string, []string, int, string) {
		t.Helper()
		var value string
		var state []string
		var code int
		out := testutil.RunWithPTYMarker(t, 24, 80, "Pick", input, func() {
			value, state, code = RunRadiolistState(cfg)
		})
		return value, state, code, out
	}
	value, state, code, out := run(t, base, "j \r")
	if code != 0 || value != "b" || state != nil {
		t.Errorf("select run = value %q state %v code %d\n%s", value, state, code, out)
	}
	values := run
	cancel := base
	cancel.DefaultButton = "cancel"
	if value, state, code, _ := values(t, cancel, "\r"); code != 1 || value != "" || state != nil {
		t.Errorf("default cancel = %q %v %d", value, state, code)
	}
	if value, state, code, _ := run(t, base, "\x1b"); code != 255 || value != "" || state != nil {
		t.Errorf("escape = %q %v %d", value, state, code)
	}
	help := base
	help.HelpButton = true
	help.HelpLabel = "Info"
	help.ItemHelp = true
	help.HelpTexts = []string{"hint a", "hint b", "hint c"}
	if value, state, code, _ := run(t, help, "\t\t\t\r"); code != 2 || value != "hint a" || strings.Join(state, ",") != "a" {
		t.Errorf("help = %q %v %d", value, state, code)
	}
	extra := base
	extra.ExtraButton = true
	extra.ExtraLabel = "More"
	extra.DefaultButton = "extra"
	if value, state, code, _ := run(t, extra, "\r"); code != 3 || value != "a" || state != nil {
		t.Errorf("extra = %q %v %d", value, state, code)
	}
	long := Radiolist_config{
		Tags: []string{"a", "b", "c", "d", "e"}, Items: []string{"A", "B", "C", "D", "E"},
		Status: []int{0, 0, 0, 0, 0}, Width: 40, Height: 10, Listheight: 2,
		Message: "Pick", DefaultItem: "e",
	}
	if value, state, code, _ := run(t, long, " \r"); code != 0 || value != "e" || state != nil {
		t.Errorf("default item = %q %v %d", value, state, code)
	}
	unknown := long
	unknown.DefaultItem = "zzz"
	if value, state, code, _ := run(t, unknown, "\r"); code != 0 || value != "" || state != nil {
		t.Errorf("unknown default item = %q %v %d", value, state, code)
	}

	var got string
	out = testutil.RunWithPTYMarker(t, 24, 80, "Pick", "\r", func() {
		got = Radiolist(Radiolist_config{
			Height: 10, Width: 40, Listheight: 3, Message: "Pick", Title: "Radiolist",
			Items: []string{"Alpha", "Bravo", "Charlie"}, Tags: []string{"a", "b", "c"},
			Status: []int{0, 1, 0},
		})
	})
	if got != "b" {
		t.Errorf("Radiolist = %q, want b", got)
	}
	for _, want := range []string{"Pick", "Alpha", "(*)", "( )", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Radiolist output missing %q", want)
		}
	}
}

func TestRadiolistColorsAndSmallTerminal(t *testing.T) {
	var got string
	out := testutil.RunWithPTYMarker(t, 24, 80, "Colored", "\r", func() {
		got = Radiolist(Radiolist_config{
			Height: 10, Width: 40, Listheight: 3,
			Message: "Colored", Title: "Colors",
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m", Border: "double",
			Items: []string{"Alpha", "Bravo", "Charlie"}, Tags: []string{"a", "b", "c"},
			Status: []int{1, 0, 0},
		})
	})
	if got != "a" {
		t.Errorf("Radiolist = %q, want a", got)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "26;27;28", "╔"} {
		if !strings.Contains(out, want) {
			t.Errorf("Radiolist with colors does not contain %q", want)
		}
	}

	out = testutil.RunWithPTYMarker(t, 10, 20, "Pick", "\r", func() {
		got = Radiolist(Radiolist_config{
			Height: 20, Width: 80, Listheight: 10,
			Message: "Pick", Title: "Radiolist",
			Items:  []string{"AlphaLongNameLong", "Bravo", "Charlie"},
			Tags:   []string{"a", "b", "c"},
			Status: []int{1, 0, 0},
		})
	})
	if got != "a" {
		t.Errorf("Radiolist small = %q, want a", got)
	}
	if strings.Contains(out, "AlphaLongNameLong") {
		t.Errorf("long item was not clipped:\n%s", out)
	}
	for _, want := range []string{"Pick", "(*)", "( )", "Bravo", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Radiolist small output missing %q", want)
		}
	}
}

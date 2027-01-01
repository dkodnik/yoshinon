// SPDX-License-Identifier: MIT
package menu

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"yoshinon/internal/listdlg"
	"yoshinon/internal/testutil"
)

func TestModelConfigAndView(t *testing.T) {
	cfg := Menu_config{
		Tags: []string{"a", "b", "c"}, Items: []string{"Alpha", "Bravo", "Charlie"},
		Width: 40, Height: 10, Listheight: 2, Message: "Choose", Title: "Menu",
		Bgcolor: "\033[1;48;2;1;2;3m", Boxcolor: "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor: "\033[1;48;2;10;11;12m", Border: "double",
		OKLabel: "Save", CancelLabel: "Back", ExtraButton: true, ExtraLabel: "More",
		NoMouse: true, ItemHelp: true, HelpTexts: []string{"hint a", "hint b", "hint c"},
		Scrollbar: true,
	}
	m := model(cfg)
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if cmd != nil {
		t.Fatalf("WindowSizeMsg cmd = %v", cmd)
	}
	m = updated.(listdlg.Model)
	v := m.View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeNone || !v.KeyboardEnhancements.ReportEventTypes {
		t.Errorf("view metadata = alt:%v mouse:%v keyboard:%+v", v.AltScreen, v.MouseMode, v.KeyboardEnhancements)
	}
	for _, want := range []string{"Choose", "Menu", "Alpha", "Bravo", "<Save>", "<More>", "<Back>", "hint a"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("content missing %q:\n%s", want, v.Content)
		}
	}
	for _, want := range []string{"1;2;3", "4;5;6", "10;11;12", "╔"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("content missing color %q", want)
		}
	}
	if !strings.Contains(v.Content, "█") || !strings.Contains(v.Content, "░") {
		t.Errorf("scrollbar missing from content:\n%s", v.Content)
	}
}

func TestMenuFunctionAndStates(t *testing.T) {
	base := Menu_config{
		Tags: []string{"a", "b", "c"}, Items: []string{"Alpha", "Bravo", "Charlie"},
		Width: 40, Height: 10, Listheight: 3, Message: "Choose", Title: "Menu",
	}
	run := func(t *testing.T, cfg Menu_config, input string) (string, int, string) {
		t.Helper()
		var value string
		var code int
		out := testutil.RunWithPTYMarker(t, 24, 80, "Choose", input, func() {
			value, code = RunMenu(cfg)
		})
		return value, code, out
	}
	if value, code, out := run(t, base, "j\r"); code != 0 || value != "b" {
		t.Errorf("RunMenu down = %q %d, want b 0\n%s", value, code, out)
	}
	cancel := base
	cancel.DefaultButton = "cancel"
	if value, code, _ := run(t, cancel, "\r"); code != 1 || value != "" {
		t.Errorf("RunMenu cancel = %q %d, want empty 1", value, code)
	}
	if value, code, _ := run(t, base, "\x1b"); code != 255 || value != "" {
		t.Errorf("RunMenu esc = %q %d, want empty 255", value, code)
	}
	extra := base
	extra.ExtraButton = true
	extra.ExtraLabel = "More"
	extra.DefaultButton = "extra"
	if value, code, _ := run(t, extra, "\r"); code != 3 || value != "a" {
		t.Errorf("RunMenu extra = %q %d, want a 3", value, code)
	}
	help := base
	help.HelpButton = true
	help.HelpLabel = "Info"
	help.ItemHelp = true
	help.HelpTexts = []string{"hint a", "hint b", "hint c"}
	if value, code, _ := run(t, help, "\t\t\t\r"); code != 2 || value != "hint a" {
		t.Errorf("RunMenu help = %q %d, want hint a 2", value, code)
	}
	helpTags := help
	helpTags.HelpTags = true
	if value, code, _ := run(t, helpTags, "\t\t\t\r"); code != 2 || value != "a" {
		t.Errorf("RunMenu help-tags = %q %d, want a 2", value, code)
	}
	long := base
	long.DefaultItem = "c"
	if value, code, _ := run(t, long, "\r"); code != 0 || value != "c" {
		t.Errorf("RunMenu default item = %q %d, want c 0", value, code)
	}
	visit := cancel
	visit.VisitItems = true
	if value, code, _ := run(t, visit, "\r"); code != 0 || value != "a" {
		t.Errorf("RunMenu visit-items = %q %d, want a 0", value, code)
	}
}

func TestMenuFunctionColorsAndSmallTerminal(t *testing.T) {
	var got string
	out := testutil.RunWithPTYMarker(t, 24, 80, "Colored", "\r", func() {
		got = Menu(Menu_config{
			Height: 10, Width: 40, Listheight: 3,
			Message: "Colored", Title: "Colors",
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m", Border: "double",
			Items: []string{"Alpha", "Bravo", "Charlie"}, Tags: []string{"a", "b", "c"},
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

	out = testutil.RunWithPTYMarker(t, 10, 20, "Pick", "\r", func() {
		got = Menu(Menu_config{
			Height: 20, Width: 80, Listheight: 10,
			Message: "Pick", Title: "Menu",
			Items: []string{"AlphaLongName", "Bravo", "Charlie"},
			Tags:  []string{"a", "b", "c"},
		})
	})
	if got != "a" {
		t.Errorf("Menu small = %q, want a", got)
	}
	if strings.Contains(out, "AlphaLongName") {
		t.Errorf("long item was not clipped:\n%s", out)
	}
	for _, want := range []string{"Pick", "Bravo", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Menu small output does not contain %q", want)
		}
	}
}

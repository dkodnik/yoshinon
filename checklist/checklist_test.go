// SPDX-License-Identifier: MIT
package checklist

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"yoshinon/internal/listdlg"
	"yoshinon/internal/testutil"
)

func TestModelConfigAndView(t *testing.T) {
	cfg := Checklist_config{
		Tags: []string{"a", "b", "c"}, Items: []string{"Alpha", "Bravo", "Charlie"},
		Status: []int{1, 0, 1}, Width: 40, Height: 10, Listheight: 3,
		Message: "Pick", Title: "Checklist",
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
	for _, want := range []string{"Pick", "Checklist", "[x]", "[ ]", "Alpha", "Bravo", "<Save>", "<More>", "<Back>", "hint a"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("content missing %q:\n%s", want, v.Content)
		}
	}
	if got := strings.Join(m.Selected(), ","); got != "a,c" {
		t.Errorf("initial selected = %q, want a,c", got)
	}
}

func TestRunChecklistStateAndWrapper(t *testing.T) {
	base := Checklist_config{
		Tags: []string{"a", "b", "c"}, Items: []string{"Alpha", "Bravo", "Charlie"},
		Status: []int{1, 0, 1}, Width: 40, Height: 10, Listheight: 2,
		Message: "Pick", Title: "Run",
	}
	run := func(t *testing.T, cfg Checklist_config, input string) ([]string, []string, int, string) {
		t.Helper()
		var values, state []string
		var code int
		out := testutil.RunWithPTYMarker(t, 24, 80, "Pick", input, func() {
			values, state, code = RunChecklistState(cfg)
		})
		return values, state, code, out
	}
	values, state, code, out := run(t, base, "\r")
	if code != 0 || strings.Join(values, ",") != "a,c" || state != nil {
		t.Errorf("OK run = values %v state %v code %d\n%s", values, state, code, out)
	}
	values, _, code, _ = run(t, base, "j \r")
	if code != 0 || strings.Join(values, ",") != "a,b,c" {
		t.Errorf("space toggle run = %v %d", values, code)
	}
	cancel := base
	cancel.DefaultButton = "cancel"
	if values, state, code, _ := run(t, cancel, "\r"); code != 1 || values != nil || state != nil {
		t.Errorf("default cancel run = %v %v %d", values, state, code)
	}
	if values, state, code, _ := run(t, base, "\x1b"); code != 255 || values != nil || state != nil {
		t.Errorf("escape run = %v %v %d", values, state, code)
	}
	help := base
	help.HelpButton = true
	help.HelpLabel = "Info"
	help.ItemHelp = true
	help.HelpTexts = []string{"hint a", "hint b", "hint c"}
	values, state, code, _ = run(t, help, "\t\t\t\r")
	if code != 2 || len(values) != 1 || values[0] != "hint a" {
		t.Errorf("help run = values %v code %d", values, code)
	}
	if strings.Join(state, ",") != "a,c" {
		t.Errorf("help run state = %v", state)
	}
	extra := base
	extra.ExtraButton = true
	extra.ExtraLabel = "More"
	extra.DefaultButton = "extra"
	if values, state, code, _ := run(t, extra, "\r"); code != 3 || len(values) != 2 || state != nil {
		t.Errorf("extra run = %v %v %d", values, state, code)
	}
	long := Checklist_config{
		Tags: []string{"a", "b", "c", "d", "e"}, Items: []string{"A", "B", "C", "D", "E"},
		Status: []int{0, 0, 0, 0, 0}, Width: 40, Height: 10, Listheight: 2,
		Message: "Pick", DefaultItem: "e",
	}
	values, _, code, _ = run(t, long, " \r")
	if code != 0 || len(values) != 1 || values[0] != "e" {
		t.Errorf("default item run = %v code %d", values, code)
	}
	unknown := long
	unknown.DefaultItem = "zzz"
	if values, _, code, _ := run(t, unknown, "\r"); code != 0 || len(values) != 0 {
		t.Errorf("unknown default item run = %v code %d", values, code)
	}

	var got []string
	out = testutil.RunWithPTYMarker(t, 24, 80, "Pick", "\r", func() {
		got = Checklist(Checklist_config{
			Height: 10, Width: 40, Listheight: 3, Message: "Pick", Title: "Checklist",
			Items: []string{"Alpha", "Bravo", "Charlie"}, Tags: []string{"a", "b", "c"},
			Status: []int{1, 0, 0},
		})
	})
	if strings.Join(got, ",") != "a" {
		t.Errorf("Checklist = %v, want [a]", got)
	}
	for _, want := range []string{"Pick", "Alpha", "[x]", "[ ]", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Checklist output missing %q", want)
		}
	}
}

func TestChecklistColorsAndSmallTerminal(t *testing.T) {
	var got []string
	out := testutil.RunWithPTYMarker(t, 24, 80, "Colored", "\r", func() {
		got = Checklist(Checklist_config{
			Height: 10, Width: 40, Listheight: 3,
			Message: "Colored", Title: "Colors",
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m", Border: "double",
			Items: []string{"Alpha", "Bravo", "Charlie"}, Tags: []string{"a", "b", "c"},
			Status: []int{1, 0, 0},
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

	out = testutil.RunWithPTYMarker(t, 10, 20, "Pick", "\r", func() {
		got = Checklist(Checklist_config{
			Height: 20, Width: 80, Listheight: 10,
			Message: "Pick", Title: "Checklist",
			Items:  []string{"AlphaLongNameLong", "Bravo", "Charlie"},
			Tags:   []string{"a", "b", "c"},
			Status: []int{1, 0, 0},
		})
	})
	if strings.Join(got, ",") != "a" {
		t.Errorf("Checklist small = %v, want [a]", got)
	}
	if strings.Contains(out, "AlphaLongNameLong") {
		t.Errorf("long item was not clipped:\n%s", out)
	}
	for _, want := range []string{"Pick", "[x]", "[ ]", "Bravo", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Checklist small output missing %q", want)
		}
	}
}

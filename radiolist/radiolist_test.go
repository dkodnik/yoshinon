// SPDX-License-Identifier: MIT
package radiolist

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"yoshinon/internal/testutil"
	"yoshinon/ui"
)

func setGlobals() {
	height = 12
	width = 40
	listheight = 2
	listwidth = 0
	tags = []string{"a", "b", "c"}
	items = []string{"Alpha", "Bravo", "Charlie"}
	status = []int{1, 0, 0}
	message = "Pick one"
	title = "Radiolist"
	border = "rounded"
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestInit(t *testing.T) {
	setGlobals()
	listheight = 9
	listwidth = 0
	out := testutil.CaptureStderr(t, 24, 80, func() {
		if cmd := (model{}).Init(); cmd != nil {
			t.Errorf("Init returned a command: %v", cmd)
		}
	})
	if listheight != len(items) {
		t.Errorf("listheight = %d, want %d", listheight, len(items))
	}
	wantWidth := ui.Width(items[2]) + ui.Width(tags[2]) + 2
	if listwidth < wantWidth {
		t.Errorf("listwidth = %d, want at least %d", listwidth, wantWidth)
	}
	if !strings.Contains(out, "╭") {
		t.Errorf("Init did not draw a border")
	}
}

func TestUpdateNavigation(t *testing.T) {
	setGlobals()
	tests := []struct {
		name     string
		start    model
		key      tea.KeyMsg
		cursor   int
		position int
		yesno    int
	}{
		{"down", model{cursor: 0, position: 0, yesno: 1}, tea.KeyMsg{Type: tea.KeyDown}, 1, 1, 1},
		{"down at end", model{cursor: 2, position: 1, yesno: 1}, tea.KeyMsg{Type: tea.KeyDown}, 2, 1, 1},
		{"j", model{cursor: 0, position: 0, yesno: 1}, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")}, 1, 1, 1},
		{"up", model{cursor: 2, position: 1, yesno: 1}, tea.KeyMsg{Type: tea.KeyUp}, 1, 0, 1},
		{"up at start", model{cursor: 0, position: 0, yesno: 1}, tea.KeyMsg{Type: tea.KeyUp}, 0, 0, 1},
		{"k", model{cursor: 1, position: 1, yesno: 1}, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")}, 0, 0, 1},
		{"tab", model{yesno: 1}, tea.KeyMsg{Type: tea.KeyTab}, 0, 0, 2},
		{"tab to 3", model{yesno: 2}, tea.KeyMsg{Type: tea.KeyTab}, 0, 0, 3},
		{"tab wraps", model{yesno: 3}, tea.KeyMsg{Type: tea.KeyTab}, 0, 0, 1},
		{"down chooses cancel", model{yesno: 2}, tea.KeyMsg{Type: tea.KeyDown}, 0, 0, 3},
		{"down wraps buttons", model{yesno: 3}, tea.KeyMsg{Type: tea.KeyDown}, 0, 0, 1},
		{"up from zero", model{yesno: 0}, tea.KeyMsg{Type: tea.KeyUp}, 0, 0, 1},
		{"up chooses ok", model{yesno: 2}, tea.KeyMsg{Type: tea.KeyUp}, 0, 0, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			updated, cmd := test.start.Update(test.key)
			got := updated.(model)
			if got.cursor != test.cursor || got.position != test.position || got.yesno != test.yesno {
				t.Errorf("got {cursor:%d position:%d yesno:%d}, want {cursor:%d position:%d yesno:%d}",
					got.cursor, got.position, got.yesno, test.cursor, test.position, test.yesno)
			}
			if cmd != nil {
				t.Errorf("unexpected command: %v", cmd)
			}
		})
	}
}

func TestUpdateSpaceAndQuit(t *testing.T) {
	setGlobals()
	updated, _ := (model{cursor: 1, yesno: 1}).Update(tea.KeyMsg{Type: tea.KeySpace})
	updatedModel := updated.(model)
	if updatedModel.cursor != 1 {
		t.Errorf("space moved the cursor to %d", updatedModel.cursor)
	}
	if status[0] != 0 || status[1] != 1 || status[2] != 0 {
		t.Errorf("space did not select exactly one item: %v", status)
	}
	updated, _ = (model{cursor: 2, yesno: 1}).Update(tea.KeyMsg{Type: tea.KeySpace})
	if status[2] != 1 {
		t.Errorf("space did not select the second item: %v", status)
	}
	if status[0] != 0 || status[1] != 0 {
		t.Errorf("space did not clear other items: %v", status)
	}

	if _, cmd := (model{}).Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil {
		t.Error("enter did not quit")
	}
	for _, key := range []tea.KeyMsg{{Type: tea.KeyEsc}, {Type: tea.KeyCtrlC}} {
		updated, cmd := (model{}).Update(key)
		if !updated.(model).cancelled || cmd == nil {
			t.Errorf("key %v did not cancel and quit", key)
		}
	}
}

func TestView(t *testing.T) {
	setGlobals()
	testutil.CaptureStderr(t, 24, 80, func() {
		(model{}).Init()
	})
	for _, yesno := range []int{1, 2, 3} {
		status = []int{1, 0, 0}
		out := testutil.CaptureStderr(t, 24, 80, func() {
			(model{cursor: 0, position: 0, yesno: yesno}).View()
		})
		for _, want := range []string{"(*)", "( )", "a", "b", "Alpha", "Bravo", "Pick one", "Radiolist", "<OK>", "<Cancel>"} {
			if !strings.Contains(out, want) {
				t.Errorf("yesno %d: View output does not contain %q", yesno, want)
			}
		}
	}
}

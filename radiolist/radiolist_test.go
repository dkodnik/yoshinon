// SPDX-License-Identifier: MIT
package radiolist

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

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
	ok_label = ""
	cancel_label = ""
	extra_label = ""
	help_label = ""
	help_tags = false
	help_texts = nil
	no_cancel = false
	no_ok = false
	extra_button = false
	help_button = false
	item_help = false
	no_items = false
	no_tags = false
	default_no = false
	default_button = ""
	default_item = ""
	visit_items = false
	timeout_secs = 0
	scrollbar = false
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
	helpbgcolor = "\033[1;48;2;13;14;15m"
	helpcolor = "\033[1;48;2;16;17;18m\033[1;38;2;19;20;21m"
	scrollbarthumbcolor = "\033[1;48;2;22;23;24m\033[1;38;2;25;26;27m"
	scrollbartrackcolor = "\033[1;48;2;28;29;30m\033[1;38;2;31;32;33m"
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

func TestScrollbarView(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	tags = []string{"a", "b", "c", "d", "e"}
	items = []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo"}
	status = []int{1, 0, 0, 0, 0}
	listheight = 3
	listwidth = 20
	scrollbar = true
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 2, position: 2, yesno: 1}).View()
	})
	if !strings.Contains(out, ui.ScrollbarThumbCell) || !strings.Contains(out, ui.ScrollbarTrackCell) {
		t.Errorf("overflowing radiolist did not draw a scrollbar:\n%q", out)
	}
	scrollbar = false
	out = testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 2, position: 2, yesno: 1}).View()
	})
	if strings.Contains(out, ui.ScrollbarThumbCell) || strings.Contains(out, ui.ScrollbarTrackCell) {
		t.Errorf("radiolist drew a scrollbar without --scrollbar:\n%q", out)
	}
	scrollbar = true
	listheight = 5
	out = testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 1}).View()
	})
	if strings.Contains(out, ui.ScrollbarThumbCell) || strings.Contains(out, ui.ScrollbarTrackCell) {
		t.Errorf("fitting radiolist drew a scrollbar:\n%q", out)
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
		{"down", model{cursor: 0, position: 0, yesno: 1}, testutil.Key(tea.KeyDown), 1, 1, 1},
		{"down at end", model{cursor: 2, position: 1, yesno: 1}, testutil.Key(tea.KeyDown), 2, 1, 1},
		{"j", model{cursor: 0, position: 0, yesno: 1}, testutil.KeyText("j"), 1, 1, 1},
		{"up", model{cursor: 2, position: 1, yesno: 1}, testutil.Key(tea.KeyUp), 1, 0, 1},
		{"up at start", model{cursor: 0, position: 0, yesno: 1}, testutil.Key(tea.KeyUp), 0, 0, 1},
		{"k", model{cursor: 1, position: 1, yesno: 1}, testutil.KeyText("k"), 0, 0, 1},
		{"tab", model{yesno: 1}, testutil.Key(tea.KeyTab), 0, 0, 2},
		{"tab to 3", model{yesno: 2}, testutil.Key(tea.KeyTab), 0, 0, 3},
		{"tab wraps", model{yesno: 3}, testutil.Key(tea.KeyTab), 0, 0, 1},
		{"down chooses cancel", model{yesno: 2}, testutil.Key(tea.KeyDown), 0, 0, 3},
		{"down wraps buttons", model{yesno: 3}, testutil.Key(tea.KeyDown), 0, 0, 1},
		{"up from zero", model{yesno: 0}, testutil.Key(tea.KeyUp), 0, 0, 1},
		{"up chooses ok", model{yesno: 2}, testutil.Key(tea.KeyUp), 0, 0, 1},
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
	updated, _ := (model{cursor: 1, yesno: 1}).Update(testutil.Key(tea.KeySpace))
	updatedModel := updated.(model)
	if updatedModel.cursor != 1 {
		t.Errorf("space moved the cursor to %d", updatedModel.cursor)
	}
	if status[0] != 0 || status[1] != 1 || status[2] != 0 {
		t.Errorf("space did not select exactly one item: %v", status)
	}
	updated, _ = (model{cursor: 2, yesno: 1}).Update(testutil.Key(tea.KeySpace))
	if status[2] != 1 {
		t.Errorf("space did not select the second item: %v", status)
	}
	if status[0] != 0 || status[1] != 0 {
		t.Errorf("space did not clear other items: %v", status)
	}

	if _, cmd := (model{}).Update(testutil.Key(tea.KeyEnter)); cmd == nil {
		t.Error("enter did not quit")
	}
	for _, key := range []tea.KeyMsg{testutil.Key(tea.KeyEsc), testutil.CtrlKey('c')} {
		updated, cmd := (model{}).Update(key)
		if !updated.(model).cancelled || cmd == nil {
			t.Errorf("key %v did not cancel and quit", key)
		}
	}
}

func TestUpdateOptions(t *testing.T) {
	setGlobals()
	default_no = true
	updated, _ := (model{cursor: 1, yesno: 1}).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); got.yesno != 3 {
		t.Errorf("defaultno enter from content: yesno = %d, want 3", got.yesno)
	}
	setGlobals()
	default_no = true
	updated, _ = (model{cursor: 1, yesno: 1}).Update(testutil.Key(tea.KeyTab))
	updated, cmd := updated.(model).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); got.yesno != 2 || got.cancelled || cmd == nil {
		t.Errorf("tab to OK then enter: %+v, cmd %v", got, cmd)
	}
	setGlobals()
	no_cancel = true
	updated, _ = (model{yesno: 1}).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 2 {
		t.Errorf("no-cancel tab from content = %d, want 2", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 1 {
		t.Errorf("no-cancel second tab = %d, want 1", got)
	}
	setGlobals()
	ok_label = "Save"
	no_cancel = true
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 1}).View()
	})
	if !strings.Contains(out, "<Save>") {
		t.Errorf("custom OK label missing: %q", out)
	}
	if strings.Contains(out, "<Cancel>") {
		t.Errorf("hidden Cancel label still rendered: %q", out)
	}
}

func TestTimeoutUpdate(t *testing.T) {
	setGlobals()
	m := model{cursor: 0, position: 0, yesno: 1}
	updated, cmd := m.Update(ui.TimeoutMsg{Seq: 0})
	if !updated.(model).cancelled || cmd == nil {
		t.Error("timeout did not cancel and quit")
	}
	updated, _ = m.Update(testutil.KeyText("j"))
	if got := updated.(model); got.timeoutSeq != 1 {
		t.Errorf("key did not advance timeout sequence: %d", got.timeoutSeq)
	}
	updated, cmd = updated.(model).Update(ui.TimeoutMsg{Seq: 0})
	if got := updated.(model); got.cancelled || cmd != nil {
		t.Errorf("stale timeout should be ignored: %+v, cmd %v", got, cmd)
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

func TestExtraButtonNavigationAndView(t *testing.T) {
	setGlobals()
	extra_button = true
	extra_label = "More"
	updated, _ := (model{cursor: 0, position: 0, yesno: 1}).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 2 {
		t.Errorf("tab to OK = %d, want 2", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("tab to Extra = %d, want 3", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 4 {
		t.Errorf("tab to Cancel = %d, want 4", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 1 {
		t.Errorf("tab wrap = %d, want 1", got)
	}
	updated, _ = (model{yesno: 1}).Update(testutil.ShiftTabKey())
	if got := updated.(model).yesno; got != 4 {
		t.Errorf("shift+tab wrap = %d, want 4", got)
	}
	updated, _ = (model{yesno: 2}).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("down to Extra = %d, want 3", got)
	}
	updated, _ = (model{yesno: 3}).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model).yesno; got != 4 {
		t.Errorf("down to Cancel = %d, want 4", got)
	}
	updated, _ = (model{yesno: 4}).Update(testutil.Key(tea.KeyUp))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("up to Extra = %d, want 3", got)
	}
	updated, _ = (model{yesno: 2}).Update(testutil.Key(tea.KeyRight))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("right to Extra = %d, want 3", got)
	}
	updated, _ = (model{yesno: 3}).Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model).yesno; got != 2 {
		t.Errorf("left to OK = %d, want 2", got)
	}
	if _, cmd := (model{yesno: 1}).Update(testutil.Key(tea.KeyEnter)); cmd == nil {
		t.Error("enter did not quit")
	}
	if _, cmd := (model{cursor: 1, yesno: 3}).Update(testutil.Key(tea.KeyEnter)); cmd == nil {
		t.Error("extra enter did not quit")
	}
	if _, cmd := (model{cursor: 1, yesno: 4}).Update(testutil.Key(tea.KeyEnter)); cmd == nil {
		t.Error("cancel enter did not quit")
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 3}).View()
	})
	for _, want := range []string{"<OK>", "<More>", "<Cancel>"} {
		if !strings.Contains(out, want) {
			t.Errorf("View output does not contain %q", want)
		}
	}
}

func TestExtraButtonNoCancelAndDefaultNo(t *testing.T) {
	setGlobals()
	extra_button = true
	no_cancel = true
	updated, _ := (model{yesno: 2}).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("no-cancel tab from OK = %d, want 3", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 1 {
		t.Errorf("no-cancel tab wrap = %d, want 1", got)
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 3}).View()
	})
	for _, want := range []string{"<OK>", "<Extra>"} {
		if !strings.Contains(out, want) {
			t.Errorf("no-cancel View output does not contain %q", want)
		}
	}
	if strings.Contains(out, "<Cancel>") {
		t.Errorf("no-cancel View rendered Cancel")
	}
	setGlobals()
	extra_button = true
	default_no = true
	updated, _ = (model{cursor: 1, yesno: 1}).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); got.yesno != 4 {
		t.Errorf("defaultno enter yesno = %d, want cancel state 4", got.yesno)
	}
}

func TestExtraLabelIgnoredWithoutExtraButton(t *testing.T) {
	setGlobals()
	extra_label = "More"
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 1}).View()
	})
	if strings.Contains(out, "<More>") {
		t.Errorf("extra label rendered without extra button")
	}
}

func TestHelpButtonNavigationAndView(t *testing.T) {
	setGlobals()
	help_button = true
	help_label = "Info"
	updated, _ := (model{cursor: 0, position: 0, yesno: 1}).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 2 {
		t.Errorf("tab to OK = %d, want 2", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("tab to Cancel = %d, want 3", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 4 {
		t.Errorf("tab to Help = %d, want 4", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 1 {
		t.Errorf("tab wrap = %d, want 1", got)
	}
	updated, _ = (model{yesno: 1}).Update(testutil.ShiftTabKey())
	if got := updated.(model).yesno; got != 4 {
		t.Errorf("shift+tab wrap = %d, want 4", got)
	}
	updated, _ = (model{yesno: 2}).Update(testutil.Key(tea.KeyRight))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("right to Cancel = %d, want 3", got)
	}
	updated, _ = (model{yesno: 3}).Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model).yesno; got != 2 {
		t.Errorf("left to OK = %d, want 2", got)
	}
	updated, _ = (model{yesno: 2}).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("down to Cancel = %d, want 3", got)
	}
	updated, _ = (model{yesno: 3}).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model).yesno; got != 4 {
		t.Errorf("down to Help = %d, want 4", got)
	}
	updated, _ = (model{yesno: 4}).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model).yesno; got != 1 {
		t.Errorf("down wraps to content = %d, want 1", got)
	}
	updated, _ = (model{yesno: 4}).Update(testutil.Key(tea.KeyUp))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("up to Cancel = %d, want 3", got)
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 4}).View()
	})
	for _, want := range []string{"<OK>", "<Info>", "<Cancel>"} {
		if !strings.Contains(out, want) {
			t.Errorf("View output does not contain %q", want)
		}
	}
	updated, cmd := (model{cursor: 1, yesno: 4}).Update(testutil.Key(tea.KeyEnter))
	got := updated.(model)
	if cmd == nil || !isHelpFocus(got.yesno) {
		t.Errorf("help enter: %+v, cmd %v", got, cmd)
	}
}

func TestHelpButtonNoCancelAndDefaultNo(t *testing.T) {
	setGlobals()
	help_button = true
	no_cancel = true
	updated, _ := (model{yesno: 1}).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 2 {
		t.Errorf("no-cancel tab to OK = %d, want 2", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("no-cancel tab to Help = %d, want 3", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 1 {
		t.Errorf("no-cancel tab wrap = %d, want 1", got)
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 3}).View()
	})
	for _, want := range []string{"<OK>", "<Help>"} {
		if !strings.Contains(out, want) {
			t.Errorf("no-cancel Help View output does not contain %q", want)
		}
	}
	if strings.Contains(out, "<Cancel>") {
		t.Errorf("no-cancel Help View rendered Cancel")
	}

	setGlobals()
	help_button = true
	extra_button = true
	updated, _ = (model{yesno: 2}).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 3 {
		t.Errorf("extra+help tab to Extra = %d, want 3", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 4 {
		t.Errorf("extra+help tab to Cancel = %d, want 4", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 5 {
		t.Errorf("extra+help tab to Help = %d, want 5", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 1 {
		t.Errorf("extra+help tab wrap = %d, want 1", got)
	}
	out = testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 5}).View()
	})
	for _, want := range []string{"<OK>", "<Extra>", "<Cancel>", "<Help>"} {
		if !strings.Contains(out, want) {
			t.Errorf("extra+help View output does not contain %q", want)
		}
	}

	setGlobals()
	help_button = true
	extra_button = true
	no_cancel = true
	updated, _ = (model{yesno: 1}).Update(testutil.Key(tea.KeyTab))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 4 {
		t.Errorf("extra+help+no-cancel tab to Help = %d, want 4", got)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	if got := updated.(model).yesno; got != 1 {
		t.Errorf("extra+help+no-cancel tab wrap = %d, want 1", got)
	}

	setGlobals()
	help_button = true
	default_no = true
	updated, _ = (model{cursor: 1, yesno: 1}).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); got.yesno != 3 {
		t.Errorf("defaultno help enter yesno = %d, want cancel state 3", got.yesno)
	}
	setGlobals()
	help_button = true
	extra_button = true
	default_no = true
	updated, _ = (model{cursor: 1, yesno: 1}).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); got.yesno != 4 {
		t.Errorf("defaultno extra+help enter yesno = %d, want cancel state 4", got.yesno)
	}
}

func TestHelpLabelIgnoredWithoutHelpButton(t *testing.T) {
	setGlobals()
	help_label = "Info"
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 1}).View()
	})
	if strings.Contains(out, "<Info>") {
		t.Errorf("help label rendered without help button")
	}
}

func TestNoOKButton(t *testing.T) {
	setGlobals()
	no_ok = true
	if lastFocusState() != 2 {
		t.Errorf("lastFocusState = %d, want 2 (Cancel)", lastFocusState())
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 1}).View()
	})
	if strings.Contains(out, "<OK>") {
		t.Errorf("OK button rendered with --nook")
	}
	if !strings.Contains(out, "<Cancel>") {
		t.Errorf("Cancel button missing with --nook")
	}
	no_cancel = true
	if lastFocusState() != 2 || !okShown() {
		t.Errorf("--nook without other buttons should keep OK: last=%d shown=%v", lastFocusState(), okShown())
	}
	out = testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 1}).View()
	})
	if !strings.Contains(out, "<OK>") {
		t.Errorf("OK button was hidden while it is the only button")
	}
}

func TestItemHelpDisplayAndResult(t *testing.T) {
	setGlobals()
	item_help = true
	help_texts = []string{"Hint Alpha", "Hint Bravo", "Hint Charlie"}

	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 1}).View()
	})
	if !strings.Contains(out, "Hint Alpha") {
		t.Errorf("View does not show the focused item's help")
	}
	if !strings.Contains(out, "\033[24;1H") {
		t.Errorf("item help is not drawn on the bottom terminal line")
	}

	out = testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 1, position: 1, yesno: 1}).View()
	})
	if !strings.Contains(out, "Hint Bravo") {
		t.Errorf("View does not show help for the moved cursor")
	}

	if got := helpResult(model{cursor: 1}); got != "Hint Bravo" {
		t.Errorf("helpResult = %q, want Hint Bravo", got)
	}
	help_tags = true
	if got := helpResult(model{cursor: 1}); got != "b" {
		t.Errorf("helpResult with --help-tags = %q, want tag b", got)
	}
	help_tags = false
	item_help = false
	if got := helpResult(model{cursor: 1}); got != "b" {
		t.Errorf("helpResult without item-help = %q, want tag b", got)
	}
	out = testutil.CaptureStderr(t, 24, 80, func() {
		(model{cursor: 0, position: 0, yesno: 1}).View()
	})
	if strings.Contains(out, "Hint Alpha") {
		t.Errorf("item help was displayed without --item-help")
	}
}

func TestDefaultFocusState(t *testing.T) {
	tests := []struct {
		name  string
		setup func()
		want  int
	}{
		{"ok", func() { default_button = "ok" }, 2},
		{"yes", func() { default_button = "yes" }, 2},
		{"no", func() { default_button = "no" }, 3},
		{"cancel", func() { default_button = "cancel" }, 3},
		{"extra without button", func() { default_button = "extra" }, 2},
		{"help without button", func() { default_button = "help" }, 2},
		{"extra with button", func() { default_button = "extra"; extra_button = true }, 3},
		{"cancel with extra", func() { default_button = "cancel"; extra_button = true }, 4},
		{"help with help button", func() { default_button = "help"; help_button = true }, 4},
		{"help with extra and help", func() { default_button = "help"; extra_button = true; help_button = true }, 5},
		{"cancel no-cancel", func() { default_button = "cancel"; no_cancel = true }, 2},
		{"ok with nook", func() { default_button = "ok"; no_ok = true }, 2},
		{"ok with nook and extra", func() { default_button = "ok"; no_ok = true; extra_button = true }, 2},
		{"ok with nook and no-cancel", func() { default_button = "ok"; no_ok = true; no_cancel = true }, 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setGlobals()
			test.setup()
			if got := defaultFocusState(); got != test.want {
				t.Errorf("defaultFocusState = %d, want %d", got, test.want)
			}
		})
	}
}

func TestNoItemsNoTagsView(t *testing.T) {
	tests := []struct {
		name    string
		noItems bool
		noTags  bool
		want    []string
		wantNot []string
	}{
		{
			name: "default",
			want: []string{"tagA DescA", "tagB DescB"},
		},
		{
			name:    "no-items",
			noItems: true,
			want:    []string{"tagA", "tagB"},
			wantNot: []string{"DescA", "DescB"},
		},
		{
			name:    "no-tags",
			noTags:  true,
			want:    []string{"DescA", "DescB"},
			wantNot: []string{"tagA", "tagB"},
		},
		{
			name:    "both ignores no-items",
			noItems: true,
			noTags:  true,
			want:    []string{"DescA", "DescB"},
			wantNot: []string{"tagA", "tagB"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setGlobals()
			tags = []string{"tagA", "tagB", "tagC"}
			items = []string{"DescA", "DescB", "DescC"}
			listwidth = 30
			no_items = test.noItems
			no_tags = test.noTags
			out := testutil.CaptureStderr(t, 24, 80, func() {
				(model{cursor: 0, position: 0, yesno: 1}).View()
			})
			for _, want := range test.want {
				if !strings.Contains(out, want) {
					t.Errorf("View does not contain %q:\n%s", want, out)
				}
			}
			for _, unwanted := range test.wantNot {
				if strings.Contains(out, unwanted) {
					t.Errorf("View contains %q:\n%s", unwanted, out)
				}
			}
		})
	}
}

func TestVisitItemsKeepsListFocusWithDefaultNo(t *testing.T) {
	setGlobals()
	default_no = true
	visit_items = true
	updated, cmd := (model{cursor: 1, yesno: 1}).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); got.cancelled || got.yesno != 1 || cmd == nil {
		t.Errorf("visit-items defaultno enter = %+v, cmd %v", got, cmd)
	}
}

func TestStage318ListNavigation(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	tags = []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "alpha2"}
	items = []string{"A", "B", "C", "D", "E", "F", "G", "A2"}
	status = []int{0, 0, 0, 0, 0, 0, 0, 0}
	listheight = 3

	cases := []struct {
		name     string
		start    model
		key      tea.KeyMsg
		cursor   int
		position int
		yesno    int
		quit     bool
	}{
		{"home", model{cursor: 6, position: 2, yesno: 1}, testutil.Key(tea.KeyHome), 0, 0, 1, false},
		{"end", model{cursor: 0, position: 0, yesno: 1}, testutil.Key(tea.KeyEnd), 7, 2, 1, false},
		{"pgdown", model{cursor: 0, position: 0, yesno: 1}, testutil.Key(tea.KeyPgDown), 3, 2, 1, false},
		{"pgup", model{cursor: 6, position: 2, yesno: 1}, testutil.Key(tea.KeyPgUp), 3, 0, 1, false},
		{"down scrolls", model{cursor: 2, position: 2, yesno: 1}, testutil.Key(tea.KeyDown), 3, 2, 1, false},
		{"hotkey cycles", model{cursor: 0, position: 0, yesno: 1}, testutil.KeyText("a"), 7, 2, 1, false},
		{"hotkey wraps", model{cursor: 7, position: 2, yesno: 1}, testutil.KeyText("a"), 0, 0, 1, false},
		{"hotkey uppercase", model{cursor: 0, position: 0, yesno: 1}, testutil.KeyText("G"), 6, 2, 1, false},
		{"unknown hotkey", model{cursor: 2, position: 2, yesno: 1}, testutil.KeyText("z"), 2, 2, 1, false},
		{"button hotkey activates", model{cursor: 2, position: 2, yesno: 2}, testutil.KeyText("c"), 2, 2, 3, true},
		{"button hotkey unmatched", model{cursor: 2, position: 2, yesno: 2}, testutil.KeyText("a"), 2, 2, 2, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			updated, cmd := tc.start.Update(tc.key)
			got := updated.(model)
			if got.cursor != tc.cursor || got.position != tc.position || got.yesno != tc.yesno {
				t.Errorf("got {cursor:%d position:%d yesno:%d}, want {%d %d %d}",
					got.cursor, got.position, got.yesno, tc.cursor, tc.position, tc.yesno)
			}
			if (cmd != nil) != tc.quit {
				t.Errorf("quit command = %v, want quit=%v", cmd != nil, tc.quit)
			}
			if got.position < 0 || got.position >= listheight {
				t.Errorf("cursor row %d is outside the %d-row viewport", got.position, listheight)
			}
			for _, v := range status {
				if v != 0 {
					t.Errorf("hotkey/navigation changed radiolist status to %v", status)
					break
				}
			}
		})
	}

	t.Run("space still selects the focused item", func(t *testing.T) {
		setGlobals()
		updated, _ := (model{cursor: 1, position: 1, yesno: 1}).Update(testutil.Key(tea.KeySpace))
		if got := updated.(model); got.cursor != 1 || got.position != 1 || status[1] != 1 {
			t.Errorf("space after setup = %+v status %v", got, status)
		}
	})

	t.Run("no-tags matches displayed descriptions", func(t *testing.T) {
		setGlobals()
		tags = []string{"x", "y"}
		items = []string{"Alpha", "Bravo"}
		status = []int{0, 0}
		listheight = 2
		no_tags = true
		updated, _ := (model{cursor: 1, position: 1, yesno: 1}).Update(testutil.KeyText("a"))
		if got := updated.(model); got.cursor != 0 || got.position != 0 {
			t.Errorf("no-tags hotkey = {cursor:%d position:%d}, want {0 0}", got.cursor, got.position)
		}
	})

	t.Run("no-items matches tags", func(t *testing.T) {
		setGlobals()
		tags = []string{"alpha", "beta"}
		items = []string{"x", "y"}
		status = []int{0, 0}
		listheight = 2
		no_items = true
		updated, _ := (model{cursor: 0, position: 0, yesno: 1}).Update(testutil.KeyText("b"))
		if got := updated.(model); got.cursor != 1 || got.position != 1 {
			t.Errorf("no-items hotkey = {cursor:%d position:%d}, want {1 1}", got.cursor, got.position)
		}
	})

	t.Run("visit-items keeps shortcut target with focus", func(t *testing.T) {
		setGlobals()
		tags = []string{"alpha", "bravo", "charlie"}
		items = []string{"A", "B", "C"}
		status = []int{0, 0, 0}
		listheight = 2
		visit_items = true
		updated, _ := (model{cursor: 0, position: 0, yesno: 1}).Update(testutil.KeyText("b"))
		if got := updated.(model); got.cursor != 1 || got.position != 1 || got.yesno != 1 {
			t.Errorf("list hotkey with visit-items = %+v", got)
		}
		updated, cmd := (model{cursor: 1, position: 1, yesno: 2}).Update(testutil.KeyText("c"))
		if got := updated.(model); got.cursor != 1 || got.yesno != 3 || cmd == nil {
			t.Errorf("button hotkey with visit-items = %+v, cmd %v", got, cmd)
		}
	})
}

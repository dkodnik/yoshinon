// SPDX-License-Identifier: MIT
package fselect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
	. "yoshinon/ui"
)

func setGlobals() {
	height = 10
	width = 50
	title = "Select"
	border = "rounded"
	ok_label = ""
	cancel_label = ""
	extra_label = ""
	no_cancel = false
	extra_button = false
	default_no = false
	default_button = ""
	timeout_secs = 0
	dselect_mode = false
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func makeTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestEntriesAndPath(t *testing.T) {
	dir := makeTree(t)
	if got := currentDirFor(""); got != "." {
		t.Errorf("empty currentDirFor = %q", got)
	}
	if got := currentDirFor(dir); got != filepath.Clean(dir) {
		t.Errorf("dir currentDirFor = %q", got)
	}
	if got := currentDirFor(filepath.Join(dir, "file.txt")); got != dir {
		t.Errorf("file currentDirFor = %q", got)
	}
	if got := currentDirFor("missing.txt"); got != "." {
		t.Errorf("missing currentDirFor = %q", got)
	}
	entries := readEntries(dir, false)
	if len(entries) != 2 || entries[0].name != "sub" || !entries[0].dir || entries[1].name != "file.txt" {
		t.Errorf("entries = %+v", entries)
	}
	dirs := readEntries(dir, true)
	if len(dirs) != 1 || dirs[0].name != "sub" {
		t.Errorf("dselect entries = %+v", dirs)
	}
	if got := readEntries(filepath.Join(dir, "missing"), false); got != nil {
		t.Errorf("missing dir entries = %+v", got)
	}
}

func TestUpdateAndView(t *testing.T) {
	setGlobals()
	dir := makeTree(t)
	m := initialModel(dir + "/")
	updated, _ := m.Update(testutil.Key(tea.KeyTab))
	m = updated.(model)
	if m.focus != 1 {
		t.Fatalf("tab focus = %d", m.focus)
	}
	updated, _ = m.Update(testutil.Key(tea.KeyDown))
	m = updated.(model)
	if m.selected != 1 {
		t.Errorf("down selected = %d", m.selected)
	}
	updated, _ = m.Update(testutil.Key(tea.KeyUp))
	m = updated.(model)
	updated, _ = m.Update(testutil.Key(tea.KeyPgDown))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyPgUp))
	updated, _ = updated.(model).Update(testutil.KeyText(" "))
	m = updated.(model)
	if !strings.HasSuffix(m.input.Value(), "sub/") {
		t.Errorf("space did not copy directory: %q", m.input.Value())
	}
	// Typing switches back to text entry.
	updated, _ = m.Update(testutil.KeyText("x"))
	m = updated.(model)
	if m.focus != 0 || !strings.HasSuffix(m.input.Value(), "x") {
		t.Errorf("typing in list = focus %d value %q", m.focus, m.input.Value())
	}
	// Up/down on buttons.
	updated, _ = m.Update(testutil.Key(tea.KeyTab))
	m = updated.(model)
	if m.focus != 1 {
		t.Fatalf("tab from text focus = %d", m.focus)
	}
	updated, _ = m.Update(testutil.Key(tea.KeyTab))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyTab))
	m = updated.(model)
	if m.focus != 3 {
		t.Errorf("tab to Cancel focus = %d", m.focus)
	}
	updated, _ = m.Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.focus != 2 {
		t.Errorf("up to OK = %d", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("down to Cancel = %d", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyUp))
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.chosen {
		t.Errorf("enter on OK = %+v", got)
	}
	// Enter in list accepts selection immediately.
	m = initialModel(dir + "/")
	m.focus = 1
	updated, _ = m.Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.chosen {
		t.Errorf("enter in list = %+v", got)
	}
	// Cancel and escape.
	m = initialModel(dir + "/")
	m.focus = 3
	updated, cmd := m.Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.cancel || got.cancelCode != 1 || cmd == nil {
		t.Errorf("cancel = %+v", got)
	}
	updated, _ = m.Update(testutil.Key(tea.KeyEsc))
	if got := updated.(model); !got.cancel || got.cancelCode != 255 {
		t.Errorf("esc = %+v", got)
	}
	// Shift-tab wraps.
	updated, _ = initialModel(dir + "/").Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if got := updated.(model); got.focus != 3 {
		t.Errorf("shift-tab wrap = %d", got.focus)
	}
	// timeout
	timeout_secs = 1
	updated, _ = m.Update(testutil.KeyText("y"))
	seq := updated.(model).timeoutSeq
	updated, _ = updated.(model).Update(TimeoutMsg{Seq: seq})
	if got := updated.(model); !got.cancel || got.cancelCode != 255 {
		t.Errorf("timeout = %+v", got)
	}
	// defaultno starts on Cancel.
	default_no = true
	if got := initialModel(dir + "/"); got.focus != 3 {
		t.Errorf("defaultno focus = %d", got.focus)
	}
	default_no = false
	// no-cancel focus wraps without Cancel.
	no_cancel = true
	nm := initialModel(dir + "/")
	if got := nm.focusCount(); got != 3 {
		t.Errorf("no_cancel focusCount = %d", got)
	}
	nm.focus = 2
	updated, _ = nm.Update(testutil.Key(tea.KeyTab))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("no_cancel tab wrap = %d", got.focus)
	}
	no_cancel = false
	out := testutil.CaptureStderr(t, 24, 80, func() {
		vm := initialModel(dir + "/")
		vm.View()
		vm.Init()
		vm.focus = 1
		vm.View()
		vm.focus = 2
		vm.View()
	})
	for _, want := range []string{"Select", "sub/", "file.txt", "<OK>", "<Cancel>", dir} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
}

func TestExtraButtonNavigationAndView(t *testing.T) {
	setGlobals()
	extra_button = true
	extra_label = "More"
	dir := makeTree(t)
	m := initialModel(dir + "/")
	if got := m.focusCount(); got != 5 {
		t.Errorf("focusCount = %d, want 5", got)
	}
	m.focus = 2
	updated, _ := m.Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("down from OK = %d, want Extra 3", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 4 {
		t.Errorf("down from Extra = %d, want Cancel 4", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("up from Cancel = %d, want Extra 3", got.focus)
	}
	m.focus = 2
	updated, _ = m.Update(testutil.Key(tea.KeyRight))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("right from OK = %d, want Extra 3", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != 2 {
		t.Errorf("left from Extra = %d, want OK 2", got.focus)
	}
	m.focus = 3
	updated, _ = m.Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.chosen || !got.extra || got.cancel {
		t.Errorf("enter on Extra = %+v", got)
	}
	m.focus = 4
	updated, _ = m.Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.cancel || got.cancelCode != 1 {
		t.Errorf("enter on Cancel = %+v", got)
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		m.focus = 3
		m.View()
	})
	for _, want := range []string{"<OK>", "<More>", "<Cancel>"} {
		if !strings.Contains(out, want) {
			t.Errorf("View output does not contain %q", want)
		}
	}
}

func TestExtraButtonNoCancelDefaultNoAndLabel(t *testing.T) {
	setGlobals()
	extra_button = true
	no_cancel = true
	dir := makeTree(t)
	m := initialModel(dir + "/")
	if got := m.focusCount(); got != 4 {
		t.Errorf("no-cancel focusCount = %d, want 4", got)
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		m.focus = 3
		m.View()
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
	if got := initialModel(dir + "/").focus; got != 4 {
		t.Errorf("defaultno extra focus = %d, want 4", got)
	}
	setGlobals()
	extra_label = "More"
	out = testutil.CaptureStderr(t, 24, 80, func() {
		initialModel(dir + "/").View()
	})
	if strings.Contains(out, "<More>") {
		t.Errorf("extra label rendered without extra button")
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
		{"cancel no-cancel", func() { default_button = "cancel"; no_cancel = true }, 2},
		{"extra no-cancel", func() { default_button = "extra"; extra_button = true; no_cancel = true }, 3},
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

func TestHelperAndStateEdgeBranches(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	dir := makeTree(t)
	// Symlinks to directories, files, and missing targets.
	if err := os.Symlink(filepath.Join(dir, "sub"), filepath.Join(dir, "linkdir")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(dir, "file.txt"), filepath.Join(dir, "linkfile")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "missing"), filepath.Join(dir, "broken")); err != nil {
		t.Fatal(err)
	}
	entries := readEntries(dir, false)
	found := map[string]entry{}
	for _, e := range entries {
		found[e.name] = e
	}
	if !found["linkdir"].dir {
		t.Errorf("symlink directory not treated as dir: %+v", found["linkdir"])
	}
	if found["linkfile"].dir || found["broken"].dir {
		t.Errorf("symlink files treated as dirs: %+v %+v", found["linkfile"], found["broken"])
	}
	onlyDirs := readEntries(dir, true)
	for _, e := range onlyDirs {
		if !e.dir {
			t.Errorf("dselect entries contain file %+v", e)
		}
	}
	if len(onlyDirs) != 2 {
		t.Errorf("dselect entries = %+v, want linkdir and sub", onlyDirs)
	}

	height = 4
	if got := listRows(); got != 1 {
		t.Errorf("listRows small = %d, want 1", got)
	}
	height = 10
	if got := listRows(); got != 5 {
		t.Errorf("listRows = %d, want 5", got)
	}

	// Initial focus from default button and defaultno.
	default_button = "cancel"
	m := initialModel(dir + "/")
	if m.focus != 3 {
		t.Errorf("default button focus = %d, want 3", m.focus)
	}
	default_button = "extra"
	extra_button = true
	m = initialModel(dir + "/")
	if m.focus != 3 {
		t.Errorf("default extra focus = %d, want 3", m.focus)
	}
	setGlobals()
	default_no = true
	m = initialModel(dir + "/")
	if m.focus != 3 {
		t.Errorf("defaultno focus = %d, want 3", m.focus)
	}
	no_cancel = true
	m = initialModel(dir + "/")
	if m.focus != 0 {
		t.Errorf("no-cancel defaultno focus = %d, want 0", m.focus)
	}
	no_cancel = false

	// setFocus wrapping and focus toggling.
	m = initialModel(dir + "/")
	m.setFocus(100)
	if m.focus != 0 {
		t.Errorf("setFocus high = %d, want 0", m.focus)
	}
	m.setFocus(-1)
	if m.focus != m.focusCount()-1 {
		t.Errorf("setFocus low = %d, want %d", m.focus, m.focusCount()-1)
	}
	m.setFocus(1)
	m.setFocus(0)

	// refreshForPath clamps selected index in both directions.
	m = initialModel(dir + "/")
	m.selected = 100
	m.refreshForPath()
	if m.selected != len(m.entries)-1 {
		t.Errorf("refresh selected high = %d, want %d", m.selected, len(m.entries)-1)
	}
	m.selected = -5
	m.refreshForPath()
	if m.selected != 0 {
		t.Errorf("refresh selected low = %d, want 0", m.selected)
	}

	// clampOffset covers selected above/below and negative offset.
	height = 6
	m.selected = 0
	m.offset = 5
	m.clampOffset()
	if m.offset != 0 {
		t.Errorf("clampOffset below = %d, want 0", m.offset)
	}
	m.selected = 3
	m.offset = 0
	m.clampOffset()
	if m.offset != 3 {
		t.Errorf("clampOffset above = %d, want 3", m.offset)
	}
	m.selected = -5
	m.offset = -3
	m.clampOffset()
	if m.offset != 0 {
		t.Errorf("clampOffset negative = %d, want 0", m.offset)
	}
	height = 10

	// acceptSelection ignores invalid indexes and selects a file.
	m = initialModel(dir + "/")
	m.selected = -1
	before := m.input.Value()
	m.acceptSelection()
	if m.input.Value() != before {
		t.Errorf("acceptSelection negative changed value to %q", m.input.Value())
	}
	m.selected = len(m.entries)
	m.acceptSelection()
	if m.input.Value() != before {
		t.Errorf("acceptSelection high changed value to %q", m.input.Value())
	}
	for i, e := range m.entries {
		if e.name == "file.txt" {
			m.selected = i
			break
		}
	}
	m.acceptSelection()
	if m.input.Value() != filepath.Join(dir, "file.txt") {
		t.Errorf("acceptSelection file = %q", m.input.Value())
	}
}

func TestUpdateEdgeBranches(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	dir := makeTree(t)
	empty := t.TempDir()
	m := initialModel(dir + "/")
	// Stale timeout.
	if updated, cmd := m.Update(TimeoutMsg{Seq: 99}); cmd != nil || updated.(model).cancel {
		t.Errorf("stale timeout changed model: %+v cmd=%v", updated, cmd)
	}
	// Empty directory list keys are no-ops.
	em := initialModel(empty + "/")
	em.focus = 1
	for _, key := range []tea.KeyMsg{
		testutil.Key(tea.KeyUp),
		testutil.Key(tea.KeyDown),
		testutil.Key(tea.KeyPgUp),
		testutil.Key(tea.KeyPgDown),
	} {
		updated, _ := em.Update(key)
		if got := updated.(model); got.focus != 1 || got.selected != 0 {
			t.Errorf("empty list key = focus %d selected %d", got.focus, got.selected)
		}
	}
	// With no entries, j/k in the list fall through as typed text.
	for _, text := range []string{"k", "j"} {
		km := initialModel(empty + "/")
		km.focus = 1
		updated, _ := km.Update(testutil.KeyText(text))
		if got := updated.(model); got.focus != 0 || !strings.HasSuffix(got.input.Value(), text) {
			t.Errorf("empty list %q = focus %d value %q", text, got.focus, got.input.Value())
		}
	}
	// Space in an empty list returns a timer without changing focus.
	updated, _ := em.Update(testutil.KeyText(" "))
	if got := updated.(model); got.focus != 1 {
		t.Errorf("empty list space = focus %d", got.focus)
	}
	// down from path entry moves to list; typing j/k in path stays there.
	pm := initialModel(empty + "/")
	updated, _ = pm.Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 1 {
		t.Errorf("down from path = focus %d, want 1", got.focus)
	}
	pm = initialModel(empty + "/")
	updated, _ = pm.Update(testutil.KeyText("j"))
	pm = updated.(model)
	updated, _ = pm.Update(testutil.KeyText("k"))
	pm = updated.(model)
	if pm.focus != 0 || !strings.HasSuffix(pm.input.Value(), "jk") {
		t.Errorf("path typing j/k = focus %d value %q", pm.focus, pm.input.Value())
	}
	// j/k navigation in list and on buttons.
	lm := initialModel(dir + "/")
	lm.focus = 1
	lm.selected = 1
	updated, _ = lm.Update(testutil.KeyText("k"))
	lm = updated.(model)
	if lm.selected != 0 {
		t.Errorf("k selected = %d, want 0", lm.selected)
	}
	updated, _ = lm.Update(testutil.KeyText("k"))
	if got := updated.(model); got.selected != 0 {
		t.Errorf("k at top selected = %d, want 0", got.selected)
	}
	updated, _ = lm.Update(testutil.KeyText("j"))
	lm = updated.(model)
	if lm.selected != 1 {
		t.Errorf("j selected = %d, want 1", lm.selected)
	}
	updated, _ = lm.Update(testutil.KeyText("j"))
	if got := updated.(model); got.selected != len(lm.entries)-1 {
		t.Errorf("j at bottom selected = %d, want %d", got.selected, len(lm.entries)-1)
	}
	// k/j on OK button move focus backward/forward, last button j no-op.
	lm.focus = 2
	updated, _ = lm.Update(testutil.KeyText("k"))
	if got := updated.(model); got.focus != 1 {
		t.Errorf("k on OK = focus %d, want 1", got.focus)
	}
	lm.focus = 2
	updated, _ = lm.Update(testutil.KeyText("j"))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("j on OK = focus %d, want 3", got.focus)
	}
	lm.focus = 3
	updated, _ = lm.Update(testutil.KeyText("j"))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("j on last button = focus %d", got.focus)
	}
	// Down at last button has no movement; space on button falls through.
	updated, _ = lm.Update(testutil.Key(tea.KeyDown))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("down on last button = focus %d, want 3", got.focus)
	}
	updated, _ = lm.Update(testutil.KeyText(" "))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("space on button = focus %d, want 3", got.focus)
	}
	// PgUp/PgDown outside list fall through to text handling when focused.
	updated, _ = m.Update(testutil.Key(tea.KeyPgUp))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("pgup on path changed focus to %d", got.focus)
	}
	updated, _ = updated.(model).Update(testutil.KeyText(" "))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("space on path changed focus to %d", got.focus)
	}
	// Non-printable key on list returns timer without switching focus.
	lm = initialModel(dir + "/")
	lm.focus = 1
	updated, _ = lm.Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != 1 {
		t.Errorf("left on list = focus %d", got.focus)
	}
	// With extra button, left/right on buttons navigates and wraps.
	extra_button = true
	em = initialModel(dir + "/")
	em.focus = 2
	updated, _ = em.Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != 1 {
		t.Errorf("left from OK = focus %d, want 1", got.focus)
	}
	updated, _ = em.Update(testutil.Key(tea.KeyRight))
	if got := updated.(model); got.focus != 3 {
		t.Errorf("right from OK = focus %d, want 3", got.focus)
	}
	// Left/right on path/list with extra button falls through to text/key handling.
	em.focus = 0
	updated, _ = em.Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != 0 {
		t.Errorf("left on path changed focus to %d", got.focus)
	}
	em.focus = 1
	updated, _ = em.Update(testutil.Key(tea.KeyLeft))
	if got := updated.(model); got.focus != 1 {
		t.Errorf("left on list with extra changed focus to %d", got.focus)
	}
	// Up from non-list controls moves upward.
	em.focus = 2
	updated, _ = em.Update(testutil.Key(tea.KeyUp))
	if got := updated.(model); got.focus != 1 {
		t.Errorf("up from OK = focus %d, want 1", got.focus)
	}
	// Extra button activate.
	em.focus = 3
	updated, _ = em.Update(testutil.Key(tea.KeyEnter))
	if got := updated.(model); !got.chosen || !got.extra || got.cancel {
		t.Errorf("enter on extra = %+v", got)
	}
}

func TestMouseAndViewEdgeBranches(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	dir := makeTree(t)
	testutil.CaptureStderr(t, 24, 80, func() {
		setGlobals()
		base := initialModel(dir + "/")
		if got := base.Init(); got == nil {
			t.Error("Init returned nil command")
		}
		no_mouse = true
		if updated, cmd := base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 16}); cmd != nil {
			t.Error("no-mouse click returned cmd")
		} else if updated.(model).focus != 0 {
			t.Error("no-mouse click changed focus")
		}
		if updated, cmd := base.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown}); cmd != nil {
			t.Error("no-mouse wheel returned cmd")
		} else if updated.(model).selected != 0 {
			t.Error("no-mouse wheel changed selection")
		}
		no_mouse = false
		if updated, cmd := base.Update(tea.MouseClickMsg{Button: tea.MouseRight, X: 17, Y: 16}); cmd != nil {
			t.Error("right click returned cmd")
		} else if updated.(model).focus != 0 {
			t.Error("right click changed focus")
		}
		// Single and double click OK.
		updated, _ := base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 16})
		if got := updated.(model); got.focus != 2 {
			t.Errorf("click OK focus = %d, want 2", got.focus)
		}
		updated, cmd := updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 16})
		if got := updated.(model); !got.chosen || cmd == nil {
			t.Errorf("double click OK = %+v cmd=%v", got, cmd)
		}
		// Click path entry.
		updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 9})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("click path focus = %d, want 0", got.focus)
		}
		// Click list rows 0 and 1.
		updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 11})
		if got := updated.(model); got.focus != 1 || got.selected != 0 {
			t.Errorf("click list row0 = focus %d selected %d", got.focus, got.selected)
		}
		updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 12})
		if got := updated.(model); got.focus != 1 || got.selected != 1 {
			t.Errorf("click list row1 = focus %d selected %d", got.focus, got.selected)
		}
		// Click outside.
		updated, _ = base.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1})
		if got := updated.(model); got.focus != 0 {
			t.Errorf("outside click focus = %d, want 0", got.focus)
		}
		// Wheel scrolls selection and clamps at ends; zero-direction wheel is no-op.
		updated, _ = base.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
		if got := updated.(model); got.selected != 1 {
			t.Errorf("wheel down selected = %d, want 1", got.selected)
		}
		updated, _ = updated.(model).Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
		if got := updated.(model); got.selected != len(got.entries)-1 {
			t.Errorf("wheel down clamp selected = %d", got.selected)
		}
		updated, _ = updated.(model).Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
		if got := updated.(model); got.selected != 0 {
			t.Errorf("wheel up selected = %d, want 0", got.selected)
		}
		updated, _ = updated.(model).Update(tea.MouseWheelMsg{Button: tea.MouseWheelLeft})
		if got := updated.(model); got.selected != 0 {
			t.Errorf("wheel left changed selected = %d", got.selected)
		}
		// Extra and cancel buttons.
		extra_button = true
		extra_label = "More"
		eb := initialModel(dir + "/")
		updated, _ = eb.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 36, Y: 16})
		if got := updated.(model); got.focus != 3 {
			t.Errorf("click Extra focus = %d, want 3", got.focus)
		}
		updated, cmd = updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 36, Y: 16})
		if got := updated.(model); !got.extra || !got.chosen || cmd == nil {
			t.Errorf("double click Extra = %+v cmd=%v", got, cmd)
		}
		updated, _ = eb.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 57, Y: 16})
		if got := updated.(model); got.focus != 4 {
			t.Errorf("click Cancel focus = %d, want 4", got.focus)
		}
		updated, _ = updated.(model).Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 57, Y: 16})
		if got := updated.(model); !got.cancel || got.cancelCode != 1 {
			t.Errorf("double click Cancel = %+v", got)
		}
	})
	// Small and oversized layout clamps in View.
	m := initialModel(dir + "/")
	height, width = 4, 10
	out := testutil.CaptureStderr(t, 24, 80, func() { m.View() })
	if out == "" {
		t.Fatal("small View produced no output")
	}
	height, width = 10, 100
	out = testutil.CaptureStderr(t, 24, 80, func() { m.View() })
	if out == "" {
		t.Fatal("oversized View produced no output")
	}
	height, width = 10, 2
	out = testutil.CaptureStderr(t, 24, 80, func() { m.View() })
	if out == "" {
		t.Fatal("narrow View produced no output")
	}
}

func TestRunFselectAndWrapper(t *testing.T) {
	t.Cleanup(setGlobals)
	dir := makeTree(t)
	run := func(cfg Fselect_config, input string) (string, int) {
		var out string
		var code int
		testutil.RunWithPTY(t, 30, 100, input, func() {
			out, code = RunFselect(cfg)
		})
		return out, code
	}
	cfg := Fselect_config{
		Path: dir + "/", Height: 12, Width: 50, Title: "Select",
		Bgcolor:     "\033[1;48;2;1;2;3m",
		Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor: "\033[1;48;2;10;11;12m",
		Border:      "thick", OKLabel: "Yep", CancelLabel: "Nope",
		ExtraButton: true, ExtraLabel: "More",
	}
	got, code := run(cfg, "\r")
	if code != 0 || got != dir+"/" {
		t.Errorf("RunFselect ok = (%q, %d)", got, code)
	}
	got, code = run(cfg, "\t\r")
	wantSub := filepath.Join(dir, "sub") + "/"
	if code != 0 || got != wantSub {
		t.Errorf("RunFselect list select = (%q, %d), want %q", got, code, wantSub)
	}
	// Dselect mode only lists directories and selects the first directory.
	dsel := cfg
	dsel.Dselect = true
	got, code = run(dsel, "\t\r")
	if code != 0 || got != wantSub {
		t.Errorf("RunFselect dselect = (%q, %d), want %q", got, code, wantSub)
	}
	// Default extra button returns code 3.
	extraCfg := cfg
	extraCfg.DefaultButton = "extra"
	got, code = run(extraCfg, "\r")
	if code != 3 || got != dir+"/" {
		t.Errorf("RunFselect extra = (%q, %d)", got, code)
	}
	// Default no cancels with code 1.
	noCfg := cfg
	noCfg.ExtraButton = false
	noCfg.DefaultNo = true
	got, code = run(noCfg, "\r")
	if code != 1 || got != "" {
		t.Errorf("RunFselect defaultno = (%q, %d)", got, code)
	}
	// Default cancel button returns code 1.
	cancelCfg := cfg
	cancelCfg.DefaultButton = "cancel"
	got, code = run(cancelCfg, "\r")
	if code != 1 || got != "" {
		t.Errorf("RunFselect default cancel = (%q, %d)", got, code)
	}
	// Escape returns 255.
	escCfg := cfg
	got, code = run(escCfg, "\x1b")
	if code != 255 || got != "" {
		t.Errorf("RunFselect esc = (%q, %d)", got, code)
	}
	// NoCancel + DefaultNo accepts the current path.
	noCancelCfg := cfg
	noCancelCfg.NoCancel = true
	noCancelCfg.DefaultNo = true
	got, code = run(noCancelCfg, "\r")
	if code != 0 || got != dir+"/" {
		t.Errorf("RunFselect no-cancel defaultno = (%q, %d)", got, code)
	}
	// Fselect wrapper success path.
	var wrapped string
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		wrapped = Fselect(Fselect_config{Path: dir + "/", Height: 12, Width: 50})
	})
	if wrapped != dir+"/" {
		t.Errorf("Fselect wrapper = %q", wrapped)
	}
}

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

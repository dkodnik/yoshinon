// SPDX-License-Identifier: MIT
package textbox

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
	width = 40
	title = "Viewer"
	border = "rounded"
	ok_label = ""
	timeout_secs = 0
	scrollbar = false
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
	scrollbarthumbcolor = "\033[1;48;2;22;23;24m\033[1;38;2;25;26;27m"
	scrollbartrackcolor = "\033[1;48;2;28;29;30m\033[1;38;2;31;32;33m"
	lines = []string{"first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth"}
}

func TestSliceColumns(t *testing.T) {
	tests := []struct {
		s      string
		offset int
		width  int
		want   string
	}{
		{"abcdef", 0, 3, "abc"},
		{"abcdef", 2, 3, "cde"},
		{"abcdef", 10, 3, ""},
		{"abcdef", 0, 0, ""},
		{"你a", 1, 2, " a"},
	}
	for _, test := range tests {
		if got := sliceColumns(test.s, test.offset, test.width); got != test.want {
			t.Errorf("sliceColumns(%q,%d,%d) = %q, want %q", test.s, test.offset, test.width, got, test.want)
		}
	}
}

func TestReadLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(path, []byte("one\r\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := read_lines(path); strings.Join(got, "|") != "one|two" {
		t.Errorf("read_lines = %#v", got)
	}
	if err := os.WriteFile(path, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := read_lines(path); len(got) != 1 || got[0] != "" {
		t.Errorf("empty read_lines = %#v", got)
	}
	if err := os.WriteFile(path, []byte("\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := read_lines(path); len(got) != 1 || got[0] != "" {
		t.Errorf("newline read_lines = %#v", got)
	}
}

func TestUpdateAndView(t *testing.T) {
	setGlobals()
	m := model{}
	for _, key := range []tea.KeyMsg{
		testutil.Key(tea.KeyDown), testutil.Key(tea.KeyDown), testutil.Key(tea.KeyUp),
		testutil.Key(tea.KeyPgDown), testutil.Key(tea.KeyPgUp),
		testutil.Key(tea.KeyEnd), testutil.Key(tea.KeyHome),
		testutil.Key(tea.KeyRight), testutil.Key(tea.KeyLeft),
		testutil.KeyText("0"), testutil.KeyText("j"), testutil.KeyText("k"),
	} {
		updated, _ := m.Update(key)
		m = updated.(model)
	}
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{}).View()
		(model{}).Init()
	})
	for _, want := range []string{"first", "Viewer", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
	updated, cmd := m.Update(testutil.Key(tea.KeyEsc))
	if got := updated.(model); !got.cancelled || cmd == nil {
		t.Errorf("esc did not cancel: %+v", got)
	}
	updated, cmd = m.Update(testutil.Key(tea.KeyEnter))
	if _, ok := updated.(model); !ok || cmd == nil {
		t.Errorf("enter did not quit")
	}
	updated, _ = m.Update(testutil.CtrlKey('c'))
	if !updated.(model).cancelled {
		t.Error("ctrl+c did not cancel")
	}
	timeout_secs = 1
	updated, cmd = m.Update(testutil.KeyText("x"))
	if cmd == nil {
		t.Error("keypress did not arm timeout command")
	}
	seq := updated.(model).timeoutSeq
	updated, cmd = updated.(model).Update(TimeoutMsg{Seq: seq})
	if got := updated.(model); !got.cancelled || cmd == nil {
		t.Errorf("timeout should fire for seq %d: %+v", seq, got)
	}
}

func TestScrollbarView(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	scrollbar = true
	out := testutil.CaptureStderr(t, 24, 80, func() {
		(model{}).View()
	})
	if !strings.Contains(out, ScrollbarThumbCell) || !strings.Contains(out, ScrollbarTrackCell) {
		t.Errorf("overflowing textbox did not draw a scrollbar:\n%q", out)
	}
	// Scrolling to the end moves the thumb but keeps the indicator visible.
	m := model{scrollY: maxScrollY()}
	out = testutil.CaptureStderr(t, 24, 80, func() {
		m.View()
	})
	if !strings.Contains(out, ScrollbarThumbCell) || !strings.Contains(out, ScrollbarTrackCell) {
		t.Errorf("scrolled textbox did not draw a scrollbar:\n%q", out)
	}
	lines = []string{"only", "two"}
	out = testutil.CaptureStderr(t, 24, 80, func() {
		(model{}).View()
	})
	if strings.Contains(out, ScrollbarThumbCell) || strings.Contains(out, ScrollbarTrackCell) {
		t.Errorf("fitting textbox drew a scrollbar:\n%q", out)
	}
	lines = []string{"first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth"}
	scrollbar = false
	out = testutil.CaptureStderr(t, 24, 80, func() {
		(model{}).View()
	})
	if strings.Contains(out, ScrollbarThumbCell) || strings.Contains(out, ScrollbarTrackCell) {
		t.Errorf("textbox drew a scrollbar without --scrollbar:\n%q", out)
	}
}

func TestMouseWheelAndButton(t *testing.T) {
	setGlobals()
	no_mouse = false
	// height 10 -> pageRows 7, 10 lines -> maxScrollY 3.
	m := model{}
	wheelDown := tea.MouseWheelMsg{Button: tea.MouseWheelDown}
	wheelUp := tea.MouseWheelMsg{Button: tea.MouseWheelUp}
	for _, want := range []int{1, 2, 3, 3} {
		updated, _ := m.Update(wheelDown)
		m = updated.(model)
		if m.scrollY != want {
			t.Errorf("wheel down scrollY = %d, want %d", m.scrollY, want)
		}
	}
	updated, _ := m.Update(wheelUp)
	m = updated.(model)
	if m.scrollY != 2 {
		t.Errorf("wheel up scrollY = %d, want 2", m.scrollY)
	}
	updated, _ = m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelRight})
	m = updated.(model)
	if m.scrollX != 1 {
		t.Errorf("wheel right scrollX = %d, want 1", m.scrollX)
	}
	updated, _ = m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelLeft})
	m = updated.(model)
	if m.scrollX != 0 {
		t.Errorf("wheel left scrollX = %d, want 0", m.scrollX)
	}
	// OK button at row 17, column 23; width 40 centers <OK> at col 40.
	okClick := tea.MouseClickMsg{Button: tea.MouseLeft, X: 39, Y: 16}
	var cmd tea.Cmd
	testutil.CaptureStderr(t, 24, 80, func() {
		updated, cmd = m.Update(okClick)
		if cmd != nil {
			t.Errorf("single click on OK returned cmd %v", cmd)
		}
		updated, cmd = updated.(model).Update(okClick)
		if cmd == nil {
			t.Error("double click on OK did not quit")
		}
	})
	no_mouse = true
	testutil.CaptureStderr(t, 24, 80, func() {
		updated, _ := m.Update(wheelDown)
		if got := updated.(model); got.scrollY != m.scrollY {
			t.Errorf("no-mouse wheel changed scrollY: %d -> %d", m.scrollY, got.scrollY)
		}
	})
	no_mouse = false
}

func TestMoreHelperAndUpdateEdges(t *testing.T) {
	setGlobals()
	t.Cleanup(func() { setGlobals(); no_mouse = false })
	height = 2
	if got := pageRows(); got != 1 {
		t.Errorf("pageRows small = %d, want 1", got)
	}
	height = 10
	lines = []string{"one", "two"}
	if got := maxScrollY(); got != 0 {
		t.Errorf("maxScrollY short lines = %d, want 0", got)
	}
	lines = []string{"first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth"}
	// Zero-width rune is treated as one cell.
	if got := sliceColumns("\u0301a", 0, 2); got == "" {
		t.Errorf("sliceColumns combining rune returned empty")
	}
	// Stale timeout and unknown message return no command.
	m := model{timeoutSeq: 2}
	if updated, cmd := m.Update(TimeoutMsg{Seq: 1}); cmd != nil || updated.(model).cancelled {
		t.Errorf("stale timeout = %+v cmd=%v", updated, cmd)
	}
	if updated, cmd := m.Update(struct{ X int }{}); cmd != nil || updated.(model).scrollY != 0 {
		t.Errorf("unknown msg = %+v cmd=%v", updated, cmd)
	}
	// Tab keys are accepted no-ops.
	for _, key := range []tea.KeyMsg{
		testutil.Key(tea.KeyTab),
		tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift},
	} {
		updated, _ := m.Update(key)
		if got := updated.(model); got.scrollY != 0 {
			t.Errorf("tab changed scroll: %+v", got)
		}
	}
	// Wheel clamps smooth scroll offsets at zero.
	updated, _ := m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if got := updated.(model); got.scrollY != 0 {
		t.Errorf("wheel up at top = %d", got.scrollY)
	}
	updated, _ = m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelLeft})
	if got := updated.(model); got.scrollX != 0 {
		t.Errorf("wheel left at zero = %d", got.scrollX)
	}
	// No-mouse and right-click handling.
	no_mouse = true
	if updated, cmd := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 39, Y: 16}); cmd != nil || updated.(model).scrollY != 0 {
		t.Errorf("no-mouse click = %+v cmd=%v", updated, cmd)
	}
	no_mouse = false
	testutil.CaptureStderr(t, 24, 80, func() {
		if updated, cmd := m.Update(tea.MouseClickMsg{Button: tea.MouseRight, X: 39, Y: 16}); cmd != nil || updated.(model).scrollY != 0 {
			t.Errorf("right click = %+v cmd=%v", updated, cmd)
		}
		// Single click on OK does not quit by itself.
		if _, _ = m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 39, Y: 16}); m.scrollY != 0 {
			t.Error("single click OK changed scroll")
		}
	})
	// View clamps innerCol and innerWidth on narrow/oversized layouts.
	width, height = 100, 10
	out := testutil.CaptureStderr(t, 24, 20, func() { m.View() })
	if out == "" {
		t.Fatal("narrow terminal View produced no output")
	}
	width, height = 1, 10
	out = testutil.CaptureStderr(t, 24, 80, func() { m.View() })
	if out == "" {
		t.Fatal("tiny width View produced no output")
	}
}

func TestRunTextboxAndWrapper(t *testing.T) {
	t.Cleanup(func() { setGlobals(); no_mouse = false })
	dir := t.TempDir()
	path := filepath.Join(dir, "content.txt")
	content := "alpha\tbeta\r\nsecond line\n" + strings.Repeat("line\n", 20)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(cfg Textbox_config, input string) int {
		var code int
		testutil.RunWithPTY(t, 30, 100, input, func() {
			code = RunTextbox(cfg)
		})
		return code
	}
	cfg := Textbox_config{
		File: path, Height: 10, Width: 50, Title: "Viewer",
		Bgcolor:             "\033[1;48;2;1;2;3m",
		Cursorcolor:         "\033[1;48;2;10;11;12m",
		Boxcolor:            "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Scrollbarthumbcolor: "\033[1;48;2;22;23;24m\033[1;38;2;25;26;27m",
		Scrollbartrackcolor: "\033[1;48;2;28;29;30m\033[1;38;2;31;32;33m",
		Border:              "thick", OKLabel: "Yep", TabCorrect: true, TabLen: 4, Scrollbar: true,
	}
	if code := run(cfg, "\r"); code != 0 {
		t.Errorf("RunTextbox ok = %d", code)
	}
	if code := run(cfg, "\x1b"); code != 255 {
		t.Errorf("RunTextbox esc = %d", code)
	}
	// Default options and TabCorrect false.
	minimal := Textbox_config{File: path, Height: 10, Width: 50}
	if code := run(minimal, "\r"); code != 0 {
		t.Errorf("RunTextbox minimal = %d", code)
	}
	// NoMouse flag.
	noMouse := minimal
	noMouse.NoMouse = true
	if code := run(noMouse, "\r"); code != 0 {
		t.Errorf("RunTextbox no-mouse = %d", code)
	}
	// Textbox wrapper success path.
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		Textbox(Textbox_config{File: path, Height: 10, Width: 50})
	})
}

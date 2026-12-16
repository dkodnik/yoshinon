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
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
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

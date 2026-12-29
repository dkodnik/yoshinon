// SPDX-License-Identifier: MIT
package ui

import (
	"os"
	"testing"
	"time"

	"golang.org/x/sys/unix"
	"yoshinon/internal/testutil"
)

func TestNewProgramWithInputAndTimeoutCmd(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	if p := NewProgram(noopModel{}, reader); p == nil {
		t.Fatal("NewProgram with input returned nil")
	}

	if cmd := TimeoutCmd(0, 0); cmd != nil {
		t.Error("TimeoutCmd(0) returned non-nil")
	}
	if cmd := TimeoutCmd(-3, 1); cmd != nil {
		t.Error("TimeoutCmd(-3) returned non-nil")
	}
	cmd := TimeoutCmd(1, 7)
	if cmd == nil {
		t.Fatal("TimeoutCmd(1) returned nil")
	}
	start := time.Now()
	msg, ok := cmd().(TimeoutMsg)
	if !ok || msg.Seq != 7 {
		t.Errorf("TimeoutCmd produced %#v", msg)
	}
	if elapsed := time.Since(start); elapsed < 500*time.Millisecond {
		t.Errorf("TimeoutCmd fired too early: %v", elapsed)
	}
}

func TestClampButtonIndexAndRenderButtonsEdges(t *testing.T) {
	cases := []struct{ index, count, want int }{
		{0, 0, 0}, {5, -1, 0}, {-1, 3, 0}, {0, 3, 0}, {2, 3, 2}, {9, 3, 2},
	}
	for _, tc := range cases {
		if got := ClampButtonIndex(tc.index, tc.count); got != tc.want {
			t.Errorf("ClampButtonIndex(%d,%d) = %d, want %d", tc.index, tc.count, got, tc.want)
		}
	}
	if got := RenderButtons(40, nil, 0, "", ""); got != "" {
		t.Errorf("RenderButtons with no labels = %q", got)
	}
}

func TestListNavigationEdgeCases(t *testing.T) {
	cases := []struct {
		name                     string
		cursor, pos, delta, n, h int
	}{
		{"cursor past end", 10, 0, -1, 5, 3},
		{"negative position", 2, -4, 0, 5, 3},
		{"position past height", 2, 9, 0, 5, 3},
		{"position past height near start", 1, 9, 0, 5, 3},
		{"negative position large cursor", 4, -2, 0, 5, 3},
		{"negative position small cursor", 0, -5, 0, 5, 3},
		{"large height", 0, 0, 1, 3, 10},
		{"last window stale position", 9, 9, 0, 10, 3},
		{"past end clamp", 4, 0, 5, 5, 2},
		{"before start clamp", 1, 0, -5, 5, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, p := MoveListCursor(tc.cursor, tc.pos, tc.delta, tc.n, tc.h)
			if c < 0 || c >= tc.n || p < 0 {
				t.Errorf("MoveListCursor = (%d,%d) out of range", c, p)
			}
		})
	}

	rows := []string{"Alpha", "Bravo"}
	for _, cursor := range []int{-1, 5} {
		got, ok := FindListHotkey(cursor, 2, 'a', func(i int) string { return rows[i] })
		if !ok || got != 0 {
			t.Errorf("FindListHotkey invalid cursor %d = (%d,%v), want (0,true)", cursor, got, ok)
		}
	}
}

func TestScrollListOutOfRangeInputs(t *testing.T) {
	cases := []struct {
		cursor, position, delta, count, height int
	}{
		{-3, 0, 1, 5, 3},
		{9, 0, -1, 5, 3},
		{2, -2, 1, 5, 3},
		{2, 9, -1, 5, 3},
	}
	for _, tc := range cases {
		cursor, position := ScrollList(tc.cursor, tc.position, tc.delta, tc.count, tc.height)
		if cursor < 0 || cursor >= tc.count || position < 0 || position >= tc.height {
			t.Errorf("ScrollList(%d,%d) = (%d,%d) out of range", tc.cursor, tc.position, cursor, position)
		}
	}
}

func withNonTTYStderr(t *testing.T, fn func()) (panicked any) {
	t.Helper()
	saved, err := unix.Dup(2)
	if err != nil {
		t.Fatal(err)
	}
	devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		unix.Close(saved)
		t.Fatal(err)
	}
	if err := unix.Dup2(int(devnull.Fd()), 2); err != nil {
		unix.Close(saved)
		devnull.Close()
		t.Fatal(err)
	}
	defer func() {
		_ = unix.Dup2(saved, 2)
		_ = unix.Close(saved)
		_ = devnull.Close()
	}()
	defer func() { panicked = recover() }()
	fn()
	return nil
}

func TestStderrIoctlPanicsWithoutTerminal(t *testing.T) {
	cases := map[string]func(){
		"Draw_borders": func() { Draw_borders("", "", "rounded", 5, 20) },
		"Show_message": func() { Show_message("hi", "t", "", 20, 5) },
		"ShowItemHelp": func() { ShowItemHelp("hi", "", "") },
		"TermSize":     func() { TermSize() },
	}
	for name, fn := range cases {
		t.Run(name, func(t *testing.T) {
			if panicked := withNonTTYStderr(t, fn); panicked == nil {
				t.Errorf("%s did not panic without a terminal", name)
			}
		})
	}
}

func TestWrapTextSpaceRemainder(t *testing.T) {
	// Exercise wrapping where the current line contains a space and the
	// remainder after that space is carried to the next line.
	lines := wrap_text("ab cdefgh", 4)
	for _, line := range lines {
		if Width(line) > 4 {
			t.Errorf("line %q wider than 4", line)
		}
	}
	lines = wrap_text("aaa bbb ccc", 5)
	for _, line := range lines {
		if Width(line) > 5 {
			t.Errorf("line %q wider than 5", line)
		}
	}
}

func TestTermSizeAndShowItemHelpNarrow(t *testing.T) {
	var rows, cols int
	testutil.CaptureStderr(t, 24, 80, func() {
		rows, cols = TermSize()
	})
	if rows != 24 || cols != 80 {
		t.Errorf("TermSize() = (%d,%d), want (24,80)", rows, cols)
	}
	out := testutil.CaptureStderr(t, 0, 10, func() {
		ShowItemHelp("help", "", "")
	})
	if out != "" {
		t.Errorf("ShowItemHelp with zero rows wrote %q", out)
	}
}

func TestWrapTextWideRemainder(t *testing.T) {
	lines := wrap_text(" abc界", 4)
	if len(lines) == 0 {
		t.Fatal("wrap_text returned no lines")
	}
	for _, line := range lines {
		if Width(line) > 4 {
			t.Errorf("line %q wider than 4", line)
		}
	}
}

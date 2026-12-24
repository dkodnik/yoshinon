// SPDX-License-Identifier: MIT

package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
)

func TestMouseTrackingSequences(t *testing.T) {
	out := testutil.CaptureStderr(t, 24, 80, func() {
		EnableMouse(false)
		DisableMouse(false)
	})
	if !strings.Contains(out, "\033[?1002h") || !strings.Contains(out, "\033[?1006h") {
		t.Errorf("enabling mouse did not emit tracking sequences: %q", out)
	}
	for _, seq := range []string{"\033[?1002l", "\033[?1003l", "\033[?1006l"} {
		if !strings.Contains(out, seq) {
			t.Errorf("disabling mouse did not emit %q: %q", seq, out)
		}
	}

	out = testutil.CaptureStderr(t, 24, 80, func() {
		EnableMouse(true)
		DisableMouse(true)
	})
	if out != "" {
		t.Errorf("--no-mouse emitted tracking sequences: %q", out)
	}
}

func TestHitRect(t *testing.T) {
	// ANSI (row=10, col=5) with height 3 and width 4 covers rows 10..12
	// and columns 5..8, which are 0-based x 4..7 and y 9..11.
	tests := []struct {
		name                  string
		row, col, height, wid int
		x, y                  int
		want                  bool
	}{
		{"top-left", 10, 5, 3, 4, 4, 9, true},
		{"bottom-right", 10, 5, 3, 4, 7, 11, true},
		{"left outside", 10, 5, 3, 4, 3, 10, false},
		{"right outside", 10, 5, 3, 4, 8, 10, false},
		{"top outside", 10, 5, 3, 4, 5, 8, false},
		{"bottom outside", 10, 5, 3, 4, 5, 12, false},
		{"zero height", 10, 5, 0, 4, 4, 9, false},
		{"zero width", 10, 5, 3, 0, 4, 9, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := HitRect(test.row, test.col, test.height, test.wid, test.x, test.y); got != test.want {
				t.Errorf("HitRect = %v, want %v", got, test.want)
			}
		})
	}
}

func TestHitButtonMatchesRenderButtons(t *testing.T) {
	cases := []struct {
		name      string
		width     int
		labels    []string
		buttonRow int
		buttonCol int
	}{
		{"single", 40, []string{"<OK>"}, 16, 23},
		{"two", 40, []string{"<OK>", "<Cancel>"}, 16, 23},
		{"extra and unicode", 50, []string{"<OK>", "<Extra>", "<Отмена>"}, 18, 18},
		{"tight", 12, []string{"<OK>", "<Cancel>"}, 5, 2},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			rendered := RenderButtons(test.width, test.labels, -1, "", "")
			offset := 0
			for i, label := range test.labels {
				idx := strings.Index(rendered[offset:], label)
				if idx < 0 {
					t.Fatalf("label %q missing from RenderButtons output %q", label, rendered)
				}
				start := Width(rendered[:offset+idx])
				for _, dx := range []int{0, Width(label) - 1} {
					x := test.buttonCol - 1 + start + dx
					if got := HitButton(test.width, test.labels, test.buttonRow, test.buttonCol, x, test.buttonRow-1); got != i {
						t.Errorf("click at label %d offset %d: HitButton = %d, want %d", i, dx, got, i)
					}
				}
				offset += idx + len(label)
				// The space immediately before a later label must not hit it.
				if i+1 < len(test.labels) {
					if next := strings.Index(rendered[offset:], test.labels[i+1]); next > 0 {
						gapX := test.buttonCol - 1 + Width(rendered[:offset]) + next - 1
						if got := HitButton(test.width, test.labels, test.buttonRow, test.buttonCol, gapX, test.buttonRow-1); got != -1 {
							t.Errorf("gap click hit button %d", got)
						}
					}
				}
			}
			if got := HitButton(test.width, test.labels, test.buttonRow, test.buttonCol, test.buttonCol-2, test.buttonRow-1); got != -1 {
				t.Errorf("click left of buttons hit %d", got)
			}
			if got := HitButton(test.width, test.labels, test.buttonRow, test.buttonCol, test.buttonCol-1, test.buttonRow); got != -1 {
				t.Errorf("click on next row hit %d", got)
			}
		})
	}
	if got := HitButton(40, nil, 16, 3, 3, 15); got != -1 {
		t.Errorf("HitButton with no labels = %d, want -1", got)
	}
}

func TestWheelDirection(t *testing.T) {
	tests := []struct {
		button tea.MouseButton
		dx, dy int
	}{
		{tea.MouseWheelUp, 0, -1},
		{tea.MouseWheelDown, 0, 1},
		{tea.MouseWheelLeft, -1, 0},
		{tea.MouseWheelRight, 1, 0},
		{tea.MouseLeft, 0, 0},
	}
	for _, test := range tests {
		dx, dy := WheelDirection(tea.MouseWheelMsg{Button: test.button})
		if dx != test.dx || dy != test.dy {
			t.Errorf("WheelDirection(%v) = (%d,%d), want (%d,%d)", test.button, dx, dy, test.dx, test.dy)
		}
	}
}

func TestClickTracker(t *testing.T) {
	var c ClickTracker
	click := func(button tea.MouseButton, x, y int) bool {
		return c.Click(tea.MouseClickMsg{Button: button, X: x, Y: y})
	}
	if click(tea.MouseLeft, 5, 6) {
		t.Error("first click reported as double")
	}
	if !click(tea.MouseLeft, 5, 6) {
		t.Error("second click at same cell was not a double click")
	}
	if click(tea.MouseLeft, 5, 7) {
		t.Error("click at a different cell was a double click")
	}
	if click(tea.MouseLeft, 5, 7) == false {
		t.Error("repeated click at new cell was not a double click")
	}
	if click(tea.MouseRight, 5, 7) {
		t.Error("right click reported as double")
	}
	if click(tea.MouseLeft, 5, 7) == false {
		t.Error("right click disturbed the tracked left click")
	}
	// A zero Button is accepted as a synthetic left click.
	var synthetic ClickTracker
	if synthetic.Click(tea.MouseClickMsg{X: 1, Y: 2}) || !synthetic.Click(tea.MouseClickMsg{X: 1, Y: 2}) {
		t.Error("synthetic mouse message did not double-click")
	}
	// Clicks farther apart than DoubleClickInterval are separate.
	c.Last = time.Now().Add(-DoubleClickInterval - time.Second)
	if click(tea.MouseLeft, 5, 7) {
		t.Error("expired click was treated as double")
	}
}

func TestHitListRowAndScrollList(t *testing.T) {
	// List at ANSI row 10, col 5, height 3, width 8, window start 2.
	if got := HitListRow(10, 5, 3, 8, 2, 10, 4, 9); got != 2 {
		t.Errorf("first row click = %d, want 2", got)
	}
	if got := HitListRow(10, 5, 3, 8, 2, 10, 11, 11); got != 4 {
		t.Errorf("last row click = %d, want 4", got)
	}
	if got := HitListRow(10, 5, 3, 8, 2, 10, 3, 9); got != -1 {
		t.Errorf("outside click = %d, want -1", got)
	}
	if got := HitListRow(10, 5, 3, 8, 2, 4, 5, 11); got != -1 {
		t.Errorf("blank row click past count = %d, want -1", got)
	}
	if got := ListVisibleStart(5, 2); got != 3 {
		t.Errorf("ListVisibleStart(5,2) = %d, want 3", got)
	}
	if got := ListVisibleStart(1, 2); got != 0 {
		t.Errorf("ListVisibleStart(1,2) = %d, want 0", got)
	}

	cursor, position := ScrollList(0, 0, 1, 5, 3)
	if cursor != 1 || position != 1 {
		t.Errorf("scroll down = (%d,%d), want (1,1)", cursor, position)
	}
	cursor, position = ScrollList(4, 2, 1, 5, 3)
	if cursor != 4 || position != 2 {
		t.Errorf("scroll down at end = (%d,%d), want (4,2)", cursor, position)
	}
	cursor, position = ScrollList(4, 2, -1, 5, 3)
	if cursor != 3 || position != 1 {
		t.Errorf("scroll up = (%d,%d), want (3,1)", cursor, position)
	}
	cursor, position = ScrollList(0, 0, -1, 5, 3)
	if cursor != 0 || position != 0 {
		t.Errorf("scroll up at start = (%d,%d), want (0,0)", cursor, position)
	}
	cursor, position = ScrollList(3, 1, 0, 5, 3)
	if cursor != 3 || position != 1 {
		t.Errorf("zero scroll = (%d,%d), want (3,1)", cursor, position)
	}
	cursor, position = ScrollList(3, 1, 1, 0, 3)
	if cursor != 3 || position != 1 {
		t.Errorf("empty list scroll = (%d,%d), want (3,1)", cursor, position)
	}
}

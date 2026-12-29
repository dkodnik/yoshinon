// SPDX-License-Identifier: MIT

package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestLayoutButtonRowMatchesRenderAndHit(t *testing.T) {
	cases := []struct {
		name   string
		width  int
		labels []string
		x, y   int
	}{
		{"single", 40, []string{"<OK>"}, 22, 15},
		{"two", 40, []string{"<Yes>", "<No>"}, 22, 15},
		{"extra unicode", 50, []string{"<OK>", "<Extra>", "<Отмена>"}, 2, 18},
		{"tight", 12, []string{"<OK>", "<Cancel>"}, 2, 5},
		{"empty", 40, nil, 22, 15},
	}
	p := testPalette()
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			row := LayoutButtonRow(test.x, test.y, test.width, test.labels)
			if len(row.Labels) != len(test.labels) {
				t.Fatalf("labels = %d, want %d", len(row.Labels), len(test.labels))
			}
			if len(test.labels) == 0 {
				if row.Hit(test.x, test.y) != -1 {
					t.Error("empty row hit a button")
				}
				if RenderButtons(test.width, test.labels, 0, p) != "" {
					t.Error("RenderButtons with no labels was not empty")
				}
				return
			}
			for i, label := range row.Labels {
				if label.Label != test.labels[i] {
					t.Errorf("label %d = %q, want %q", i, label.Label, test.labels[i])
				}
				for _, x := range []int{label.Rect.X, label.Rect.Right() - 1} {
					if got := row.Hit(x, test.y); got != i {
						t.Errorf("click at label %d x=%d hit %d", i, x, got)
					}
				}
				if row.Hit(label.Rect.X-1, test.y) == i || row.Hit(label.Rect.Right(), test.y) == i {
					t.Errorf("click outside label %d hit it", i)
				}
			}
			if row.Hit(test.x, test.y-1) != -1 || row.Hit(test.x, test.y+1) != -1 {
				t.Error("click on another row hit a button")
			}
			// Rendering uses the exact same rectangles and focus style.
			c := NewCanvas(80, 25)
			row.DrawActive(c, p, 0)
			styled := c.String()
			if !strings.Contains(styled, string(p.Cursor)+test.labels[0]) {
				t.Errorf("active label not drawn in cursor style: %q", styled)
			}
			if len(test.labels) > 1 && !strings.Contains(styled, string(p.Box)+test.labels[1]) {
				t.Errorf("inactive label not drawn in box style: %q", styled)
			}
			plain := strings.Join(c.Plain(), "\n")
			for _, label := range test.labels {
				if !strings.Contains(plain, label) {
					t.Errorf("rendered canvas missing %q", label)
				}
			}
			if text := RenderButtons(test.width, test.labels, 0, p); !strings.Contains(stripANSI(text), test.labels[0]) {
				t.Errorf("RenderButtons missing active label: %q", text)
			}
		})
	}
}

func TestButtonFocusAndClamp(t *testing.T) {
	tests := []struct {
		active, count int
		key           string
		want          int
		ok            bool
	}{
		{0, 3, "tab", 1, true}, {2, 3, "tab", 0, true}, {2, 3, "shift+tab", 1, true},
		{0, 3, "shift+tab", 2, true}, {1, 3, "right", 2, true}, {2, 3, "right", 2, true},
		{1, 3, "left", 0, true}, {0, 3, "left", 0, true}, {0, 3, "down", 1, true},
		{0, 3, "up", 0, true}, {3, 3, "left", 1, true}, {-4, 3, "right", 1, true},
		{1, 3, "x", 1, false}, {0, 1, "tab", 0, true}, {0, 0, "tab", 0, false},
	}
	for _, test := range tests {
		got, ok := MoveButtonFocus(test.active, test.count, test.key)
		if got != test.want || ok != test.ok {
			t.Errorf("MoveButtonFocus(%d,%d,%q) = (%d,%v), want (%d,%v)",
				test.active, test.count, test.key, got, ok, test.want, test.ok)
		}
	}
	if ClampButtonIndex(5, 3) != 2 || ClampButtonIndex(-2, 3) != 0 || ClampButtonIndex(4, 0) != 0 {
		t.Error("ClampButtonIndex is wrong")
	}
	if ClipStyledLabel("abcdef", 3) != "abc" || ClipStyledLabel("abc", 0) != "" || ClipStyledLabel("你好", 2) != "你" {
		t.Error("ClipStyledLabel is wrong")
	}
}

func TestScrollbarLayoutAndDraw(t *testing.T) {
	tests := []struct {
		name                   string
		total, visible, off, h int
		wantStart, wantLen     int
	}{
		{"overflow start", 10, 5, 0, 5, 0, 2}, {"overflow middle", 10, 5, 2, 5, 1, 2},
		{"overflow end", 10, 5, 5, 5, 3, 2}, {"offset clamped high", 10, 5, 99, 5, 3, 2},
		{"offset clamped low", 10, 5, -3, 5, 0, 2}, {"fits", 5, 5, 0, 5, 0, 0},
		{"fits with room", 3, 5, 0, 5, 0, 0}, {"tiny thumb", 100, 1, 0, 5, 0, 1},
		{"tiny thumb bottom", 100, 1, 99, 5, 4, 1}, {"track smaller than thumb", 6, 5, 1, 2, 1, 1},
		{"bad total", 0, 5, 0, 5, 0, 0}, {"bad visible", 10, 0, 0, 5, 0, 0},
		{"bad track", 10, 5, 0, 0, 0, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			start, length := ScrollbarThumb(test.total, test.visible, test.off, test.h)
			if start != test.wantStart || length != test.wantLen {
				t.Errorf("ScrollbarThumb = (%d,%d), want (%d,%d)", start, length, test.wantStart, test.wantLen)
			}
			bar := LayoutScrollbar(Rect{X: 3, Y: 4, Width: 1, Height: test.h}, test.total, test.visible, test.off)
			if bar.Start != test.wantStart || bar.Length != test.wantLen {
				t.Errorf("LayoutScrollbar = (%d,%d)", bar.Start, bar.Length)
			}
		})
	}
	p := testPalette()
	c := NewCanvas(10, 12)
	LayoutScrollbar(Rect{X: 6, Y: 2, Width: 1, Height: 5}, 10, 5, 0).Draw(c, p.ScrollThumb, p.ScrollTrack)
	rows := c.Plain()
	for row := 2; row < 7; row++ {
		want := ScrollbarTrackCell
		if row == 2 || row == 3 {
			want = ScrollbarThumbCell
		}
		if !strings.HasPrefix(rows[row], strings.Repeat(" ", 6)+want) {
			t.Errorf("scrollbar row %d = %q, want %q", row, rows[row], want)
		}
	}
	if got := strings.Count(c.String(), string(p.ScrollThumb)); got != 2 {
		t.Errorf("thumb style used %d times, want 2", got)
	}
	empty := NewCanvas(4, 4)
	LayoutScrollbar(Rect{X: 0, Y: 0, Width: 1, Height: 4}, 4, 4, 0).Draw(empty, p.ScrollThumb, p.ScrollTrack)
	if strings.Contains(strings.Join(empty.Plain(), ""), ScrollbarThumbCell) {
		t.Error("scrollbar drew when content fit")
	}
	if (LayoutScrollbar(Rect{X: 0, Y: 0, Width: 1, Height: -1}, 10, 2, 0)).Length != 0 {
		t.Error("negative track height produced a thumb")
	}
}

func TestWrapTextClipAndCenterX(t *testing.T) {
	tests := []struct {
		text  string
		width int
		want  []string
	}{
		{"hello world", 5, []string{"hello", "world"}},
		{"hello world", 20, []string{"hello world"}},
		{"abcdef", 3, []string{"abc", "def"}},
		{"你好世界", 4, []string{"你好", "世界"}},
		{"a\nb", 10, []string{"a", "b"}},
		{"one two three", 7, []string{"one two", "three"}},
		{"", 3, []string{""}},
	}
	for _, test := range tests {
		got := WrapText(test.text, test.width)
		if len(got) != len(test.want) {
			t.Errorf("WrapText(%q,%d) = %#v, want %#v", test.text, test.width, got, test.want)
			continue
		}
		for i := range got {
			if got[i] != test.want[i] {
				t.Errorf("WrapText(%q,%d) = %#v, want %#v", test.text, test.width, got, test.want)
			}
		}
	}
	text := "The quick brown fox 跳过了 the lazy dog"
	lines := WrapText(text, 8)
	if strings.Join(strings.Fields(strings.Join(lines, " ")), " ") != strings.Join(strings.Fields(text), " ") {
		t.Fatalf("wrapped text lost content: %#v", lines)
	}
	for _, line := range lines {
		if Width(line) > 8 {
			t.Errorf("line %q wider than 8", line)
		}
	}
	clipTests := []struct {
		text  string
		width int
		want  string
	}{
		{"alpha", 10, "alpha"}, {"alpha", 5, "alpha"}, {"alpha", 3, "alp"}, {"alpha", 0, ""},
		{"alpha", -3, ""}, {"你好世界", 5, "你好"}, {"", 4, ""},
	}
	for _, test := range clipTests {
		if got := Clip(test.text, test.width); got != test.want {
			t.Errorf("Clip(%q,%d) = %q, want %q", test.text, test.width, got, test.want)
		}
	}
	if CenterX(80, 5) != 39 || Width("a你好b") != 6 {
		t.Error("CenterX or Width is wrong")
	}
}

func TestClickTrackerWheelAndHitHelpers(t *testing.T) {
	now := time.Unix(1000, 0)
	c := ClickTracker{Now: func() time.Time { return now }}
	if c.Click(tea.MouseClickMsg{Button: tea.MouseLeft, X: 5, Y: 6}) {
		t.Error("first click was double")
	}
	if !c.Click(tea.MouseClickMsg{Button: tea.MouseLeft, X: 5, Y: 6}) {
		t.Error("second click was not double")
	}
	if c.Click(tea.MouseClickMsg{Button: tea.MouseLeft, X: 5, Y: 7}) {
		t.Error("click at another cell was double")
	}
	if c.Click(tea.MouseClickMsg{Button: tea.MouseRight, X: 5, Y: 7}) {
		t.Error("right click was double")
	}
	// A right click does not disturb the remembered left click.
	if !c.Click(tea.MouseClickMsg{Button: tea.MouseLeft, X: 5, Y: 7}) {
		t.Error("right click disturbed tracked left click")
	}
	now = now.Add(DoubleClickInterval + time.Second)
	if c.Click(tea.MouseClickMsg{Button: tea.MouseLeft, X: 5, Y: 7}) {
		t.Error("expired click was double")
	}
	var synthetic ClickTracker
	if synthetic.Click(tea.MouseClickMsg{X: 1, Y: 2}) || !synthetic.Click(tea.MouseClickMsg{X: 1, Y: 2}) {
		t.Error("synthetic click was not double")
	}
	if !IsLeftClick(tea.MouseClickMsg{Button: tea.MouseNone}) || IsLeftClick(tea.MouseClickMsg{Button: tea.MouseRight}) {
		t.Error("IsLeftClick is wrong")
	}

	wheelTests := []struct {
		button tea.MouseButton
		dx, dy int
	}{
		{tea.MouseWheelUp, 0, -1}, {tea.MouseWheelDown, 0, 1}, {tea.MouseWheelLeft, -1, 0},
		{tea.MouseWheelRight, 1, 0}, {tea.MouseLeft, 0, 0},
	}
	for _, test := range wheelTests {
		dx, dy := WheelDirection(tea.MouseWheelMsg{Button: test.button})
		if dx != test.dx || dy != test.dy {
			t.Errorf("WheelDirection(%v) = (%d,%d)", test.button, dx, dy)
		}
	}

	r := Rect{X: 5, Y: 10, Width: 8, Height: 3}
	if !HitRect(r, 5, 10) || HitRect(r, 5, 9) || HitRect(r, 13, 10) {
		t.Error("HitRect is wrong")
	}
	if got := HitListRow(r, 2, 10, 5, 10); got != 2 {
		t.Errorf("first list row = %d", got)
	}
	if got := HitListRow(r, 2, 10, 12, 12); got != 4 {
		t.Errorf("last list row = %d", got)
	}
	if HitListRow(r, 2, 10, 4, 10) != -1 || HitListRow(r, 2, 4, 5, 12) != -1 {
		t.Error("HitListRow accepted an outside or blank row")
	}
}

func TestTimeoutCmd(t *testing.T) {
	if TimeoutCmd(0, 1) != nil || TimeoutCmd(-3, 1) != nil {
		t.Error("disabled timeout returned a command")
	}
	if TimeoutCmd(1, 4) == nil {
		t.Error("enabled timeout returned nil")
	}
}

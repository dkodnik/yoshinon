// SPDX-License-Identifier: MIT

package tui

import "testing"

func TestFitSize(t *testing.T) {
	tests := []struct {
		name          string
		rows, cols    int
		height, width int
		wantH, wantW  int
		wantOK        bool
	}{
		{"fits", 24, 80, 8, 40, 8, 40, true},
		{"clamps height", 10, 80, 20, 40, 6, 40, true},
		{"clamps width", 24, 20, 8, 80, 8, 16, true},
		{"clamps both", 10, 20, 20, 80, 6, 16, true},
		{"minimum box", 24, 80, 0, -5, 1, 1, true},
		{"minimum terminal", MinTermRows, MinTermCols, 20, 80, MinTermRows - 4, MinTermCols - 4, true},
		{"too few rows", MinTermRows - 1, 80, 8, 40, 0, 0, false},
		{"too few cols", 24, MinTermCols - 1, 8, 40, 0, 0, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			height, width, ok := FitSize(test.rows, test.cols, test.height, test.width)
			if ok != test.wantOK || height != test.wantH || width != test.wantW {
				t.Errorf("FitSize = (%d,%d,%v), want (%d,%d,%v)", height, width, ok, test.wantH, test.wantW, test.wantOK)
			}
		})
	}
}

func TestFitListHeight(t *testing.T) {
	tests := []struct{ height, list, want int }{
		{24, 5, 5}, {10, 10, 6}, {6, 5, 2}, {5, 5, 1}, {3, 5, 1}, {12, -1, 0}, {12, 0, 0},
	}
	for _, test := range tests {
		if got := FitListHeight(test.height, test.list); got != test.want {
			t.Errorf("FitListHeight(%d,%d) = %d, want %d", test.height, test.list, got, test.want)
		}
	}
}

func TestNewLayoutMatchesLegacyPositions(t *testing.T) {
	layout, ok := NewLayout(Size{Width: 80, Height: 24}, 8, 40)
	if !ok {
		t.Fatal("NewLayout rejected a large terminal")
	}
	if layout.Box != (Rect{20, 8, 42, 10}) {
		t.Errorf("Box = %v, want (20,8 42x10)", layout.Box)
	}
	if layout.Inner != (Rect{21, 9, 40, 8}) {
		t.Errorf("Inner = %v, want (21,9 40x8)", layout.Inner)
	}
	if layout.TitleY != 8 || layout.MessageY != 10 || layout.ButtonX != 22 || layout.ButtonY != 15 || layout.ButtonWidth != 40 {
		t.Errorf("unexpected anchors: %+v", layout)
	}
	if layout.Help != (Rect{0, 23, 80, 1}) {
		t.Errorf("Help = %v", layout.Help)
	}
	if got := layout.ListRect(5, 20); got != (Rect{31, 11, 20, 5}) {
		t.Errorf("ListRect = %v, want (31,11 20x5)", got)
	}
}

func TestNewLayoutAtMinimumSize(t *testing.T) {
	layout, ok := NewLayout(Size{Width: 20, Height: 9}, 20, 80)
	if !ok {
		t.Fatal("NewLayout rejected the minimum size")
	}
	if layout.Box != (Rect{2, 2, 18, 7}) {
		t.Errorf("Box = %v, want (2,2 18x7)", layout.Box)
	}
	if layout.Inner != (Rect{3, 3, 16, 5}) {
		t.Errorf("Inner = %v, want (3,3 16x5)", layout.Inner)
	}
	if layout.ButtonX != 4 || layout.ButtonY != 6 || layout.Help.Y != 8 {
		t.Errorf("unexpected minimum anchors: %+v", layout)
	}
	for _, size := range []Size{{Width: 19, Height: 9}, {Width: 20, Height: 8}, {Width: 0, Height: 0}} {
		if _, ok := NewLayout(size, 8, 40); ok {
			t.Errorf("NewLayout(%+v) succeeded below the minimum", size)
		}
	}
}

func TestRectGeometry(t *testing.T) {
	r := Rect{X: 2, Y: 3, Width: 4, Height: 5}
	if r.Right() != 6 || r.Bottom() != 8 || r.Empty() {
		t.Fatalf("bad rect extents: %+v", r)
	}
	for _, test := range []struct {
		x, y int
		want bool
	}{
		{2, 3, true}, {5, 7, true}, {1, 3, false}, {6, 3, false}, {2, 2, false}, {2, 8, false},
	} {
		if got := r.Contains(test.x, test.y); got != test.want {
			t.Errorf("Contains(%d,%d) = %v, want %v", test.x, test.y, got, test.want)
		}
	}
	if (Rect{}).Empty() != true || (Rect{Height: -1}).Contains(0, 0) {
		t.Error("empty rectangle checks failed")
	}
	if got := Clamp(9, 0, 3); got != 3 {
		t.Errorf("Clamp = %d", got)
	}
	if got := Clamp(-1, 2, 0); got != 2 {
		t.Errorf("Clamp with inverted range = %d, want low", got)
	}
	if got := Repeat("ab", 3); got != "ababab" {
		t.Errorf("Repeat = %q", got)
	}
	if Repeat("x", 0) != "" || Repeat("", 4) != "" {
		t.Error("Repeat should collapse empty or zero input")
	}
	if (Size{Width: 19, Height: 9}).ScreenTooSmall() != true || (Size{Width: 20, Height: 9}).ScreenTooSmall() {
		t.Error("ScreenTooSmall is wrong")
	}
}

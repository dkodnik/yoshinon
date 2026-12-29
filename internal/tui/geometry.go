// SPDX-License-Identifier: MIT

// Package tui contains the pure Bubble Tea-native building blocks used by
// yoshinon's version 2 dialogs: screen layout, canvas rendering, frames,
// button rows, scrollbars, item-help lines, click tracking and program setup.
//
// Everything in this package is independent of terminal I/O: models compose
// the returned strings into tea.View.Content and let Bubble Tea render them.
package tui

import (
	"fmt"
	"strings"
)

const (
	// MinTermRows and MinTermCols are the smallest terminal dimensions in
	// which a dialog can be drawn legibly.
	MinTermRows = 9
	MinTermCols = 20
)

// Size is a width/height pair in terminal cells.
type Size struct {
	Width  int
	Height int
}

// Rect is a rectangle in 0-based screen cells. Width and Height are extents,
// not inclusive coordinates.
type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

// Right returns the exclusive right edge.
func (r Rect) Right() int { return r.X + r.Width }

// Bottom returns the exclusive bottom edge.
func (r Rect) Bottom() int { return r.Y + r.Height }

// Empty reports whether the rectangle covers no cells.
func (r Rect) Empty() bool { return r.Width <= 0 || r.Height <= 0 }

// Contains reports whether the 0-based cell x,y lies inside the rectangle.
func (r Rect) Contains(x, y int) bool {
	if r.Empty() {
		return false
	}
	return x >= r.X && x < r.Right() && y >= r.Y && y < r.Bottom()
}

// FitSize clamps box dimensions to the terminal while keeping the two-cell
// margin used by the frame layout. ok is false when the terminal is smaller
// than MinTermRows x MinTermCols.
func FitSize(rows, cols, height, width int) (int, int, bool) {
	if rows < MinTermRows || cols < MinTermCols {
		return 0, 0, false
	}
	maxHeight := rows - 4
	maxWidth := cols - 4
	if height > maxHeight {
		height = maxHeight
	}
	if width > maxWidth {
		width = maxWidth
	}
	if height < 1 {
		height = 1
	}
	if width < 1 {
		width = 1
	}
	return height, width, true
}

// FitListHeight clamps the number of visible list rows so that a list fits
// between the message and buttons inside a box of the given height.
func FitListHeight(height, listHeight int) int {
	if listHeight < 0 {
		return 0
	}
	maxHeight := height - 4
	if maxHeight < 1 {
		maxHeight = 1
	}
	if listHeight > maxHeight {
		listHeight = maxHeight
	}
	return listHeight
}

// Layout is the explicit geometry shared by rendering and hit-testing. All
// coordinates are 0-based screen cells. Box is the outer frame including its
// border; Inner is the content area inside the border.
type Layout struct {
	Screen      Size
	Box         Rect
	Inner       Rect
	TitleY      int
	MessageY    int
	ButtonX     int
	ButtonY     int
	ButtonWidth int
	Help        Rect
}

// NewLayout computes the dialog geometry for a screen and requested box
// dimensions. The positioning formulas match yoshinon's 1.x frame, but use
// 0-based rectangles so rendering and mouse hit-testing share one geometry.
func NewLayout(screen Size, height, width int) (Layout, bool) {
	height, width, ok := FitSize(screen.Height, screen.Width, height, width)
	if !ok {
		return Layout{Screen: screen}, false
	}
	boxX := (screen.Width - width) / 2
	if boxX < 0 {
		boxX = 0
	}
	boxY := 1
	if top := (screen.Height-height)/2 - 1; top > 0 {
		boxY += top
	}
	layout := Layout{
		Screen:      screen,
		Box:         Rect{X: boxX, Y: boxY, Width: width + 2, Height: height + 2},
		Inner:       Rect{X: boxX + 1, Y: boxY + 1, Width: width, Height: height},
		TitleY:      (screen.Height - height) / 2,
		MessageY:    (screen.Height-height)/2 + 2,
		ButtonX:     (screen.Width-width)/2 + 2,
		ButtonY:     (screen.Height-height)/2 + height - 1,
		ButtonWidth: width,
		Help:        Rect{X: 0, Y: screen.Height - 1, Width: screen.Width, Height: 1},
	}
	return layout, true
}

// ListRect returns the geometry of a list of the given height and width
// centered inside the dialog area, matching yoshinon's list widgets.
func (l Layout) ListRect(listHeight, listWidth int) Rect {
	height := listHeight
	if height < 0 {
		height = 0
	}
	width := listWidth
	if width < 0 {
		width = 0
	}
	y := (l.Screen.Height/2 - height/2) + 1
	x := ((l.Screen.Width - width) / 2) + 1
	return Rect{X: x, Y: y, Width: width, Height: height}
}

// CenterX returns the 0-based column used by a single centered message.
func CenterX(screenWidth, textWidth int) int {
	return screenWidth/2 - textWidth/2 + 1
}

// Clamp limits v to the inclusive range [low, high].
func Clamp(v, low, high int) int {
	if high < low {
		return low
	}
	if v < low {
		return low
	}
	if v > high {
		return high
	}
	return v
}

// Repeat returns s repeated n times, or "" for n <= 0.
func Repeat(s string, n int) string {
	if n <= 0 || s == "" {
		return ""
	}
	return strings.Repeat(s, n)
}

// String formats a rectangle for diagnostics and tests.
func (r Rect) String() string {
	return fmt.Sprintf("(%d,%d %dx%d)", r.X, r.Y, r.Width, r.Height)
}

// ScreenTooSmall reports whether size is below the renderable minimum.
func (s Size) ScreenTooSmall() bool {
	return s.Height < MinTermRows || s.Width < MinTermCols
}

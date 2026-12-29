// SPDX-License-Identifier: MIT

package tui

import (
	"strings"

	"github.com/mattn/go-runewidth"
)

// ButtonLabel is one button's label and explicit 0-based hit rectangle.
type ButtonLabel struct {
	Label string
	Rect  Rect
}

// ButtonRow is the pure layout of a horizontal button row.
type ButtonRow struct {
	X      int
	Y      int
	Width  int
	Labels []ButtonLabel
}

// LayoutButtonRow places labels using the same gap distribution as yoshinon's
// 1.x RenderButtons. x,y is the row's starting cell and width is the box's
// inner width (not the row's outer frame width).
func LayoutButtonRow(x, y, width int, labels []string) ButtonRow {
	row := ButtonRow{X: x, Y: y, Width: width}
	if len(labels) == 0 {
		return row
	}
	total := 0
	for _, label := range labels {
		total += runewidth.StringWidth(label)
	}
	gap := width - 2 - total
	if gap < 0 {
		gap = 0
	}
	row.Labels = make([]ButtonLabel, len(labels))
	if len(labels) == 1 {
		start := x + gap/2
		row.Labels[0] = ButtonLabel{Label: labels[0], Rect: Rect{X: start, Y: y, Width: runewidth.StringWidth(labels[0]), Height: 1}}
		return row
	}
	gaps := len(labels) - 1
	baseGap := gap / gaps
	extraGap := gap % gaps
	cursor := x
	for i, label := range labels {
		w := runewidth.StringWidth(label)
		row.Labels[i] = ButtonLabel{Label: label, Rect: Rect{X: cursor, Y: y, Width: w, Height: 1}}
		cursor += w
		if i < gaps {
			g := baseGap
			if i < extraGap {
				g++
			}
			cursor += g
		}
	}
	return row
}

// Hit returns the index of the button under the 0-based mouse cell, or -1.
func (r ButtonRow) Hit(x, y int) int {
	for i, label := range r.Labels {
		if label.Rect.Contains(x, y) {
			return i
		}
	}
	return -1
}

// Draw paints the labels on c. active is highlighted with p.Cursor; all other
// labels use p.Box. A negative active index leaves every label unfocused.
func (r ButtonRow) Draw(c *Canvas, p Palette) {
	r.DrawActive(c, p, -1)
}

// DrawActive paints the labels with one focused button.
func (r ButtonRow) DrawActive(c *Canvas, p Palette, active int) {
	if c == nil {
		return
	}
	for i, label := range r.Labels {
		style := p.Box
		if i == active {
			style = p.Cursor
		}
		c.Write(label.Rect.X, label.Rect.Y, label.Label, style)
	}
}

// RenderButtons renders a standalone styled row string for tests and callers
// that do not compose a full canvas. The output matches the 1.x layout except
// that styles are applied per button instead of embedding a trailing boxcolor.
func RenderButtons(width int, labels []string, active int, p Palette) string {
	row := LayoutButtonRow(0, 0, width, labels)
	if len(labels) == 0 {
		return ""
	}
	totalEnd := 0
	for _, label := range row.Labels {
		if end := label.Rect.Right(); end > totalEnd {
			totalEnd = end
		}
	}
	c := NewCanvas(totalEnd, 1)
	row.DrawActive(c, p, active)
	return strings.TrimRight(c.String(), " ")
}

// ClipStyledLabel is a small helper for callers that already have a plain
// label and want to make sure it fits in a button rectangle.
func ClipStyledLabel(label string, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	used := 0
	for _, r := range label {
		w := runewidth.RuneWidth(r)
		if used+w > width {
			break
		}
		b.WriteRune(r)
		used += w
	}
	return b.String()
}

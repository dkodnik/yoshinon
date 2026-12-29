// SPDX-License-Identifier: MIT

package tui

import (
	"strings"

	"github.com/mattn/go-runewidth"
)

// Style is an ANSI SGR prefix applied to cells. Empty means the terminal's
// current unstyled state. The canvas resets before switching between styles.
type Style string

// Cell is one screen cell. A wide rune stores its text in the leading cell
// and marks the following cell as a continuation.
type Cell struct {
	Text         string
	Style        Style
	Width        int
	Continuation bool
}

// Canvas is a fixed-size cell grid used to compose a complete screen before
// handing it to Bubble Tea as View.Content. It has no terminal side effects.
type Canvas struct {
	Width  int
	Height int
	cells  []Cell
}

// NewCanvas creates a blank canvas filled with unstyled spaces.
func NewCanvas(width, height int) *Canvas {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	c := &Canvas{Width: width, Height: height, cells: make([]Cell, width*height)}
	for i := range c.cells {
		c.cells[i] = Cell{Text: " ", Width: 1}
	}
	return c
}

func (c *Canvas) index(x, y int) int { return y*c.Width + x }

// ClearCell restores cell x,y to a space without touching its style.
func (c *Canvas) ClearCell(x, y int) {
	if x < 0 || x >= c.Width || y < 0 || y >= c.Height {
		return
	}
	i := c.index(x, y)
	cell := &c.cells[i]
	if cell.Continuation && x > 0 {
		lead := &c.cells[c.index(x-1, y)]
		lead.Text = " "
		lead.Width = 1
		lead.Continuation = false
	} else if cell.Width == 2 && x+1 < c.Width {
		next := &c.cells[c.index(x+1, y)]
		next.Text = " "
		next.Width = 1
		next.Continuation = false
	}
	c.cells[i] = Cell{Text: " ", Style: cell.Style, Width: 1}
}

// Fill paints every cell with the given style while keeping spaces.
func (c *Canvas) Fill(style Style) {
	for i := range c.cells {
		c.cells[i] = Cell{Text: " ", Style: style, Width: 1}
	}
}

// FillRect paints a rectangle with spaces in style, clipping to the canvas.
func (c *Canvas) FillRect(r Rect, style Style) {
	x1 := max(r.X, 0)
	y1 := max(r.Y, 0)
	x2 := min(r.Right(), c.Width)
	y2 := min(r.Bottom(), c.Height)
	for y := y1; y < y2; y++ {
		for x := x1; x < x2; x++ {
			i := c.index(x, y)
			if c.cells[i].Continuation && x > 0 {
				c.ClearCell(x, y)
			}
			c.cells[i] = Cell{Text: " ", Style: style, Width: 1}
		}
	}
}

// Write puts plain text at x,y with style, clipping at the canvas edge. It
// returns the x position after the last written cell. Combining marks attach
// to the previous cell when one is available.
func (c *Canvas) Write(x, y int, text string, style Style) int {
	if y < 0 || y >= c.Height {
		return x
	}
	for _, r := range text {
		w := runewidth.RuneWidth(r)
		if w == 0 {
			if x > 0 && x <= c.Width {
				if prev := &c.cells[c.index(min(x-1, c.Width-1), y)]; !prev.Continuation {
					prev.Text += string(r)
				}
			}
			continue
		}
		if x < 0 {
			x += w
			continue
		}
		if x >= c.Width {
			break
		}
		if w == 2 && x+1 >= c.Width {
			break
		}
		c.ClearCell(x, y)
		if w == 2 {
			c.ClearCell(x+1, y)
		}
		cell := Cell{Text: string(r), Style: style, Width: w}
		c.cells[c.index(x, y)] = cell
		if w == 2 {
			c.cells[c.index(x+1, y)] = Cell{Style: style, Continuation: true}
		}
		x += w
	}
	return x
}

// Plain returns the unstyled text of every row for tests and analysis.
func (c *Canvas) Plain() []string {
	rows := make([]string, c.Height)
	for y := 0; y < c.Height; y++ {
		var b strings.Builder
		for x := 0; x < c.Width; x++ {
			cell := c.cells[c.index(x, y)]
			if cell.Continuation {
				continue
			}
			b.WriteString(cell.Text)
		}
		rows[y] = b.String()
	}
	return rows
}

// String renders the canvas as styled rows joined by newlines. ANSI styles
// are reset between style changes and at the end of each row so the Bubble
// Tea renderer never leaks attributes into neighbouring cells.
func (c *Canvas) String() string {
	if c.Width <= 0 || c.Height <= 0 {
		return ""
	}
	var b strings.Builder
	for y := 0; y < c.Height; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		var active Style
		for x := 0; x < c.Width; x++ {
			cell := c.cells[c.index(x, y)]
			if cell.Continuation {
				continue
			}
			if cell.Style != active {
				if active != "" {
					b.WriteString("\033[0m")
				}
				if cell.Style != "" {
					b.WriteString(string(cell.Style))
				}
				active = cell.Style
			}
			b.WriteString(cell.Text)
		}
		if active != "" {
			b.WriteString("\033[0m")
		}
	}
	return b.String()
}

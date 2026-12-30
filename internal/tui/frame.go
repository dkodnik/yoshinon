// SPDX-License-Identifier: MIT

package tui

import (
	"strings"

	"github.com/mattn/go-runewidth"
)

// BorderChars contains the glyphs of one border style.
type BorderChars struct {
	Top         string
	Bottom      string
	Left        string
	Right       string
	TopLeft     string
	TopRight    string
	BottomLeft  string
	BottomRight string
}

var (
	roundedBorder = BorderChars{"─", "─", "│", "│", "╭", "╮", "╰", "╯"}
	normalBorder  = BorderChars{"─", "─", "│", "│", "┌", "┐", "└", "┘"}
	thickBorder   = BorderChars{"━", "━", "┃", "┃", "┏", "┓", "┗", "┛"}
	doubleBorder  = BorderChars{"═", "═", "║", "║", "╔", "╗", "╚", "╝"}
	hiddenBorder  = BorderChars{" ", " ", " ", " ", " ", " ", " ", " "}
)

// BorderFor resolves a border option name. Unknown names use the rounded
// style, matching the default dialog border.
func BorderFor(name string) BorderChars {
	switch name {
	case "normal":
		return normalBorder
	case "thick":
		return thickBorder
	case "double":
		return doubleBorder
	case "hidden":
		return hiddenBorder
	default:
		return roundedBorder
	}
}

// Frame combines explicit layout geometry with a border style.
type Frame struct {
	Layout Layout
	Border BorderChars
	Name   string
}

// NewFrame creates a fitted frame. ok is false when the screen is below the
// minimum size.
func NewFrame(screen Size, height, width int, border string) (Frame, bool) {
	layout, ok := NewLayout(screen, height, width)
	if !ok {
		return Frame{}, false
	}
	if border == "" {
		border = "rounded"
	}
	return Frame{Layout: layout, Border: BorderFor(border), Name: border}, true
}

// NewCanvas creates a screen-sized canvas filled with the palette background.
func (f Frame) NewCanvas(p Palette) *Canvas {
	c := NewCanvas(f.Layout.Screen.Width, f.Layout.Screen.Height)
	c.Fill(p.Background)
	return c
}

// Paint draws the full background and the box frame, then overlays title on
// the top border exactly where the 1.x Show_message placed it.
func (f Frame) Paint(c *Canvas, p Palette, title string) {
	if c == nil {
		return
	}
	c.Fill(p.Background)
	box := f.Layout.Box
	inner := f.Layout.Inner
	if box.Empty() {
		return
	}
	top := f.Border.TopLeft + strings.Repeat(f.Border.Top, max(inner.Width, 0)) + f.Border.TopRight
	bottom := f.Border.BottomLeft + strings.Repeat(f.Border.Bottom, max(inner.Width, 0)) + f.Border.BottomRight
	c.Write(box.X, box.Y, top, p.Box)
	for y := inner.Y; y < inner.Bottom(); y++ {
		c.Write(box.X, y, f.Border.Left, p.Box)
		c.FillRect(Rect{X: inner.X, Y: y, Width: inner.Width, Height: 1}, p.Box)
		c.Write(box.X+box.Width-1, y, f.Border.Right, p.Box)
	}
	c.Write(box.X, box.Bottom()-1, bottom, p.Box)
	if title != "" {
		x := (f.Layout.Screen.Width - runewidth.StringWidth(title)) / 2
		c.Write(x, f.Layout.TitleY, " "+title+" ", p.Box)
	}
}

// PaintMessage overlays the dialog message inside the frame. A message that
// fits the inner width is centered at the 1.x message position; longer
// messages wrap by display width starting at the first inner column.
func (f Frame) PaintMessage(c *Canvas, p Palette, message string) {
	if c == nil || message == "" {
		return
	}
	width := f.Layout.Inner.Width
	row := f.Layout.MessageY
	if runewidth.StringWidth(message) <= width-1 {
		x := CenterX(f.Layout.Screen.Width, runewidth.StringWidth(message))
		c.Write(x, row, message, p.Box)
		return
	}
	for i, line := range WrapText(message, width-1) {
		c.Write(f.Layout.Inner.X, row+i, line, p.Box)
	}
}

// View renders a complete screen for a simple message/button dialog. Widgets
// with extra content can call NewCanvas/Paint/PaintMessage directly instead.
func (f Frame) View(p Palette, title, message string, buttons ButtonRow) string {
	c := f.NewCanvas(p)
	f.Paint(c, p, title)
	f.PaintMessage(c, p, message)
	buttons.Draw(c, p)
	return c.String()
}

// DrawHelp clears the item-help row with the help background and draws the
// leading-space-prefixed help text clipped to the row width.
func DrawHelp(c *Canvas, row Rect, text string, bg, fg Style) {
	if c == nil || row.Empty() {
		return
	}
	c.FillRect(row, bg)
	if text != "" {
		c.Write(row.X, row.Y, " "+Clip(text, row.Width-1), fg)
	}
}

// Width returns the display width of s in terminal cells.
func Width(s string) int {
	return runewidth.StringWidth(s)
}

// Clip truncates s to at most width cells without adding an ellipsis.
func Clip(s string, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	used := 0
	for _, r := range s {
		w := runewidth.RuneWidth(r)
		if used+w > width {
			break
		}
		b.WriteRune(r)
		used += w
	}
	return b.String()
}

// WrapText greedily wraps text at spaces, falling back to breaking between
// runes when a single word or CJK run is wider than width. It preserves
// explicit newlines and returns at least one line.
func WrapText(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	var lines []string
	var line []rune
	lineWidth := 0
	lastSpace := -1

	flush := func() {
		if len(line) > 0 {
			lines = append(lines, string(line))
		}
		line = nil
		lineWidth = 0
		lastSpace = -1
	}
	add := func(r rune) {
		line = append(line, r)
		lineWidth += runewidth.RuneWidth(r)
		if r == ' ' {
			lastSpace = len(line) - 1
		}
	}
	rest := func() []rune {
		remainder := line[lastSpace+1:]
		for len(remainder) > 0 && remainder[0] == ' ' {
			remainder = remainder[1:]
		}
		return remainder
	}

	for _, r := range text {
		if r == '\n' {
			flush()
			continue
		}
		w := runewidth.RuneWidth(r)
		if r == ' ' && lineWidth+w > width {
			flush()
			continue
		}
		if lineWidth+w > width && lineWidth > 0 {
			if lastSpace >= 0 {
				remainder := append([]rune(nil), rest()...)
				line = line[:lastSpace]
				flush()
				for _, rr := range remainder {
					add(rr)
				}
				if lineWidth+w > width && lineWidth > 0 {
					flush()
				}
			} else {
				flush()
			}
		}
		add(r)
	}
	if len(line) > 0 {
		flush()
	}
	if len(lines) == 0 {
		lines = append(lines, "")
	}
	return lines
}

// TooSmallContent renders the localized too-small notice on a canvas of the
// given screen size, wrapping and centering the message. It returns an empty
// string before the first WindowSizeMsg has supplied usable dimensions.
func TooSmallContent(screen Size, p Palette, message string) string {
	if screen.Width <= 0 || screen.Height <= 0 {
		return ""
	}
	c := NewCanvas(screen.Width, screen.Height)
	c.Fill(p.Background)
	lines := WrapText(message, screen.Width)
	startY := (screen.Height - len(lines)) / 2
	if startY < 0 {
		startY = 0
	}
	for i, line := range lines {
		if startY+i >= screen.Height {
			break
		}
		x := (screen.Width - Width(line)) / 2
		if x < 0 {
			x = 0
		}
		c.Write(x, startY+i, line, p.Box)
	}
	return c.String()
}

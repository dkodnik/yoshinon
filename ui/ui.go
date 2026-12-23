// SPDX-License-Identifier: MIT
/*
 *
 * This file is part of yoshinon, with ABSOLUTELY NO WARRANTY.
 *
 * MIT License
 *
 * Copyright (c) 2023 Moe-hacker
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 *
 *
 *
 */
package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/mattn/go-runewidth"
	"golang.org/x/sys/unix"
)

// NewProgram creates a Bubble Tea program for a dialog that paints itself
// directly to stderr.  Bubble Tea's built-in renderer output is discarded:
// when it is attached to the terminal it enters the alternate screen and
// clears it after the dialog has already been drawn, leaving the screen blank
// until the next key press.  Input handling and raw terminal mode are set up
// as usual.
func NewProgram(m tea.Model, input ...*os.File) *tea.Program {
	opts := []tea.ProgramOption{tea.WithOutput(io.Discard)}
	if len(input) > 0 && input[0] != nil {
		opts = append(opts, tea.WithInput(input[0]))
	}
	return tea.NewProgram(m, opts...)
}

const (
	// MinTermRows and MinTermCols are the smallest terminal dimensions in
	// which a dialog can be drawn legibly.  Smaller terminals get a localized
	// "window is too small" error instead of a clipped box.
	MinTermRows = 9
	MinTermCols = 20
)

// FitSize returns the box dimensions clamped to the terminal size.  The box
// keeps a two-cell margin on every side, matching the layout of Draw_borders.
// ok is false when the terminal is too small to display a box at all.
func FitSize(wsrow, wscol, height, width int) (int, int, bool) {
	if wsrow < MinTermRows || wscol < MinTermCols {
		return 0, 0, false
	}
	maxHeight := wsrow - 4
	maxWidth := wscol - 4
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

// FitListHeight clamps the number of visible list rows so that the list fits
// between the message and the buttons inside a box of the given height.
func FitListHeight(height, listheight int) int {
	if listheight < 0 {
		return 0
	}
	maxHeight := height - 4
	if maxHeight < 1 {
		maxHeight = 1
	}
	if listheight > maxHeight {
		listheight = maxHeight
	}
	return listheight
}

// TimeoutMsg is delivered by TimeoutCmd when the inactivity timeout expires.
// Seq identifies the timer generation so stale ticks are ignored after a key
// press resets the timer.
type TimeoutMsg struct {
	Seq int
}

// TimeoutCmd schedules a TimeoutMsg after seconds of inactivity.  A value of
// zero or less disables the timer and returns nil.
func TimeoutCmd(seconds, seq int) tea.Cmd {
	if seconds <= 0 {
		return nil
	}
	return tea.Tick(time.Duration(seconds)*time.Second, func(time.Time) tea.Msg {
		return TimeoutMsg{Seq: seq}
	})
}

// ClampButtonIndex clamps a button index to the valid range [0, count-1].
func ClampButtonIndex(index, count int) int {
	if count <= 0 || index < 0 {
		return 0
	}
	if index >= count {
		return count - 1
	}
	return index
}

// MoveButtonFocus updates the focused button index for a key.  Tab and
// Shift+Tab wrap around the row; the arrow keys stop at the first/last
// button.  ok reports whether key was a focus-navigation key.
func MoveButtonFocus(active, count int, key string) (index int, ok bool) {
	if count <= 0 {
		return 0, false
	}
	active = ClampButtonIndex(active, count)
	switch key {
	case "tab":
		return (active + 1) % count, true
	case "shift+tab":
		return (active - 1 + count) % count, true
	case "left", "up":
		if active > 0 {
			active--
		}
		return active, true
	case "right", "down":
		if active < count-1 {
			active++
		}
		return active, true
	}
	return active, false
}

// RenderButtons lays out a row of already-bracketed button labels inside the
// box.  active is the index of the selected button, or a negative value when
// no button is focused (the content area is active).
func RenderButtons(width int, labels []string, active int, boxcolor, cursorcolor string) string {
	if len(labels) == 0 {
		return ""
	}
	total := 0
	for _, label := range labels {
		total += Width(label)
	}
	gap := width - 2 - total
	if gap < 0 {
		gap = 0
	}
	draw := func(b *strings.Builder, i int, label string) {
		if i == active {
			b.WriteString(cursorcolor + label + "\033[0m" + boxcolor)
		} else {
			b.WriteString(boxcolor + label)
		}
	}
	if len(labels) == 1 {
		var b strings.Builder
		b.WriteString(strings.Repeat(" ", gap/2))
		draw(&b, 0, labels[0])
		return b.String()
	}
	gaps := len(labels) - 1
	baseGap := gap / gaps
	extraGap := gap % gaps
	var b strings.Builder
	for i, label := range labels {
		if i > 0 {
			gapWidth := baseGap
			if i-1 < extraGap {
				gapWidth++
			}
			b.WriteString(strings.Repeat(" ", gapWidth))
		}
		draw(&b, i, label)
	}
	return b.String()
}

// Clip truncates s to at most width terminal cells.  It does not append an
// ellipsis so the result can be padded and aligned reliably.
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

type borderStruct struct {
	Top         string
	Bottom      string
	Left        string
	Right       string
	TopLeft     string
	TopRight    string
	BottomRight string
	BottomLeft  string
}

var roundedBorder = borderStruct{
	Top:         "─",
	Bottom:      "─",
	Left:        "│",
	Right:       "│",
	TopLeft:     "╭",
	TopRight:    "╮",
	BottomLeft:  "╰",
	BottomRight: "╯",
}
var normalBorder = borderStruct{
	Top:         "─",
	Bottom:      "─",
	Left:        "│",
	Right:       "│",
	TopLeft:     "┌",
	TopRight:    "┐",
	BottomLeft:  "└",
	BottomRight: "┘",
}
var thickBorder = borderStruct{
	Top:         "━",
	Bottom:      "━",
	Left:        "┃",
	Right:       "┃",
	TopLeft:     "┏",
	TopRight:    "┓",
	BottomLeft:  "┗",
	BottomRight: "┛",
}

var doubleBorder = borderStruct{
	Top:         "═",
	Bottom:      "═",
	Left:        "║",
	Right:       "║",
	TopLeft:     "╔",
	TopRight:    "╗",
	BottomLeft:  "╚",
	BottomRight: "╝",
}

var hiddenBorder = borderStruct{
	Top:         " ",
	Bottom:      " ",
	Left:        " ",
	Right:       " ",
	TopLeft:     " ",
	TopRight:    " ",
	BottomLeft:  " ",
	BottomRight: " ",
}
var border = roundedBorder

func Draw_borders(bgcolor string, boxcolor string, bordertype string, height int, width int) {
	switch bordertype {
	case "rounded":
		border = roundedBorder
	case "normal":
		border = normalBorder
	case "thick":
		border = thickBorder
	case "double":
		border = doubleBorder
	case "hidden":
		border = hiddenBorder
	}
	// Clear the screen.
	fmt.Fprint(os.Stderr, "\033c")
	// Set background color.
	ws, err := unix.IoctlGetWinsize(syscall.Stderr, unix.TIOCGWINSZ)
	if err != nil {
		panic(err)
	}
	wsrow := int(ws.Row)
	wscol := int(ws.Col)
	fmt.Fprint(os.Stderr, bgcolor+"\033[?25l")
	// Fill the screen with the background color.  Position every row
	// explicitly instead of relying on newlines: the terminal is in raw mode
	// while dialogs run, so a bare "\n" moves down without returning to the
	// first column and lines would drift across the screen.
	if wsrow > 0 && wscol > 0 {
		blank := strings.Repeat(" ", wscol)
		for row := 1; row <= wsrow; row++ {
			fmt.Fprintf(os.Stderr, "\033[%d;1H%s", row, blank)
		}
	}
	// Draw the border.
	topRow := 2
	if wsrow-height > 0 {
		if offset := (wsrow-height)/2 - 1; offset > 0 {
			topRow += offset
		}
	}
	leftCol := max((wscol-width)/2+1, 1)
	topLine := border.TopLeft + strings.Repeat(border.Top, max(width, 0)) + border.TopRight
	fmt.Fprint(os.Stderr, "\033[0m"+boxcolor+fmt.Sprintf("\033[%d;%dH", topRow, leftCol)+topLine+bgcolor)
	innerLine := border.Left + strings.Repeat(" ", max(width, 0)) + border.Right
	for i := 0; i < height; i++ {
		fmt.Fprint(os.Stderr, "\033[0m"+boxcolor+fmt.Sprintf("\033[%d;%dH", topRow+1+i, leftCol)+innerLine+bgcolor)
	}
	bottomLine := border.BottomLeft + strings.Repeat(border.Bottom, max(width, 0)) + border.BottomRight
	fmt.Fprint(os.Stderr, "\033[0m"+boxcolor+fmt.Sprintf("\033[%d;%dH", topRow+height+1, leftCol)+bottomLine+bgcolor)
}

func Show_message(message string, title string, boxcolor string, width int, height int) {
	ws, err := unix.IoctlGetWinsize(syscall.Stderr, unix.TIOCGWINSZ)
	if err != nil {
		panic(err)
	}
	wsrow := int(ws.Row)
	wscol := int(ws.Col)
	control := ""
	row := (wsrow-height)/2 + 1
	col := (wscol-Width(title))/2 + 1
	control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
	if title != "" {
		fmt.Fprint(os.Stderr, boxcolor+control)
		fmt.Fprint(os.Stderr, " "+title+" ")
	}
	row = (wsrow-height)/2 + 3
	if Width(message) <= width-1 {
		col = ((wscol / 2) - Width(message)/2) + 2
		control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
		fmt.Fprint(os.Stderr, boxcolor+control+message)
		return
	}
	// The message is larger than width: wrap it by display width so UTF-8
	// text (including CJK) does not get split in the middle of a rune.
	col = (wscol-width)/2 + 2
	for _, line := range wrap_text(message, width-1) {
		control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
		fmt.Fprint(os.Stderr, boxcolor+control+line)
		row++
	}
}

// ShowItemHelp draws the --item-help line on the last terminal row, like
// dialog does.  The row is cleared first so moving between items does not
// leave stale text behind.
func ShowItemHelp(text string, bgcolor string, boxcolor string) {
	ws, err := unix.IoctlGetWinsize(syscall.Stderr, unix.TIOCGWINSZ)
	if err != nil {
		panic(err)
	}
	wsrow := int(ws.Row)
	wscol := int(ws.Col)
	if wsrow < 1 || wscol < 1 {
		return
	}
	control := fmt.Sprintf("\033[%d;1H", wsrow)
	fmt.Fprint(os.Stderr, control+bgcolor+strings.Repeat(" ", wscol)+"\033[0m")
	if text != "" {
		fmt.Fprint(os.Stderr, control+boxcolor+" "+Clip(text, wscol-1)+"\033[0m"+bgcolor)
	}
}

// Width returns the number of terminal columns used by s.  It is used instead
// of len() for centering and padding, because UTF-8 text and CJK characters
// do not occupy one column per byte.
func Width(s string) int {
	return runewidth.StringWidth(s)
}

// wrap_text greedily wraps text at spaces, falling back to breaking a line
// between runes when a single word (or CJK text without spaces) is too long.
func wrap_text(text string, width int) []string {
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
			// A trailing space does not fit: start the next word on a new
			// line instead of breaking before the previous word.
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
					// The remainder itself does not fit; start a new line.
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

// SPDX-License-Identifier: MIT

package ui

import (
	"fmt"
	"os"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/sys/unix"
)

const (
	mouseSequenceOn  = "\033[?1002h\033[?1006h"
	mouseSequenceOff = "\033[?1002l\033[?1003l\033[?1006l"

	// DoubleClickInterval is the largest delay between two left-button
	// presses at the same cell that is treated as a double click.
	DoubleClickInterval = 500 * time.Millisecond
)

// EnableMouse asks the terminal to report button presses, releases and wheel
// events using SGR coordinates.  Bubble Tea's renderer output is discarded in
// this project, so the tracking sequences are written directly to stderr.
// With --no-mouse nothing is written, leaving the terminal untouched.
func EnableMouse(noMouse bool) {
	if noMouse {
		return
	}
	fmt.Fprint(os.Stderr, mouseSequenceOn)
}

// DisableMouse resets the mouse tracking modes enabled by EnableMouse.  It is
// a no-op with --no-mouse so no tracking sequences reach the terminal.
func DisableMouse(noMouse bool) {
	if noMouse {
		return
	}
	fmt.Fprint(os.Stderr, mouseSequenceOff)
}

// ClickTracker remembers the previous left click so consecutive presses at
// the same cell within DoubleClickInterval can be recognized as a double
// click.  Models embed it by value and call Click from Update.
type ClickTracker struct {
	Last   time.Time
	X, Y   int
	Button tea.MouseButton
}

// IsLeftClick reports whether msg is a primary mouse click.  Bubble Tea uses
// MouseLeft for real SGR presses; a zero Button (MouseNone) is accepted too so
// synthetic click messages behave predictably.
func IsLeftClick(msg tea.MouseClickMsg) bool {
	return msg.Button == tea.MouseLeft || msg.Button == tea.MouseNone
}

// Click records msg and reports whether it completes a double click against
// the previously recorded left click.  Coordinates are Bubble Tea's 0-based
// cell coordinates.
func (c *ClickTracker) Click(msg tea.MouseClickMsg) bool {
	if !IsLeftClick(msg) {
		return false
	}
	now := time.Now()
	double := !c.Last.IsZero() &&
		c.Button == tea.MouseLeft &&
		c.X == msg.X && c.Y == msg.Y &&
		now.Sub(c.Last) <= DoubleClickInterval
	c.Last = now
	c.X = msg.X
	c.Y = msg.Y
	c.Button = tea.MouseLeft
	return double
}

// TermSize returns the terminal dimensions reported for stderr.
func TermSize() (rows, cols int) {
	ws, err := unix.IoctlGetWinsize(syscall.Stderr, unix.TIOCGWINSZ)
	if err != nil {
		panic(err)
	}
	return int(ws.Row), int(ws.Col)
}

// HitRect reports whether the 0-based mouse coordinates x,y fall inside a
// rectangle whose top-left corner and extent are given in ANSI 1-based cell
// coordinates, matching how the widgets draw themselves.
func HitRect(row, col, height, width, x, y int) bool {
	if height <= 0 || width <= 0 {
		return false
	}
	mx, my := x+1, y+1
	return mx >= col && mx < col+width && my >= row && my < row+height
}

// HitButton returns the index of the button label under the 0-based mouse
// coordinates x,y, or -1 when the mouse is outside every button.  buttonRow
// and buttonCol are the ANSI 1-based row and column where RenderButtons starts
// drawing; width is the width passed to RenderButtons and labels are the same
// already-bracketed labels.
func HitButton(width int, labels []string, buttonRow, buttonCol, x, y int) int {
	if len(labels) == 0 || y+1 != buttonRow {
		return -1
	}
	col := x + 1
	total := 0
	for _, label := range labels {
		total += Width(label)
	}
	gap := width - 2 - total
	if gap < 0 {
		gap = 0
	}
	if len(labels) == 1 {
		start := buttonCol + gap/2
		if col >= start && col < start+Width(labels[0]) {
			return 0
		}
		return -1
	}
	start := buttonCol
	gaps := len(labels) - 1
	baseGap := gap / gaps
	extraGap := gap % gaps
	for i, label := range labels {
		w := Width(label)
		if col >= start && col < start+w {
			return i
		}
		start += w
		if i < gaps {
			g := baseGap
			if i < extraGap {
				g++
			}
			start += g
		}
	}
	return -1
}

// WheelDirection converts a wheel message into a signed step: -1 for
// up/left, +1 for down/right and 0 for other buttons.
func WheelDirection(msg tea.MouseWheelMsg) (dx, dy int) {
	switch msg.Button {
	case tea.MouseWheelUp:
		return 0, -1
	case tea.MouseWheelDown:
		return 0, 1
	case tea.MouseWheelLeft:
		return -1, 0
	case tea.MouseWheelRight:
		return 1, 0
	}
	return 0, 0
}

// HitListRow returns the data index of the row clicked inside a list that
// starts drawing at ANSI 1-based row,col, shows height rows and width cells,
// and whose first visible row is windowStart.  It returns -1 when the click
// is outside the list or on a blank row past count.
func HitListRow(row, col, height, width, windowStart, count, x, y int) int {
	if !HitRect(row, col, height, width, x, y) {
		return -1
	}
	idx := windowStart + (y + 1 - row)
	if idx < 0 || idx >= count {
		return -1
	}
	return idx
}

// ListVisibleStart returns the index of the first visible row for the
// cursor/position pair used by the list widgets.
func ListVisibleStart(cursor, position int) int {
	start := cursor - position
	if start < 0 {
		return 0
	}
	return start
}

// ScrollList moves a list cursor by delta rows while keeping the cursor
// visible inside listheight rows.  It returns the new cursor and position.
// movement follows the same rules as Up/Down keys: position is the cursor's
// row on screen and the viewport slides once the cursor reaches an edge.
func ScrollList(cursor, position, delta, count, listheight int) (int, int) {
	if count <= 0 || listheight <= 0 || delta == 0 {
		return cursor, position
	}
	if cursor < 0 {
		cursor = 0
	}
	if cursor >= count {
		cursor = count - 1
	}
	if position < 0 {
		position = 0
	}
	if position >= listheight {
		position = listheight - 1
	}
	for delta > 0 {
		if cursor < count-1 {
			cursor++
		}
		if position < listheight-1 {
			position++
		}
		delta--
	}
	for delta < 0 {
		if cursor > 0 {
			cursor--
		}
		if position > 0 {
			position--
		}
		delta++
	}
	return cursor, position
}

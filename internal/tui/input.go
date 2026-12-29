// SPDX-License-Identifier: MIT

package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

const (
	// DoubleClickInterval is the largest delay between two left-button
	// presses at the same cell that is treated as a double click.
	DoubleClickInterval = 500 * time.Millisecond
)

// IsLeftClick reports whether msg is a primary mouse click. Bubble Tea uses
// MouseLeft for real SGR presses; a zero Button (MouseNone) is accepted too
// so synthetic click messages behave predictably.
func IsLeftClick(msg tea.MouseClickMsg) bool {
	return msg.Button == tea.MouseLeft || msg.Button == tea.MouseNone
}

// ClickTracker remembers the previous left click so consecutive presses at
// the same cell within DoubleClickInterval can be recognized as a double
// click. Models embed it by value and call Click from Update. Now is an
// optional clock injection for deterministic tests; nil means time.Now.
type ClickTracker struct {
	Last   time.Time
	X, Y   int
	Button tea.MouseButton
	Now    func() time.Time
}

func (c *ClickTracker) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// Click records msg and reports whether it completes a double click against
// the previously recorded left click. Coordinates are Bubble Tea's 0-based
// cell coordinates.
func (c *ClickTracker) Click(msg tea.MouseClickMsg) bool {
	if !IsLeftClick(msg) {
		return false
	}
	now := c.now()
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

// WheelDirection converts a wheel message into signed steps: -1 for up/left,
// +1 for down/right and 0 for other buttons.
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

// HitRect reports whether the 0-based mouse cell x,y falls inside r.
func HitRect(r Rect, x, y int) bool {
	return r.Contains(x, y)
}

// HitListRow returns the data index of the row clicked inside rect whose first
// visible row is windowStart. It returns -1 when the click is outside the
// rectangle or on a blank row past count.
func HitListRow(rect Rect, windowStart, count, x, y int) int {
	if !rect.Contains(x, y) {
		return -1
	}
	idx := windowStart + (y - rect.Y)
	if idx < 0 || idx >= count {
		return -1
	}
	return idx
}

// MoveButtonFocus updates the focused button index for a key. Tab and
// Shift+Tab wrap around the row; the arrow keys stop at the first/last
// button. ok reports whether key was a focus-navigation key.
func MoveButtonFocus(active, count int, key string) (index int, ok bool) {
	if count <= 0 {
		return 0, false
	}
	active = Clamp(active, 0, count-1)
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

// TimeoutMsg is delivered by TimeoutCmd when the inactivity timeout expires.
// Seq identifies the timer generation so stale ticks are ignored after a key
// press resets the timer.
type TimeoutMsg struct {
	Seq int
}

// TimeoutCmd schedules a TimeoutMsg after seconds of inactivity. A value of
// zero or less disables the timer and returns nil.
func TimeoutCmd(seconds, seq int) tea.Cmd {
	if seconds <= 0 {
		return nil
	}
	return tea.Tick(time.Duration(seconds)*time.Second, func(time.Time) tea.Msg {
		return TimeoutMsg{Seq: seq}
	})
}

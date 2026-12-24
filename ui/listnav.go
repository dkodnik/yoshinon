// SPDX-License-Identifier: MIT

package ui

import "unicode"

// MoveListCursor moves a list cursor by delta rows in a list of count items
// while keeping the cursor visible in a viewport of listheight rows.  position
// is the cursor's row inside the viewport (0 is the top row).  The returned
// cursor and position always describe a consistent visible window, also when
// the incoming pair was out of range.  Moving past either end clamps at the
// first or last item.
func MoveListCursor(cursor, position, delta, count, listheight int) (int, int) {
	if count <= 0 {
		return cursor, position
	}
	if listheight < 1 {
		listheight = 1
	}
	if listheight > count {
		listheight = count
	}
	if cursor < 0 {
		cursor = 0
	}
	if cursor >= count {
		cursor = count - 1
	}
	start := cursor - position
	if start < 0 {
		start = 0
		position = cursor
	}
	maxStart := count - listheight
	if start > maxStart {
		start = maxStart
		position = cursor - start
	}
	if position < 0 {
		position = 0
		start = cursor
	}
	if position >= listheight {
		position = listheight - 1
		start = cursor - position
		if start < 0 {
			start = 0
			position = cursor
		}
		if start > maxStart {
			start = maxStart
			position = cursor - start
		}
	}

	var target int
	if delta < -cursor {
		target = 0
	} else if delta > count-1-cursor {
		target = count - 1
	} else {
		target = cursor + delta
	}
	newStart := start
	if target < newStart {
		newStart = target
	} else if target >= newStart+listheight {
		newStart = target - listheight + 1
	}
	if newStart < 0 {
		newStart = 0
	}
	if newStart > maxStart {
		newStart = maxStart
	}
	return target, target - newStart
}

// FindListHotkey searches the list rows for the next row whose displayed text
// starts with key (case-insensitive).  It starts at the row after cursor,
// wraps around, and returns the matching index.  This lets repeated presses
// cycle through rows that share the same initial letter.
func FindListHotkey(cursor, count int, key rune, text func(int) string) (int, bool) {
	if count <= 0 || !unicode.IsLetter(key) {
		return cursor, false
	}
	if cursor < 0 || cursor >= count {
		cursor = 0
	}
	for step := 1; step <= count; step++ {
		idx := (cursor + step) % count
		if MatchListHotkey(text(idx), key) {
			return idx, true
		}
	}
	return cursor, false
}

// HotkeyRune reports whether key is a single letter suitable as a list or
// button shortcut.
func HotkeyRune(key string) (rune, bool) {
	runes := []rune(key)
	if len(runes) == 1 && unicode.IsLetter(runes[0]) {
		return runes[0], true
	}
	return 0, false
}

// MatchListHotkey reports whether text starts with key, ignoring case.
func MatchListHotkey(text string, key rune) bool {
	for _, r := range text {
		return unicode.ToLower(r) == unicode.ToLower(key)
	}
	return false
}

// FindButtonHotkey returns the index of the first button label whose hotkey
// (the first uppercase letter in the label, as in dialog) matches key, or -1.
func FindButtonHotkey(key rune, labels []string) int {
	for i, label := range labels {
		for _, r := range label {
			if unicode.IsUpper(r) {
				if unicode.ToLower(r) == unicode.ToLower(key) {
					return i
				}
				break
			}
		}
	}
	return -1
}

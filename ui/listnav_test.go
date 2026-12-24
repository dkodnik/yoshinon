// SPDX-License-Identifier: MIT

package ui

import "testing"

func TestMoveListCursor(t *testing.T) {
	tests := []struct {
		name                     string
		cursor, pos, delta, n, h int
		wantCursor, wantPos      int
	}{
		{"down from top", 0, 0, 1, 5, 3, 1, 1},
		{"down scrolls at bottom", 2, 2, 1, 5, 3, 3, 2},
		{"down at end", 4, 2, 1, 5, 3, 4, 2},
		{"up from top", 0, 0, -1, 5, 3, 0, 0},
		{"up scrolls at top", 3, 0, -1, 5, 3, 2, 0},
		{"home", 4, 2, -100, 5, 3, 0, 0},
		{"end", 0, 0, 100, 5, 3, 4, 2},
		{"page down", 0, 0, 3, 10, 3, 3, 2},
		{"page up", 6, 2, -3, 10, 3, 3, 0},
		{"page down clamps", 8, 2, 3, 10, 3, 9, 2},
		{"fits all", 0, 0, 1, 3, 5, 1, 1},
		{"list shorter than viewport", 2, 2, 1, 3, 5, 2, 2},
		{"bad cursor", -2, 4, 1, 5, 3, 1, 1},
		{"empty list", 0, 0, 1, 0, 3, 0, 0},
		{"zero height", 1, 0, 1, 5, 0, 2, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cursor, pos := MoveListCursor(test.cursor, test.pos, test.delta, test.n, test.h)
			if cursor != test.wantCursor || pos != test.wantPos {
				t.Errorf("MoveListCursor(%d,%d,%d,%d,%d) = (%d,%d), want (%d,%d)",
					test.cursor, test.pos, test.delta, test.n, test.h,
					cursor, pos, test.wantCursor, test.wantPos)
			}
			if test.n > 0 && test.h > 0 {
				h := test.h
				if h > test.n {
					h = test.n
				}
				start := cursor - pos
				if pos < 0 || pos >= h || start < 0 || start+h > test.n {
					t.Errorf("cursor %d row %d is not visible in %d rows of %d", cursor, pos, h, test.n)
				}
			}
		})
	}
}

func TestFindListHotkey(t *testing.T) {
	rows := []string{"Alpha", "Bravo", "Beta", "Charlie"}
	for _, test := range []struct {
		cursor, count int
		key           rune
		want          int
		ok            bool
	}{
		{0, 4, 'b', 1, true},
		{1, 4, 'b', 2, true},
		{2, 4, 'b', 1, true},
		{3, 4, 'a', 0, true},
		{0, 4, 'B', 1, true},
		{0, 4, 'z', 0, false},
		{0, 4, '1', 0, false},
		{0, 0, 'a', 0, false},
	} {
		got, ok := FindListHotkey(test.cursor, test.count, test.key, func(i int) string { return rows[i] })
		if got != test.want || ok != test.ok {
			t.Errorf("FindListHotkey(%d,%d,%q) = (%d,%v), want (%d,%v)",
				test.cursor, test.count, test.key, got, ok, test.want, test.ok)
		}
	}
	if !MatchListHotkey("日本語", '日') || MatchListHotkey("", 'a') || MatchListHotkey("a", 'A') == false {
		t.Error("MatchListHotkey is wrong")
	}
	for _, key := range []string{"a", "Z", "ж"} {
		if r, ok := HotkeyRune(key); !ok || string(r) != key {
			t.Errorf("HotkeyRune(%q) = (%q,%v)", key, r, ok)
		}
	}
	for _, key := range []string{"", "ab", "1", "pgdown", " "} {
		if _, ok := HotkeyRune(key); ok {
			t.Errorf("HotkeyRune(%q) accepted a non-letter", key)
		}
	}
}

func TestFindButtonHotkey(t *testing.T) {
	labels := []string{"<OK>", "<Save>", "<Cancel>", "<Help>"}
	for _, test := range []struct {
		key  rune
		want int
	}{
		{'o', 0},
		{'O', 0},
		{'s', 1},
		{'c', 2},
		{'h', 3},
		{'x', -1},
	} {
		if got := FindButtonHotkey(test.key, labels); got != test.want {
			t.Errorf("FindButtonHotkey(%q) = %d, want %d", test.key, got, test.want)
		}
	}
	if got := FindButtonHotkey('a', []string{"<abc>"}); got != -1 {
		t.Errorf("lowercase-only label hotkey = %d, want -1", got)
	}
}

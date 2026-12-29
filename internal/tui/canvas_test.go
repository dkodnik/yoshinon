// SPDX-License-Identifier: MIT

package tui

import (
	"regexp"
	"strings"
	"testing"
)

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

func stripANSI(s string) string { return ansiRE.ReplaceAllString(s, "") }

func TestCanvasWriteAndClip(t *testing.T) {
	c := NewCanvas(5, 2)
	if next := c.Write(0, 0, "abcdef", Style("\033[31m")); next != 5 {
		t.Errorf("Write returned %d, want clipped x=5", next)
	}
	if got := c.Plain()[0]; got != "abcde" {
		t.Errorf("row 0 = %q", got)
	}
	// Writing a wide rune that does not fit must stop rather than split it.
	c.Write(4, 1, "你", Style(""))
	if got := c.Plain()[1]; got != "     " {
		t.Errorf("wide rune at the edge was split: %q", got)
	}
	c.Write(3, 1, "你", Style(""))
	if got := c.Plain()[1]; got != "   你" {
		t.Errorf("wide rune row = %q", got)
	}
}

func TestCanvasOverwritesWideCellsCleanly(t *testing.T) {
	c := NewCanvas(6, 1)
	c.Write(0, 0, "你好", Style(""))
	c.Write(1, 0, "x", Style(""))
	if got := c.Plain()[0]; got != " x好  " {
		t.Errorf("overwriting the second half of a wide rune produced %q", got)
	}
	c = NewCanvas(6, 1)
	c.Write(0, 0, "你好", Style(""))
	c.Write(0, 0, "x", Style(""))
	if got := c.Plain()[0]; got != "x 好  " {
		t.Errorf("overwriting the first half of a wide rune produced %q", got)
	}
}

func TestCanvasCombiningAndNegativeX(t *testing.T) {
	c := NewCanvas(4, 1)
	c.Write(1, 0, "e\u0301", Style(""))
	if got := c.Plain()[0]; got != " e\u0301  " {
		t.Errorf("combining mark row = %q", got)
	}
	c.Write(-2, 0, "abc", Style(""))
	if got := c.Plain()[0]; got != "ce\u0301  " {
		t.Errorf("negative-x clipping row = %q", got)
	}
	c.Write(0, 5, "ignored", Style(""))
	if next := c.Write(2, 0, "", Style("")); next != 2 {
		t.Errorf("empty write returned %d", next)
	}
}

func TestCanvasStylesAndFill(t *testing.T) {
	p := Palette{
		Background: Style("\033[44m"),
		Box:        Style("\033[43m\033[30m"),
		Cursor:     Style("\033[42m\033[30m"),
	}
	c := NewCanvas(4, 2)
	c.Fill(p.Background)
	c.FillRect(Rect{X: 1, Y: 0, Width: 2, Height: 1}, p.Box)
	c.Write(1, 0, "ab", p.Cursor)
	c.Write(1, 1, "z", p.Box)
	c.Write(9, 0, "ignored", p.Box)
	c.Write(0, 9, "ignored", p.Box)
	edge := NewCanvas(2, 2)
	edge.FillRect(Rect{X: -5, Y: -5, Width: 7, Height: 7}, p.Box)
	if got := edge.Plain(); got[0] != "  " || got[1] != "  " {
		t.Errorf("clipped FillRect = %#v", got)
	}
	rendered := c.String()
	for _, want := range []string{"\033[44m", "\033[43m", "\033[42m", "\033[0m", "ab", "z"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("styled output is missing %q: %q", want, rendered)
		}
	}
	if got := stripANSI(rendered); got != " ab \n z  " {
		t.Errorf("plain rendered grid = %q", got)
	}
	if rows := c.Plain(); len(rows) != 2 || rows[0] != " ab " || rows[1] != " z  " {
		t.Errorf("Plain = %#v", rows)
	}
	empty := NewCanvas(0, 3)
	if empty.String() != "" {
		t.Error("empty canvas rendered text")
	}
}

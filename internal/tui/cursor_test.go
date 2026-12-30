// SPDX-License-Identifier: MIT

package tui

import (
	"image/color"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestCursorColorParsesTrueColorStyles(t *testing.T) {
	if got := CursorColor(Style("\033[1;48;2;10;11;12m")); got != (color.RGBA{R: 10, G: 11, B: 12, A: 255}) {
		t.Errorf("background cursor color = %#v", got)
	}
	if got := CursorColor(Style("\033[1;38;2;20;21;22m")); got != (color.RGBA{R: 20, G: 21, B: 22, A: 255}) {
		t.Errorf("foreground fallback cursor color = %#v", got)
	}
	if got := CursorColor(Style("\033[1;38;2;1;2;3m\033[1;48;2;4;5;6m")); got != (color.RGBA{R: 4, G: 5, B: 6, A: 255}) {
		t.Errorf("background should win over foreground: %#v", got)
	}
	if got := CursorColor(Style("\033[1;48;2;4;5;6m\033[1;48;2;7;8;9m")); got != (color.RGBA{R: 4, G: 5, B: 6, A: 255}) {
		t.Errorf("first background cursor color = %#v, want 4;5;6", got)
	}
}

func TestCursorColorFallbacks(t *testing.T) {
	for _, style := range []Style{
		"",
		"\033[7m",
		"\033[1;48;5;12m",
		"\033[1;48;2;300;0;0m",
		"\033[1;48;2;bad;1;2m",
		"not-an-escape\033[",
		"\033[1;48;2;1;2m",
	} {
		if got := CursorColor(style); got != nil {
			t.Errorf("CursorColor(%q) = %#v, want nil", style, got)
		}
	}
	// A malformed 24-bit triple is ignored but a later valid foreground is used.
	if got := CursorColor(Style("\033[1;38;2;999;1;2;38;2;7;8;9m")); got != (color.RGBA{R: 7, G: 8, B: 9, A: 255}) {
		t.Errorf("malformed fg fallback = %#v", got)
	}
}

func TestNewCursor(t *testing.T) {
	c := NewCursor(3, 4, Style("\033[1;48;2;10;11;12m"))
	if c == nil || c.X != 3 || c.Y != 4 {
		t.Fatalf("NewCursor = %#v", c)
	}
	if c.Shape != tea.CursorBlock || !c.Blink {
		t.Errorf("cursor shape/blink = %v/%v", c.Shape, c.Blink)
	}
	if c.Color != (color.RGBA{R: 10, G: 11, B: 12, A: 255}) {
		t.Errorf("cursor color = %#v", c.Color)
	}
	plain := NewCursor(0, 0, Style("\033[7m"))
	if plain == nil || plain.Color != nil {
		t.Errorf("NO_COLOR cursor = %#v, want nil color", plain)
	}
}

// SPDX-License-Identifier: MIT

package tui

import (
	"image/color"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// CursorColor extracts a true-color RGB value from a palette SGR style. The
// background colour is preferred (text cursors in yoshinon are block cursors)
// and the foreground colour is used as a fallback. Styles without a 24-bit
// colour, including NO_COLOR reverse-video emphasis, return nil so the
// terminal keeps its default cursor colour.
func CursorColor(style Style) color.Color {
	s := string(style)
	var fg color.Color
	for i := 0; i < len(s); i++ {
		if s[i] != '\x1b' || i+1 >= len(s) || s[i+1] != '[' {
			continue
		}
		start := i + 2
		j := start
		for j < len(s) && (s[j] < '@' || s[j] > '~') {
			j++
		}
		if j >= len(s) {
			break
		}
		if s[j] == 'm' {
			params := strings.Split(s[start:j], ";")
			for k := 0; k+4 < len(params); k++ {
				if params[k+1] != "2" || (params[k] != "48" && params[k] != "38") {
					continue
				}
				r, errR := strconv.Atoi(params[k+2])
				g, errG := strconv.Atoi(params[k+3])
				b, errB := strconv.Atoi(params[k+4])
				if errR != nil || errG != nil || errB != nil ||
					r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
					continue
				}
				c := color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
				if params[k] == "48" {
					return c
				}
				if fg == nil {
					fg = c
				}
				k += 4
			}
		}
		i = j
	}
	return fg
}

// NewCursor returns a blinking terminal cursor at x,y styled from a palette
// cursor style. Theme colour overrides become the terminal cursor colour when
// 24-bit colours are enabled; NO_COLOR keeps the terminal default.
func NewCursor(x, y int, style Style) *tea.Cursor {
	c := tea.NewCursor(x, y)
	c.Blink = true
	c.Shape = tea.CursorBlock
	c.Color = CursorColor(style)
	return c
}

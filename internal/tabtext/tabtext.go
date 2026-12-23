// SPDX-License-Identifier: MIT

// Package tabtext implements dialog's --tab-correct text handling.
package tabtext

import (
	"strings"

	"github.com/mattn/go-runewidth"
)

// Correct converts each tab character to a single space.  This is what dialog
// does for prompts and other non-textbox widgets when --tab-correct is set.
func Correct(s string) string {
	return strings.ReplaceAll(s, "\t", " ")
}

// Expand converts tabs to spaces aligned to tabLen-column stops, resetting
// the column at line breaks.  A non-positive tabLen uses dialog's default of
// 8 columns.
func Expand(s string, tabLen int) string {
	if tabLen <= 0 {
		tabLen = 8
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		switch r {
		case '\t':
			n := tabLen - col%tabLen
			b.WriteString(strings.Repeat(" ", n))
			col += n
		case '\n', '\r':
			b.WriteRune(r)
			col = 0
		default:
			b.WriteRune(r)
			col += runewidth.RuneWidth(r)
		}
	}
	return b.String()
}

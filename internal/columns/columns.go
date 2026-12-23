// SPDX-License-Identifier: MIT

// Package columns implements dialog's --column-separator alignment for list
// item text.
package columns

import (
	"strings"

	"yoshinon/ui"
)

// Align splits every row on sep and pads each part to the widest part in its
// column, joining columns with a single space.  The separator itself is not
// displayed.  An empty separator returns rows unchanged.  Shorter rows are
// padded to the full aligned width, matching dialog's dlg_align_columns().
func Align(rows []string, sep string) []string {
	if sep == "" || len(rows) == 0 {
		return rows
	}
	split := make([][]string, len(rows))
	maxCols := 0
	for i, row := range rows {
		parts := strings.Split(row, sep)
		split[i] = parts
		if len(parts) > maxCols {
			maxCols = len(parts)
		}
	}
	maxWidth := make([]int, maxCols)
	for _, parts := range split {
		for i, part := range parts {
			if w := ui.Width(part); w > maxWidth[i] {
				maxWidth[i] = w
			}
		}
	}
	realWidth := maxCols - 1
	for _, w := range maxWidth {
		realWidth += w
	}
	aligned := make([]string, len(rows))
	for i, parts := range split {
		var b strings.Builder
		for j, part := range parts {
			if j > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(part)
			if pad := maxWidth[j] - ui.Width(part); pad > 0 {
				b.WriteString(strings.Repeat(" ", pad))
			}
		}
		if pad := realWidth - ui.Width(b.String()); pad > 0 {
			b.WriteString(strings.Repeat(" ", pad))
		}
		aligned[i] = b.String()
	}
	return aligned
}

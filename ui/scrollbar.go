// SPDX-License-Identifier: MIT

package ui

import (
	"fmt"
	"os"
)

const (
	// ScrollbarTrackCell and ScrollbarThumbCell are the cells used for the
	// right-margin scroll indicator drawn by --scrollbar.
	ScrollbarTrackCell = "░"
	ScrollbarThumbCell = "█"
)

// ScrollbarThumb returns the 0-based start row and length of the scrollbar
// thumb within a track of trackHeight cells.  total is the number of content
// rows, visible the number of rows shown at once and offset the first visible
// row.  When the content fits (total <= visible) the result is (0, 0) and no
// scrollbar should be drawn.
func ScrollbarThumb(total, visible, offset, trackHeight int) (start, length int) {
	if total <= 0 || visible <= 0 || trackHeight <= 0 || total <= visible {
		return 0, 0
	}
	if offset < 0 {
		offset = 0
	}
	if maxOffset := total - visible; offset > maxOffset {
		offset = maxOffset
	}
	length = trackHeight * visible / total
	if length < 1 {
		length = 1
	}
	if length > trackHeight {
		length = trackHeight
	}
	maxStart := trackHeight - length
	if maxStart <= 0 || total <= visible {
		return 0, length
	}
	start = offset * maxStart / (total - visible)
	if start < 0 {
		start = 0
	}
	if start > maxStart {
		start = maxStart
	}
	return start, length
}

// DrawScrollbar draws a vertical scroll indicator in the right margin at
// ANSI 1-based column col, starting at ANSI 1-based row top and occupying
// trackHeight rows.  The bar is only drawn when total exceeds visible.  The
// thumb uses thumbColor and the track uses trackColor; colors are full ANSI
// sequences as used by the widgets.
func DrawScrollbar(col, top, trackHeight, total, visible, offset int, thumbColor, trackColor string) {
	start, length := ScrollbarThumb(total, visible, offset, trackHeight)
	if length <= 0 {
		return
	}
	for i := 0; i < trackHeight; i++ {
		cell := ScrollbarTrackCell
		color := trackColor
		if i >= start && i < start+length {
			cell = ScrollbarThumbCell
			color = thumbColor
		}
		fmt.Fprintf(os.Stderr, "\033[%d;%dH%s%s\033[0m", top+i, col, color, cell)
	}
}

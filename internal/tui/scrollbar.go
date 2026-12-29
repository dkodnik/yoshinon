// SPDX-License-Identifier: MIT

package tui

const (
	// ScrollbarTrackCell and ScrollbarThumbCell are the cells used for the
	// right-margin scroll indicator drawn by --scrollbar.
	ScrollbarTrackCell = "░"
	ScrollbarThumbCell = "█"
)

// Scrollbar is the pure geometry of a vertical scrollbar track.
type Scrollbar struct {
	Track  Rect
	Start  int
	Length int
}

// LayoutScrollbar computes the thumb position and length inside track. When
// content fits, Length is zero and Draw emits nothing.
func LayoutScrollbar(track Rect, total, visible, offset int) Scrollbar {
	bar := Scrollbar{Track: track}
	if total <= 0 || visible <= 0 || track.Height <= 0 || total <= visible {
		return bar
	}
	if offset < 0 {
		offset = 0
	}
	if maxOffset := total - visible; offset > maxOffset {
		offset = maxOffset
	}
	length := track.Height * visible / total
	if length < 1 {
		length = 1
	}
	if length > track.Height {
		length = track.Height
	}
	bar.Length = length
	maxStart := track.Height - length
	if maxStart <= 0 {
		return bar
	}
	start := offset * maxStart / (total - visible)
	if start < 0 {
		start = 0
	}
	if start > maxStart {
		start = maxStart
	}
	bar.Start = start
	return bar
}

// Draw paints the scrollbar cells in thumb/track styles on c.
func (b Scrollbar) Draw(c *Canvas, thumb, track Style) {
	if c == nil || b.Length <= 0 || b.Track.Empty() {
		return
	}
	for i := 0; i < b.Track.Height; i++ {
		cell := ScrollbarTrackCell
		style := track
		if i >= b.Start && i < b.Start+b.Length {
			cell = ScrollbarThumbCell
			style = thumb
		}
		c.Write(b.Track.X, b.Track.Y+i, cell, style)
	}
}

// ScrollbarThumb returns the 0-based start row and length of the thumb for a
// track of trackHeight cells. It is kept as a convenience for geometry tests.
func ScrollbarThumb(total, visible, offset, trackHeight int) (start, length int) {
	bar := LayoutScrollbar(Rect{X: 0, Y: 0, Width: 1, Height: trackHeight}, total, visible, offset)
	return bar.Start, bar.Length
}

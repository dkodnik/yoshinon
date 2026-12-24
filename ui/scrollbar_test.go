// SPDX-License-Identifier: MIT

package ui

import (
	"fmt"
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestScrollbarThumb(t *testing.T) {
	tests := []struct {
		name                string
		total, visible, off int
		track               int
		wantStart, wantLen  int
	}{
		{"overflow start", 10, 5, 0, 5, 0, 2},
		{"overflow middle", 10, 5, 2, 5, 1, 2},
		{"overflow end", 10, 5, 5, 5, 3, 2},
		{"offset clamped low", 10, 5, -3, 5, 0, 2},
		{"offset clamped high", 10, 5, 99, 5, 3, 2},
		{"fits exactly", 5, 5, 0, 5, 0, 0},
		{"fits with room", 3, 5, 0, 5, 0, 0},
		{"tiny thumb", 100, 1, 0, 5, 0, 1},
		{"tiny thumb bottom", 100, 1, 99, 5, 4, 1},
		{"track smaller than thumb", 6, 5, 1, 2, 1, 1},
		{"bad total", 0, 5, 0, 5, 0, 0},
		{"bad visible", 10, 0, 0, 5, 0, 0},
		{"bad track", 10, 5, 0, 0, 0, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			start, length := ScrollbarThumb(test.total, test.visible, test.off, test.track)
			if start != test.wantStart || length != test.wantLen {
				t.Errorf("ScrollbarThumbCell(%d,%d,%d,%d) = (%d,%d), want (%d,%d)",
					test.total, test.visible, test.off, test.track,
					start, length, test.wantStart, test.wantLen)
			}
		})
	}
}

func TestDrawScrollbar(t *testing.T) {
	thumbColor := "\033[1;38;2;11;22;33m"
	trackColor := "\033[1;38;2;44;55;66m"
	out := testutil.CaptureStderr(t, 24, 80, func() {
		DrawScrollbar(61, 10, 5, 10, 5, 0, thumbColor, trackColor)
	})
	for _, want := range []string{
		fmt.Sprintf("\033[10;61H%s%s\033[0m", thumbColor, ScrollbarThumbCell),
		fmt.Sprintf("\033[11;61H%s%s\033[0m", thumbColor, ScrollbarThumbCell),
		fmt.Sprintf("\033[12;61H%s%s\033[0m", trackColor, ScrollbarTrackCell),
		fmt.Sprintf("\033[13;61H%s%s\033[0m", trackColor, ScrollbarTrackCell),
		fmt.Sprintf("\033[14;61H%s%s\033[0m", trackColor, ScrollbarTrackCell),
	} {
		if !strings.Contains(out, want) {
			t.Errorf("DrawScrollbar output does not contain %q:\n%q", want, out)
		}
	}

	// Moving the offset moves the thumb to the bottom of the track.
	out = testutil.CaptureStderr(t, 24, 80, func() {
		DrawScrollbar(61, 10, 5, 10, 5, 5, thumbColor, trackColor)
	})
	for _, want := range []string{
		fmt.Sprintf("\033[10;61H%s%s\033[0m", trackColor, ScrollbarTrackCell),
		fmt.Sprintf("\033[11;61H%s%s\033[0m", trackColor, ScrollbarTrackCell),
		fmt.Sprintf("\033[12;61H%s%s\033[0m", trackColor, ScrollbarTrackCell),
		fmt.Sprintf("\033[13;61H%s%s\033[0m", thumbColor, ScrollbarThumbCell),
		fmt.Sprintf("\033[14;61H%s%s\033[0m", thumbColor, ScrollbarThumbCell),
	} {
		if !strings.Contains(out, want) {
			t.Errorf("scrolled DrawScrollbar output does not contain %q:\n%q", want, out)
		}
	}

	out = testutil.CaptureStderr(t, 24, 80, func() {
		DrawScrollbar(61, 10, 5, 5, 5, 0, thumbColor, trackColor)
	})
	if strings.Contains(out, ScrollbarThumbCell) || strings.Contains(out, ScrollbarTrackCell) {
		t.Errorf("DrawScrollbar drew a bar when content fits: %q", out)
	}
}

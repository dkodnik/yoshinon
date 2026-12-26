// SPDX-License-Identifier: MIT

// Package ansi centralizes NO_COLOR detection and the non-color SGR styles
// used to keep keyboard focus visible when colors are disabled.
package ansi

import "os"

// Disabled reports whether NO_COLOR is set to a non-empty value, per
// https://no-color.org/.
func Disabled() bool {
	return os.Getenv("NO_COLOR") != ""
}

const (
	// Reset clears SGR attributes without selecting a color.
	Reset = "\033[0m"
	// Reverse selects reverse video for focused items when colors are off.
	Reverse = "\033[7m"
	// Bold emphasizes the item-help line when colors are off.
	Bold = "\033[1m"
)

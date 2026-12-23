// SPDX-License-Identifier: MIT

// Package buttoncode maps dialog button names to their exit codes and helps
// widgets resolve a --default-button selection.
package buttoncode

import "strings"

// Dialog exit codes shared by the button names accepted by --default-button.
const (
	OK     = 0
	Cancel = 1
	Help   = 2
	Extra  = 3
)

// Button identifies one visible button by its dialog exit code and by the
// widget-specific index used to focus it.
type Button struct {
	Code  int
	Index int
}

// Canonical returns the lower-case canonical name for one of the button names
// accepted by --default-button.  Matching is case-insensitive, like dialog.
func Canonical(name string) (string, bool) {
	lower := strings.ToLower(name)
	switch lower {
	case "ok", "yes", "no", "cancel", "help", "extra":
		return lower, true
	}
	return "", false
}

// Code returns the dialog exit code associated with a button name.  Unknown
// names return -1.
func Code(name string) int {
	canonical, ok := Canonical(name)
	if !ok {
		return -1
	}
	switch canonical {
	case "ok", "yes":
		return OK
	case "no", "cancel":
		return Cancel
	case "help":
		return Help
	case "extra":
		return Extra
	}
	return -1
}

// Resolve returns the index of the visible button matching name.  When name
// is empty, unknown or refers to a button that is not shown, it returns the
// index of the first visible button.  When no buttons are visible it returns
// fallback.
func Resolve(name string, buttons []Button, fallback int) int {
	if len(buttons) == 0 {
		return fallback
	}
	code := Code(name)
	if code >= 0 {
		for _, button := range buttons {
			if button.Code == code {
				return button.Index
			}
		}
	}
	return buttons[0].Index
}

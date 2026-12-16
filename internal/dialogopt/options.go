// SPDX-License-Identifier: MIT

// Package dialogopt parses the common options shared by every yoshinon box.
//
// Box-specific arguments are returned untouched, so callers only have to
// describe their own layout.  The parser intentionally stops at the first
// positional argument: like dialog, options that appear after the message are
// data, not options.
package dialogopt

import (
	"fmt"
	"strconv"
)

// Options holds the common visual, button, input and output options of a box.
// Empty values mean that the caller's default (normally the selected theme or
// the localized built-in label) should be kept.
type Options struct {
	Title       string
	Bgcolor     string
	Boxcolor    string
	Cursorcolor string
	Border      string

	// Button labels.  They are stored without angle brackets; the widgets add
	// them when drawing the button.
	OKLabel     string
	CancelLabel string
	YesLabel    string
	NoLabel     string
	DefaultNo   bool
	NoCancel    bool

	// List and input options.
	DefaultItem string
	MaxInput    int
	Timeout     int // seconds; 0 disables the timeout

	// Date/time formatting for calendar and timebox results.
	DateFormat string
	TimeFormat string

	// Result formatting options.
	OutputFD        int // file descriptor, defaults to stdout (1)
	SeparateOutput  bool
	OutputSeparator string
	SeparateWidget  string
	Quoted          bool
	SingleQuoted    bool
}

// MissingValueError reports an option that was not followed by a value.
type MissingValueError struct {
	Option string
}

func (e *MissingValueError) Error() string {
	return fmt.Sprintf("missing value for %s", e.Option)
}

// InvalidValueError reports an option value that could not be parsed.
type InvalidValueError struct {
	Option string
	Value  string
}

func (e *InvalidValueError) Error() string {
	return fmt.Sprintf("invalid value for %s: %s", e.Option, e.Value)
}

// Background renders an R;G;B value as a background color escape sequence.
func Background(rgb string) string {
	return "\033[1;48;2;" + rgb + "m"
}

// Box renders an R;G;B value as the box background with black foreground.
func Box(rgb string) string {
	return Background(rgb) + "\033[1;38;2;0;0;0m"
}

// Cursor renders an R;G;B value as a cursor/selection background.
func Cursor(rgb string) string {
	return Background(rgb)
}

// Parse consumes common options from the start of args and returns the
// remaining positional arguments.  Common options that are not present keep
// their value from defaults.
func Parse(args []string, defaults Options) (Options, []string, error) {
	opts := defaults
	if opts.OutputFD == 0 {
		opts.OutputFD = 1
	}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--":
			return opts, args[i+1:], nil
		case "--bgcolor":
			value, next, err := optionValue(args, i, "--bgcolor")
			if err != nil {
				return opts, nil, err
			}
			opts.Bgcolor = Background(value)
			i = next
		case "--boxcolor":
			value, next, err := optionValue(args, i, "--boxcolor")
			if err != nil {
				return opts, nil, err
			}
			opts.Boxcolor = Box(value)
			i = next
		case "--cursorcolor":
			value, next, err := optionValue(args, i, "--cursorcolor")
			if err != nil {
				return opts, nil, err
			}
			opts.Cursorcolor = Cursor(value)
			i = next
		case "--border":
			value, next, err := optionValue(args, i, "--border")
			if err != nil {
				return opts, nil, err
			}
			opts.Border = value
			i = next
		case "--title":
			value, next, err := optionValue(args, i, "--title")
			if err != nil {
				return opts, nil, err
			}
			opts.Title = value
			i = next
		case "--ok-label", "--ok-button":
			value, next, err := optionValue(args, i, args[i])
			if err != nil {
				return opts, nil, err
			}
			opts.OKLabel = value
			i = next
		case "--cancel-label", "--cancel-button":
			value, next, err := optionValue(args, i, args[i])
			if err != nil {
				return opts, nil, err
			}
			opts.CancelLabel = value
			i = next
		case "--yes-label", "--yes-button":
			value, next, err := optionValue(args, i, args[i])
			if err != nil {
				return opts, nil, err
			}
			opts.YesLabel = value
			i = next
		case "--no-label", "--no-button":
			value, next, err := optionValue(args, i, args[i])
			if err != nil {
				return opts, nil, err
			}
			opts.NoLabel = value
			i = next
		case "--scrolltext", "--scrollbar":
			// Accepted for compatibility with dialog/whiptail; textbox
			// already scrolls its contents.
		case "--defaultno":
			opts.DefaultNo = true
		case "--no-cancel", "--nocancel":
			opts.NoCancel = true
		case "--default-item":
			value, next, err := optionValue(args, i, "--default-item")
			if err != nil {
				return opts, nil, err
			}
			opts.DefaultItem = value
			i = next
		case "--max-input":
			value, next, err := optionValue(args, i, "--max-input")
			if err != nil {
				return opts, nil, err
			}
			n, err := nonNegativeInt(args[i], value)
			if err != nil {
				return opts, nil, err
			}
			opts.MaxInput = n
			i = next
		case "--timeout":
			value, next, err := optionValue(args, i, "--timeout")
			if err != nil {
				return opts, nil, err
			}
			n, err := nonNegativeInt("--timeout", value)
			if err != nil {
				return opts, nil, err
			}
			opts.Timeout = n
			i = next
		case "--date-format":
			value, next, err := optionValue(args, i, "--date-format")
			if err != nil {
				return opts, nil, err
			}
			opts.DateFormat = value
			i = next
		case "--time-format":
			value, next, err := optionValue(args, i, "--time-format")
			if err != nil {
				return opts, nil, err
			}
			opts.TimeFormat = value
			i = next
		case "--separate-output":
			opts.SeparateOutput = true
		case "--output-separator", "--separator":
			value, next, err := optionValue(args, i, args[i])
			if err != nil {
				return opts, nil, err
			}
			opts.OutputSeparator = value
			i = next
		case "--separate-widget":
			value, next, err := optionValue(args, i, "--separate-widget")
			if err != nil {
				return opts, nil, err
			}
			opts.SeparateWidget = value
			i = next
		case "--quoted":
			opts.Quoted = true
		case "--single-quoted":
			opts.SingleQuoted = true
		case "--stdout":
			opts.OutputFD = 1
		case "--output-fd":
			value, next, err := optionValue(args, i, "--output-fd")
			if err != nil {
				return opts, nil, err
			}
			n, err := nonNegativeInt("--output-fd", value)
			if err != nil {
				return opts, nil, err
			}
			opts.OutputFD = n
			i = next
		default:
			return opts, args[i:], nil
		}
	}
	return opts, nil, nil
}

func optionValue(args []string, i int, name string) (string, int, error) {
	next := i + 1
	if next >= len(args) {
		return "", i, &MissingValueError{Option: name}
	}
	return args[next], next, nil
}

func nonNegativeInt(option, value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 {
		return 0, &InvalidValueError{Option: option, Value: value}
	}
	return n, nil
}

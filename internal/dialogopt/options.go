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

	"yoshinon/internal/ansi"
	"yoshinon/internal/buttoncode"
)

// Options holds the common visual, button, input and output options of a box.
// Empty values mean that the caller's default (normally the selected theme or
// the localized built-in label) should be kept.
type Options struct {
	Title               string
	Bgcolor             string
	Boxcolor            string
	Cursorcolor         string
	Helpbgcolor         string
	Helpcolor           string
	Scrollbarthumbcolor string
	Scrollbartrackcolor string
	Border              string

	// Button labels.  They are stored without angle brackets; the widgets add
	// them when drawing the button.
	OKLabel       string
	CancelLabel   string
	YesLabel      string
	NoLabel       string
	ExtraButton   bool
	ExtraLabel    string
	HelpButton    bool
	HelpLabel     string
	DefaultNo     bool
	DefaultButton string
	NoCancel      bool
	NoOK          bool

	// List and input options.
	DefaultItem     string
	VisitItems      bool
	ColumnSeparator string
	TabCorrect      bool
	TabLen          int // tab width for --textbox; 0 means the default 8
	ItemHelp        bool
	HelpTags        bool
	HelpStatus      bool
	NoItems         bool
	NoTags          bool
	MaxInput        int
	Timeout         int // seconds; 0 disables the timeout

	// Date/time formatting for calendar and timebox results.
	DateFormat string
	TimeFormat string

	// Input options.
	InputFD    int // keyboard input file descriptor; 0 means stdin
	InputFDSet bool
	NoMouse    bool // disable terminal mouse tracking

	// Draw a right-margin scrollbar on overflowing scrollable widgets.
	Scrollbar bool

	// Result formatting options.
	OutputFD        int // file descriptor, defaults to stdout (1)
	SeparateOutput  bool
	OutputSeparator string
	SeparateWidget  string
	// SeparateWidgetSet records an explicit --separate-widget, including an
	// empty value, because chained results use a tab when the flag is absent.
	SeparateWidgetSet bool
	Quoted            bool
	SingleQuoted      bool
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

// UnknownButtonError reports a --default-button name that dialog does not
// recognize.
type UnknownButtonError struct {
	Value string
}

func (e *UnknownButtonError) Error() string {
	return fmt.Sprintf("unknown button name: %s", e.Value)
}

// Background renders an R;G;B value as a background color escape sequence.
func Background(rgb string) string {
	if ansi.Disabled() {
		return ansi.Reset
	}
	return "\033[1;48;2;" + rgb + "m"
}

// Box renders an R;G;B value as the box background with black foreground.
func Box(rgb string) string {
	if ansi.Disabled() {
		return ansi.Reset
	}
	return Background(rgb) + "\033[1;38;2;0;0;0m"
}

// Cursor renders an R;G;B value as a cursor/selection background.
func Cursor(rgb string) string {
	if ansi.Disabled() {
		return ansi.Reverse
	}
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
	for i := 0; i < len(args); {
		if args[i] == "--" {
			return opts, args[i+1:], nil
		}
		next, handled, err := Consume(args, i, &opts)
		if err != nil {
			return opts, nil, err
		}
		if !handled {
			return opts, args[i:], nil
		}
		i = next
	}
	return opts, nil, nil
}

// Consume parses the common option at args[i] into opts.  It returns the next
// index to inspect, whether args[i] was a common option, and any parse error.
// Unknown options and "--" are not consumed.
func Consume(args []string, i int, opts *Options) (int, bool, error) {
	if opts.OutputFD == 0 {
		opts.OutputFD = 1
	}
	switch args[i] {
	case "--bgcolor":
		value, next, err := optionValue(args, i, "--bgcolor")
		if err != nil {
			return i, true, err
		}
		opts.Bgcolor = Background(value)
		// Keep the --item-help line in sync with an explicit box background
		// override, as it was before themes gained dedicated help keys.
		opts.Helpbgcolor = Background(value)
		return next + 1, true, nil
	case "--boxcolor":
		value, next, err := optionValue(args, i, "--boxcolor")
		if err != nil {
			return i, true, err
		}
		opts.Boxcolor = Box(value)
		// The help line text and scrollbar track historically followed
		// --boxcolor; keep that override behaviour.  With NO_COLOR the help
		// line still uses bold so its emphasis is not lost.
		opts.Helpcolor = Box(value)
		if ansi.Disabled() {
			opts.Helpcolor = ansi.Bold
		}
		opts.Scrollbartrackcolor = Box(value)
		return next + 1, true, nil
	case "--cursorcolor":
		value, next, err := optionValue(args, i, "--cursorcolor")
		if err != nil {
			return i, true, err
		}
		opts.Cursorcolor = Cursor(value)
		opts.Scrollbarthumbcolor = Cursor(value)
		return next + 1, true, nil
	case "--border":
		value, next, err := optionValue(args, i, "--border")
		if err != nil {
			return i, true, err
		}
		opts.Border = value
		return next + 1, true, nil
	case "--title":
		value, next, err := optionValue(args, i, "--title")
		if err != nil {
			return i, true, err
		}
		opts.Title = value
		return next + 1, true, nil
	case "--ok-label", "--ok-button":
		value, next, err := optionValue(args, i, args[i])
		if err != nil {
			return i, true, err
		}
		opts.OKLabel = value
		return next + 1, true, nil
	case "--cancel-label", "--cancel-button":
		value, next, err := optionValue(args, i, args[i])
		if err != nil {
			return i, true, err
		}
		opts.CancelLabel = value
		return next + 1, true, nil
	case "--yes-label", "--yes-button":
		value, next, err := optionValue(args, i, args[i])
		if err != nil {
			return i, true, err
		}
		opts.YesLabel = value
		return next + 1, true, nil
	case "--no-label", "--no-button":
		value, next, err := optionValue(args, i, args[i])
		if err != nil {
			return i, true, err
		}
		opts.NoLabel = value
		return next + 1, true, nil
	case "--extra-button":
		opts.ExtraButton = true
		return i + 1, true, nil
	case "--extra-label":
		value, next, err := optionValue(args, i, "--extra-label")
		if err != nil {
			return i, true, err
		}
		opts.ExtraLabel = value
		return next + 1, true, nil
	case "--help-button":
		opts.HelpButton = true
		return i + 1, true, nil
	case "--help-label":
		value, next, err := optionValue(args, i, "--help-label")
		if err != nil {
			return i, true, err
		}
		opts.HelpLabel = value
		return next + 1, true, nil
	case "--scrolltext":
		// Accepted for compatibility with dialog/whiptail; textbox
		// already scrolls its contents.
		return i + 1, true, nil
	case "--scrollbar":
		opts.Scrollbar = true
		return i + 1, true, nil
	case "--defaultno":
		opts.DefaultNo = true
		opts.DefaultButton = ""
		return i + 1, true, nil
	case "--default-button":
		value, next, err := optionValue(args, i, "--default-button")
		if err != nil {
			return i, true, err
		}
		name, ok := buttoncode.Canonical(value)
		if !ok {
			return i, true, &UnknownButtonError{Value: value}
		}
		opts.DefaultButton = name
		opts.DefaultNo = buttoncode.Code(name) == buttoncode.Cancel
		return next + 1, true, nil
	case "--no-cancel", "--nocancel":
		opts.NoCancel = true
		return i + 1, true, nil
	case "--nook", "--no-ok":
		opts.NoOK = true
		return i + 1, true, nil
	case "--default-item":
		value, next, err := optionValue(args, i, "--default-item")
		if err != nil {
			return i, true, err
		}
		opts.DefaultItem = value
		return next + 1, true, nil
	case "--visit-items":
		opts.VisitItems = true
		return i + 1, true, nil
	case "--column-separator":
		value, next, err := optionValue(args, i, "--column-separator")
		if err != nil {
			return i, true, err
		}
		opts.ColumnSeparator = value
		return next + 1, true, nil
	case "--tab-correct":
		opts.TabCorrect = true
		return i + 1, true, nil
	case "--tab-len":
		value, next, err := optionValue(args, i, "--tab-len")
		if err != nil {
			return i, true, err
		}
		n, err := nonNegativeInt("--tab-len", value)
		if err != nil {
			return i, true, err
		}
		opts.TabLen = n
		return next + 1, true, nil
	case "--item-help":
		opts.ItemHelp = true
		return i + 1, true, nil
	case "--help-tags":
		opts.HelpTags = true
		return i + 1, true, nil
	case "--help-status":
		opts.HelpStatus = true
		return i + 1, true, nil
	case "--no-items", "--noitem":
		opts.NoItems = true
		return i + 1, true, nil
	case "--no-tags", "--notags":
		opts.NoTags = true
		return i + 1, true, nil
	case "--max-input":
		value, next, err := optionValue(args, i, "--max-input")
		if err != nil {
			return i, true, err
		}
		n, err := nonNegativeInt(args[i], value)
		if err != nil {
			return i, true, err
		}
		opts.MaxInput = n
		return next + 1, true, nil
	case "--timeout":
		value, next, err := optionValue(args, i, "--timeout")
		if err != nil {
			return i, true, err
		}
		n, err := nonNegativeInt("--timeout", value)
		if err != nil {
			return i, true, err
		}
		opts.Timeout = n
		return next + 1, true, nil
	case "--date-format":
		value, next, err := optionValue(args, i, "--date-format")
		if err != nil {
			return i, true, err
		}
		opts.DateFormat = value
		return next + 1, true, nil
	case "--time-format":
		value, next, err := optionValue(args, i, "--time-format")
		if err != nil {
			return i, true, err
		}
		opts.TimeFormat = value
		return next + 1, true, nil
	case "--separate-output":
		opts.SeparateOutput = true
		return i + 1, true, nil
	case "--output-separator", "--separator":
		value, next, err := optionValue(args, i, args[i])
		if err != nil {
			return i, true, err
		}
		opts.OutputSeparator = value
		return next + 1, true, nil
	case "--separate-widget":
		value, next, err := optionValue(args, i, "--separate-widget")
		if err != nil {
			return i, true, err
		}
		opts.SeparateWidget = value
		opts.SeparateWidgetSet = true
		return next + 1, true, nil
	case "--quoted":
		opts.Quoted = true
		return i + 1, true, nil
	case "--single-quoted":
		opts.SingleQuoted = true
		return i + 1, true, nil
	case "--stdout":
		opts.OutputFD = 1
		return i + 1, true, nil
	case "--input-fd":
		value, next, err := optionValue(args, i, "--input-fd")
		if err != nil {
			return i, true, err
		}
		n, err := nonNegativeInt("--input-fd", value)
		if err != nil {
			return i, true, err
		}
		opts.InputFD = n
		opts.InputFDSet = true
		return next + 1, true, nil
	case "--no-mouse":
		opts.NoMouse = true
		return i + 1, true, nil
	case "--output-fd":
		value, next, err := optionValue(args, i, "--output-fd")
		if err != nil {
			return i, true, err
		}
		n, err := nonNegativeInt("--output-fd", value)
		if err != nil {
			return i, true, err
		}
		opts.OutputFD = n
		return next + 1, true, nil
	}
	return i, false, nil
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

// SPDX-License-Identifier: MIT
package dialogopt

import (
	"errors"
	"testing"
)

func TestValueErrorMessages(t *testing.T) {
	missing := &MissingValueError{Option: "--title"}
	if got := missing.Error(); got != "missing value for --title" {
		t.Errorf("MissingValueError = %q", got)
	}
	invalid := &InvalidValueError{Option: "--timeout", Value: "bad"}
	if got := invalid.Error(); got != "invalid value for --timeout: bad" {
		t.Errorf("InvalidValueError = %q", got)
	}
}

func TestConsumeStartsOutputFD(t *testing.T) {
	var opts Options
	next, handled, err := Consume([]string{"--title", "T"}, 0, &opts)
	if err != nil || !handled || next != 2 {
		t.Fatalf("Consume = (%d, %v, %v)", next, handled, err)
	}
	if opts.OutputFD != 1 || opts.Title != "T" {
		t.Errorf("opts = %+v", opts)
	}
}

func TestMissingValueForEveryCommonOption(t *testing.T) {
	options := []string{
		"--bgcolor", "--boxcolor", "--cursorcolor", "--border", "--title",
		"--ok-label", "--ok-button", "--cancel-label", "--cancel-button",
		"--yes-label", "--yes-button", "--no-label", "--no-button",
		"--extra-label", "--help-label", "--default-button", "--default-item",
		"--column-separator", "--tab-len", "--max-input", "--timeout",
		"--date-format", "--time-format", "--output-separator", "--separator",
		"--separate-widget", "--input-fd", "--output-fd",
	}
	for _, option := range options {
		if _, _, err := Parse([]string{option}, Options{}); err == nil {
			t.Errorf("Parse(%q) succeeded, want missing value error", option)
		} else {
			var missing *MissingValueError
			if !errors.As(err, &missing) {
				t.Errorf("Parse(%q) error = %T, want MissingValueError", option, err)
			}
		}
	}
}

func TestScrolltextAndDefaultButtonMissing(t *testing.T) {
	got, rest, err := Parse([]string{"--scrolltext", "Message"}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rest) != 1 || rest[0] != "Message" {
		t.Errorf("rest = %#v", rest)
	}
	if got.OutputFD != 1 {
		t.Errorf("OutputFD = %d, want 1", got.OutputFD)
	}
}

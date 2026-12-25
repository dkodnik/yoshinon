// SPDX-License-Identifier: MIT
package dialogopt

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func encodeFuzzArgs(args ...string) string {
	return strings.Join(args, "\x00")
}

func decodeFuzzArgs(data string) []string {
	return strings.Split(data, "\x00")
}

// FuzzParse exercises the common-option parser with arbitrary argument lists.
// The seeds come from the unit tests above and cover option values, aliases,
// "--" escaping, invalid numbers and missing values.
func FuzzParse(f *testing.F) {
	seeds := [][]string{
		{},
		{"Message", "10", "40"},
		{"--title", "Title", "--bgcolor", "1;2;3", "--boxcolor", "4;5;6", "--cursorcolor", "7;8;9", "--border", "double", "Message", "10", "40"},
		{"--title", "T", "Message", "--border", "double"},
		{"--title", "--not-an-option", "Message"},
		{"--title"},
		{"--title", "T", "--", "--not-an-option", "value"},
		{
			"--ok-label", "Save", "--cancel-button", "Back", "--yes-label", "Sure",
			"--no-button", "Nope", "--extra-button", "--extra-label", "More",
			"--help-button", "--help-label", "Info", "--defaultno", "--no-cancel",
			"--nook", "--default-item", "b", "--item-help", "--help-tags",
			"--help-status", "--no-items", "--no-tags", "--visit-items",
			"--column-separator", "|", "--tab-correct", "--tab-len", "4",
			"--input-fd", "3", "--no-mouse", "--scrollbar", "--max-input", "12",
			"--timeout", "5", "--separate-output", "--output-separator", "|",
			"--separate-widget", ",", "--quoted", "--single-quoted",
			"--date-format", "%Y-%m-%d", "--time-format", "%H:%M:%S",
			"--output-fd", "3", "Message",
		},
		{"--title", "first", "--title", "second", "--max-input", "10", "--max-input", "20", "--output-fd", "2", "--stdout"},
		{"--max-input", "x"},
		{"--timeout", "-1"},
		{"--output-fd", "abc"},
		{"--tab-len", "x"},
		{"--tab-len", "-1"},
		{"--input-fd", "x"},
		{"--input-fd", "-1"},
		{"--noitem", "--notags", "Message"},
		{"--default-button", "ok", "Message"},
		{"--default-button", "CaNcEl", "Message"},
		{"--default-button", "unknown", "Message"},
		{"--default-button", "Message"},
		{"--default-button"},
		{"--theme", "dark", "--msgbox", "hello", "8", "40"},
		{"--and-widget", "--yesno", "continue?", "8", "40"},
	}
	for _, args := range seeds {
		f.Add(encodeFuzzArgs(args...))
	}
	defaults := Options{Title: "default", Border: "rounded", Bgcolor: "bg", Boxcolor: "box", Cursorcolor: "cursor"}
	f.Fuzz(func(t *testing.T, data string) {
		args := decodeFuzzArgs(data)
		opts, rest, err := Parse(args, defaults)
		if opts.OutputFD == 0 {
			t.Fatalf("Parse(%q) returned OutputFD 0", args)
		}
		if err != nil {
			var missing *MissingValueError
			var invalid *InvalidValueError
			var unknown *UnknownButtonError
			if !errors.As(err, &missing) && !errors.As(err, &invalid) && !errors.As(err, &unknown) {
				t.Fatalf("Parse(%q) returned unexpected error type %T: %v", args, err, err)
			}
			return
		}
		if len(rest) > len(args) {
			t.Fatalf("Parse(%q) returned %d rest args", args, len(rest))
		}
		want := args[len(args)-len(rest):]
		if !slices.Equal(rest, want) {
			t.Fatalf("Parse(%q) returned rest %q, not a suffix of args (want %q)", args, rest, want)
		}
	})
}

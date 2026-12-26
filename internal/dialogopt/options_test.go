// SPDX-License-Identifier: MIT
package dialogopt

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"yoshinon/internal/ansi"
)

func TestParseCommonOptions(t *testing.T) {
	defaults := Options{
		Title:       "default title",
		Bgcolor:     "bg",
		Boxcolor:    "box",
		Cursorcolor: "cursor",
		Border:      "rounded",
	}
	got, rest, err := Parse([]string{
		"--title", "Title",
		"--bgcolor", "1;2;3",
		"--boxcolor", "4;5;6",
		"--cursorcolor", "7;8;9",
		"--border", "double",
		"Message", "10", "40",
	}, defaults)
	if err != nil {
		t.Fatal(err)
	}
	want := Options{
		Title:               "Title",
		Bgcolor:             "\033[1;48;2;1;2;3m",
		Boxcolor:            "\033[1;48;2;4;5;6m\033[1;38;2;0;0;0m",
		Cursorcolor:         "\033[1;48;2;7;8;9m",
		Helpbgcolor:         "\033[1;48;2;1;2;3m",
		Helpcolor:           "\033[1;48;2;4;5;6m\033[1;38;2;0;0;0m",
		Scrollbarthumbcolor: "\033[1;48;2;7;8;9m",
		Scrollbartrackcolor: "\033[1;48;2;4;5;6m\033[1;38;2;0;0;0m",
		Border:              "double",
		OutputFD:            1,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse options = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(rest, []string{"Message", "10", "40"}) {
		t.Errorf("Parse rest = %#v", rest)
	}
}

func TestNoColorStyles(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if got := Background("1;2;3"); got != ansi.Reset {
		t.Errorf("Background with NO_COLOR = %q, want %q", got, ansi.Reset)
	}
	if got := Box("1;2;3"); got != ansi.Reset {
		t.Errorf("Box with NO_COLOR = %q, want %q", got, ansi.Reset)
	}
	if got := Cursor("1;2;3"); got != ansi.Reverse {
		t.Errorf("Cursor with NO_COLOR = %q, want %q", got, ansi.Reverse)
	}
	got, rest, err := Parse([]string{
		"--bgcolor", "1;2;3",
		"--boxcolor", "4;5;6",
		"--cursorcolor", "7;8;9",
		"Message",
	}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := Options{
		Bgcolor:             ansi.Reset,
		Boxcolor:            ansi.Reset,
		Cursorcolor:         ansi.Reverse,
		Helpbgcolor:         ansi.Reset,
		Helpcolor:           ansi.Bold,
		Scrollbarthumbcolor: ansi.Reverse,
		Scrollbartrackcolor: ansi.Reset,
		OutputFD:            1,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse with NO_COLOR = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(rest, []string{"Message"}) {
		t.Errorf("Parse rest = %#v", rest)
	}
}

func TestEmptyNoColorKeepsColors(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	if got := Background("1;2;3"); got != "\033[1;48;2;1;2;3m" {
		t.Errorf("Background with empty NO_COLOR = %q", got)
	}
	if got := Cursor("1;2;3"); got != "\033[1;48;2;1;2;3m" {
		t.Errorf("Cursor with empty NO_COLOR = %q", got)
	}
}

func TestParseKeepsDefaults(t *testing.T) {
	defaults := Options{
		Title:       "Title",
		Bgcolor:     "bg",
		Boxcolor:    "box",
		Cursorcolor: "cursor",
		Border:      "rounded",
	}
	got, rest, err := Parse([]string{"Message", "10", "40"}, defaults)
	if err != nil {
		t.Fatal(err)
	}
	defaults.OutputFD = 1
	if !reflect.DeepEqual(got, defaults) {
		t.Errorf("Parse changed defaults: %+v", got)
	}
	if !reflect.DeepEqual(rest, []string{"Message", "10", "40"}) {
		t.Errorf("Parse rest = %#v", rest)
	}
}

func TestParseStopsAtFirstPositional(t *testing.T) {
	got, rest, err := Parse([]string{"--title", "T", "Message", "--border", "double"}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "T" || got.Border != "" {
		t.Errorf("Parse options = %+v", got)
	}
	if !reflect.DeepEqual(rest, []string{"Message", "--border", "double"}) {
		t.Errorf("Parse rest = %#v", rest)
	}
}

func TestParseOptionValueMayLookLikeOption(t *testing.T) {
	got, rest, err := Parse([]string{"--title", "--not-an-option", "Message"}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "--not-an-option" {
		t.Errorf("title = %q", got.Title)
	}
	if !reflect.DeepEqual(rest, []string{"Message"}) {
		t.Errorf("Parse rest = %#v", rest)
	}
}

func TestParseMissingValue(t *testing.T) {
	_, _, err := Parse([]string{"--title"}, Options{})
	var missing *MissingValueError
	if !errors.As(err, &missing) {
		t.Fatalf("error = %v, want MissingValueError", err)
	}
	if missing.Option != "--title" {
		t.Errorf("option = %q, want --title", missing.Option)
	}
}

func TestParseEmpty(t *testing.T) {
	got, rest, err := Parse(nil, Options{Title: "default"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "default" || got.OutputFD != 1 || rest != nil {
		t.Errorf("Parse = (%+v, %#v), want default options, output fd 1 and nil rest", got, rest)
	}
}

func TestParseEscape(t *testing.T) {
	got, rest, err := Parse([]string{"--title", "T", "--", "--not-an-option", "value"}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "T" {
		t.Errorf("title = %q", got.Title)
	}
	if !reflect.DeepEqual(rest, []string{"--not-an-option", "value"}) {
		t.Errorf("rest = %#v", rest)
	}
}

func TestParseBehaviorAndResultOptions(t *testing.T) {
	got, rest, err := Parse([]string{
		"--ok-label", "Save",
		"--cancel-button", "Back",
		"--yes-label", "Sure",
		"--no-button", "Nope",
		"--extra-button",
		"--extra-label", "More",
		"--help-button",
		"--help-label", "Info",
		"--defaultno",
		"--no-cancel",
		"--nook",
		"--default-item", "b",
		"--item-help",
		"--help-tags",
		"--help-status",
		"--no-items",
		"--no-tags",
		"--visit-items",
		"--column-separator", "|",
		"--tab-correct",
		"--tab-len", "4",
		"--input-fd", "3",
		"--no-mouse",
		"--scrollbar",
		"--max-input", "12",
		"--timeout", "5",
		"--separate-output",
		"--output-separator", "|",
		"--separate-widget", ",",
		"--quoted",
		"--single-quoted",
		"--date-format", "%Y-%m-%d",
		"--time-format", "%H:%M:%S",
		"--output-fd", "3",
		"Message",
	}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := Options{
		OKLabel:           "Save",
		CancelLabel:       "Back",
		YesLabel:          "Sure",
		NoLabel:           "Nope",
		ExtraButton:       true,
		ExtraLabel:        "More",
		HelpButton:        true,
		HelpLabel:         "Info",
		DefaultNo:         true,
		NoCancel:          true,
		NoOK:              true,
		DefaultItem:       "b",
		ItemHelp:          true,
		HelpTags:          true,
		HelpStatus:        true,
		NoItems:           true,
		NoTags:            true,
		VisitItems:        true,
		ColumnSeparator:   "|",
		TabCorrect:        true,
		TabLen:            4,
		InputFD:           3,
		InputFDSet:        true,
		NoMouse:           true,
		Scrollbar:         true,
		MaxInput:          12,
		Timeout:           5,
		OutputFD:          3,
		SeparateOutput:    true,
		OutputSeparator:   "|",
		SeparateWidget:    ",",
		SeparateWidgetSet: true,
		Quoted:            true,
		SingleQuoted:      true,
		DateFormat:        "%Y-%m-%d",
		TimeFormat:        "%H:%M:%S",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(rest, []string{"Message"}) {
		t.Errorf("rest = %#v", rest)
	}
}

func TestParseLastValueWins(t *testing.T) {
	got, _, err := Parse([]string{
		"--title", "first", "--title", "second",
		"--max-input", "10", "--max-input", "20",
		"--output-fd", "2", "--stdout",
	}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "second" || got.MaxInput != 20 || got.OutputFD != 1 {
		t.Errorf("Parse = %+v", got)
	}
}

func TestParseInvalidNumbers(t *testing.T) {
	for _, args := range [][]string{
		{"--max-input", "x"},
		{"--timeout", "-1"},
		{"--output-fd", "abc"},
		{"--tab-len", "x"},
		{"--tab-len", "-1"},
		{"--input-fd", "x"},
		{"--input-fd", "-1"},
	} {
		_, _, err := Parse(args, Options{})
		var invalid *InvalidValueError
		if !errors.As(err, &invalid) {
			t.Errorf("%v: error = %v, want InvalidValueError", args, err)
		}
	}
}

func TestParseNoItemsNoTagsAliases(t *testing.T) {
	got, rest, err := Parse([]string{"--noitem", "--notags", "Message"}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !got.NoItems || !got.NoTags {
		t.Errorf("options = %+v, want NoItems and NoTags", got)
	}
	if !reflect.DeepEqual(rest, []string{"Message"}) {
		t.Errorf("rest = %#v", rest)
	}
}

func TestParseDefaultButton(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		canonical string
		defaultNo bool
	}{
		{"ok", []string{"--default-button", "ok"}, "ok", false},
		{"yes", []string{"--default-button", "yes"}, "yes", false},
		{"no", []string{"--default-button", "no"}, "no", true},
		{"cancel", []string{"--default-button", "cancel"}, "cancel", true},
		{"help", []string{"--default-button", "help"}, "help", false},
		{"extra", []string{"--default-button", "extra"}, "extra", false},
		{"case insensitive", []string{"--default-button", "CaNcEl"}, "cancel", true},
		{"defaultno then ok", []string{"--defaultno", "--default-button", "ok"}, "ok", false},
		{"defaultno then cancel", []string{"--defaultno", "--default-button", "cancel"}, "cancel", true},
		{"defaultno then help", []string{"--defaultno", "--default-button", "help"}, "help", false},
		{"ok then defaultno", []string{"--default-button", "ok", "--defaultno"}, "", true},
		{"cancel then defaultno", []string{"--default-button", "cancel", "--defaultno"}, "", true},
		{"last occurrence wins", []string{"--default-button", "ok", "--default-button", "no"}, "no", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, rest, err := Parse(append(test.args, "Message"), Options{})
			if err != nil {
				t.Fatal(err)
			}
			if got.DefaultButton != test.canonical {
				t.Errorf("DefaultButton = %q, want %q", got.DefaultButton, test.canonical)
			}
			if got.DefaultNo != test.defaultNo {
				t.Errorf("DefaultNo = %v, want %v", got.DefaultNo, test.defaultNo)
			}
			if !reflect.DeepEqual(rest, []string{"Message"}) {
				t.Errorf("rest = %#v", rest)
			}
		})
	}
}

func TestParseUnknownDefaultButton(t *testing.T) {
	for _, value := range []string{"", "unknown", "okay", "OK!"} {
		_, _, err := Parse([]string{"--default-button", value, "Message"}, Options{})
		var unknown *UnknownButtonError
		if !errors.As(err, &unknown) {
			t.Fatalf("%q: error = %v, want UnknownButtonError", value, err)
		}
		if unknown.Value != value {
			t.Errorf("%q: Value = %q", value, unknown.Value)
		}
		if !strings.Contains(unknown.Error(), value) {
			t.Errorf("%q: error message = %q", value, unknown.Error())
		}
	}
}

func TestParseDefaultButtonMissingValue(t *testing.T) {
	_, _, err := Parse([]string{"--default-button"}, Options{})
	var missing *MissingValueError
	if !errors.As(err, &missing) {
		t.Fatalf("error = %v, want MissingValueError", err)
	}
	if missing.Option != "--default-button" {
		t.Errorf("option = %q, want --default-button", missing.Option)
	}
}

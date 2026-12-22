// SPDX-License-Identifier: MIT
package dialogopt

import (
	"errors"
	"reflect"
	"testing"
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
		Title:       "Title",
		Bgcolor:     "\033[1;48;2;1;2;3m",
		Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;0;0;0m",
		Cursorcolor: "\033[1;48;2;7;8;9m",
		Border:      "double",
		OutputFD:    1,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse options = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(rest, []string{"Message", "10", "40"}) {
		t.Errorf("Parse rest = %#v", rest)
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
	} {
		_, _, err := Parse(args, Options{})
		var invalid *InvalidValueError
		if !errors.As(err, &invalid) {
			t.Errorf("%v: error = %v, want InvalidValueError", args, err)
		}
	}
}

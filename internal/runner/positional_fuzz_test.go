// SPDX-License-Identifier: MIT
package runner

import (
	"errors"
	"strings"
	"testing"
)

func encodeFuzzArgs(args ...string) string {
	return strings.Join(args, "\x00")
}

func decodeFuzzArgs(data string) []string {
	return strings.Split(data, "\x00")
}

func isExpectedPositionalError(err error, allowed ...error) bool {
	var invalid *invalidNumberError
	if errors.As(err, &invalid) {
		return true
	}
	for _, want := range allowed {
		if errors.Is(err, want) {
			return true
		}
	}
	return false
}

// FuzzParseListArgs fuzzes the positional argument parsing shared by menu,
// radiolist and checklist, including both list shapes, --no-items and
// --item-help.  Seeds mirror the integration and broken-list tests.
func FuzzParseListArgs(f *testing.F) {
	type seed struct {
		variant  uint8
		noItems  bool
		itemHelp bool
		args     []string
	}
	seeds := []seed{
		{0, false, false, []string{"Message", "10", "40", "3", "a", "Alpha", "b", "Bravo"}},
		{0, false, true, []string{"Message", "10", "40", "3", "a", "Alpha", "Hint A", "b", "Bravo", "Hint B"}},
		{0, true, false, []string{"Message", "10", "40", "3", "a", "b"}},
		{0, true, true, []string{"Message", "10", "40", "3", "a", "Hint A", "b", "Hint B"}},
		{1, false, false, []string{"Message", "10", "40", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}},
		{1, false, true, []string{"Message", "10", "40", "3", "a", "Alpha", "ON", "Hint A", "b", "Bravo", "OFF", "Hint B"}},
		{1, true, false, []string{"Message", "10", "40", "3", "a", "ON", "b", "off"}},
		{1, true, true, []string{"Message", "10", "40", "3", "a", "ON", "Hint A"}},
		{2, false, false, []string{"Pick", "10", "50", "3", "tag one", "Alpha", "ON", "tag two", "Bravo", "OFF"}},
		{2, false, true, []string{"Pick", "10", "50", "3", "tag one", "Alpha", "ON", "Hint A"}},
		{0, false, false, []string{"Message", "10", "40", "3", "a", "Alpha", "b"}},
		{1, false, false, []string{"Message", "10", "40", "3", "a", "Alpha", "ON", "b"}},
		{2, false, false, []string{"Message", "10", "40", "3", "a", "Alpha"}},
		{0, false, false, []string{"Message", "x", "40", "3"}},
		{1, false, false, []string{"Message", "10", "x", "3"}},
		{0, false, false, []string{"Message"}},
		{0, false, false, []string{}},
	}
	for _, s := range seeds {
		f.Add(s.variant, s.noItems, s.itemHelp, encodeFuzzArgs(s.args...))
	}
	f.Fuzz(func(t *testing.T, variant uint8, noItems, itemHelp bool, data string) {
		variant %= 3
		baseStep := 1
		broken := errMenuBroken
		if variant != 0 {
			baseStep = 2
			broken = errListBroken
		}
		rest := decodeFuzzArgs(data)
		parsed, err := parseListArgs(rest, baseStep, noItems, itemHelp, broken)
		if err != nil {
			if !isExpectedPositionalError(err, errMissingArgs, broken) {
				t.Fatalf("parseListArgs(%q, %d, %v, %v) returned unexpected error %T: %v",
					rest, baseStep, noItems, itemHelp, err, err)
			}
			return
		}
		if len(rest) < 4 {
			t.Fatalf("parseListArgs(%q) accepted fewer than 4 positional arguments", rest)
		}
		step := baseStep
		if !noItems {
			step++
		}
		if itemHelp {
			step++
		}
		if (len(rest)-4)%step != 0 {
			t.Fatalf("parseListArgs(%q) accepted %d list tokens not divisible by step %d", rest, len(rest)-4, step)
		}
		count := (len(rest) - 4) / step
		if len(parsed.Tags) != count || len(parsed.Items) != count {
			t.Fatalf("parseListArgs(%q) returned %d tags and %d items, want %d", rest, len(parsed.Tags), len(parsed.Items), count)
		}
		if baseStep == 1 && parsed.Status != nil {
			t.Fatalf("parseListArgs(%q) menu rows unexpectedly have statuses", rest)
		}
		if baseStep == 2 && len(parsed.Status) != count {
			t.Fatalf("parseListArgs(%q) returned %d statuses, want %d", rest, len(parsed.Status), count)
		}
		if itemHelp && len(parsed.HelpTexts) != count {
			t.Fatalf("parseListArgs(%q) returned %d help texts, want %d", rest, len(parsed.HelpTexts), count)
		}
		if !itemHelp && parsed.HelpTexts != nil {
			t.Fatalf("parseListArgs(%q) returned help texts without item-help", rest)
		}
	})
}

// FuzzParseFormArgs fuzzes --form positional parsing for 8-token fields and
// the 9-token --item-help variant.  Seeds come from the form integration and
// broken/invalid-number tests.
func FuzzParseFormArgs(f *testing.F) {
	type seed struct {
		itemHelp bool
		args     []string
	}
	seeds := []seed{
		{false, []string{"Fill", "10", "40", "3", "Name:", "1", "1", "Alice", "1", "10", "8", "8"}},
		{false, []string{"Profile", "12", "50", "2", "Name:", "1", "1", "Alice", "1", "10", "5", "5", "Age:", "2", "1", "30", "2", "10", "5", "5"}},
		{true, []string{"Fill", "10", "40", "3", "Name:", "1", "1", "Alice", "1", "10", "8", "8", "Type your name"}},
		{false, []string{"Fill", "10", "40", "3", "Name:", "1", "1", "Alice", "1", "10", "8"}},
		{false, []string{"Fill", "10", "40", "3"}},
		{false, []string{"Fill", "10", "40", "3", "Name:", "bad", "1", "v", "1", "1", "5", "5"}},
		{true, []string{"Fill", "x", "40", "3"}},
		{false, []string{"Fill", "10", "40"}},
		{false, []string{}},
	}
	for _, s := range seeds {
		f.Add(s.itemHelp, encodeFuzzArgs(s.args...))
	}
	f.Fuzz(func(t *testing.T, itemHelp bool, data string) {
		rest := decodeFuzzArgs(data)
		parsed, err := parseFormArgs(rest, itemHelp)
		if err != nil {
			if !isExpectedPositionalError(err, errMissingArgs, errFormBroken) {
				t.Fatalf("parseFormArgs(%q, %v) returned unexpected error %T: %v", rest, itemHelp, err, err)
			}
			return
		}
		if len(rest) < 4 {
			t.Fatalf("parseFormArgs(%q) accepted fewer than 4 positional arguments", rest)
		}
		step := 8
		if itemHelp {
			step = 9
		}
		if (len(rest)-4)%step != 0 {
			t.Fatalf("parseFormArgs(%q) accepted %d field tokens not divisible by step %d", rest, len(rest)-4, step)
		}
		want := (len(rest) - 4) / step
		if len(parsed.Items) != want {
			t.Fatalf("parseFormArgs(%q) returned %d items, want %d", rest, len(parsed.Items), want)
		}
		if itemHelp {
			for i, item := range parsed.Items {
				if item.Help != rest[4+i*step+8] {
					t.Fatalf("parseFormArgs(%q) item %d help = %q", rest, i, item.Help)
				}
			}
		}
	})
}

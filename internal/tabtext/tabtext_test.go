// SPDX-License-Identifier: MIT
package tabtext

import "testing"

func TestCorrect(t *testing.T) {
	if got := Correct("a\tb\tc"); got != "a b c" {
		t.Errorf("Correct = %q, want %q", got, "a b c")
	}
	if got := Correct("no tabs"); got != "no tabs" {
		t.Errorf("Correct without tabs = %q", got)
	}
}

func TestExpand(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		tabLen int
		want   string
	}{
		{"default width", "a\tb", 0, "a       b"},
		{"explicit four", "a\tb", 4, "a   b"},
		{"aligned to stop", "abc\tX", 4, "abc X"},
		{"leading tab", "\tx", 8, "        x"},
		{"tab at stop advances", "abcd\tx", 4, "abcd    x"},
		{"newline resets column", "ab\tcd\n\te", 4, "ab  cd\n    e"},
		{"wide characters", "日本\tx", 4, "日本    x"},
		{"negative width falls back", "a\tb", -1, "a       b"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Expand(test.in, test.tabLen); got != test.want {
				t.Errorf("Expand(%q, %d) = %q, want %q", test.in, test.tabLen, got, test.want)
			}
		})
	}
}

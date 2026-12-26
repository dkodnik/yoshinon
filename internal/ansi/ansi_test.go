// SPDX-License-Identifier: MIT

package ansi

import "testing"

func TestDisabled(t *testing.T) {
	for _, test := range []struct {
		value string
		want  bool
	}{
		{"", false},
		{"1", true},
		{"0", true},
		{"false", true},
	} {
		t.Run(test.value, func(t *testing.T) {
			t.Setenv("NO_COLOR", test.value)
			if got := Disabled(); got != test.want {
				t.Errorf("Disabled() with NO_COLOR=%q = %v, want %v", test.value, got, test.want)
			}
		})
	}
}

func TestStylesHaveNoColor(t *testing.T) {
	styles := map[string]string{
		"Reset":   Reset,
		"Reverse": Reverse,
		"Bold":    Bold,
	}
	for name, style := range styles {
		switch style {
		case "\033[0m", "\033[7m", "\033[1m":
		default:
			t.Errorf("%s = %q, want a non-color SGR sequence", name, style)
		}
	}
}

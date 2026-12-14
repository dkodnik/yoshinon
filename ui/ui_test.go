// SPDX-License-Identifier: MIT

package ui

import (
	"strings"
	"testing"
)

func TestWidth(t *testing.T) {
	tests := map[string]int{
		"":     0,
		"abc":  3,
		"café": 4,
		"你好":   4,
		"a你好b": 6,
		"日本語":  6,
		"<ОК>": 4,
	}
	for input, want := range tests {
		if got := Width(input); got != want {
			t.Errorf("Width(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestWrapText(t *testing.T) {
	tests := []struct {
		text  string
		width int
		want  []string
	}{
		{"hello world", 5, []string{"hello", "world"}},
		{"hello world", 20, []string{"hello world"}},
		{"abcdef", 3, []string{"abc", "def"}},
		{"你好世界", 4, []string{"你好", "世界"}},
		{"a\nb", 10, []string{"a", "b"}},
		{"one two three", 7, []string{"one two", "three"}},
	}
	for _, test := range tests {
		got := wrap_text(test.text, test.width)
		if len(got) != len(test.want) {
			t.Errorf("wrap_text(%q, %d) = %#v, want %#v", test.text, test.width, got, test.want)
			continue
		}
		for i := range got {
			if got[i] != test.want[i] {
				t.Errorf("wrap_text(%q, %d) = %#v, want %#v", test.text, test.width, got, test.want)
				break
			}
		}
	}
}

func TestWrapTextKeepsContent(t *testing.T) {
	text := "The quick brown fox 跳过了 the lazy dog"
	lines := wrap_text(text, 8)
	joined := strings.Join(lines, " ")
	if strings.Join(strings.Fields(joined), " ") != strings.Join(strings.Fields(text), " ") {
		t.Fatalf("wrapped text lost content: %#v", lines)
	}
	for _, line := range lines {
		if Width(line) > 8 {
			t.Errorf("line %q is wider than 8 columns", line)
		}
	}
}

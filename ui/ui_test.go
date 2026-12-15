// SPDX-License-Identifier: MIT

package ui

import (
	"strings"
	"testing"

	"yoshinon/internal/testutil"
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

func TestDrawBorders(t *testing.T) {
	tests := []struct {
		name       string
		borderType string
		contains   string
	}{
		{"rounded", "rounded", "╭"},
		{"normal", "normal", "┌"},
		{"thick", "thick", "┏"},
		{"double", "double", "╔"},
		{"hidden", "hidden", " "},
		{"unknown does not panic", "unknown", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out := testutil.CaptureStderr(t, 24, 80, func() {
				Draw_borders("\033[1;48;2;1;2;3m", "\033[1;48;2;4;5;6m", test.borderType, 10, 40)
			})
			if !strings.Contains(out, "\033c") {
				t.Errorf("screen was not cleared")
			}
			if test.contains != "" && !strings.Contains(out, test.contains) {
				t.Errorf("border %q not found in output", test.contains)
			}
			if !strings.Contains(out, "48;2;1;2;3") || !strings.Contains(out, "48;2;4;5;6") {
				t.Errorf("colors missing from output")
			}
		})
	}
}

func TestShowMessageFits(t *testing.T) {
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Show_message("Hello", "Title", "\033[1m", 40, 10)
	})
	for _, want := range []string{"Hello", "Title", "\033["} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
}

func TestShowMessageWraps(t *testing.T) {
	message := "The quick brown fox jumps over the lazy dog"
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Show_message(message, "Long", "\033[1m", 20, 12)
	})
	for _, word := range strings.Fields(message) {
		if !strings.Contains(out, word) {
			t.Errorf("wrapped output lost %q", word)
		}
	}
}

func TestShowMessageWrapsCJK(t *testing.T) {
	message := "你好世界这是一个很长的中文消息"
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Show_message(message, "标题", "\033[1m", 20, 12)
	})
	for _, part := range []string{"你好", "世界", "中文消息", "标题"} {
		if !strings.Contains(out, part) {
			t.Errorf("wrapped output lost %q", part)
		}
	}
}

func TestShowMessageExactWidth(t *testing.T) {
	message := strings.Repeat("x", 19)
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Show_message(message, "", "", 20, 12)
	})
	if !strings.Contains(out, message) {
		t.Errorf("message was not printed unchanged")
	}
}

func TestWrapTextEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		width int
	}{
		{"zero width", "abc", 0},
		{"leading spaces", "  abc", 2},
		{"trailing spaces", "abc  ", 3},
		{"empty", "", 4},
		{"only spaces", "   ", 1},
		{"long CJK", "一二三四五六七八九十", 3},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			lines := wrap_text(test.text, test.width)
			if len(lines) == 0 {
				t.Fatal("wrap_text returned no lines")
			}
			width := test.width
			if width < 1 {
				width = 1
			}
			for _, line := range lines {
				if Width(line) > width {
					t.Errorf("line %q is wider than %d", line, width)
				}
			}
		})
	}
}

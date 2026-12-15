// SPDX-License-Identifier: MIT

package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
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

func TestDrawBordersUsesAbsoluteCursorPositioning(t *testing.T) {
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Draw_borders("\033[1;48;2;1;2;3m", "\033[1;48;2;4;5;6m", "rounded", 10, 40)
	})
	// Raw-mode terminals do not translate LF into CR+LF, so writing the
	// frame with bare newlines made its rows drift diagonally across the
	// screen.  Every row must be placed with an absolute cursor move instead.
	if strings.Contains(out, "\n") {
		t.Errorf("Draw_borders emitted a bare newline:\n%q", out)
	}
	topLeft := "\033[8;21H╭"
	if !strings.Contains(out, topLeft) {
		t.Errorf("top-left border is not positioned with an absolute cursor move; missing %q", topLeft)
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

func TestFitSize(t *testing.T) {
	tests := []struct {
		name          string
		wsrow, wscol  int
		height, width int
		wantH, wantW  int
		wantOK        bool
	}{
		{"fits", 24, 80, 8, 40, 8, 40, true},
		{"clamps height", 10, 80, 20, 40, 6, 40, true},
		{"clamps width", 24, 20, 8, 80, 8, 16, true},
		{"clamps both", 10, 20, 20, 80, 6, 16, true},
		{"minimum box", 24, 80, 0, -5, 1, 1, true},
		{"exact minimum terminal", MinTermRows, MinTermCols, 20, 80, MinTermRows - 4, MinTermCols - 4, true},
		{"too few rows", MinTermRows - 1, 80, 8, 40, 0, 0, false},
		{"too few cols", 24, MinTermCols - 1, 8, 40, 0, 0, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			height, width, ok := FitSize(test.wsrow, test.wscol, test.height, test.width)
			if ok != test.wantOK || height != test.wantH || width != test.wantW {
				t.Errorf("FitSize = (%d, %d, %v), want (%d, %d, %v)",
					height, width, ok, test.wantH, test.wantW, test.wantOK)
			}
		})
	}
}

func TestFitListHeight(t *testing.T) {
	tests := []struct {
		height, listheight int
		want               int
	}{
		{24, 5, 5},
		{10, 10, 6},
		{6, 5, 2},
		{5, 5, 1},
		{3, 5, 1},
		{12, -1, 0},
		{12, 0, 0},
	}
	for _, test := range tests {
		if got := FitListHeight(test.height, test.listheight); got != test.want {
			t.Errorf("FitListHeight(%d, %d) = %d, want %d", test.height, test.listheight, got, test.want)
		}
	}
}

func TestClip(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		width int
		want  string
	}{
		{"unchanged", "alpha", 10, "alpha"},
		{"exact", "alpha", 5, "alpha"},
		{"cut ascii", "alpha", 3, "alp"},
		{"zero width", "alpha", 0, ""},
		{"negative width", "alpha", -3, ""},
		{"cut CJK", "你好世界", 5, "你好"},
		{"empty", "", 4, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Clip(test.text, test.width); got != test.want {
				t.Errorf("Clip(%q, %d) = %q, want %q", test.text, test.width, got, test.want)
			}
		})
	}
}

type noopModel struct{}

func (noopModel) Init() tea.Cmd                         { return nil }
func (m noopModel) Update(tea.Msg) (tea.Model, tea.Cmd) { return m, nil }
func (noopModel) View() tea.View                        { return tea.NewView("") }

func TestNewProgram(t *testing.T) {
	if p := NewProgram(noopModel{}); p == nil {
		t.Fatal("NewProgram returned nil")
	}
}

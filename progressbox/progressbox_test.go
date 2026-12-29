// SPDX-License-Identifier: MIT
package progressbox

import (
	"io"
	"os"
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func setGlobals() {
	height = 8
	width = 40
	message = "Loading"
	title = "Progress"
	border = "rounded"
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
}

func TestInnerRows(t *testing.T) {
	setGlobals()
	if got := innerRows(); got != 5 {
		t.Errorf("innerRows = %d, want 5", got)
	}
	height = 1
	if got := innerRows(); got != 1 {
		t.Errorf("small innerRows = %d, want 1", got)
	}
}

func TestRender(t *testing.T) {
	setGlobals()
	out := testutil.CaptureStderr(t, 24, 80, func() {
		render([]string{"alpha", "beta"}, 24, 80)
	})
	for _, want := range []string{"alpha", "beta", "Loading", "Progress"} {
		if !strings.Contains(out, want) {
			t.Errorf("render output does not contain %q", want)
		}
	}
}

func runProgressbox(t *testing.T, cfg Progressbox_config, stdin string) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(writer, stdin); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = reader
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Progressbox(cfg)
	})
	os.Stdin = oldStdin
	_ = reader.Close()
	return out
}

func TestRenderClampAndOverflow(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	lines := []string{"one", "two", "three", "four", "five", "six", "seven", "eight"}
	message = ""
	out := testutil.CaptureStderr(t, 24, 80, func() {
		// Narrow terminal column places innerCol below 1 and clamps it.
		render(lines, 24, 0)
		// Width 1 clamps innerWidth to 1 and triggers line clipping.
		width = 1
		render(lines, 24, 80)
	})
	if out == "" {
		t.Fatal("render produced no output")
	}
	// Blank rows are padded past the end of a short line list.
	width = 40
	message = "Msg"
	out = testutil.CaptureStderr(t, 24, 80, func() {
		render([]string{"only"}, 24, 80)
	})
	if !strings.Contains(out, "Msg") || !strings.Contains(out, "only") {
		t.Errorf("short render missing content: %q", out)
	}
}

func TestProgressboxStreams(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)
	cfg := Progressbox_config{
		Message: "Loading", Title: "Progress", Height: 8, Width: 40,
		Bgcolor:  "[1;48;2;1;2;3m",
		Boxcolor: "[1;48;2;4;5;6m[1;38;2;7;8;9m",
		Border:   "thick", TabCorrect: true,
	}
	input := "a\tb\r\nline2\nline3\nline4\nline5\nline6\nline7\nline8\r"
	out := runProgressbox(t, cfg, input)
	for _, want := range []string{"Loading", "Progress", "line8"} {
		if !strings.Contains(out, want) {
			t.Errorf("Progressbox output missing %q", want)
		}
	}
	if strings.Contains(out, "a\tb") {
		t.Errorf("TabCorrect did not expand tabs: %q", out)
	}
	// Empty stream still renders the box and returns immediately.
	emptyCfg := Progressbox_config{Message: "", Height: 1, Width: 1}
	out = runProgressbox(t, emptyCfg, "")
	if out == "" {
		t.Fatal("empty Progressbox produced no output")
	}
	// A stream with a final unterminated line flushes it before EOF.
	out = runProgressbox(t, Progressbox_config{Message: "M", Height: 8, Width: 40}, "first\nlast")
	if !strings.Contains(out, "last") {
		t.Errorf("unterminated final line missing: %q", out)
	}
	// Blank line and TabCorrect disabled path.
	out = runProgressbox(t, Progressbox_config{Message: "M", Height: 8, Width: 40}, "\n")
	if out == "" {
		t.Fatal("blank line Progressbox produced no output")
	}
}

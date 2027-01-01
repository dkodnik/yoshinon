// SPDX-License-Identifier: MIT
package textbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestReadLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(path, []byte("one\r\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := read_lines(path); strings.Join(got, "|") != "one|two" {
		t.Errorf("read_lines = %#v", got)
	}
	if err := os.WriteFile(path, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := read_lines(path); len(got) != 1 || got[0] != "" {
		t.Errorf("empty read_lines = %#v", got)
	}
	if err := os.WriteFile(path, []byte("\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := read_lines(path); len(got) != 1 || got[0] != "" {
		t.Errorf("newline read_lines = %#v", got)
	}
}

func TestRunTextboxRenderedAndExits(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "content.txt")
	content := "alpha\tbeta\r\nsecond line\n" + strings.Repeat("line\n", 20)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(cfg Textbox_config, input string) (string, int) {
		t.Helper()
		var code int
		out := testutil.RunWithPTY(t, 30, 100, input, func() {
			code = RunTextbox(cfg)
		})
		return out, code
	}
	cfg := Textbox_config{
		File: path, Height: 10, Width: 50, Title: "Viewer",
		Bgcolor:             "\033[1;48;2;1;2;3m",
		Cursorcolor:         "\033[1;48;2;10;11;12m",
		Boxcolor:            "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Scrollbarthumbcolor: "\033[1;48;2;22;23;24m\033[1;38;2;25;26;27m",
		Scrollbartrackcolor: "\033[1;48;2;28;29;30m\033[1;38;2;31;32;33m",
		Border:              "thick", OKLabel: "Yep", TabCorrect: true, TabLen: 4, Scrollbar: true,
	}
	out, code := run(cfg, "\r")
	if code != 0 {
		t.Errorf("RunTextbox ok = %d", code)
	}
	for _, want := range []string{"Viewer", "alpha   beta", "second line", "<Yep>", "█", "░"} {
		if !strings.Contains(out, want) {
			t.Errorf("RunTextbox output does not contain %q:\n%q", want, out)
		}
	}
	if _, code := run(cfg, "\x1b"); code != 255 {
		t.Errorf("RunTextbox esc = %d, want 255", code)
	}
	// Default options and TabCorrect false.
	minimal := Textbox_config{File: path, Height: 10, Width: 50}
	if _, code := run(minimal, "\r"); code != 0 {
		t.Errorf("RunTextbox minimal = %d", code)
	}
	// NoMouse flag.
	noMouse := minimal
	noMouse.NoMouse = true
	if _, code := run(noMouse, "\r"); code != 0 {
		t.Errorf("RunTextbox no-mouse = %d", code)
	}
	// Textbox wrapper success path.
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		Textbox(Textbox_config{File: path, Height: 10, Width: 50})
	})
}

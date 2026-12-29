// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestRunRemainingWrappersInProcess(t *testing.T) {
	load_theme(nil)
	dir := t.TempDir()
	text := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(text, []byte("line one\nline two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	regular := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(regular, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("textbox", func(t *testing.T) {
		out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
			run_textbox([]string{"--textbox", text, "10", "50"})
		})
		if !strings.Contains(out, "line one") {
			t.Errorf("run_textbox output missing content: %q", out)
		}
	})

	t.Run("form", func(t *testing.T) {
		var got string
		out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
			got = run_form([]string{"--form", "Profile", "12", "50", "2",
				"Name:", "1", "1", "Alice", "1", "10", "10", "10"})
		})
		if !strings.Contains(out, "Alice") || got != "Alice\n" {
			t.Errorf("run_form result = %q output=%q", got, out)
		}
	})

	t.Run("fselect", func(t *testing.T) {
		var got string
		testutil.RunWithPTY(t, 24, 80, "\r", func() {
			got = run_fselect([]string{"--fselect", regular, "12", "50"}, false)
		})
		if got != regular {
			t.Errorf("run_fselect = %q, want %q", got, regular)
		}
	})

	t.Run("dselect", func(t *testing.T) {
		var got string
		dirArg := dir + string(os.PathSeparator)
		testutil.RunWithPTY(t, 24, 80, "\r", func() {
			got = run_fselect([]string{"--dselect", dirArg, "12", "50"}, true)
		})
		if got == "" {
			t.Error("run_fselect(dselect) returned empty result")
		}
	})

	t.Run("calendar", func(t *testing.T) {
		var got string
		testutil.RunWithPTY(t, 24, 80, "\r", func() {
			got = run_calendar([]string{"--calendar", "Pick", "12", "50", "15", "6", "2026"})
		})
		if got != "15/06/2026" {
			t.Errorf("run_calendar = %q", got)
		}
	})

	t.Run("timebox", func(t *testing.T) {
		var got string
		testutil.RunWithPTY(t, 24, 80, "\r", func() {
			got = run_timebox([]string{"--timebox", "Pick", "12", "50", "12", "34", "56"})
		})
		if got != "12:34:56" {
			t.Errorf("run_timebox = %q", got)
		}
	})

	t.Run("pause", func(t *testing.T) {
		out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
			run_pause([]string{"--pause", "Wait", "8", "40", "5"})
		})
		if !strings.Contains(out, "Wait") {
			t.Errorf("run_pause output missing message: %q", out)
		}
	})

	t.Run("progressbox", func(t *testing.T) {
		old := os.Stdin
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			os.Stdin = old
			reader.Close()
		}()
		os.Stdin = reader
		if _, err := writer.WriteString("alpha\nbeta\n"); err != nil {
			t.Fatal(err)
		}
		writer.Close()
		out := testutil.CaptureStderr(t, 24, 80, func() {
			run_progressbox([]string{"--progressbox", "Working", "8", "40"})
		})
		if !strings.Contains(out, "Working") || !strings.Contains(out, "alpha") {
			t.Errorf("run_progressbox output = %q", out)
		}
	})
}

func TestMainHelperActionExitPaths(t *testing.T) {
	for _, test := range []struct {
		action string
		args   []string
	}{
		{"runbox-error", nil},
		{"report-default", nil},
		{"opt-value", nil},
	} {
		t.Run(test.action, func(t *testing.T) {
			t.Setenv("YOSHINON_MAIN_ACTION", test.action)
			_, stderr, err := testutil.RunCommand(t, helperCommand(t, test.args...), "")
			if got := exitCode(t, err); got != 1 {
				t.Errorf("%s exit = %d, want 1", test.action, got)
			}
			if stderr == "" {
				t.Errorf("%s produced no error output", test.action)
			}
		})
	}
}

func TestMainHelperParseArgsLanguageMissing(t *testing.T) {
	_, stderr, err := testutil.RunCommand(t, helperCommand(t, "--lang"), "")
	if got := exitCode(t, err); got != 1 {
		t.Fatalf("--lang missing value exit = %d, want 1", got)
	}
	if !strings.Contains(stderr, "missing") {
		t.Errorf("error does not mention missing value: %q", stderr)
	}
}

func TestMainHelperResultWriteError(t *testing.T) {
	t.Setenv("YOSHINON_CLOSE_STDOUT", "1")
	cmd := helperCommand(t, "--inputbox", "Type", "8", "40")
	out, err := testutil.RunCommandPTY(t, cmd, 30, 100, "hi\r", true)
	if err == nil {
		t.Fatalf("closed stdout should make result writing fail\n%s", out)
	}
}

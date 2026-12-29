// SPDX-License-Identifier: MIT
package textbox

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"yoshinon/internal/testutil"
)

func TestTextboxExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_TEXTBOX_EXIT_HELPER")
	if mode == "" {
		return
	}
	switch mode {
	case "missing":
		missing := filepath.Join(t.TempDir(), "missing.txt")
		RunTextbox(Textbox_config{File: missing, Height: 10, Width: 50})
	case "small":
		testutil.CaptureStderr(t, 8, 20, func() {
			RunTextbox(Textbox_config{File: os.DevNull, Height: 10, Width: 50})
		})
	case "wrapper":
		testutil.RunWithPTY(t, 30, 100, "\x1b", func() {
			Textbox(Textbox_config{File: os.DevNull, Height: 10, Width: 50, Title: "Text"})
		})
	}
	os.Exit(99)
}

func TestTextboxExitPaths(t *testing.T) {
	const envKey = "YOSHINON_TEXTBOX_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"missing", 1},
		{"small", 1},
		{"wrapper", 255},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestTextboxExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

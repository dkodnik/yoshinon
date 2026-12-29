// SPDX-License-Identifier: MIT
package form

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestFormExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_FORM_EXIT_HELPER")
	if mode == "" {
		return
	}
	cfg := Form_config{Height: 12, Width: 50, Items: []Item{{
		Label: "Name", ItemX: 10, ItemY: 1, LabelX: 1, LabelY: 1, FieldLen: 10, InputLen: 10,
	}}}
	switch mode {
	case "small":
		testutil.CaptureStderr(t, 8, 20, func() { RunForm(cfg) })
	case "wrapper":
		testutil.RunWithPTY(t, 30, 100, "\x1b", func() { Form(cfg) })
	}
	os.Exit(99)
}

func TestFormExitPaths(t *testing.T) {
	const envKey = "YOSHINON_FORM_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"small", 1},
		{"wrapper", 255},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestFormExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

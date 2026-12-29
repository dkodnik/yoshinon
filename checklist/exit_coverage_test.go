// SPDX-License-Identifier: MIT
package checklist

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestChecklistExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_CHECKLIST_EXIT_HELPER")
	if mode == "" {
		return
	}
	cfg := Checklist_config{Height: 12, Width: 40, Title: "Checklist", Message: "Pick"}
	switch mode {
	case "small":
		testutil.CaptureStderr(t, 8, 20, func() { RunChecklist(cfg) })
	case "wrapper":
		testutil.RunWithPTY(t, 30, 100, "\x1b", func() { Checklist(cfg) })
	}
	os.Exit(99)
}

func TestChecklistExitPaths(t *testing.T) {
	const envKey = "YOSHINON_CHECKLIST_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"small", 1},
		{"wrapper", 255},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestChecklistExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

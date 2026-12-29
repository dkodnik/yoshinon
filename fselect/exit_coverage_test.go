// SPDX-License-Identifier: MIT
package fselect

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestFselectExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_FSELECT_EXIT_HELPER")
	if mode == "" {
		return
	}
	cfg := Fselect_config{Path: t.TempDir() + "/", Height: 12, Width: 50, Title: "Files"}
	switch mode {
	case "small":
		testutil.CaptureStderr(t, 8, 20, func() { RunFselect(cfg) })
	case "wrapper":
		testutil.RunWithPTY(t, 30, 100, "\x1b", func() { Fselect(cfg) })
	}
	os.Exit(99)
}

func TestFselectExitPaths(t *testing.T) {
	const envKey = "YOSHINON_FSELECT_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"small", 1},
		{"wrapper", 255},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestFselectExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

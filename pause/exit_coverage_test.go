// SPDX-License-Identifier: MIT
package pause

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestPauseExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_PAUSE_EXIT_HELPER")
	if mode == "" {
		return
	}
	cfg := Pause_config{Height: 10, Width: 40, Message: "wait", Title: "Pause", Seconds: 5}
	switch mode {
	case "small":
		testutil.RunWithPTY(t, 8, 20, "", func() { RunPause(cfg) })
	case "wrapper":
		testutil.RunWithPTYMarker(t, 30, 100, "wait", "\x1b", func() { Pause(cfg) })
	}
	os.Exit(99)
}

func TestPauseExitPaths(t *testing.T) {
	const envKey = "YOSHINON_PAUSE_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"small", 1},
		{"wrapper", 255},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestPauseExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

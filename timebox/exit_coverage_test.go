// SPDX-License-Identifier: MIT
package timebox

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestTimeboxExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_TIMEBOX_EXIT_HELPER")
	if mode == "" {
		return
	}
	cfg := Timebox_config{Height: 10, Width: 50, Message: "time", Title: "Time", Hour: 1, Minute: 2, Second: 3}
	switch mode {
	case "small":
		testutil.CaptureStderr(t, 8, 20, func() { RunTimebox(cfg) })
	case "wrapper":
		testutil.RunWithPTY(t, 30, 100, "\x1b", func() { Timebox(cfg) })
	}
	os.Exit(99)
}

func TestTimeboxExitPaths(t *testing.T) {
	const envKey = "YOSHINON_TIMEBOX_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"small", 1},
		{"wrapper", 255},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestTimeboxExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

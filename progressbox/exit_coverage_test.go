// SPDX-License-Identifier: MIT
package progressbox

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestProgressboxExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_PROGRESSBOX_EXIT_HELPER")
	if mode == "" {
		return
	}
	cfg := Progressbox_config{Height: 8, Width: 40, Message: "Loading", Title: "Progress"}
	switch mode {
	case "small":
		testutil.CaptureStderr(t, 8, 20, func() { Progressbox(cfg) })
	case "read-error":
		dir, err := os.Open(t.TempDir())
		if err != nil {
			os.Exit(98)
		}
		os.Stdin = dir
		testutil.CaptureStderr(t, 24, 80, func() { Progressbox(cfg) })
	}
	os.Exit(99)
}

func TestProgressboxExitPaths(t *testing.T) {
	const envKey = "YOSHINON_PROGRESSBOX_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"small", 1},
		{"read-error", 1},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestProgressboxExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

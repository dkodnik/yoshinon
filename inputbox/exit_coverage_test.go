// SPDX-License-Identifier: MIT
package inputbox

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestInputboxExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_INPUTBOX_EXIT_HELPER")
	if mode == "" {
		return
	}
	cfg := Inputbox_config{Height: 10, Width: 40, Listheight: 1, Message: "value", Title: "Input"}
	switch mode {
	case "small":
		testutil.RunWithPTY(t, 8, 20, "", func() { RunInputbox(cfg) })
	case "wrapper":
		testutil.RunWithPTYMarker(t, 30, 100, "value", "\x1b", func() { Inputbox(cfg) })
	}
	os.Exit(99)
}

func TestInputboxExitPaths(t *testing.T) {
	const envKey = "YOSHINON_INPUTBOX_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"small", 1},
		{"wrapper", 255},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestInputboxExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

// SPDX-License-Identifier: MIT
package passwordbox

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestPasswordboxExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_PASSWORDBOX_EXIT_HELPER")
	if mode == "" {
		return
	}
	cfg := Passwordbox_config{Height: 10, Width: 40, Listheight: 1, Message: "value", Title: "Pass"}
	switch mode {
	case "small":
		testutil.RunWithPTY(t, 8, 20, "", func() { RunPasswordbox(cfg) })
	case "wrapper":
		testutil.RunWithPTYMarker(t, 30, 100, "value", "\x1b", func() { Passwordbox(cfg) })
	}
	os.Exit(99)
}

func TestPasswordboxExitPaths(t *testing.T) {
	const envKey = "YOSHINON_PASSWORDBOX_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"small", 1},
		{"wrapper", 255},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestPasswordboxExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

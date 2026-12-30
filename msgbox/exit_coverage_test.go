// SPDX-License-Identifier: MIT
package msgbox

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestMsgboxExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_MSGBOX_EXIT_HELPER")
	if mode == "" {
		return
	}
	cfg := Msgbox_config{Height: 10, Width: 40, Message: "hi", Title: "Msg"}
	switch mode {
	case "small":
		testutil.RunWithPTY(t, 8, 20, "", func() { RunMsgbox(cfg) })
	case "infobox-small":
		testutil.RunWithPTY(t, 8, 20, "", func() { Infobox(cfg) })
	case "wrapper":
		testutil.RunWithPTYMarker(t, 30, 100, "hi", "\x1b", func() { Msgbox(cfg) })
	}
	os.Exit(99)
}

func TestMsgboxExitPaths(t *testing.T) {
	const envKey = "YOSHINON_MSGBOX_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"small", 1},
		{"infobox-small", 1},
		{"wrapper", 255},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestMsgboxExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

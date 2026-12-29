// SPDX-License-Identifier: MIT
package calendar

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestCalendarExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_CALENDAR_EXIT_HELPER")
	if mode == "" {
		return
	}
	cfg := Calendar_config{Height: 12, Width: 50, Day: 1, Month: 1, Year: 2026}
	switch mode {
	case "small":
		testutil.CaptureStderr(t, 8, 20, func() { RunCalendar(cfg) })
	case "wrapper":
		testutil.RunWithPTY(t, 30, 100, "\x1b", func() { Calendar(cfg) })
	}
	os.Exit(99)
}

func TestCalendarExitPaths(t *testing.T) {
	const envKey = "YOSHINON_CALENDAR_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"small", 1},
		{"wrapper", 255},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestCalendarExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

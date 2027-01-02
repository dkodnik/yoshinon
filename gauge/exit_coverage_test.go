// SPDX-License-Identifier: MIT
package gauge

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestGaugeExitHelper(t *testing.T) {
	mode := os.Getenv("YOSHINON_GAUGE_EXIT_HELPER")
	if mode == "" {
		return
	}
	cfg := Gauge_config{Height: 8, Width: 40, Message: "Loading", Title: "Gauge"}
	switch mode {
	case "small":
		reader, writer, err := os.Pipe()
		if err != nil {
			os.Exit(98)
		}
		os.Stdin = reader
		t.Cleanup(func() { writer.Close(); reader.Close() })
		testutil.CaptureStderr(t, 8, 20, func() { Gauge(cfg) })
	case "stat-error":
		if err := os.Stdin.Close(); err != nil {
			os.Exit(98)
		}
		testutil.CaptureStderr(t, 24, 80, func() { Gauge(cfg) })
	case "no-pipe":
		f, err := os.CreateTemp(t.TempDir(), "empty")
		if err != nil {
			os.Exit(98)
		}
		os.Stdin = f
		testutil.CaptureStderr(t, 24, 80, func() { Gauge(cfg) })
	case "not-number":
		path := t.TempDir() + "/input"
		if err := os.WriteFile(path, []byte("abc\n"), 0o600); err != nil {
			os.Exit(98)
		}
		f, err := os.Open(path)
		if err != nil {
			os.Exit(98)
		}
		os.Stdin = f
		testutil.CaptureStderr(t, 24, 80, func() { Gauge(cfg) })
	}
	os.Exit(99)
}

func TestGaugeExitPaths(t *testing.T) {
	const envKey = "YOSHINON_GAUGE_EXIT_HELPER"
	for _, tc := range []struct {
		mode string
		code int
	}{
		{"small", 1},
		{"stat-error", 1},
		{"no-pipe", 1},
		{"not-number", 1},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestGaugeExitHelper$")
			cmd.Env = append(os.Environ(), envKey+"="+tc.mode)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d (output: %s)", err, tc.code, out)
			}
		})
	}
}

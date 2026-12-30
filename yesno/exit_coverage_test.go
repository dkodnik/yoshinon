// SPDX-License-Identifier: MIT
package yesno

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"yoshinon/internal/testutil"
)

func TestYesnoExitHelper(t *testing.T) {
	if os.Getenv("YOSHINON_YESNO_EXIT_HELPER") == "" {
		return
	}
	testutil.RunWithPTY(t, 8, 20, "", func() {
		Yesno(Yesno_config{Height: 10, Width: 40, Message: "ok?"})
	})
	os.Exit(99)
}

func TestYesnoExitPaths(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestYesnoExitHelper$")
	cmd.Env = append(os.Environ(), "YOSHINON_YESNO_EXIT_HELPER=1")
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("exit = %v, want 1 (output: %s)", err, out)
	}
}

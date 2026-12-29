// SPDX-License-Identifier: MIT
package runner

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
	"yoshinon/internal/dialogopt"
)

const runnerExitHelperEnv = "YOSHINON_RUNNER_EXIT_HELPER"

func TestRunnerExitHelper(t *testing.T) {
	action := os.Getenv(runnerExitHelperEnv)
	if action == "" {
		return
	}
	switch action {
	case "missing":
		exitArgError(errMissingArgs)
	case "menu-broken":
		exitArgError(errMenuBroken)
	case "list-broken":
		exitArgError(errListBroken)
	case "form-broken":
		exitArgError(errFormBroken)
	case "invalid-number":
		exitArgError(&invalidNumberError{value: "wat"})
	case "other":
		exitArgError(errors.New("boom"))
	case "toint":
		ToInt("not-a-number")
	case "needargs":
		NeedArgs([]string{"only"}, 0, 2)
	case "boxinput-badfd":
		boxInput(dialogopt.Options{InputFDSet: true, InputFD: -1})
	case "boxinput-write-only":
		boxInput(dialogopt.Options{InputFDSet: true, InputFD: 1})
	case "boxinput-dup":
		dupInputFD = func(int) (int, error) { return -1, unix.EMFILE }
		boxInput(dialogopt.Options{InputFDSet: true, InputFD: 0})
	}
	os.Exit(99)
}

func TestRunnerExitPaths(t *testing.T) {
	actions := []string{
		"missing", "menu-broken", "list-broken", "form-broken",
		"invalid-number", "other", "toint", "needargs",
		"boxinput-badfd", "boxinput-write-only", "boxinput-dup",
	}
	for _, action := range actions {
		t.Run(action, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestRunnerExitHelper$")
			cmd.Env = append(os.Environ(), runnerExitHelperEnv+"="+action)
			out, err := cmd.CombinedOutput()
			exitErr, ok := err.(*exec.ExitError)
			if !ok || exitErr.ExitCode() != 1 {
				t.Fatalf("exit = %v, want status 1 (output: %s)", err, out)
			}
			if !strings.Contains(string(out), "report at:") {
				t.Errorf("error report missing from output: %s", out)
			}
		})
	}
}

// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"yoshinon/internal/compat"
)

// compatYoshinonInvocation runs the current test binary in helper mode so the
// real main() executes in a child process with the desired CLI arguments.
func compatYoshinonInvocation(t *testing.T, input string, args ...string) compat.Invocation {
	t.Helper()
	data, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	env := []string{
		"YOSHINON_MAIN_HELPER=1",
		"YOSHINON_MAIN_ARGS=" + string(data),
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, "config"),
		"YOSHINON_LANG=en",
		"YOSHINON_THEME=default",
		"YOSHINON_I18N_AUTO=0",
		"LC_ALL=C",
		"LC_MESSAGES=",
		"LANGUAGE=",
		"LANG=C",
	}
	return compat.Invocation{
		Args:           []string{"-test.run=^TestMainHelper$"},
		Input:          input,
		Env:            env,
		Rows:           24,
		Cols:           80,
		ResultOnStderr: false,
	}
}

// TestCompatHarnessSmoke is opt-in: without YOSHINON_COMPAT=1 (or with no
// installed reference dialog/whiptail) it skips cleanly.
func TestCompatHarnessSmoke(t *testing.T) {
	if !compat.Enabled() {
		t.Skip("set YOSHINON_COMPAT=1 to run compatibility tests against real dialog/whiptail")
	}
	for _, name := range []string{"dialog", "whiptail"} {
		name := name
		t.Run(name, func(t *testing.T) {
			reference, ok := compat.FindReference(name)
			if !ok {
				t.Skipf("reference %s binary is not installed", name)
			}
			args := []string{"--msgbox", "Compatibility smoke test", "8", "40"}
			refResult, err := compat.Run(reference, compat.Invocation{
				Args:           args,
				Input:          "\r",
				Rows:           24,
				Cols:           80,
				ResultOnStderr: true,
			})
			if err != nil {
				t.Fatalf("run reference %s: %v", reference, err)
			}
			// Native yoshinon expects the box type first and writes results
			// on stdout; the argument-order and stream conventions of
			// dialog/whiptail belong to the wrapper and are covered by the
			// corpus in Stage 4.3.
			yoshinonResult, err := compat.Run(os.Args[0], compatYoshinonInvocation(t, "\r", boxFirst(args...)...))
			if err != nil {
				t.Fatalf("run yoshinon: %v", err)
			}
			if diffs := compat.Compare(refResult, yoshinonResult); len(diffs) != 0 {
				t.Fatalf("reference %s and yoshinon differ: %v\nreference screen:\n%s\nyoshinon screen:\n%s",
					name, diffs, refResult.Screen, yoshinonResult.Screen)
			}
		})
	}
}

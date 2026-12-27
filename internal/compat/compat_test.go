// SPDX-License-Identifier: MIT

package compat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnabled(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{"", false},
		{"0", false},
		{"false", false},
		{"1", true},
		{"true", true},
		{"YES", true},
		{" on ", false},
	}
	for _, tc := range tests {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("YOSHINON_COMPAT", tc.value)
			if got := Enabled(); got != tc.want {
				t.Fatalf("Enabled() with %q = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestCompare(t *testing.T) {
	base := Result{ExitCode: 0, Result: "ok\n"}
	if diffs := Compare(base, base); len(diffs) != 0 {
		t.Fatalf("identical results differ: %v", diffs)
	}
	got := Result{ExitCode: 1, Result: "no\n", TimedOut: true}
	diffs := Compare(base, got)
	if len(diffs) != 3 {
		t.Fatalf("got %d differences, want 3: %v", len(diffs), diffs)
	}
	joined := diffs[0].String() + "\n" + diffs[1].String() + "\n" + diffs[2].String()
	for _, want := range []string{"exit code", "result stream", "timeout"} {
		if !strings.Contains(joined, want) {
			t.Errorf("differences do not mention %q: %s", want, joined)
		}
	}
}

func TestMergeEnv(t *testing.T) {
	base := []string{"A=1", "B=2", "C=3"}
	got := mergeEnv(base, []string{"B=override", "D=4"})
	want := []string{"A=1", "C=3", "B=override", "D=4"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("mergeEnv = %v, want %v", got, want)
	}
	if strings.Join(mergeEnv(base, nil), "|") != strings.Join(base, "|") {
		t.Fatalf("mergeEnv without overrides changed the base environment")
	}
}

func TestWithDefaultTerm(t *testing.T) {
	base := []string{"HOME=/tmp", "TERM="}
	got := withDefaultTerm(base)
	if !containsEnv(got, "TERM=xterm") {
		t.Fatalf("withDefaultTerm(%v) = %v, want TERM=xterm", base, got)
	}
	kept := withDefaultTerm([]string{"TERM=screen-256color"})
	if !containsEnv(kept, "TERM=screen-256color") || containsEnv(kept, "TERM=xterm") {
		t.Fatalf("withDefaultTerm overwrote non-empty TERM: %v", kept)
	}
}

func containsEnv(env []string, want string) bool {
	for _, entry := range env {
		if entry == want {
			return true
		}
	}
	return false
}

func TestFindReferenceSkipsYoshinonWrapper(t *testing.T) {
	dir := t.TempDir()
	wrapperDir := filepath.Join(dir, "bin")
	if err := os.Mkdir(wrapperDir, 0o755); err != nil {
		t.Fatal(err)
	}
	wrapper := filepath.Join(wrapperDir, "whiptail")
	if err := os.WriteFile(wrapper, []byte("#!/usr/bin/env bash\n# yoshinon-wrapper\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	realDir := filepath.Join(dir, "ref")
	if err := os.Mkdir(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	real := filepath.Join(realDir, "whiptail")
	if err := os.WriteFile(real, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YOSHINON_COMPAT_WHIPTAIL", "")
	t.Setenv("PATH", wrapperDir+string(os.PathListSeparator)+realDir)

	found, ok := FindReference("whiptail")
	if !ok {
		t.Fatal("FindReference did not find the usable reference binary")
	}
	if filepath.Base(found) != "whiptail" || found == wrapper {
		t.Fatalf("FindReference returned %q, want %q (not the wrapper)", found, real)
	}

	t.Setenv("YOSHINON_COMPAT_WHIPTAIL", wrapper)
	if got, ok := FindReference("whiptail"); ok {
		t.Fatalf("FindReference accepted wrapper override %q", got)
	}
}

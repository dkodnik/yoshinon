// SPDX-License-Identifier: MIT
package version

import (
	"runtime/debug"
	"strings"
	"testing"

	i18n "yoshinon/i18n"
	"yoshinon/internal/testutil"
)

func withBuildInfo(t *testing.T, info *debug.BuildInfo, ok bool) {
	t.Helper()
	original := readBuildInfo
	readBuildInfo = func() (*debug.BuildInfo, bool) { return info, ok }
	t.Cleanup(func() { readBuildInfo = original })
}

func TestVersionEnglish(t *testing.T) {
	withBuildInfo(t, &debug.BuildInfo{
		Deps: []*debug.Module{{Path: bubbleTeaModule, Version: "v2.3.0"}},
	}, true)
	out := testutil.CaptureStdout(t, func() {
		Version("9.9", "abcdef1")
	})
	for _, want := range []string{
		"#Meet the modern TUI",
		"Licensed under the MIT License",
		"yoshinon : 9.9",
		"Commit ID : abcdef1",
		"Powered by Bubble Tea v2.3.0",
		"Copyright (C) 2023 Moe-hacker, 2026 dkodnik",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("version output does not contain %q:\n%s", want, out)
		}
	}
}

func TestVersionNoColor(t *testing.T) {
	withBuildInfo(t, &debug.BuildInfo{
		Deps: []*debug.Module{{Path: bubbleTeaModule, Version: "v2.3.0"}},
	}, true)
	t.Setenv("NO_COLOR", "1")
	out := testutil.CaptureStdout(t, func() {
		Version("9.9", "abcdef1")
	})
	if strings.Contains(out, "\033[") {
		t.Errorf("--version emitted ANSI escapes with NO_COLOR:\n%q", out)
	}
	for _, want := range []string{"yoshinon : 9.9", "Commit ID : abcdef1", "Powered by Bubble Tea v2.3.0"} {
		if !strings.Contains(out, want) {
			t.Errorf("--version with NO_COLOR does not contain %q:\n%s", want, out)
		}
	}
}

func TestVersionColorWhenNoColorEmpty(t *testing.T) {
	withBuildInfo(t, &debug.BuildInfo{
		Deps: []*debug.Module{{Path: bubbleTeaModule, Version: "v2.3.0"}},
	}, true)
	t.Setenv("NO_COLOR", "")
	out := testutil.CaptureStdout(t, func() {
		Version("9.9", "abcdef1")
	})
	if !strings.Contains(out, "\033[1;38;2;254;228;208m") {
		t.Errorf("--version did not use color when NO_COLOR is empty:\n%q", out)
	}
}

func TestVersionTranslated(t *testing.T) {
	withBuildInfo(t, &debug.BuildInfo{
		Deps: []*debug.Module{{Path: bubbleTeaModule, Version: "v2.3.0"}},
	}, true)
	if err := i18n.Init(i18n.Options{Lang: "ru"}); err != nil {
		t.Fatal(err)
	}
	defer i18n.Init(i18n.Options{Disable: true})
	out := testutil.CaptureStdout(t, func() {
		Version("1.0", "abc")
	})
	for _, want := range []string{"#Современный TUI", "Лицензия MIT", "Работает на Bubble Tea v2.3.0"} {
		if !strings.Contains(out, want) {
			t.Errorf("translated version output does not contain %q:\n%s", want, out)
		}
	}
}

func withEmbeddedCommit(t *testing.T, value string) {
	t.Helper()
	original := embeddedCommit
	embeddedCommit = value
	t.Cleanup(func() { embeddedCommit = original })
}

func TestCommitResolution(t *testing.T) {
	t.Run("explicit wins", func(t *testing.T) {
		withEmbeddedCommit(t, "embedded1")
		withBuildInfo(t, &debug.BuildInfo{
			Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "0123456789abcdef"}},
		}, true)
		if got := Commit("explicit1"); got != "explicit1" {
			t.Errorf("Commit = %q, want explicit1", got)
		}
	})
	t.Run("tarball stamp", func(t *testing.T) {
		withEmbeddedCommit(t, "1234567")
		withBuildInfo(t, nil, false)
		if got := Commit(""); got != "1234567" {
			t.Errorf("Commit = %q, want 1234567", got)
		}
	})
	t.Run("vcs revision", func(t *testing.T) {
		withEmbeddedCommit(t, "dev")
		withBuildInfo(t, &debug.BuildInfo{
			Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "abcdef0123456789abcdef0123456789abcdef01"}},
		}, true)
		if got := Commit("dev"); got != "abcdef0" {
			t.Errorf("Commit = %q, want abcdef0", got)
		}
	})
	t.Run("skip unrelated and empty settings", func(t *testing.T) {
		withEmbeddedCommit(t, "dev")
		withBuildInfo(t, &debug.BuildInfo{
			Settings: []debug.BuildSetting{
				{Key: "vcs.time", Value: "2026-01-01"},
				{Key: "vcs.revision", Value: "   "},
			},
		}, true)
		if got := Commit("dev"); got != "unknown" {
			t.Errorf("Commit = %q, want unknown", got)
		}
	})
	t.Run("unknown", func(t *testing.T) {
		withEmbeddedCommit(t, "dev")
		withBuildInfo(t, &debug.BuildInfo{}, true)
		if got := Commit("unknown"); got != "unknown" {
			t.Errorf("Commit = %q, want unknown", got)
		}
	})
}

func TestBubbleTeaVersion(t *testing.T) {
	t.Run("linked version", func(t *testing.T) {
		withBuildInfo(t, &debug.BuildInfo{
			Deps: []*debug.Module{{Path: bubbleTeaModule, Version: "v2.3.0"}},
		}, true)
		if got := BubbleTeaVersion(); got != "v2.3.0" {
			t.Errorf("BubbleTeaVersion = %q, want v2.3.0", got)
		}
	})
	t.Run("replaced version", func(t *testing.T) {
		withBuildInfo(t, &debug.BuildInfo{
			Deps: []*debug.Module{{
				Path:    bubbleTeaModule,
				Version: "v2.3.0",
				Replace: &debug.Module{Path: bubbleTeaModule, Version: "v2.4.0"},
			}},
		}, true)
		if got := BubbleTeaVersion(); got != "v2.4.0" {
			t.Errorf("BubbleTeaVersion = %q, want replacement v2.4.0", got)
		}
	})
	t.Run("missing build info", func(t *testing.T) {
		withBuildInfo(t, nil, false)
		if got := BubbleTeaVersion(); got != "" {
			t.Errorf("BubbleTeaVersion = %q, want empty", got)
		}
	})
	t.Run("bubble tea not listed", func(t *testing.T) {
		withBuildInfo(t, &debug.BuildInfo{
			Deps: []*debug.Module{{Path: "example.com/other", Version: "v1.0.0"}},
		}, true)
		if got := BubbleTeaVersion(); got != "" {
			t.Errorf("BubbleTeaVersion = %q, want empty", got)
		}
	})
}

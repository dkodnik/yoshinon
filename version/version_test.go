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

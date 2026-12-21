// SPDX-License-Identifier: MIT
package version

import (
	"strings"
	"testing"

	i18n "yoshinon/i18n"
	"yoshinon/internal/testutil"
)

func TestVersionEnglish(t *testing.T) {
	out := testutil.CaptureStdout(t, func() {
		Version("9.9", "abcdef1")
	})
	for _, want := range []string{
		"#Meet the modern TUI",
		"Licensed under the MIT License",
		"yoshinon : 9.9",
		"Commit ID : abcdef1",
		"Powered by Bubble Tea",
		"Copyright (C) 2023 Moe-hacker, 2026 dkodnik",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("version output does not contain %q:\n%s", want, out)
		}
	}
}

func TestVersionTranslated(t *testing.T) {
	if err := i18n.Init(i18n.Options{Lang: "ru"}); err != nil {
		t.Fatal(err)
	}
	defer i18n.Init(i18n.Options{Disable: true})
	out := testutil.CaptureStdout(t, func() {
		Version("1.0", "abc")
	})
	for _, want := range []string{"#Современный TUI", "Лицензия MIT", "Работает на Bubble Tea"} {
		if !strings.Contains(out, want) {
			t.Errorf("translated version output does not contain %q:\n%s", want, out)
		}
	}
}

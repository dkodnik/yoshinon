// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestChangelogPolicyAndSubstages(t *testing.T) {
	data, err := os.ReadFile(repoFile(t, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	changelog := string(data)
	for _, want := range []string{
		"# Changelog",
		"## Versioning",
		"## [Unreleased]",
		"1.x",
		"backward-compatible",
		"2.0",
		"intentional behaviour changes",
		"vMAJOR.MINOR.PATCH",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md does not contain %q", want)
		}
	}

	roadmapData, err := os.ReadFile(repoFile(t, "ROADMAP.md"))
	if err != nil {
		t.Fatal(err)
	}
	stageRE := regexp.MustCompile(`(?m)^### (Stage [34]\.[0-9]+) .*\(complete\)`)
	matches := stageRE.FindAllStringSubmatch(string(roadmapData), -1)
	if len(matches) < 30 {
		t.Fatalf("ROADMAP.md has only %d completed Stage 3/4 substages", len(matches))
	}
	unreleased := strings.Index(changelog, "## [Unreleased]")
	if unreleased < 0 {
		t.Fatal("CHANGELOG.md is missing ## [Unreleased]")
	}
	for _, match := range matches {
		stage := match[1]
		if !strings.Contains(changelog[unreleased:], stage) {
			t.Errorf("CHANGELOG.md Unreleased section is missing %s", stage)
		}
	}

	mainData, err := os.ReadFile(repoFile(t, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	versionRE := regexp.MustCompile(`var Version_code = "([0-9]+\.[0-9]+\.[0-9]+)"`)
	versionMatch := versionRE.FindSubmatch(mainData)
	if versionMatch == nil {
		t.Fatalf("main.go does not declare a MAJOR.MINOR.PATCH Version_code")
	}
	version := string(versionMatch[1])
	if !strings.Contains(changelog, "## ["+version+"] - ") {
		t.Errorf("CHANGELOG.md has no release section for Version_code %s", version)
	}
}

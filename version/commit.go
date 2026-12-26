// SPDX-License-Identifier: MIT
package version

import (
	_ "embed"
	"strings"
)

// commit.txt holds a development placeholder in the repository and is stamped
// with the commit hash inside source tarballs produced by "make dist".
//
//go:embed commit.txt
var embeddedCommit string

// Commit resolves the commit hash shown by --version. An explicit value from
// the linker (-X main.Commit_id=...) wins, followed by the source tarball
// stamp and then the VCS revision embedded by Go itself. "unknown" is used
// when no commit information is available at all.
func Commit(explicit string) string {
	if commit := strings.TrimSpace(explicit); commit != "" && commit != "dev" && commit != "unknown" {
		return commit
	}
	if commit := strings.TrimSpace(embeddedCommit); commit != "" && commit != "dev" && commit != "unknown" {
		return commit
	}
	if info, ok := readBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key != "vcs.revision" {
				continue
			}
			revision := strings.TrimSpace(setting.Value)
			if revision == "" {
				continue
			}
			if len(revision) > 7 {
				revision = revision[:7]
			}
			return revision
		}
	}
	return "unknown"
}

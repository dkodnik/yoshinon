// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestMakefileReproducibleFlags(t *testing.T) {
	data, err := os.ReadFile(repoFile(t, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	makefile := string(data)
	for _, want := range []string{
		"CGO_ENABLED ?= 0",
		"CGO_ENABLED=0 $(GOLANG) build",
		"BUILD_FLAGS ?= -trimpath -buildvcs=false",
		"SOURCE_DATE_EPOCH",
		"-X main.Commit_id=$(COMMIT)",
		"scripts/check-reproducible.sh",
		"tar --sort=name --mtime=\"@$$epoch\" --owner=0 --group=0 --numeric-owner",
		"gzip -n",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile does not contain %q", want)
		}
	}
}

func TestReproducibleBuildScript(t *testing.T) {
	for _, tool := range []string{"bash", "make", "tar", "gzip", "sha256sum", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not installed", tool)
		}
	}
	script := repoFile(t, "scripts", "check-reproducible.sh")
	info, err := os.Stat(script)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatalf("%s is not executable (mode %v)", script, info.Mode())
	}
	cmd := exec.Command(script)
	cmd.Dir = repoFile(t)
	cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("reproducible build check failed: %v\n%s", err, out)
	}
	text := string(out)
	if !strings.Contains(text, "CGO_ENABLED=0") {
		t.Errorf("reproducible build check output does not mention CGO_ENABLED=0:\n%s", text)
	}
	re := regexp.MustCompile(`static builds match: ([0-9a-f]{64})`)
	if !re.MatchString(text) {
		t.Errorf("reproducible build check output does not report matching SHA-256:\n%s", text)
	}
}

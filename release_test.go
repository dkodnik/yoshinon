// SPDX-License-Identifier: MIT
package main

import (
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func setEnv(env []string, key, value string) []string {
	prefix := key + "="
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, prefix) {
			out = append(out, entry)
		}
	}
	return append(out, prefix+value)
}

func TestReleaseWorkflow(t *testing.T) {
	data, err := os.ReadFile(repoFile(t, ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(data)
	for _, want := range []string{
		"push:",
		"tags:",
		"- 'v*'",
		"workflow_dispatch:",
		"permissions:",
		"contents: write",
		"make check",
		"scripts/build-release.sh",
		"actions/upload-artifact@v4",
		"if: startsWith(github.ref, 'refs/tags/v')",
		"GH_TOKEN: ${{ github.token }}",
		"gh release create",
		"--verify-tag",
		"--generate-notes",
		"linux/amd64 and linux/arm64",
		"dist/SHA256SUMS",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf("release workflow does not contain %q", want)
		}
	}
}

func sha256File(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestBuildReleaseScript(t *testing.T) {
	for _, tool := range []string{"bash", "go", "sha256sum"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not installed", tool)
		}
	}
	script := repoFile(t, "scripts", "build-release.sh")
	info, err := os.Stat(script)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatalf("%s is not executable (mode %v)", script, info.Mode())
	}
	outdir := t.TempDir()
	version := "9.8.7"
	commit := "abcdef1"
	cmd := exec.Command(script)
	cmd.Dir = repoFile(t)
	env := os.Environ()
	env = setEnv(env, "VERSION", version)
	env = setEnv(env, "COMMIT", commit)
	env = setEnv(env, "SOURCE_DATE_EPOCH", "1700000000")
	env = setEnv(env, "OUTDIR", outdir)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build-release script failed: %v\n%s", err, out)
	}

	targets := []struct {
		arch    string
		machine elf.Machine
	}{
		{"amd64", elf.EM_X86_64},
		{"arm64", elf.EM_AARCH64},
	}
	checksums := make(map[string]string)
	for _, target := range targets {
		name := "yoshinon-" + version + "-linux-" + target.arch
		path := filepath.Join(outdir, name)
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("missing release binary %s: %v", name, err)
		}
		if info.Mode()&0o111 == 0 {
			t.Errorf("%s is not executable (mode %v)", name, info.Mode())
		}
		binary, err := elf.Open(path)
		if err != nil {
			t.Fatalf("open %s as ELF: %v", name, err)
		}
		if binary.Machine != target.machine {
			t.Errorf("%s ELF machine = %v, want %v", name, binary.Machine, target.machine)
		}
		for _, program := range binary.Progs {
			if program.Type == elf.PT_INTERP {
				t.Errorf("%s has a PT_INTERP segment (not static)", name)
			}
		}
		binary.Close()
		checksums[name] = sha256File(t, path)
	}

	data, err := os.ReadFile(filepath.Join(outdir, "SHA256SUMS"))
	if err != nil {
		t.Fatalf("read SHA256SUMS: %v", err)
	}
	lineRE := regexp.MustCompile(`^([0-9a-f]{64})  (yoshinon-[0-9.]+-linux-(?:amd64|arm64))$`)
	seen := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		match := lineRE.FindStringSubmatch(line)
		if match == nil {
			t.Fatalf("malformed SHA256SUMS line %q", line)
		}
		seen[match[2]] = match[1]
	}
	for name, want := range checksums {
		if got := seen[name]; got != want {
			t.Errorf("SHA256SUMS[%s] = %q, want %q", name, got, want)
		}
	}
	if len(seen) != len(checksums) {
		t.Errorf("SHA256SUMS lists %d files, want %d", len(seen), len(checksums))
	}

	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		versionCmd := exec.Command(filepath.Join(outdir, "yoshinon-"+version+"-linux-amd64"), "--version")
		versionCmd.Env = setEnv(os.Environ(), "YOSHINON_LANG", "en")
		versionOut, err := versionCmd.CombinedOutput()
		if err != nil {
			t.Fatalf("release binary --version failed: %v\n%s", err, versionOut)
		}
		for _, want := range []string{"yoshinon : " + version, "Commit ID : " + commit} {
			if !strings.Contains(string(versionOut), want) {
				t.Errorf("release binary --version does not contain %q:\n%s", want, versionOut)
			}
		}
	}
}

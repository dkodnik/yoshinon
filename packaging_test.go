// SPDX-License-Identifier: MIT
package main

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMakeTargets(t *testing.T) {
	makePath, err := exec.LookPath("make")
	if err != nil {
		t.Skip("make not installed")
	}
	root := repoFile(t)
	tests := []struct {
		target string
		want   []string
	}{
		{"test", []string{"test ./..."}},
		{"vet", []string{"vet ./..."}},
		{"check", []string{"gofmt -s -l .", "vet ./...", "test ./..."}},
		{"static", []string{"CGO_ENABLED=0", "-trimpath", "-buildvcs=false", "-X main.Commit_id="}},
		{"reproducible", []string{"scripts/check-reproducible.sh"}},
		{"dist", []string{"tar --sort=name", "gzip -n", "version/commit.txt", "version/epoch.txt"}},
	}
	for _, test := range tests {
		t.Run(test.target, func(t *testing.T) {
			cmd := exec.Command(makePath, "-n", test.target)
			cmd.Dir = root
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("make -n %s failed: %v\n%s", test.target, err, out)
			}
			for _, want := range test.want {
				if !strings.Contains(string(out), want) {
					t.Errorf("make -n %s output does not contain %q:\n%s", test.target, want, out)
				}
			}
		})
	}
}

func TestMakefileInstallUninstallLayout(t *testing.T) {
	data, err := os.ReadFile(repoFile(t, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	makefile := string(data)
	for _, want := range []string{
		"install: all",
		"install -m 0755 yoshinon $(DESTDIR)$(BINDIR)/yoshinon",
		"install -m 0644 man/yoshinon.1 $(DESTDIR)$(MANDIR)/man1/yoshinon.1",
		"install -m 0644 man/yoshinon-wrapper.1 $(DESTDIR)$(MANDIR)/man1/yoshinon-wrapper.1",
		"install -m 0644 contrib/completions/yoshinon.bash $(DESTDIR)$(BASHCOMPDIR)/yoshinon",
		"install -m 0644 contrib/completions/_yoshinon $(DESTDIR)$(ZSHCOMPDIR)/_yoshinon",
		"install -m 0644 contrib/completions/yoshinon.fish $(DESTDIR)$(FISHCOMPDIR)/yoshinon.fish",
		"install-compat: install",
		"install -m 0755 contrib/whiptail/yoshinon-wrapper.sh $(DESTDIR)$(BINDIR)/yoshinon-wrapper",
		"ln -sf yoshinon-wrapper $(DESTDIR)$(BINDIR)/dialog",
		"ln -sf yoshinon-wrapper $(DESTDIR)$(BINDIR)/whiptail",
		"install-aliases: install",
		"install -d $(DESTDIR)$(SYSCONFDIR)/profile.d",
		"install -m 0644 contrib/whiptail/aliases.sh $(DESTDIR)$(SYSCONFDIR)/profile.d/yoshinon.sh",
		"rm -f $(DESTDIR)$(BINDIR)/yoshinon",
		"rm -f $(DESTDIR)$(MANDIR)/man1/yoshinon.1",
		"rm -f $(DESTDIR)$(MANDIR)/man1/yoshinon-wrapper.1",
		"rm -f $(DESTDIR)$(BASHCOMPDIR)/yoshinon",
		"rm -f $(DESTDIR)$(ZSHCOMPDIR)/_yoshinon",
		"rm -f $(DESTDIR)$(FISHCOMPDIR)/yoshinon.fish",
		"rm -f $(DESTDIR)$(BINDIR)/yoshinon-wrapper",
		"rm -f $(DESTDIR)$(SYSCONFDIR)/profile.d/yoshinon.sh",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile does not contain %q", want)
		}
	}
}

func extractTarGz(t *testing.T, archive, dest string) []string {
	t.Helper()
	file, err := os.Open(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	var names []string
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("read tar archive: %v", err)
		}
		names = append(names, header.Name)
		target := filepath.Join(dest, filepath.FromSlash(header.Name))
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				t.Fatal(err)
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				t.Fatal(err)
			}
			mode := os.FileMode(header.Mode) & 0o777
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := io.Copy(out, reader); err != nil {
				out.Close()
				t.Fatal(err)
			}
			if err := out.Close(); err != nil {
				t.Fatal(err)
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(header.Linkname, target); err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatalf("unexpected tar entry %q type %d", header.Name, header.Typeflag)
		}
	}
	return names
}

func TestDistBuildsWithoutGit(t *testing.T) {
	makePath, err := exec.LookPath("make")
	if err != nil {
		t.Skip("make not installed")
	}
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not installed")
	}
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not installed")
	}
	root := repoFile(t)
	revCmd := exec.Command(gitPath, "rev-parse", "--short", "HEAD")
	revCmd.Dir = root
	revOut, err := revCmd.Output()
	if err != nil {
		t.Skipf("not a git checkout: %v", err)
	}
	commit := strings.TrimSpace(string(revOut))
	if commit == "" {
		t.Fatal("git rev-parse returned an empty commit")
	}

	distDir := t.TempDir()
	distCmd := exec.Command(makePath, "dist", "DISTDIR="+distDir)
	distCmd.Dir = root
	if out, err := distCmd.CombinedOutput(); err != nil {
		t.Fatalf("make dist failed: %v\n%s", err, out)
	}
	archives, err := filepath.Glob(filepath.Join(distDir, "yoshinon-*.tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	if len(archives) != 1 {
		t.Fatalf("make dist produced %d archives, want 1: %v", len(archives), archives)
	}
	extractDir := t.TempDir()
	names := extractTarGz(t, archives[0], extractDir)
	for _, name := range names {
		for _, part := range strings.Split(name, "/") {
			if part == ".git" {
				t.Errorf("source archive contains .git entry %q", name)
			}
		}
		if strings.HasSuffix(name, ".tar.gz") || name == "yoshinon" || name == "./yoshinon" {
			t.Errorf("source archive contains build artifact %q", name)
		}
	}
	topEntries, err := os.ReadDir(extractDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(topEntries) != 1 || !topEntries[0].IsDir() || !strings.HasPrefix(topEntries[0].Name(), "yoshinon-") {
		t.Fatalf("source archive top level = %v, want a single yoshinon-* directory", topEntries)
	}
	top := filepath.Join(extractDir, topEntries[0].Name())
	if _, err := os.Stat(filepath.Join(top, ".git")); !os.IsNotExist(err) {
		t.Fatalf("extracted archive unexpectedly has .git: %v", err)
	}
	stamp, err := os.ReadFile(filepath.Join(top, "version", "commit.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(stamp)); got != commit {
		t.Errorf("version/commit.txt = %q, want %q", got, commit)
	}

	checkVersion := func(binary string) {
		t.Helper()
		cmd := exec.Command(binary, "--version")
		cmd.Env = append(os.Environ(), "YOSHINON_LANG=en")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s --version failed: %v\n%s", binary, err, out)
		}
		if !strings.Contains(string(out), "Commit ID : "+commit) {
			t.Errorf("%s --version does not report commit %q:\n%s", binary, commit, out)
		}
	}

	// A Makefile build in the extracted tarball resolves the stamped commit.
	buildCmd := exec.Command(makePath)
	buildCmd.Dir = top
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("make in source tarball failed: %v\n%s", err, out)
	}
	checkVersion(filepath.Join(top, "yoshinon"))

	// A plain "go build" without git uses the embedded stamp as well.
	goBuild := exec.Command(goPath, "build", "-o", "yoshinon-go", "main.go")
	goBuild.Dir = top
	if out, err := goBuild.CombinedOutput(); err != nil {
		t.Fatalf("go build in source tarball failed: %v\n%s", err, out)
	}
	checkVersion(filepath.Join(top, "yoshinon-go"))
}

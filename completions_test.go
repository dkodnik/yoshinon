// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func completionPath(t *testing.T, name string) string {
	t.Helper()
	return repoFile(t, "contrib", "completions", name)
}

func readCompletion(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(completionPath(t, name))
	if err != nil {
		t.Fatalf("read completion %s: %v", name, err)
	}
	return string(data)
}

func bashZshCompletionOptions(content string) map[string]bool {
	re := regexp.MustCompile(`--[a-z0-9-]+`)
	options := make(map[string]bool)
	for _, match := range re.FindAllString(content, -1) {
		options[match] = true
	}
	return options
}

func fishCompletionOptions(content string) map[string]bool {
	re := regexp.MustCompile(`(?:^|\s)-l\s+([a-z0-9-]+)`)
	options := make(map[string]bool)
	for _, match := range re.FindAllStringSubmatch(content, -1) {
		options["--"+match[1]] = true
	}
	return options
}

func TestCompletionsCoverHelpAndAliases(t *testing.T) {
	stdout, stderr, err := testutil.RunCommand(t, helperCommand(t, "--help"), "")
	if code := exitCode(t, err); code != 0 {
		t.Fatalf("--help exit = %d, want 0 (%s)", code, stderr)
	}
	fromHelp := helpOptions(t, stdout)
	files := []struct {
		name string
		opts func(string) map[string]bool
	}{
		{"yoshinon.bash", bashZshCompletionOptions},
		{"_yoshinon", bashZshCompletionOptions},
		{"yoshinon.fish", fishCompletionOptions},
	}
	// Extra supported options and aliases beyond --help should also complete.
	extras := []string{
		"--language", "--i18n-dir", "--i18n-domain", "--no-i18n",
		"--noitem", "--notags", "--nocancel", "--no-ok", "--separator",
		"--ok-button", "--cancel-button", "--yes-button", "--no-button",
		"--scrolltext",
	}
	for _, file := range files {
		t.Run(file.name, func(t *testing.T) {
			content := readCompletion(t, file.name)
			options := file.opts(content)
			var missing []string
			for _, option := range append(append([]string{}, fromHelp...), extras...) {
				if !options[option] {
					missing = append(missing, option)
				}
			}
			sort.Strings(missing)
			if len(missing) != 0 {
				t.Errorf("%s is missing completions for %v", file.name, missing)
			}
			for _, value := range []string{
				"rounded", "normal", "thick", "double", "hidden",
				"default", "dark", "light", "hacker",
				"en", "ru", "zh_CN", "zh_TW", "ja", "de", "it", "es", "fr",
				"ok", "yes", "no", "cancel", "help", "extra",
			} {
				if !strings.Contains(content, value) {
					t.Errorf("%s does not mention value %q", file.name, value)
				}
			}
		})
	}
}

func TestCompletionBashSmoke(t *testing.T) {
	path, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not installed")
	}
	file := completionPath(t, "yoshinon.bash")
	if out, err := exec.Command(path, "-n", file).CombinedOutput(); err != nil {
		t.Fatalf("bash syntax check failed: %v\n%s", err, out)
	}
	script := `
source "$1" || exit 1
fail=0
COMP_WORDS=(yoshinon --me)
COMP_CWORD=1
_yoshinon
[[ " ${COMPREPLY[*]} " == *" --menu "* ]] || { echo "missing --menu in: ${COMPREPLY[*]}"; fail=1; }
COMP_WORDS=(yoshinon --border "")
COMP_CWORD=2
_yoshinon
[[ " ${COMPREPLY[*]} " == *" rounded "* ]] || { echo "missing border values in: ${COMPREPLY[*]}"; fail=1; }
[[ " ${COMPREPLY[*]} " == *" hidden "* ]] || { echo "missing hidden border in: ${COMPREPLY[*]}"; fail=1; }
COMP_WORDS=(yoshinon --menu Pick 10 40 3 --no-)
COMP_CWORD=6
_yoshinon
[[ " ${COMPREPLY[*]} " == *" --no-tags "* ]] || { echo "missing --no-tags in: ${COMPREPLY[*]}"; fail=1; }
exit $fail
`
	if out, err := exec.Command(path, "-c", script, "bash", file).CombinedOutput(); err != nil {
		t.Fatalf("bash completion smoke test failed: %v\n%s", err, out)
	}
}

func TestCompletionZshSmoke(t *testing.T) {
	path, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not installed")
	}
	file := completionPath(t, "_yoshinon")
	if out, err := exec.Command(path, "-n", file).CombinedOutput(); err != nil {
		t.Fatalf("zsh syntax check failed: %v\n%s", err, out)
	}
	script := `
compadd() {
    if [[ "$1" == "--" ]]; then
        shift
    fi
    printf '%s\n' "$@"
}
source "$1" || exit 1
words=(yoshinon --me)
CURRENT=2
_yoshinon
words=(yoshinon --border "")
CURRENT=3
_yoshinon
`
	out, err := exec.Command(path, "-f", "-c", script, "zsh", file).CombinedOutput()
	if err != nil {
		t.Fatalf("zsh completion smoke test failed: %v\n%s", err, out)
	}
	text := string(out)
	for _, want := range []string{"--menu", "rounded", "hidden"} {
		if !strings.Contains(text, want) {
			t.Errorf("zsh completion smoke output does not contain %q:\n%s", want, text)
		}
	}
}

func TestCompletionFishSmoke(t *testing.T) {
	path, err := exec.LookPath("fish")
	if err != nil {
		t.Skip("fish not installed")
	}
	file := completionPath(t, "yoshinon.fish")
	if out, err := exec.Command(path, "-n", file).CombinedOutput(); err != nil {
		t.Fatalf("fish syntax check failed: %v\n%s", err, out)
	}
	cmd := exec.Command(path, "-c", `source $COMPLETION_FILE; complete -C 'yoshinon --me'`)
	cmd.Env = append(os.Environ(), "COMPLETION_FILE="+file)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fish completion smoke test failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "--menu") {
		t.Errorf("fish completion smoke output does not contain --menu:\n%s", out)
	}
}

func TestMakefileInstallsCompletions(t *testing.T) {
	data, err := os.ReadFile(repoFile(t, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	makefile := string(data)
	for _, want := range []string{
		"BASHCOMPDIR ?= $(PREFIX)/share/bash-completion/completions",
		"ZSHCOMPDIR ?= $(PREFIX)/share/zsh/site-functions",
		"FISHCOMPDIR ?= $(PREFIX)/share/fish/vendor_completions.d",
		"contrib/completions/yoshinon.bash $(DESTDIR)$(BASHCOMPDIR)/yoshinon",
		"contrib/completions/_yoshinon $(DESTDIR)$(ZSHCOMPDIR)/_yoshinon",
		"contrib/completions/yoshinon.fish $(DESTDIR)$(FISHCOMPDIR)/yoshinon.fish",
		"rm -f $(DESTDIR)$(BASHCOMPDIR)/yoshinon",
		"rm -f $(DESTDIR)$(ZSHCOMPDIR)/_yoshinon",
		"rm -f $(DESTDIR)$(FISHCOMPDIR)/yoshinon.fish",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile does not contain %q", want)
		}
	}
}

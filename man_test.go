// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func repoFile(t *testing.T, parts ...string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test source file")
	}
	return filepath.Join(append([]string{filepath.Dir(file)}, parts...)...)
}

func readManPage(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(repoFile(t, "man", name))
	if err != nil {
		t.Fatalf("read man page %s: %v", name, err)
	}
	return string(data)
}

// helpOptions extracts the box and option names listed by --help.  The help
// output prints each entry at the start of a line with a two-space indent.
func helpOptions(t *testing.T, output string) []string {
	t.Helper()
	re := regexp.MustCompile(`(?m)^  (--[a-z0-9-]+)(?:[ \t]|$)`)
	seen := make(map[string]bool)
	var options []string
	for _, match := range re.FindAllStringSubmatch(output, -1) {
		name := match[1]
		if !seen[name] {
			seen[name] = true
			options = append(options, name)
		}
	}
	sort.Strings(options)
	return options
}

// manSectionOptions extracts bold option tags from the named sections of a
// roff man page.  Each option must appear exactly once in those sections.
func manSectionOptions(t *testing.T, page string, sections ...string) []string {
	t.Helper()
	wanted := make(map[string]bool)
	for _, section := range sections {
		wanted[section] = true
	}
	seen := make(map[string]bool)
	var options []string
	active := false
	previous := ""
	for _, raw := range strings.Split(page, "\n") {
		line := strings.ReplaceAll(raw, `\-`, "-")
		if strings.HasPrefix(line, ".SH ") {
			active = wanted[strings.TrimSpace(strings.TrimPrefix(line, ".SH "))]
		} else if active && previous == ".TP" && strings.HasPrefix(line, `\fB--`) {
			rest := strings.TrimPrefix(line, `\fB`)
			end := strings.Index(rest, `\fR`)
			if end < 0 {
				t.Fatalf("malformed bold option line in man page: %q", raw)
			}
			name := rest[:end]
			if !regexp.MustCompile(`^--[a-z0-9-]+$`).MatchString(name) {
				t.Fatalf("malformed bold option tag in man page: %q", name)
			}
			if seen[name] {
				t.Errorf("man page lists %s more than once in %v", name, sections)
			}
			seen[name] = true
			options = append(options, name)
		}
		previous = strings.TrimSpace(raw)
	}
	sort.Strings(options)
	return options
}

// readmeUsageBlock returns the fenced example block under the README Usage
// heading.
func readmeUsageBlock(t *testing.T, readme string) string {
	t.Helper()
	heading := strings.Index(readme, "## Usage:")
	if heading < 0 {
		t.Fatal("README.md is missing the Usage section")
	}
	rest := readme[heading:]
	open := strings.Index(rest, "```")
	if open < 0 {
		t.Fatal("README.md Usage section has no fenced block")
	}
	rest = rest[open+3:]
	close := strings.Index(rest, "```")
	if close < 0 {
		t.Fatal("README.md Usage block is not closed")
	}
	return rest[:close]
}

// markdownOptions collects --option tokens from prose and lists, ignoring
// ordinary hyphenation or markdown table separators.
func markdownOptions(markdown string) []string {
	re := regexp.MustCompile(`--[a-z0-9][a-z0-9-]*`)
	seen := make(map[string]bool)
	var options []string
	for _, match := range re.FindAllStringIndex(markdown, -1) {
		start, end := match[0], match[1]
		if start > 0 {
			prev := markdown[start-1]
			if (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9') || prev == '-' {
				continue
			}
		}
		if end < len(markdown) && markdown[end] == '_' {
			continue
		}
		name := markdown[start:end]
		if !seen[name] {
			seen[name] = true
			options = append(options, name)
		}
	}
	sort.Strings(options)
	return options
}

func optionDiff(want, got []string) (missing, extra []string) {
	wantSet := make(map[string]bool, len(want))
	for _, option := range want {
		wantSet[option] = true
	}
	gotSet := make(map[string]bool, len(got))
	for _, option := range got {
		gotSet[option] = true
	}
	for _, option := range want {
		if !gotSet[option] {
			missing = append(missing, option)
		}
	}
	for _, option := range got {
		if !wantSet[option] {
			extra = append(extra, option)
		}
	}
	return missing, extra
}

func TestDocumentationOptionsMatchHelp(t *testing.T) {
	stdout, stderr, err := testutil.RunCommand(t, helperCommand(t, "--help"), "")
	if code := exitCode(t, err); code != 0 {
		t.Fatalf("--help exit = %d, want 0 (%s)", code, stderr)
	}
	fromHelp := helpOptions(t, stdout)
	if len(fromHelp) < 60 {
		t.Errorf("--help yielded only %d options, expected boxes plus common options", len(fromHelp))
	}

	t.Run("README.md", func(t *testing.T) {
		readme, err := os.ReadFile(repoFile(t, "README.md"))
		if err != nil {
			t.Fatal(err)
		}
		fromReadme := helpOptions(t, readmeUsageBlock(t, string(readme)))
		missing, extra := optionDiff(fromHelp, fromReadme)
		if len(missing) > 0 || len(extra) > 0 {
			t.Errorf("README.md usage option list differs from --help\nmissing from README.md: %v\nextra in README.md: %v", missing, extra)
		}
	})

	t.Run("man/yoshinon.1", func(t *testing.T) {
		fromMan := manSectionOptions(t, readManPage(t, "yoshinon.1"), "BOXES", "OPTIONS")
		missing, extra := optionDiff(fromHelp, fromMan)
		if len(missing) > 0 || len(extra) > 0 {
			t.Errorf("man/yoshinon.1 option list differs from --help\nmissing from man page: %v\nextra in man page: %v", missing, extra)
		}
	})

	t.Run("AGENTS.md", func(t *testing.T) {
		agents, err := os.ReadFile(repoFile(t, "AGENTS.md"))
		if err != nil {
			t.Fatal(err)
		}
		fromAgents := markdownOptions(string(agents))
		missing, _ := optionDiff(fromHelp, fromAgents)
		if len(missing) > 0 {
			t.Errorf("AGENTS.md does not document options listed by --help: %v", missing)
		}
	})
}

func TestManPageCoverage(t *testing.T) {
	page := strings.ReplaceAll(readManPage(t, "yoshinon.1"), `\-`, "-")
	for _, section := range []string{
		".SH NAME", ".SH SYNOPSIS", ".SH DESCRIPTION", ".SH BOXES",
		".SH OPTIONS", ".SH THEMES", ".SH LANGUAGES", ".SH EXIT STATUS",
		".SH ENVIRONMENT", ".SH FILES", ".SH SEE ALSO",
	} {
		if !strings.Contains(page, section+"\n") {
			t.Errorf("yoshinon.1 is missing section %s", section)
		}
	}
	for _, want := range []string{
		// Themes.
		"default", "dark", "light", "hacker", "YOSHINON_THEME",
		"YOSHINON_THEME_DIR", "scrollbarthumb", "scrollbartrack",
		// Interface languages and script i18n options.
		"en", "ru", "zh_CN", "zh_TW", "ja", "de", "it", "es", "fr",
		"--language", "--i18n-dir", "--i18n-domain", "--no-i18n",
		"YOSHINON_LANG", "YOSHINON_I18N_DIR", "YOSHINON_I18N_DOMAIN",
		"YOSHINON_I18N_AUTO", "LC_ALL", "LC_MESSAGES", "LANGUAGE", "LANG",
		"i18n.conf", "msgctxt",
		// Result and terminal conventions.
		"standard output", "standard error", "9 rows or 20 columns",
		"status 1", "status 2", "status 3", "status 255",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("yoshinon.1 does not document %q", want)
		}
	}
	for _, code := range []string{".B 0", ".B 1", ".B 2", ".B 3", ".B 255"} {
		if !strings.Contains(page, code+"\n") {
			t.Errorf("yoshinon.1 exit status section is missing %s", code)
		}
	}
}

func TestWrapperManPageCoverage(t *testing.T) {
	page := strings.ReplaceAll(readManPage(t, "yoshinon-wrapper.1"), `\-`, "-")
	if !strings.Contains(page, ".TH YOSHINON-WRAPPER 1") {
		t.Fatal("yoshinon-wrapper.1 has the wrong .TH header")
	}
	for _, section := range []string{
		".SH NAME", ".SH SYNOPSIS", ".SH DESCRIPTION", ".SH EXIT STATUS",
		".SH ENVIRONMENT", ".SH SEE ALSO",
	} {
		if !strings.Contains(page, section+"\n") {
			t.Errorf("yoshinon-wrapper.1 is missing section %s", section)
		}
	}
	for _, want := range []string{
		"dialog", "whiptail", "YOSHINON", "YOSHINON_THEME", "YOSHINON_LANG",
		"--and-widget", "--separate-widget", "--output-fd", "--stdout",
		"--defaultno", "--help-button", "--extra-button",
		"--item-help", "--help-tags", "--help-status", "--no-items",
		"--no-tags", "--input-fd", "--no-mouse", "--scrollbar",
		"--backtitle", "--fb", "--aspect", "--sleep", "--begin",
		"--infobox", "--gauge", "--progressbox", "--pause",
		"--textbox", "--form", "--fselect", "--dselect",
		"--calendar", "--timebox",
		"Exit status 127 is used", "255", "127",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("yoshinon-wrapper.1 does not document %q", want)
		}
	}
}

func TestMakefileInstallsManPages(t *testing.T) {
	data, err := os.ReadFile(repoFile(t, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	makefile := string(data)
	for _, want := range []string{
		"MANDIR ?= $(PREFIX)/share/man",
		"$(DESTDIR)$(MANDIR)/man1",
		"$(DESTDIR)$(MANDIR)/man1/yoshinon.1",
		"$(DESTDIR)$(MANDIR)/man1/yoshinon-wrapper.1",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile does not contain %q", want)
		}
	}
	if got := strings.Count(makefile, "rm -f $(DESTDIR)$(MANDIR)/man1/yoshinon.1"); got != 1 {
		t.Errorf("Makefile uninstall should remove yoshinon.1 once, found %d", got)
	}
	if got := strings.Count(makefile, "rm -f $(DESTDIR)$(MANDIR)/man1/yoshinon-wrapper.1"); got != 1 {
		t.Errorf("Makefile uninstall should remove yoshinon-wrapper.1 once, found %d", got)
	}
}

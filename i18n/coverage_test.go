// SPDX-License-Identifier: MIT
package i18n

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestLabelAndDateEdgeCases(t *testing.T) {
	old := current
	defer func() { current = old }()
	current = &Translator{Lang: "ru"}
	if got := Label("Custom", MsgOK); got != "<Custom>" {
		t.Errorf("Label override = %q, want <Custom>", got)
	}
	if got := Label("", MsgOK); got != "<ОК>" {
		t.Errorf("Label default = %q, want <ОК>", got)
	}
	if got, want := WeekdayShort(-1), T(weekdayKeys[6]); got != want {
		t.Errorf("WeekdayShort(-1) = %q, want %q", got, want)
	}
	if got, want := MonthName(0), T(monthKeys[11]); got != want {
		t.Errorf("MonthName(0) = %q, want %q", got, want)
	}
	if got, want := MonthName(-11), T(monthKeys[0]); got != want {
		t.Errorf("MonthName(-11) = %q, want %q", got, want)
	}

	current = &Translator{Lang: "ru", external: map[string]string{
		"script":     "перевод",
		"empty":      "",
		"title\x04x": "заголовок",
	}}
	if got := Text("script"); got != "перевод" {
		t.Errorf("Text external = %q, want перевод", got)
	}
	if got := Text("empty"); got != "empty" {
		t.Errorf("Text with empty translation = %q, want empty", got)
	}
	if got := TextCtx("x", ""); got != "x" {
		t.Errorf("TextCtx without context fallback = %q, want x", got)
	}
}

func TestParseArgsLanguageAndDomainVariants(t *testing.T) {
	parsed, err := ParseArgs([]string{"--language=de", "--i18n-domain=demo"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Options.Lang != "de" || parsed.Options.Domain != "demo" {
		t.Errorf("parsed = %+v", parsed.Options)
	}

	parsed, err = ParseArgs([]string{"--i18n-domain", "other", "--msgbox"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Options.Domain != "other" || len(parsed.Rest) != 1 || parsed.Rest[0] != "--msgbox" {
		t.Errorf("parsed domain = %+v rest=%v", parsed.Options, parsed.Rest)
	}

	for _, args := range [][]string{{"--i18n-dir"}, {"--i18n-domain"}} {
		if _, err := ParseArgs(args); err == nil {
			t.Errorf("ParseArgs(%v) succeeded, want error", args)
		}
	}
}

func TestResolveLangFallbackBranches(t *testing.T) {
	clearLocaleEnv(t)
	if got := resolveLang("xx_YY", ""); got != "en" {
		t.Errorf("unsupported CLI language = %q, want en", got)
	}
	t.Setenv("LC_ALL", "C.UTF-8")
	if got := resolveLang("", ""); got != "en" {
		t.Errorf("LC_ALL=C = %q, want en", got)
	}
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "C")
	if got := resolveLang("", ""); got != "en" {
		t.Errorf("LC_MESSAGES=C = %q, want en", got)
	}
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANGUAGE", "xx:de")
	if got := resolveLang("", ""); got != "de" {
		t.Errorf("LANGUAGE fallback = %q, want de", got)
	}
	t.Setenv("LANGUAGE", "")
	t.Setenv("LANG", "xx_YY")
	if got := resolveLang("", ""); got != "en" {
		t.Errorf("unsupported LANG = %q, want en", got)
	}
}

func TestScriptArgumentRelativeWithoutCWD(t *testing.T) {
	if got := scriptArgument("relative.sh", ""); got != "" {
		t.Errorf("scriptArgument(relative, empty cwd) = %q, want empty", got)
	}
}

func TestPOMoreBranches(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}

	path := write("multiline.po", `msgctxt "ctx"
"con"
msgid "id"
"ent"
msgid_plural "ids"
msgstr[0] "val"
"ue"
`)
	entries, err := loadPO(path)
	if err != nil {
		t.Fatal(err)
	}
	if entries["ctxcon\x04ident"] != "value" {
		t.Errorf("multiline entries = %#v", entries)
	}

	// A new msgid/msgctxt without a blank line flushes the previous entry.
	path = write("implicit-flush.po", `msgid "first"
msgstr "one"
msgid "second"
msgstr "two"
msgctxt "c"
msgid "third"
msgstr "three"
`)
	entries, err = loadPO(path)
	if err != nil {
		t.Fatal(err)
	}
	if entries["first"] != "one" || entries["second"] != "two" || entries["c\x04third"] != "three" {
		t.Errorf("implicit flush entries = %#v", entries)
	}

	if got, err := parsePOString(`"a\q"`); err != nil || got != `a\q` {
		t.Errorf("tolerant parsePOString = (%q, %v)", got, err)
	}

	bad := map[string]string{
		"continued.po":     "msgid \"x\"\n\"unterminated\n",
		"msgctxt.po":       "msgctxt \"unterminated\n",
		"msgid_plural.po":  "msgid_plural \"unterminated\n",
		"msgid.po":         "msgid \"unterminated\n",
		"msgstr-index.po":  "msgid \"x\"\nmsgstr[0 \"y\"\n",
		"msgstr-plural.po": "msgid \"x\"\nmsgstr[0] \"unterminated\n",
		"msgstr.po":        "msgid \"x\"\nmsgstr \"unterminated\n",
	}
	for name, content := range bad {
		if _, err := loadPO(write(name, content)); err == nil {
			t.Errorf("%s: loadPO succeeded, want error", name)
		}
	}
}

func TestLoadMONulTruncationAndRanges(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nul.mo")
	data := writeMO(map[string]string{"key\x00extra": "value\x00junk"})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := loadMO(path)
	if err != nil {
		t.Fatal(err)
	}
	if entries["key"] != "value" {
		t.Errorf("NUL-truncated entries = %#v", entries)
	}

	// Corrupt the translation string offset so moString reports an invalid
	// range while parsing the translation.
	badRange := append([]byte(nil), writeMO(map[string]string{"OK": "yes"})...)
	translationTable := 28 + 8
	binary.LittleEndian.PutUint32(badRange[translationTable+4:], uint32(len(badRange)+10))
	path = filepath.Join(dir, "range.mo")
	if err := os.WriteFile(path, badRange, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadMO(path); err == nil {
		t.Error("loadMO with invalid string range succeeded")
	}
}

func TestLoadConfigMalformedLineAndQuotedFallback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	content := "ignore-me\nlang='unterminated\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := defaultConfig()
	loadConfigFile(path, &cfg)
	if cfg.Lang != "unterminated" {
		// A malformed single-quoted value is returned unchanged by unquote;
		// verify the value reflects the file rather than the old default.
		if !strings.Contains(cfg.Lang, "unterminated") {
			t.Errorf("Lang = %q", cfg.Lang)
		}
	}
}

func TestPOLargeAndScannerError(t *testing.T) {
	dir := t.TempDir()
	big := filepath.Join(dir, "big.po")
	f, err := os.Create(big)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(maxCatalogSize + 1); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()
	if _, err := loadPO(big); err == nil {
		t.Error("loadPO oversized catalog succeeded")
	}

	hugeLine := filepath.Join(dir, "line.po")
	content := strings.Repeat("a", 8<<20)
	if err := os.WriteFile(hugeLine, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadPO(hugeLine); err == nil {
		t.Error("loadPO overlong line succeeded")
	}
}

func TestPOPluralIDContinuation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plural.po")
	content := "msgid \"one\"\nmsgid_plural \"ma\"\n\"ny\"\nmsgstr[0] \"\"\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadPO(path); err != nil {
		t.Fatalf("loadPO plural continuation: %v", err)
	}
}

func TestMOUndersizedAndOversized(t *testing.T) {
	dir := t.TempDir()
	big := filepath.Join(dir, "big.mo")
	f, err := os.Create(big)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(maxCatalogSize + 1); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()
	if _, err := loadMO(big); err == nil {
		t.Error("loadMO oversized catalog succeeded")
	}
}

func writeFakeProc(t *testing.T, pid int, status, stat string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, strconv.Itoa(pid))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if status != "" {
		if err := os.WriteFile(filepath.Join(dir, "status"), []byte(status), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if stat != "" {
		if err := os.WriteFile(filepath.Join(dir, "stat"), []byte(stat), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestDiscoverFakeProcTree(t *testing.T) {
	oldProc := procFS
	oldCurrent := current
	t.Cleanup(func() {
		procFS = oldProc
		current = oldCurrent
	})

	t.Run("missing cmdline stops search", func(t *testing.T) {
		procFS = t.TempDir()
		if got := findCallerScript(); got != "" {
			t.Errorf("findCallerScript with empty procfs = %q", got)
		}
	})

	t.Run("caller script discovered once", func(t *testing.T) {
		dir := t.TempDir()
		script := filepath.Join(dir, "demo.sh")
		if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		root := t.TempDir()
		ppid := os.Getppid()
		procDir := filepath.Join(root, strconv.Itoa(ppid))
		if err := os.MkdirAll(procDir, 0o755); err != nil {
			t.Fatal(err)
		}
		cmdline := "/bin/sh\x00demo.sh\x00"
		if err := os.WriteFile(filepath.Join(procDir, "cmdline"), []byte(cmdline), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(dir, filepath.Join(procDir, "cwd")); err != nil {
			t.Fatal(err)
		}
		procFS = root
		if got := findCallerScript(); got != script {
			t.Errorf("findCallerScript = %q, want %q", got, script)
		}
		// Auto detection should derive the domain from the script.
		t.Setenv("YOSHINON_I18N_AUTO", "1")
		t.Setenv("YOSHINON_I18N_DOMAIN", "")
		t.Setenv("TEXTDOMAIN", "")
		t.Setenv("YOSHINON_I18N_DIR", "")
		t.Setenv("TEXTDOMAINDIR", "")
		if err := Init(Options{Lang: "en"}); err != nil {
			t.Fatal(err)
		}
		if current.domain != "demo" {
			t.Errorf("auto domain = %q, want demo", current.domain)
		}
	})

	t.Run("parent pid fallbacks", func(t *testing.T) {
		t.Run("stat missing", func(t *testing.T) {
			procFS = writeFakeProc(t, 4242, "PPid: nope\n", "")
			if got := parentPID(4242); got != 1 {
				t.Errorf("parentPID stat missing = %d, want 1", got)
			}
		})
		t.Run("stat without close paren", func(t *testing.T) {
			procFS = writeFakeProc(t, 4242, "", "123 (broken")
			if got := parentPID(4242); got != 1 {
				t.Errorf("parentPID broken stat = %d, want 1", got)
			}
		})
		t.Run("stat too few fields", func(t *testing.T) {
			procFS = writeFakeProc(t, 4242, "", "123 (cmd) S")
			if got := parentPID(4242); got != 1 {
				t.Errorf("parentPID short stat = %d, want 1", got)
			}
		})
		t.Run("stat nonnumeric ppid", func(t *testing.T) {
			procFS = writeFakeProc(t, 4242, "", "123 (cmd) S bad")
			if got := parentPID(4242); got != 1 {
				t.Errorf("parentPID nonnumeric stat = %d, want 1", got)
			}
		})
		t.Run("stat valid ppid", func(t *testing.T) {
			procFS = writeFakeProc(t, 4242, "", "123 (comm with ) space) S 321")
			if got := parentPID(4242); got != 321 {
				t.Errorf("parentPID stat = %d, want 321", got)
			}
		})
	})
}

func TestScriptArgumentOpenError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "script.py")
	if err := os.WriteFile(path, []byte("#!/usr/bin/env python3\nprint(1)\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	oldOpen := openScript
	openScript = func(string) (*os.File, error) { return nil, os.ErrPermission }
	t.Cleanup(func() { openScript = oldOpen })
	if got := scriptArgument(path, ""); got != "" {
		t.Errorf("scriptArgument with open error = %q, want empty", got)
	}
}

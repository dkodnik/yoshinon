// SPDX-License-Identifier: MIT
package i18n

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestLanguageVariants(t *testing.T) {
	tests := map[string][]string{
		"en":    {"en"},
		"ru":    {"ru", "ru_RU", "ru-RU"},
		"zh_CN": {"zh_CN", "zh-CN", "zh", "zh_Hans", "zh-Hans"},
		"zh_TW": {"zh_TW", "zh-TW", "zh", "zh_Hant", "zh-Hant"},
	}
	for lang, want := range tests {
		got := languageVariants(lang)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("languageVariants(%q) = %v, want %v", lang, got, want)
		}
	}
	// Variants must be unique.
	seen := make(map[string]bool)
	for _, value := range languageVariants("zh_CN") {
		if seen[value] {
			t.Errorf("duplicate variant %q", value)
		}
		seen[value] = true
	}
}

func TestValidDomain(t *testing.T) {
	for _, domain := range []string{"demo", "my.script", "a_b-c"} {
		if !validDomain(domain) {
			t.Errorf("validDomain(%q) = false", domain)
		}
	}
	for _, domain := range []string{"", ".", "..", "a/b", `a\b`, "a\x00b"} {
		if validDomain(domain) {
			t.Errorf("validDomain(%q) = true", domain)
		}
	}
}

func TestCatalogCandidates(t *testing.T) {
	paths := catalogCandidates("/locale", "ru", "demo")
	if len(paths) == 0 {
		t.Fatal("no candidates")
	}
	var foundMO, foundPO bool
	for _, path := range paths {
		if path == "/locale/ru/LC_MESSAGES/demo.mo" {
			foundMO = true
		}
		if path == "/locale/ru/LC_MESSAGES/demo.po" {
			foundPO = true
		}
	}
	if !foundMO || !foundPO {
		t.Fatalf("standard paths missing: %v", paths)
	}
	// The .mo file must be tried before the .po file.
	for i, path := range paths {
		if path == "/locale/ru/LC_MESSAGES/demo.po" {
			if i == 0 || paths[i-1] != "/locale/ru/LC_MESSAGES/demo.mo" {
				t.Errorf(".po is not immediately after .mo: %v", paths)
			}
		}
	}
	for _, path := range paths {
		if strings.Contains(path, "zh") {
			t.Errorf("unexpected language in candidates: %q", path)
		}
	}
}

func TestLoadCatalogFileErrors(t *testing.T) {
	if _, err := loadCatalogFile(filepath.Join(t.TempDir(), "missing.mo")); err == nil {
		t.Error("missing file should fail")
	}
	path := filepath.Join(t.TempDir(), "catalog.txt")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCatalogFile(path); err == nil {
		t.Error("unsupported extension should fail")
	}
}

func TestMOErrors(t *testing.T) {
	dir := t.TempDir()
	small := filepath.Join(dir, "small.mo")
	if err := os.WriteFile(small, []byte("tiny"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadMO(small); err == nil {
		t.Error("short MO should fail")
	}

	badMagic := filepath.Join(dir, "magic.mo")
	data := make([]byte, 28)
	binary.LittleEndian.PutUint32(data[0:4], 0x12345678)
	if err := os.WriteFile(badMagic, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadMO(badMagic); err == nil {
		t.Error("bad magic should fail")
	}

	badTable := filepath.Join(dir, "table.mo")
	data = make([]byte, 28)
	binary.LittleEndian.PutUint32(data[0:4], 0x950412de)
	binary.LittleEndian.PutUint32(data[8:12], 1)
	binary.LittleEndian.PutUint32(data[12:16], 1000)
	binary.LittleEndian.PutUint32(data[16:20], 2000)
	if err := os.WriteFile(badTable, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadMO(badTable); err == nil {
		t.Error("invalid table offset should fail")
	}

	hugeCount := make([]byte, 28)
	binary.LittleEndian.PutUint32(hugeCount[0:4], 0x950412de)
	binary.LittleEndian.PutUint32(hugeCount[8:12], 2_000_000)
	path := filepath.Join(dir, "count.mo")
	if err := os.WriteFile(path, hugeCount, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadMO(path); err == nil {
		t.Error("huge message count should fail")
	}
}

func writeMOOrder(entries map[string]string, order binary.ByteOrder) []byte {
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	const headerSize = 28
	originalTable := headerSize
	translationTable := originalTable + 8*len(keys)
	originalData := translationTable + 8*len(keys)
	originalSize := 0
	translationSize := 0
	for _, key := range keys {
		originalSize += len(key) + 1
		translationSize += len(entries[key]) + 1
	}
	translationData := originalData + originalSize
	total := translationData + translationSize
	data := make([]byte, total)
	order.PutUint32(data[0:4], 0x950412de)
	order.PutUint32(data[4:8], 0)
	order.PutUint32(data[8:12], uint32(len(keys)))
	order.PutUint32(data[12:16], uint32(originalTable))
	order.PutUint32(data[16:20], uint32(translationTable))
	offset := originalData
	for i, key := range keys {
		order.PutUint32(data[originalTable+i*8:], uint32(len(key)))
		order.PutUint32(data[originalTable+i*8+4:], uint32(offset))
		copy(data[offset:], key)
		offset += len(key) + 1
	}
	offset = translationData
	for i, key := range keys {
		value := entries[key]
		order.PutUint32(data[translationTable+i*8:], uint32(len(value)))
		order.PutUint32(data[translationTable+i*8+4:], uint32(offset))
		copy(data[offset:], value)
		offset += len(value) + 1
	}
	return data
}

func TestMOBigEndian(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.mo")
	data := writeMOOrder(map[string]string{"OK": "OK!"}, binary.BigEndian)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := loadMO(path)
	if err != nil {
		t.Fatal(err)
	}
	if entries["OK"] != "OK!" {
		t.Errorf("big-endian MO not parsed: %#v", entries)
	}
}

func TestParsePOString(t *testing.T) {
	tests := map[string]string{
		"":              "",
		`"hello"`:       "hello",
		`"a\nb"`:        "a\nb",
		"unquoted":      "unquoted",
		`"unterminated`: "",
	}
	for input, want := range tests {
		got, err := parsePOString(input)
		if want == "" && input == `"unterminated` {
			if err == nil {
				t.Errorf("parsePOString(%q) unexpectedly succeeded", input)
			}
			continue
		}
		if err != nil {
			t.Errorf("parsePOString(%q): %v", input, err)
			continue
		}
		if got != want {
			t.Errorf("parsePOString(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestPOMultilineAndErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "multi.po")
	content := `msgid ""
"concat"
msgstr ""
"translated"

msgid "single"
msgstr "one"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := loadPO(path)
	if err != nil {
		t.Fatal(err)
	}
	if entries["concat"] != "translated" || entries["single"] != "one" {
		t.Errorf("multiline PO not parsed: %#v", entries)
	}

	badIndex := filepath.Join(dir, "bad-index.po")
	if err := os.WriteFile(badIndex, []byte("msgid \"x\"\nmsgstr[abc] \"y\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadPO(badIndex); err == nil {
		t.Error("invalid msgstr index should fail")
	}

	badString := filepath.Join(dir, "bad-string.po")
	if err := os.WriteFile(badString, []byte("msgid \"unterminated\nmsgstr \"x\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadPO(badString); err == nil {
		t.Error("invalid quoted string should fail")
	}
}

func TestAddCatalogEntry(t *testing.T) {
	entries := map[string]string{}
	addCatalogEntry(entries, "OK", "first")
	addCatalogEntry(entries, "OK", "second")
	if entries["OK"] != "first" {
		t.Errorf("duplicate entry overwrote value: %q", entries["OK"])
	}
	addCatalogEntry(entries, "ctx\x04ID", "value")
	if entries["ID"] != "value" {
		t.Errorf("context fallback missing: %#v", entries)
	}
}

func TestLoadExternalCatalogsFallbacks(t *testing.T) {
	dir := t.TempDir()
	locale := filepath.Join(dir, "ru", "LC_MESSAGES")
	if err := os.MkdirAll(locale, 0o755); err != nil {
		t.Fatal(err)
	}
	content := []byte("msgid \"fallback\"\nmsgstr \"резерв\"\n")
	if err := os.WriteFile(filepath.Join(locale, "yoshinon-scripts.po"), content, 0o600); err != nil {
		t.Fatal(err)
	}
	got := loadExternalCatalogs([]string{dir}, "ru", "missing-domain")
	if got["fallback"] != "резерв" {
		t.Errorf("fallback domain was not loaded: %#v", got)
	}
	if got := loadExternalCatalogs([]string{dir}, "ru", "bad/domain"); got["fallback"] != "резерв" {
		t.Errorf("invalid domain did not fall back: %#v", got)
	}
	if got := loadExternalCatalogs([]string{dir}, "de", "missing-domain"); got != nil {
		t.Errorf("unexpected catalog for German: %#v", got)
	}
}

func TestLoadExternalCatalogsCompact(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ru.mo")
	if err := os.WriteFile(path, writeMO(map[string]string{"compact": "компакт"}), 0o600); err != nil {
		t.Fatal(err)
	}
	got := loadExternalCatalogs([]string{dir}, "ru", "demo")
	if got["compact"] != "компакт" {
		t.Errorf("compact catalog not loaded: %#v", got)
	}
}

func TestUnquote(t *testing.T) {
	tests := map[string]string{
		`"value"`:  "value",
		`'value'`:  "value",
		`unquoted`: "unquoted",
		`"`:        `"`,
		`"a\"b"`:   `a"b`,
	}
	for input, want := range tests {
		if got := unquote(input); got != want {
			t.Errorf("unquote(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestParseBool(t *testing.T) {
	for _, value := range []string{"1", "true", "yes", "on", "enable", "enabled", "TRUE"} {
		if !parseBool(value, false) {
			t.Errorf("parseBool(%q) = false", value)
		}
	}
	for _, value := range []string{"0", "false", "no", "off", "disable", "disabled", "FALSE"} {
		if parseBool(value, true) {
			t.Errorf("parseBool(%q) = true", value)
		}
	}
	if !parseBool("unknown", true) {
		t.Error("fallback true was ignored")
	}
	if parseBool("unknown", false) {
		t.Error("fallback false was ignored")
	}
}

func TestConfigFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "i18n.conf")
	content := `# comment
; another comment
lang=ru
dir=/one:/two
domain=demo
auto=no
language="de"
catalog='/three'
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := defaultConfig()
	loadConfigFile(path, &cfg)
	if cfg.Lang != "de" {
		t.Errorf("Lang = %q, want de", cfg.Lang)
	}
	if cfg.Dir != "/three" {
		t.Errorf("Dir = %q, want /three", cfg.Dir)
	}
	if cfg.Domain != "demo" {
		t.Errorf("Domain = %q, want demo", cfg.Domain)
	}
	if cfg.Auto {
		t.Error("Auto = true, want false")
	}
}

func TestConfigMissingFile(t *testing.T) {
	cfg := defaultConfig()
	loadConfigFile(filepath.Join(t.TempDir(), "missing"), &cfg)
	if !cfg.Auto || cfg.Lang != "" {
		t.Errorf("missing config changed defaults: %+v", cfg)
	}
}

func TestScriptArgument(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	script := write("run.sh", "#!/bin/sh\n")
	if got := scriptArgument(script, ""); got != script {
		t.Errorf("absolute script = %q, want %q", got, script)
	}
	if got := scriptArgument("run.sh", dir); got != script {
		t.Errorf("relative script = %q, want %q", got, script)
	}
	write("shebang", "#!/usr/bin/env python3\n")
	if got := scriptArgument("shebang", dir); got == "" {
		t.Error("file with shebang was not detected")
	}
	write("plain.txt", "hello")
	if got := scriptArgument("plain.txt", dir); got != "" {
		t.Errorf("plain file detected as script: %q", got)
	}
	write("empty.sh", "")
	if got := scriptArgument("empty.sh", dir); got != "" {
		t.Errorf("empty script detected: %q", got)
	}
	write("yoshinon", "#!/bin/sh\n")
	if got := scriptArgument("yoshinon", dir); got != "" {
		t.Errorf("yoshinon binary detected as caller script: %q", got)
	}
	if got := scriptArgument("-c", dir); got != "" {
		t.Errorf("option detected as script: %q", got)
	}
	if got := scriptArgument("missing.sh", dir); got != "" {
		t.Errorf("missing file detected: %q", got)
	}
	if got := scriptArgument(dir, dir); got != "" {
		t.Errorf("directory detected as script: %q", got)
	}
}

func TestDomainFromScript(t *testing.T) {
	tests := map[string]string{
		"/tmp/backup.sh":    "backup",
		"/tmp/my script.sh": "my_script",
		"/tmp/备份.sh":        "备份",
		"/tmp/a@b#c.sh":     "a_b_c",
		"/tmp/.hidden":      "yoshinon-scripts",
	}
	for path, want := range tests {
		if got := domainFromScript(path); got != want {
			t.Errorf("domainFromScript(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestParentPID(t *testing.T) {
	if got, want := parentPID(os.Getpid()), os.Getppid(); got != want {
		t.Errorf("parentPID(self) = %d, want %d", got, want)
	}
	if got := parentPID(1 << 30); got != 1 {
		t.Errorf("parentPID(missing) = %d, want 1", got)
	}
}

func TestFindCallerScriptDoesNotPanic(t *testing.T) {
	script := findCallerScript()
	if script != "" {
		if info, err := os.Stat(script); err != nil || !info.Mode().IsRegular() {
			t.Errorf("findCallerScript returned a bad path %q: %v", script, err)
		}
	}
}

func TestFirstNonEmpty(t *testing.T) {
	if got := firstNonEmpty("", "", "x", "y"); got != "x" {
		t.Errorf("firstNonEmpty = %q, want x", got)
	}
	if got := firstNonEmpty("", ""); got != "" {
		t.Errorf("firstNonEmpty = %q, want empty", got)
	}
}

func TestExpandHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if got := expandHome("~"); got != home {
		t.Errorf("expandHome(~) = %q, want %q", got, home)
	}
	want := filepath.Join(home, "locale")
	if got := expandHome("~/locale"); got != want {
		t.Errorf("expandHome(~/locale) = %q, want %q", got, want)
	}
	if got := expandHome("/absolute"); got != "/absolute" {
		t.Errorf("expandHome(absolute) = %q", got)
	}
}

func TestAddUnique(t *testing.T) {
	var dirs []string
	seen := map[string]bool{}
	addUnique(&dirs, seen, "/a")
	addUnique(&dirs, seen, "/a/")
	addUnique(&dirs, seen, "")
	addUnique(&dirs, seen, "/b")
	if strings.Join(dirs, ",") != "/a,/b" {
		t.Errorf("dirs = %v, want [/a /b]", dirs)
	}
}

func TestCollectDirs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("YOSHINON_I18N_DIR", "/env-one:/env-two")
	t.Setenv("TEXTDOMAINDIR", "/text-domain")
	opts := Options{Dir: "/cli"}
	cfg := config{Dir: "/config"}
	script := "/tmp/my script/run.sh"
	dirs := collectDirs(opts, cfg, script)
	expectedPrefix := []string{"/cli", "/env-one", "/env-two", "/text-domain", "/config", "/tmp/my script/locale", "/tmp/my script/i18n", "/tmp/my script/.i18n", filepath.Join(home, "data", "yoshinon", "i18n")}
	for i, want := range expectedPrefix {
		if i >= len(dirs) || dirs[i] != want {
			t.Fatalf("dirs[%d] = %q, want %q (all: %v)", i, dirs[i], want, dirs)
		}
	}
	for _, want := range []string{"/usr/local/share/yoshinon/i18n", "/usr/share/yoshinon/i18n", "/usr/local/share/locale", "/usr/share/locale"} {
		found := false
		for _, dir := range dirs {
			if dir == want {
				found = true
			}
		}
		if !found {
			t.Errorf("collectDirs does not contain %q", want)
		}
	}
	seen := map[string]bool{}
	for _, dir := range dirs {
		if seen[dir] {
			t.Errorf("duplicate directory %q", dir)
		}
		seen[dir] = true
	}
}

func TestPrintLanguages(t *testing.T) {
	out := testutil.CaptureStdout(t, PrintLanguages)
	for _, language := range Languages {
		if !strings.Contains(out, language.Code) || !strings.Contains(out, language.Name) {
			t.Errorf("PrintLanguages output does not contain %s/%s", language.Code, language.Name)
		}
	}
}

func TestTf(t *testing.T) {
	defer Init(Options{Disable: true})
	if err := Init(Options{Lang: "ru"}); err != nil {
		t.Fatal(err)
	}
	if got := Tf(MsgInvalidNum, "x"); got != "Недопустимое число: x" {
		t.Errorf("Tf = %q", got)
	}
}

func TestInitDisable(t *testing.T) {
	if err := Init(Options{Lang: "ru"}); err != nil {
		t.Fatal(err)
	}
	if err := Init(Options{Disable: true}); err != nil {
		t.Fatal(err)
	}
	if current.Lang != "en" || T(MsgCancel) != "Cancel" {
		t.Errorf("Disable did not restore English: %q / %q", current.Lang, T(MsgCancel))
	}
}

func TestInitExternalCatalog(t *testing.T) {
	dir := t.TempDir()
	locale := filepath.Join(dir, "ru", "LC_MESSAGES")
	if err := os.MkdirAll(locale, 0o755); err != nil {
		t.Fatal(err)
	}
	content := `msgctxt "message"
msgid "Hello"
msgstr "Привет"

msgid "OK"
msgstr "Хорошо"
`
	if err := os.WriteFile(filepath.Join(locale, "demo.po"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YOSHINON_I18N_AUTO", "0")
	if err := Init(Options{Lang: "ru", Dir: dir, Domain: "demo"}); err != nil {
		t.Fatal(err)
	}
	defer Init(Options{Disable: true})
	if got := TextCtx("Hello", "message"); got != "Привет" {
		t.Errorf("TextCtx = %q", got)
	}
	if got := T("OK"); got != "Хорошо" {
		t.Errorf("external core override = %q", got)
	}
	if got := Text("untranslated"); got != "untranslated" {
		t.Errorf("Text changed unknown text: %q", got)
	}
}

func TestInitConfigFile(t *testing.T) {
	home := t.TempDir()
	configHome := filepath.Join(home, "config")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("YOSHINON_LANG", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANGUAGE", "")
	t.Setenv("LANG", "")
	dir := filepath.Join(configHome, "yoshinon")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "lang=de\nauto=no\n"
	if err := os.WriteFile(filepath.Join(dir, "i18n.conf"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Init(Options{}); err != nil {
		t.Fatal(err)
	}
	defer Init(Options{Disable: true})
	if current.Lang != "de" {
		t.Errorf("config language not used: %q", current.Lang)
	}
	if got := T(MsgCancel); got != "Abbrechen" {
		t.Errorf("T(Cancel) = %q", got)
	}
}

func TestInitAutoFromEnvironment(t *testing.T) {
	t.Setenv("YOSHINON_LANG", "ja")
	t.Setenv("YOSHINON_I18N_AUTO", "no")
	if err := Init(Options{}); err != nil {
		t.Fatal(err)
	}
	defer Init(Options{Disable: true})
	if current.Lang != "ja" {
		t.Errorf("YOSHINON_LANG = %q, want ja", current.Lang)
	}
	if current.domain != "yoshinon-scripts" {
		t.Errorf("domain = %q, want yoshinon-scripts", current.domain)
	}
}

func TestParsePOStringInvalidUTF8(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.po")
	if err := os.WriteFile(path, []byte("msgid \"x\"\nmsgstr \"\xff\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := loadPO(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := entries["x"]; ok {
		t.Errorf("invalid UTF-8 translation was loaded: %#v", entries)
	}
}

func TestMOInvalidUTF8(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.mo")
	data := writeMO(map[string]string{"x": string([]byte{0xff})})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := loadMO(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := entries["x"]; ok {
		t.Errorf("invalid UTF-8 translation was loaded: %#v", entries)
	}
}

func TestMOHeaderEntrySkipped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "header.mo")
	data := writeMO(map[string]string{"": "Content-Type: text/plain"})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := loadMO(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("MO header was not skipped: %#v", entries)
	}
}

func TestUnusedBuffer(t *testing.T) {
	// Keep bytes imported for MO construction helpers.
	var buf bytes.Buffer
	if buf.Len() != 0 {
		t.Fatal("unexpected buffer")
	}
}

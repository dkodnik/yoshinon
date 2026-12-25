// SPDX-License-Identifier: MIT

package i18n

import (
	"encoding/binary"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCatalogsCoverCoreKeys(t *testing.T) {
	for _, language := range Languages {
		if language.Code == "en" {
			if _, ok := catalogs[language.Code]; ok {
				t.Errorf("English must use source strings, not a catalog")
			}
			continue
		}
		catalog, ok := catalogs[language.Code]
		if !ok {
			t.Errorf("missing catalog for %s", language.Code)
			continue
		}
		for _, key := range CoreKeys {
			if catalog[key] == "" {
				t.Errorf("%s: missing translation for %q", language.Code, key)
			}
		}
	}
}

// TestCatalogParity is the strict catalog contract: every Msg* constant must
// be listed in CoreKeys, every non-English locale must translate all of them
// with non-empty text, and no locale may ship keys that are not in CoreKeys.
func TestCatalogParity(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "catalog.go", nil, 0)
	if err != nil {
		t.Fatalf("parse catalog.go: %v", err)
	}
	sourceKeys := make(map[string]bool)
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			values, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range values.Names {
				if !strings.HasPrefix(name.Name, "Msg") {
					continue
				}
				if i >= len(values.Values) {
					t.Errorf("message constant %s has no literal value", name.Name)
					continue
				}
				lit, ok := values.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					t.Errorf("message constant %s is not a string literal", name.Name)
					continue
				}
				value, err := strconv.Unquote(lit.Value)
				if err != nil || value == "" {
					t.Errorf("message constant %s has invalid value %q: %v", name.Name, lit.Value, err)
					continue
				}
				sourceKeys[value] = true
			}
		}
	}
	if len(sourceKeys) == 0 {
		t.Fatal("no Msg* constants found in catalog.go")
	}

	core := make(map[string]bool, len(CoreKeys))
	for _, key := range CoreKeys {
		if key == "" {
			t.Error("CoreKeys contains an empty key")
			continue
		}
		if core[key] {
			t.Errorf("CoreKeys contains duplicate key %q", key)
		}
		core[key] = true
	}
	for key := range sourceKeys {
		if !core[key] {
			t.Errorf("CoreKeys is missing message constant value %q", key)
		}
	}
	for key := range core {
		if !sourceKeys[key] {
			t.Errorf("CoreKeys contains %q which is not a Msg* constant value", key)
		}
	}

	languages := make(map[string]bool, len(Languages))
	for _, language := range Languages {
		if language.Code == "" || languages[language.Code] {
			t.Errorf("invalid or duplicate language code %q", language.Code)
		}
		languages[language.Code] = true
		if language.Code == "en" {
			if _, ok := catalogs["en"]; ok {
				t.Error("English must use source strings, not a catalog")
			}
			continue
		}
		catalog, ok := catalogs[language.Code]
		if !ok {
			t.Errorf("missing catalog for %s", language.Code)
			continue
		}
		for key := range sourceKeys {
			if catalog[key] == "" {
				t.Errorf("%s: missing translation for %q", language.Code, key)
			}
		}
		for key, value := range catalog {
			if !sourceKeys[key] {
				t.Errorf("%s: unknown catalog key %q", language.Code, key)
			}
			if !core[key] {
				t.Errorf("%s: catalog key %q is not listed in CoreKeys", language.Code, key)
			}
			if value == "" {
				t.Errorf("%s: empty translation for %q", language.Code, key)
			}
		}
	}
	for code := range catalogs {
		if !languages[code] {
			t.Errorf("catalog for unsupported language %q", code)
		}
	}
}

func TestExtraButtonLabelTranslations(t *testing.T) {
	want := map[string]string{
		"en":    "Extra",
		"ru":    "Дополнительно",
		"de":    "Extra",
		"it":    "Extra",
		"es":    "Extra",
		"fr":    "Extra",
		"ja":    "拡張",
		"zh_CN": "附加",
		"zh_TW": "其他",
	}
	old := current
	defer func() { current = old }()
	for _, language := range Languages {
		current = &Translator{Lang: language.Code}
		if got := T(MsgExtra); got != want[language.Code] {
			t.Errorf("%s: T(Extra) = %q, want %q", language.Code, got, want[language.Code])
		}
	}
}

func TestHelpButtonLabelTranslations(t *testing.T) {
	want := map[string]string{
		"en":    "Help",
		"ru":    "Справка",
		"de":    "Hilfe",
		"it":    "Aiuto",
		"es":    "Ayuda",
		"fr":    "Aide",
		"ja":    "ヘルプ",
		"zh_CN": "帮助",
		"zh_TW": "求助",
	}
	old := current
	defer func() { current = old }()
	for _, language := range Languages {
		current = &Translator{Lang: language.Code}
		if got := T(MsgHelp); got != want[language.Code] {
			t.Errorf("%s: T(Help) = %q, want %q", language.Code, got, want[language.Code])
		}
	}
}

func TestNormalizeLang(t *testing.T) {
	tests := map[string]string{
		"":            "",
		"C":           "",
		"ru":          "ru",
		"ru_RU.UTF-8": "ru",
		"RU_ru":       "ru",
		"de-DE":       "de",
		"zh":          "zh_CN",
		"zh_CN.UTF-8": "zh_CN",
		"zh-Hans":     "zh_CN",
		"zh_SG":       "zh_CN",
		"zh_TW":       "zh_TW",
		"zh-Hant":     "zh_TW",
		"zh_HK":       "zh_TW",
		"ja_JP.eucJP": "ja",
		"es_MX":       "es",
		"fr_CA":       "fr",
		"it_IT":       "it",
		"en_US":       "en",
		"xx_YY":       "",
	}
	for input, want := range tests {
		if got := NormalizeLang(input); got != want {
			t.Errorf("NormalizeLang(%q) = %q, want %q", input, got, want)
		}
	}
}

func clearLocaleEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{"YOSHINON_LANG", "LC_ALL", "LC_MESSAGES", "LANGUAGE", "LANG"} {
		t.Setenv(name, "")
	}
}

func TestResolveLangPrecedence(t *testing.T) {
	clearLocaleEnv(t)
	if got := resolveLang("de", "ru"); got != "de" {
		t.Errorf("--lang should win, got %q", got)
	}
	t.Setenv("YOSHINON_LANG", "ja")
	if got := resolveLang("", "ru"); got != "ja" {
		t.Errorf("YOSHINON_LANG should win over config, got %q", got)
	}
	t.Setenv("YOSHINON_LANG", "")
	if got := resolveLang("", "ru"); got != "ru" {
		t.Errorf("config should be used, got %q", got)
	}
	t.Setenv("LC_ALL", "fr_FR.UTF-8")
	if got := resolveLang("", ""); got != "fr" {
		t.Errorf("LC_ALL should be used, got %q", got)
	}
	t.Setenv("LC_ALL", "C.UTF-8")
	if got := resolveLang("", "de"); got != "de" {
		t.Errorf("C locale should not hide the configured language, got %q", got)
	}
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "es_ES.UTF-8")
	if got := resolveLang("", ""); got != "es" {
		t.Errorf("LC_MESSAGES should be used, got %q", got)
	}
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANGUAGE", "it:de")
	if got := resolveLang("", ""); got != "it" {
		t.Errorf("LANGUAGE list should be used, got %q", got)
	}
	t.Setenv("LANGUAGE", "")
	t.Setenv("LANG", "zh_TW.UTF-8")
	if got := resolveLang("", ""); got != "zh_TW" {
		t.Errorf("LANG should be used, got %q", got)
	}
	t.Setenv("LANG", "C")
	if got := resolveLang("", ""); got != "en" {
		t.Errorf("C locale should fall back to English, got %q", got)
	}
}

func TestParseArgs(t *testing.T) {
	parsed, err := ParseArgs([]string{"--msgbox", "hello", "--lang", "ru", "10", "40", "--no-i18n", "--i18n-dir", "/tmp/locale"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Options.Lang != "ru" || !parsed.Options.Disable || parsed.Options.Dir != "/tmp/locale" {
		t.Fatalf("unexpected options: %+v", parsed.Options)
	}
	want := []string{"--msgbox", "hello", "10", "40"}
	if len(parsed.Rest) != len(want) {
		t.Fatalf("rest = %v, want %v", parsed.Rest, want)
	}
	for i := range want {
		if parsed.Rest[i] != want[i] {
			t.Fatalf("rest = %v, want %v", parsed.Rest, want)
		}
	}
	if _, err := ParseArgs([]string{"--lang"}); err == nil {
		t.Fatal("missing --lang value should be an error")
	}
	parsed, err = ParseArgs([]string{"--msgbox", "--", "--lang", "not an option"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Options.Lang != "" {
		t.Fatalf("-- should stop option parsing, got %+v", parsed.Options)
	}
	if len(parsed.Rest) != 3 || parsed.Rest[2] != "not an option" {
		t.Fatalf("unexpected rest after --: %v", parsed.Rest)
	}
	parsed, err = ParseArgs([]string{"--lang=ja", "--i18n-dir=/tmp/x", "--list-langs"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Options.Lang != "ja" || parsed.Options.Dir != "/tmp/x" || !parsed.ListLangs {
		t.Fatalf("--opt=value parsing failed: %+v", parsed)
	}
}

func TestDateNames(t *testing.T) {
	old := current
	defer func() { current = old }()
	current = &Translator{Lang: "ru"}
	if got := WeekdayShort(1); got != "Пн" {
		t.Errorf("WeekdayShort(1) = %q", got)
	}
	if got := MonthName(3); got != "Март" {
		t.Errorf("MonthName(3) = %q", got)
	}
	current = &Translator{Lang: "en"}
	if got := WeekdayShort(0); got != "Sun" {
		t.Errorf("WeekdayShort(0) = %q", got)
	}
	if got := MonthName(12); got != "December" {
		t.Errorf("MonthName(12) = %q", got)
	}
}

func TestTranslatorLookup(t *testing.T) {
	old := current
	defer func() { current = old }()

	current = &Translator{Lang: "ru"}
	if got := T(MsgCancel); got != "Отмена" {
		t.Errorf("T(Cancel) = %q", got)
	}
	if got := T("not translated"); got != "not translated" {
		t.Errorf("unknown id should be returned unchanged, got %q", got)
	}
	if got := Button(MsgOK); got != "<ОК>" {
		t.Errorf("Button(OK) = %q", got)
	}

	current = &Translator{Lang: "ru", external: map[string]string{
		"OK":          "external OK",
		"title\x04Hi": "external title",
	}}
	if got := T(MsgOK); got != "external OK" {
		t.Errorf("external catalog should override built-in text, got %q", got)
	}
	if got := TextCtx("Hi", "title"); got != "external title" {
		t.Errorf("context lookup failed, got %q", got)
	}
	if got := TextCtx("Hi", "message"); got != "Hi" {
		t.Errorf("unrelated context should stay unchanged, got %q", got)
	}
	if got := Text("script text"); got != "script text" {
		t.Errorf("script text should stay unchanged, got %q", got)
	}
}

func TestLoadPO(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.po")
	content := `msgid ""
msgstr "Content-Type: text/plain; charset=UTF-8\n"

#, fuzzy
msgid "fuzzy"
msgstr "ignored"

msgctxt "title"
msgid "Hello"
msgstr "Привет"

msgid "menu"
msgid_plural "menus"
msgstr[0] "меню"
msgstr[1] "меню"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := loadPO(path)
	if err != nil {
		t.Fatal(err)
	}
	if entries["title\x04Hello"] != "Привет" {
		t.Errorf("context entry missing: %#v", entries)
	}
	if entries["Hello"] != "Привет" {
		t.Errorf("plain fallback for contextual entry missing: %#v", entries)
	}
	if entries["menu"] != "меню" {
		t.Errorf("plural entry missing: %#v", entries)
	}
	if _, ok := entries["fuzzy"]; ok {
		t.Errorf("fuzzy entry should be ignored: %#v", entries)
	}
}

func TestLoadMO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.mo")
	entries := map[string]string{
		"title\x04Hello": "Привет",
		"OK":             "ОК",
	}
	if err := os.WriteFile(path, writeMO(entries), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := loadMO(path)
	if err != nil {
		t.Fatal(err)
	}
	if got["title\x04Hello"] != "Привет" || got["Hello"] != "Привет" {
		t.Errorf("context entry missing: %#v", got)
	}
	if got["OK"] != "ОК" {
		t.Errorf("plain entry missing: %#v", got)
	}
}

func TestLoadExternalCatalogs(t *testing.T) {
	dir := t.TempDir()
	locale := filepath.Join(dir, "ru", "LC_MESSAGES")
	if err := os.MkdirAll(locale, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(locale, "myscript.mo")
	if err := os.WriteFile(path, writeMO(map[string]string{
		"message\x04Launch": "Запуск",
		"OK":                "Хорошо",
	}), 0o600); err != nil {
		t.Fatal(err)
	}
	got := loadExternalCatalogs([]string{dir}, "ru", "myscript")
	if got["message\x04Launch"] != "Запуск" {
		t.Errorf("catalog not loaded from %s: %#v", path, got)
	}
	if got["Launch"] != "Запуск" {
		t.Errorf("plain fallback missing: %#v", got)
	}
}

// writeMO creates a minimal little-endian GNU MO file.
func writeMO(entries map[string]string) []byte {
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
	binary.LittleEndian.PutUint32(data[0:4], 0x950412de)
	binary.LittleEndian.PutUint32(data[4:8], 0)
	binary.LittleEndian.PutUint32(data[8:12], uint32(len(keys)))
	binary.LittleEndian.PutUint32(data[12:16], uint32(originalTable))
	binary.LittleEndian.PutUint32(data[16:20], uint32(translationTable))

	offset := originalData
	for i, key := range keys {
		binary.LittleEndian.PutUint32(data[originalTable+i*8:], uint32(len(key)))
		binary.LittleEndian.PutUint32(data[originalTable+i*8+4:], uint32(offset))
		copy(data[offset:], key)
		offset += len(key) + 1
	}
	offset = translationData
	for i, key := range keys {
		value := entries[key]
		binary.LittleEndian.PutUint32(data[translationTable+i*8:], uint32(len(value)))
		binary.LittleEndian.PutUint32(data[translationTable+i*8+4:], uint32(offset))
		copy(data[offset:], value)
		offset += len(value) + 1
	}
	if offset != total {
		panic("MO size mismatch")
	}
	return data
}

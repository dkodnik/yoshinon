// SPDX-License-Identifier: MIT
/*
 * This file is part of yoshinon, with ABSOLUTELY NO WARRANTY.
 *
 * MIT License
 *
 * Copyright (c) 2023 Moe-hacker
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 */

// Package i18n implements yoshinon's built-in translations and an optional
// gettext-compatible layer for the text that unchanged shell scripts pass to
// yoshinon.
package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Options are the i18n-related command-line options.
type Options struct {
	Lang    string
	Dir     string
	Domain  string
	Disable bool
}

// Parsed is the result of ParseArgs.
type Parsed struct {
	Rest      []string
	Options   Options
	ListLangs bool
}

// Language describes a language supported by the built-in catalog.
type Language struct {
	Code string
	Name string
}

// Languages lists all supported languages, English first.
var Languages = []Language{
	{"en", "English"},
	{"ru", "Русский"},
	{"zh_CN", "简体中文"},
	{"zh_TW", "繁體中文"},
	{"ja", "日本語"},
	{"de", "Deutsch"},
	{"it", "Italiano"},
	{"es", "Español"},
	{"fr", "Français"},
}

// Translator holds the selected language and an optional external catalog.
type Translator struct {
	Lang     string
	external map[string]string
	dirs     []string
	domain   string
}

var current = &Translator{Lang: "en"}

// T translates a string built into yoshinon.  External catalogs take
// precedence over the compiled-in translations, followed by English.
func T(msgid string) string {
	return current.T(msgid)
}

// Tf translates a format string and applies fmt.Sprintf arguments.
func Tf(format string, args ...any) string {
	return fmt.Sprintf(T(format), args...)
}

// Text translates text supplied by a script.  Only an external catalog is
// consulted, so unrelated script text is never changed by the built-in UI
// translations.
func Text(text string) string {
	return current.Text(text)
}

// TextCtx is Text with a gettext msgctxt.  It is used for titles, messages and
// menu items so catalogs can distinguish identical strings by role.
func TextCtx(text, context string) string {
	return current.TextCtx(text, context)
}

// Button renders a translated button label, e.g. <OK> or <Отмена>.
func Button(key string) string {
	return "<" + T(key) + ">"
}

// Label renders a custom button label when override is non-empty, or the
// localized built-in label for key otherwise.
func Label(override, key string) string {
	if override != "" {
		return "<" + override + ">"
	}
	return Button(key)
}

var weekdayKeys = [7]string{
	MsgDaySun, MsgDayMon, MsgDayTue, MsgDayWed, MsgDayThu, MsgDayFri, MsgDaySat,
}

var monthKeys = [12]string{
	MsgMonthJan, MsgMonthFeb, MsgMonthMar, MsgMonthApr, MsgMonthMay, MsgMonthJun,
	MsgMonthJul, MsgMonthAug, MsgMonthSep, MsgMonthOct, MsgMonthNov, MsgMonthDec,
}

// WeekdayShort returns the localized short weekday name (0 = Sunday).
func WeekdayShort(day int) string {
	day %= 7
	if day < 0 {
		day += 7
	}
	return T(weekdayKeys[day])
}

// MonthName returns the localized month name (1 = January).
func MonthName(month int) string {
	month = (month - 1) % 12
	if month < 0 {
		month += 12
	}
	return T(monthKeys[month])
}

// PrintLanguages writes the supported languages to stdout.
func PrintLanguages() {
	for _, lang := range Languages {
		fmt.Printf("  %-7s %s\n", lang.Code, lang.Name)
	}
}

func (t *Translator) lookupExternal(msgid, context string) (string, bool) {
	if t.external == nil {
		return "", false
	}
	if context != "" {
		if value, ok := t.external[context+"\x04"+msgid]; ok && value != "" {
			return value, true
		}
	}
	if value, ok := t.external[msgid]; ok && value != "" {
		return value, true
	}
	return "", false
}

// T translates a built-in string.
func (t *Translator) T(msgid string) string {
	if value, ok := t.lookupExternal(msgid, ""); ok {
		return value
	}
	if t.Lang != "en" {
		if catalog, ok := catalogs[t.Lang]; ok {
			if value, ok := catalog[msgid]; ok && value != "" {
				return value
			}
		}
	}
	return msgid
}

// Text translates a script-provided string.
func (t *Translator) Text(text string) string {
	if value, ok := t.lookupExternal(text, ""); ok {
		return value
	}
	return text
}

// TextCtx translates a script-provided string with a gettext context.
func (t *Translator) TextCtx(text, context string) string {
	if value, ok := t.lookupExternal(text, context); ok {
		return value
	}
	return text
}

// ParseArgs extracts i18n options from args and returns the remaining
// arguments.  Like --theme, the options may appear anywhere on the command
// line.
func ParseArgs(args []string) (Parsed, error) {
	var parsed Parsed
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			parsed.Rest = append(parsed.Rest, args[i+1:]...)
			return parsed, nil
		case arg == "--lang" || arg == "--language":
			i++
			if i >= len(args) {
				return parsed, fmt.Errorf("missing value for %s", arg)
			}
			parsed.Options.Lang = args[i]
		case strings.HasPrefix(arg, "--lang="):
			parsed.Options.Lang = strings.TrimPrefix(arg, "--lang=")
		case strings.HasPrefix(arg, "--language="):
			parsed.Options.Lang = strings.TrimPrefix(arg, "--language=")
		case arg == "--i18n-dir":
			i++
			if i >= len(args) {
				return parsed, fmt.Errorf("missing value for --i18n-dir")
			}
			parsed.Options.Dir = args[i]
		case strings.HasPrefix(arg, "--i18n-dir="):
			parsed.Options.Dir = strings.TrimPrefix(arg, "--i18n-dir=")
		case arg == "--i18n-domain":
			i++
			if i >= len(args) {
				return parsed, fmt.Errorf("missing value for --i18n-domain")
			}
			parsed.Options.Domain = args[i]
		case strings.HasPrefix(arg, "--i18n-domain="):
			parsed.Options.Domain = strings.TrimPrefix(arg, "--i18n-domain=")
		case arg == "--no-i18n":
			parsed.Options.Disable = true
		case arg == "--list-langs":
			parsed.ListLangs = true
		default:
			parsed.Rest = append(parsed.Rest, arg)
		}
	}
	return parsed, nil
}

// NormalizeLang turns a locale or language name into one of the supported
// codes.  Unknown languages return an empty string.
func NormalizeLang(code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return ""
	}
	code = strings.ReplaceAll(code, "-", "_")
	if index := strings.IndexAny(code, ".@"); index >= 0 {
		code = code[:index]
	}
	lower := strings.ToLower(code)
	switch {
	case strings.HasPrefix(lower, "zh"):
		if strings.Contains(lower, "tw") || strings.Contains(lower, "hk") ||
			strings.Contains(lower, "mo") || strings.Contains(lower, "hant") {
			return "zh_TW"
		}
		return "zh_CN"
	case strings.HasPrefix(lower, "ru"):
		return "ru"
	case strings.HasPrefix(lower, "ja"):
		return "ja"
	case strings.HasPrefix(lower, "de"):
		return "de"
	case strings.HasPrefix(lower, "it"):
		return "it"
	case strings.HasPrefix(lower, "es"):
		return "es"
	case strings.HasPrefix(lower, "fr"):
		return "fr"
	case strings.HasPrefix(lower, "en"):
		return "en"
	}
	return ""
}

func isCLocale(value string) bool {
	value = strings.TrimSpace(value)
	if index := strings.IndexAny(value, ".@"); index >= 0 {
		value = value[:index]
	}
	value = strings.ToLower(value)
	return value == "c" || value == "posix"
}

func resolveLang(cli, configured string) string {
	for _, value := range []string{
		cli,
		os.Getenv("YOSHINON_LANG"),
		configured,
	} {
		if value == "" {
			continue
		}
		if lang := NormalizeLang(value); lang != "" {
			return lang
		}
		return "en"
	}
	if value := os.Getenv("LC_ALL"); value != "" {
		if isCLocale(value) {
			return "en"
		}
		if lang := NormalizeLang(value); lang != "" {
			return lang
		}
	}
	if value := os.Getenv("LC_MESSAGES"); value != "" {
		if isCLocale(value) {
			return "en"
		}
		if lang := NormalizeLang(value); lang != "" {
			return lang
		}
	}
	if value := os.Getenv("LANGUAGE"); value != "" {
		for _, part := range strings.Split(value, ":") {
			if lang := NormalizeLang(part); lang != "" {
				return lang
			}
		}
	}
	if value := os.Getenv("LANG"); value != "" {
		if isCLocale(value) {
			return "en"
		}
		if lang := NormalizeLang(value); lang != "" {
			return lang
		}
	}
	return "en"
}

// Init resolves the language, loads an optional external catalog and installs
// the global translator.
func Init(opts Options) error {
	if opts.Disable {
		current = &Translator{Lang: "en"}
		return nil
	}

	config := loadConfig()
	lang := resolveLang(opts.Lang, config.Lang)

	domain := firstNonEmpty(
		opts.Domain,
		os.Getenv("YOSHINON_I18N_DOMAIN"),
		os.Getenv("TEXTDOMAIN"),
		config.Domain,
	)

	auto := config.Auto
	if value, ok := os.LookupEnv("YOSHINON_I18N_AUTO"); ok {
		auto = parseBool(value, auto)
	}

	script := ""
	if auto {
		script = findCallerScript()
		if script != "" && domain == "" {
			domain = domainFromScript(script)
		}
	}
	if domain == "" {
		domain = "yoshinon-scripts"
	}

	dirs := collectDirs(opts, config, script)
	external := loadExternalCatalogs(dirs, lang, domain)

	current = &Translator{
		Lang:     lang,
		external: external,
		dirs:     dirs,
		domain:   domain,
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func expandHome(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			if path == "~" {
				return home
			}
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

func addUnique(dirs *[]string, seen map[string]bool, path string) {
	path = strings.TrimSpace(expandHome(path))
	if path == "" {
		return
	}
	clean := filepath.Clean(path)
	if seen[clean] {
		return
	}
	seen[clean] = true
	*dirs = append(*dirs, clean)
}

func collectDirs(opts Options, config config, script string) []string {
	var dirs []string
	seen := make(map[string]bool)
	addList := func(value string) {
		for _, item := range filepath.SplitList(value) {
			addUnique(&dirs, seen, item)
		}
	}

	addList(opts.Dir)
	addList(os.Getenv("YOSHINON_I18N_DIR"))
	addList(os.Getenv("TEXTDOMAINDIR"))
	addList(config.Dir)

	if script != "" {
		base := filepath.Dir(script)
		addUnique(&dirs, seen, filepath.Join(base, "locale"))
		addUnique(&dirs, seen, filepath.Join(base, "i18n"))
		addUnique(&dirs, seen, filepath.Join(base, ".i18n"))
	}

	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		addUnique(&dirs, seen, filepath.Join(xdg, "yoshinon", "i18n"))
	} else if home, err := os.UserHomeDir(); err == nil {
		addUnique(&dirs, seen, filepath.Join(home, ".local", "share", "yoshinon", "i18n"))
	}
	addUnique(&dirs, seen, "/usr/local/share/yoshinon/i18n")
	addUnique(&dirs, seen, "/usr/share/yoshinon/i18n")
	addUnique(&dirs, seen, "/usr/local/share/locale")
	addUnique(&dirs, seen, "/usr/share/locale")
	return dirs
}

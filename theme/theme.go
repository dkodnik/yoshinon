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
 *
 *
 *
 */

// Package theme implements yoshinon's built-in and user-provided themes.
package theme

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"yoshinon/internal/ansi"
)

// Theme contains the final ANSI escape sequences and border style used by the
// UI packages.
type Theme struct {
	Bgcolor     string
	Boxcolor    string
	Cursorcolor string
	// Helpbgcolor clears the --item-help line and Helpcolor styles its text.
	Helpbgcolor string
	Helpcolor   string
	// Scrollbarthumbcolor and Scrollbartrackcolor style the --scrollbar.
	Scrollbarthumbcolor string
	Scrollbartrackcolor string
	Border              string
}

// rawTheme stores colors as R;G;B triples before they are turned into ANSI
// escape sequences.
type rawTheme struct {
	bgcolor       string
	boxbg         string
	textcolor     string
	cursorcolor   string
	cursorfg      string
	helpbg        string
	helpfg        string
	scrollthumb   string
	scrollthumbfg string
	scrolltrack   string
	scrolltrackfg string
	border        string
}

var builtinOrder = []string{"default", "dark", "light", "hacker"}

var builtins = map[string]rawTheme{
	"default": {
		bgcolor:       "100;149;237",
		boxbg:         "254;228;208",
		textcolor:     "0;0;0",
		cursorcolor:   "0;135;115",
		helpbg:        "254;228;208",
		helpfg:        "0;0;0",
		scrollthumb:   "0;135;115",
		scrollthumbfg: "0;0;0",
		scrolltrack:   "254;228;208",
		scrolltrackfg: "0;0;0",
		border:        "rounded",
	},
	"dark": {
		bgcolor:       "24;24;24",
		boxbg:         "40;40;40",
		textcolor:     "230;230;230",
		cursorcolor:   "80;120;200",
		cursorfg:      "0;0;0",
		helpbg:        "40;40;40",
		helpfg:        "230;230;230",
		scrollthumb:   "80;120;200",
		scrollthumbfg: "0;0;0",
		scrolltrack:   "40;40;40",
		scrolltrackfg: "230;230;230",
		border:        "rounded",
	},
	"light": {
		bgcolor:       "245;245;245",
		boxbg:         "255;255;255",
		textcolor:     "30;30;30",
		cursorcolor:   "90;135;205",
		helpbg:        "255;255;255",
		helpfg:        "30;30;30",
		scrollthumb:   "90;135;205",
		scrollthumbfg: "30;30;30",
		scrolltrack:   "255;255;255",
		scrolltrackfg: "30;30;30",
		border:        "rounded",
	},
	// Green phosphor terminal look of the 1980s/1990s.
	"hacker": {
		bgcolor:       "0;0;0",
		boxbg:         "0;0;0",
		textcolor:     "51;255;51",
		cursorcolor:   "0;160;0",
		cursorfg:      "0;0;0",
		helpbg:        "0;0;0",
		helpfg:        "51;255;51",
		scrollthumb:   "0;160;0",
		scrollthumbfg: "0;0;0",
		scrolltrack:   "0;0;0",
		scrolltrackfg: "51;255;51",
		border:        "normal",
	},
}

var validBorders = map[string]bool{
	"rounded": true,
	"normal":  true,
	"thick":   true,
	"double":  true,
	"hidden":  true,
}

func bg(color string) string {
	return "\033[1;48;2;" + color + "m"
}

func fg(color string) string {
	return "\033[1;38;2;" + color + "m"
}

func (r rawTheme) resolve() Theme {
	if ansi.Disabled() {
		return Theme{
			Bgcolor:             ansi.Reset,
			Boxcolor:            ansi.Reset,
			Cursorcolor:         ansi.Reverse,
			Helpbgcolor:         ansi.Reset,
			Helpcolor:           ansi.Bold,
			Scrollbarthumbcolor: ansi.Reverse,
			Scrollbartrackcolor: ansi.Reset,
			Border:              r.border,
		}
	}
	cursorfg := r.cursorfg
	if cursorfg == "" {
		cursorfg = r.textcolor
	}
	helpbg := r.helpbg
	if helpbg == "" {
		helpbg = r.boxbg
	}
	helpfg := r.helpfg
	if helpfg == "" {
		helpfg = r.textcolor
	}
	scrollthumb := r.scrollthumb
	if scrollthumb == "" {
		scrollthumb = r.cursorcolor
	}
	scrollthumbfg := r.scrollthumbfg
	if scrollthumbfg == "" {
		scrollthumbfg = cursorfg
	}
	scrolltrack := r.scrolltrack
	if scrolltrack == "" {
		scrolltrack = r.boxbg
	}
	scrolltrackfg := r.scrolltrackfg
	if scrolltrackfg == "" {
		scrolltrackfg = r.textcolor
	}
	return Theme{
		Bgcolor:             bg(r.bgcolor),
		Boxcolor:            bg(r.boxbg) + fg(r.textcolor),
		Cursorcolor:         bg(r.cursorcolor) + fg(cursorfg),
		Helpbgcolor:         bg(helpbg),
		Helpcolor:           bg(helpbg) + fg(helpfg),
		Scrollbarthumbcolor: bg(scrollthumb) + fg(scrollthumbfg),
		Scrollbartrackcolor: bg(scrolltrack) + fg(scrolltrackfg),
		Border:              r.border,
	}
}

func normalizeRGB(color string) (string, error) {
	parts := strings.Split(color, ";")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid color %q: expected R;G;B", color)
	}
	out := make([]string, 3)
	for i, part := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 0 || n > 255 {
			return "", fmt.Errorf("invalid color %q: components must be 0..255", color)
		}
		out[i] = strconv.Itoa(n)
	}
	return strings.Join(out, ";"), nil
}

// dirs returns theme lookup directories, most specific first.
func dirs() []string {
	var result []string
	if dir := os.Getenv("YOSHINON_THEME_DIR"); dir != "" {
		result = append(result, dir)
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		result = append(result, filepath.Join(xdg, "yoshinon", "themes"))
	} else if home, err := os.UserHomeDir(); err == nil {
		result = append(result, filepath.Join(home, ".config", "yoshinon", "themes"))
	}
	result = append(result, "/etc/yoshinon/themes")
	return result
}

func findFile(name string) (string, error) {
	// Do not allow path traversal through the theme name.
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return "", fmt.Errorf("invalid theme name %q", name)
	}
	for _, dir := range dirs() {
		path := filepath.Join(dir, name)
		if stat, err := os.Stat(path); err == nil && stat.Mode().IsRegular() {
			return path, nil
		}
	}
	return "", os.ErrNotExist
}

func loadFile(path string) (rawTheme, error) {
	ret := builtins["default"]
	file, err := os.Open(path)
	if err != nil {
		return ret, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		key, value, ok := strings.Cut(text, "=")
		if !ok {
			return ret, fmt.Errorf("%s:%d: expected key=value", path, line)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		switch key {
		case "bgcolor":
			ret.bgcolor = value
		case "boxbg", "boxcolor":
			ret.boxbg = value
		case "textcolor", "fgcolor":
			ret.textcolor = value
		case "cursorcolor":
			ret.cursorcolor = value
		case "cursorfg", "cursortextcolor":
			ret.cursorfg = value
		case "helpbg", "helpbackground", "helpbgcolor", "helpline", "helplinebg", "helplinebgcolor":
			ret.helpbg = value
		case "helpfg", "helpfgcolor", "helpcolor", "helpforeground", "helptext", "helptextcolor", "helptextfg", "helplinefg", "helplinefgcolor", "helplinetextcolor":
			ret.helpfg = value
		case "scrollbar", "scrollbarcolor", "scrollbarthumb", "scrollbarthumbbg", "scrollbarthumbbgcolor", "scrollbarthumbcolor", "scrollthumb", "scrollthumbbg", "scrollthumbcolor":
			ret.scrollthumb = value
		case "scrollbarfg", "scrollbarfgcolor", "scrollbarthumbfg", "scrollbarthumbfgcolor", "scrollbarthumbtextcolor", "scrollthumbfg", "scrollthumbtextcolor":
			ret.scrollthumbfg = value
		case "scrollbarbg", "scrollbarbgcolor", "scrollbartrack", "scrollbartrackbg", "scrollbartrackbgcolor", "scrollbartrackcolor", "scrolltrack", "scrolltrackbg", "scrolltrackbgcolor", "scrolltrackcolor":
			ret.scrolltrack = value
		case "scrollbartrackfg", "scrollbartrackfgcolor", "scrollbartracktextcolor", "scrolltrackfg", "scrolltrackfgcolor", "scrolltracktextcolor":
			ret.scrolltrackfg = value
		case "border":
			ret.border = value
		default:
			return ret, fmt.Errorf("%s:%d: unknown key %q", path, line, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return ret, err
	}

	colors := []struct {
		name  string
		value *string
		// required colors are present in every built-in theme; foreground
		// colors may be empty and fall back to a theme default.
		required bool
	}{
		{"bgcolor", &ret.bgcolor, true},
		{"boxbg", &ret.boxbg, true},
		{"textcolor", &ret.textcolor, true},
		{"cursorcolor", &ret.cursorcolor, true},
		{"helpbg", &ret.helpbg, true},
		{"helpfg", &ret.helpfg, false},
		{"scrollbarthumb", &ret.scrollthumb, true},
		{"scrollbarthumbfg", &ret.scrollthumbfg, false},
		{"scrollbartrack", &ret.scrolltrack, true},
		{"scrollbartrackfg", &ret.scrolltrackfg, false},
		{"cursorfg", &ret.cursorfg, false},
	}
	for _, color := range colors {
		if *color.value == "" && !color.required {
			continue
		}
		normalized, err := normalizeRGB(*color.value)
		if err != nil {
			return ret, fmt.Errorf("%s: %s: %w", path, color.name, err)
		}
		*color.value = normalized
	}
	ret.border = strings.ToLower(ret.border)
	if !validBorders[ret.border] {
		return ret, fmt.Errorf("%s: invalid border %q", path, ret.border)
	}
	return ret, nil
}

// Load returns a theme by name. A user theme file overrides a built-in theme
// with the same name.
func Load(name string) (Theme, error) {
	if name == "" {
		name = "default"
	}
	if path, err := findFile(name); err == nil {
		raw, err := loadFile(path)
		if err != nil {
			return Theme{}, err
		}
		return raw.resolve(), nil
	}
	if raw, ok := builtins[name]; ok {
		return raw.resolve(), nil
	}
	return Theme{}, fmt.Errorf("theme %q not found", name)
}

// Names returns all available theme names: built-ins first, then user files.
func Names() []string {
	seen := make(map[string]bool)
	var result []string
	for _, name := range builtinOrder {
		result = append(result, name)
		seen[name] = true
	}
	var user []string
	for _, dir := range dirs() {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			if !seen[entry.Name()] {
				user = append(user, entry.Name())
				seen[entry.Name()] = true
			}
		}
	}
	sort.Strings(user)
	return append(result, user...)
}

// PrintList writes available theme names to stdout.
func PrintList() {
	for _, name := range Names() {
		fmt.Println(name)
	}
}

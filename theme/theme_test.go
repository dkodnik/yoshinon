// SPDX-License-Identifier: MIT
package theme

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"yoshinon/internal/ansi"
	"yoshinon/internal/testutil"
)

func setupDirs(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("YOSHINON_THEME_DIR", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "xdg"))
	t.Setenv("HOME", filepath.Join(dir, "home"))
	t.Setenv("NO_COLOR", "")
	return dir
}

func TestBuiltinThemes(t *testing.T) {
	setupDirs(t)
	for _, name := range builtinOrder {
		th, err := Load(name)
		if err != nil {
			t.Fatalf("Load(%q): %v", name, err)
		}
		if th.Bgcolor == "" || th.Boxcolor == "" || th.Cursorcolor == "" || th.Border == "" ||
			th.Helpbgcolor == "" || th.Helpcolor == "" ||
			th.Scrollbarthumbcolor == "" || th.Scrollbartrackcolor == "" {
			t.Errorf("Load(%q) returned incomplete theme: %+v", name, th)
		}
	}
	hacker, err := Load("hacker")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(hacker.Boxcolor, "38;2;51;255;51") {
		t.Errorf("hacker theme is not green: %q", hacker.Boxcolor)
	}
	if hacker.Border != "normal" {
		t.Errorf("hacker border = %q, want normal", hacker.Border)
	}
	if !strings.Contains(hacker.Cursorcolor, "48;2;0;160;0") || !strings.Contains(hacker.Cursorcolor, "38;2;0;0;0") {
		t.Errorf("hacker cursor contrast is wrong: %q", hacker.Cursorcolor)
	}
	if hacker.Helpbgcolor != "\033[1;48;2;0;0;0m" || hacker.Helpcolor != "\033[1;48;2;0;0;0m\033[1;38;2;51;255;51m" {
		t.Errorf("hacker help line colors are wrong: bg=%q color=%q", hacker.Helpbgcolor, hacker.Helpcolor)
	}
	if hacker.Scrollbarthumbcolor != "\033[1;48;2;0;160;0m\033[1;38;2;0;0;0m" ||
		hacker.Scrollbartrackcolor != "\033[1;48;2;0;0;0m\033[1;38;2;51;255;51m" {
		t.Errorf("hacker scrollbar colors are wrong: thumb=%q track=%q",
			hacker.Scrollbarthumbcolor, hacker.Scrollbartrackcolor)
	}
}

func TestBuiltinHelpAndScrollbarDefaults(t *testing.T) {
	setupDirs(t)
	tests := map[string]struct {
		helpbg, helpfg   string
		thumbbg, thumbfg string
		trackbg, trackfg string
	}{
		"default": {"254;228;208", "0;0;0", "0;135;115", "0;0;0", "254;228;208", "0;0;0"},
		"dark":    {"40;40;40", "230;230;230", "80;120;200", "0;0;0", "40;40;40", "230;230;230"},
		"light":   {"255;255;255", "30;30;30", "90;135;205", "30;30;30", "255;255;255", "30;30;30"},
		"hacker":  {"0;0;0", "51;255;51", "0;160;0", "0;0;0", "0;0;0", "51;255;51"},
	}
	for name, want := range tests {
		th, err := Load(name)
		if err != nil {
			t.Fatal(err)
		}
		if th.Helpcolor != bg(want.helpbg)+fg(want.helpfg) {
			t.Errorf("%s Helpcolor = %q, want bg %s fg %s", name, th.Helpcolor, want.helpbg, want.helpfg)
		}
		if th.Scrollbarthumbcolor != bg(want.thumbbg)+fg(want.thumbfg) {
			t.Errorf("%s Scrollbarthumbcolor = %q, want bg %s fg %s", name, th.Scrollbarthumbcolor, want.thumbbg, want.thumbfg)
		}
		if th.Scrollbartrackcolor != bg(want.trackbg)+fg(want.trackfg) {
			t.Errorf("%s Scrollbartrackcolor = %q, want bg %s fg %s", name, th.Scrollbartrackcolor, want.trackbg, want.trackfg)
		}
	}
}

func parseThemeRGB(t *testing.T, value string) [3]float64 {
	t.Helper()
	parts := strings.Split(value, ";")
	if len(parts) != 3 {
		t.Fatalf("invalid theme RGB %q", value)
	}
	var rgb [3]float64
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || n > 255 {
			t.Fatalf("invalid theme RGB component %q in %q", part, value)
		}
		s := float64(n) / 255
		if s <= 0.04045 {
			rgb[i] = s / 12.92
		} else {
			rgb[i] = math.Pow((s+0.055)/1.055, 2.4)
		}
	}
	return rgb
}

func relativeLuminance(rgb [3]float64) float64 {
	return 0.2126*rgb[0] + 0.7152*rgb[1] + 0.0722*rgb[2]
}

func contrastRatio(t *testing.T, fg, bg string) float64 {
	t.Helper()
	l1 := relativeLuminance(parseThemeRGB(t, fg))
	l2 := relativeLuminance(parseThemeRGB(t, bg))
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func themeOr(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// TestBuiltinThemeContrast enforces WCAG 2.1 AA text contrast (4.5:1) for
// every built-in theme and 3:1 non-text contrast for focus and scrollbar
// indicators.
func TestBuiltinThemesNoColor(t *testing.T) {
	setupDirs(t)
	t.Setenv("NO_COLOR", "1")
	for name, raw := range builtins {
		t.Run(name, func(t *testing.T) {
			th, err := Load(name)
			if err != nil {
				t.Fatalf("Load(%q): %v", name, err)
			}
			want := Theme{
				Bgcolor:             ansi.Reset,
				Boxcolor:            ansi.Reset,
				Cursorcolor:         ansi.Reverse,
				Helpbgcolor:         ansi.Reset,
				Helpcolor:           ansi.Bold,
				Scrollbarthumbcolor: ansi.Reverse,
				Scrollbartrackcolor: ansi.Reset,
				Border:              raw.border,
			}
			if th != want {
				t.Errorf("Load(%q) with NO_COLOR = %+v, want %+v", name, th, want)
			}
		})
	}
}

func TestBuiltinThemeContrast(t *testing.T) {
	for _, name := range builtinOrder {
		t.Run(name, func(t *testing.T) {
			r := builtins[name]
			checks := []struct {
				label       string
				fg, bg      string
				minContrast float64
			}{
				{"text on box", r.textcolor, r.boxbg, 4.5},
				{"text on background", r.textcolor, r.bgcolor, 4.5},
				{"help text", themeOr(r.helpfg, r.textcolor), themeOr(r.helpbg, r.boxbg), 4.5},
				{"cursor text", themeOr(r.cursorfg, r.textcolor), r.cursorcolor, 4.5},
				{"scroll thumb", themeOr(r.scrollthumbfg, r.cursorfg, r.textcolor), themeOr(r.scrollthumb, r.cursorcolor), 4.5},
				{"scroll track", themeOr(r.scrolltrackfg, r.textcolor), themeOr(r.scrolltrack, r.boxbg), 4.5},
				{"cursor vs box", r.cursorcolor, r.boxbg, 3.0},
				{"scroll thumb vs track", themeOr(r.scrollthumb, r.cursorcolor), themeOr(r.scrolltrack, r.boxbg), 3.0},
			}
			for _, check := range checks {
				if got := contrastRatio(t, check.fg, check.bg); got < check.minContrast {
					t.Errorf("%s contrast %.2f:1, want >= %.1f:1 (fg %s, bg %s)",
						check.label, got, check.minContrast, check.fg, check.bg)
				}
			}
		})
	}
}

func TestLoadDefaultWhenEmpty(t *testing.T) {
	setupDirs(t)
	if _, err := Load(""); err != nil {
		t.Fatalf("Load(\"\"): %v", err)
	}
}

func TestUserThemeOverridesBuiltin(t *testing.T) {
	dir := setupDirs(t)
	path := filepath.Join(dir, "dark")
	content := "# comment\nbgcolor=1;2;3\nboxbg=4;5;6\ntextcolor=7;8;9\ncursorcolor=10;11;12\nborder=double\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	th, err := Load("dark")
	if err != nil {
		t.Fatal(err)
	}
	if th.Bgcolor != "\033[1;48;2;1;2;3m" {
		t.Errorf("Bgcolor = %q", th.Bgcolor)
	}
	if !strings.Contains(th.Boxcolor, "48;2;4;5;6") || !strings.Contains(th.Boxcolor, "38;2;7;8;9") {
		t.Errorf("Boxcolor = %q", th.Boxcolor)
	}
	if th.Border != "double" {
		t.Errorf("Border = %q", th.Border)
	}
}

func TestUserThemePartialFile(t *testing.T) {
	dir := setupDirs(t)
	if err := os.WriteFile(filepath.Join(dir, "partial"), []byte("bgcolor=9;9;9\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	th, err := Load("partial")
	if err != nil {
		t.Fatal(err)
	}
	def, _ := Load("default")
	if th.Boxcolor != def.Boxcolor || th.Border != def.Border {
		t.Errorf("partial theme did not inherit defaults: %+v", th)
	}
	if !strings.Contains(th.Bgcolor, "9;9;9") {
		t.Errorf("Bgcolor = %q", th.Bgcolor)
	}
}

func TestUserThemeHelpAndScrollbarKeys(t *testing.T) {
	dir := setupDirs(t)
	content := "helpbg=1;2;3\nhelpfg=4;5;6\n" +
		"scrollbarthumb=7;8;9\nscrollbarthumbfg=10;11;12\n" +
		"scrollbartrack=13;14;15\nscrollbartrackfg=16;17;18\n"
	if err := os.WriteFile(filepath.Join(dir, "custom"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	th, err := Load("custom")
	if err != nil {
		t.Fatal(err)
	}
	if th.Helpbgcolor != "\033[1;48;2;1;2;3m" {
		t.Errorf("Helpbgcolor = %q", th.Helpbgcolor)
	}
	if th.Helpcolor != "\033[1;48;2;1;2;3m\033[1;38;2;4;5;6m" {
		t.Errorf("Helpcolor = %q", th.Helpcolor)
	}
	if th.Scrollbarthumbcolor != "\033[1;48;2;7;8;9m\033[1;38;2;10;11;12m" {
		t.Errorf("Scrollbarthumbcolor = %q", th.Scrollbarthumbcolor)
	}
	if th.Scrollbartrackcolor != "\033[1;48;2;13;14;15m\033[1;38;2;16;17;18m" {
		t.Errorf("Scrollbartrackcolor = %q", th.Scrollbartrackcolor)
	}

	aliases := "helplinebg=1;2;3\nhelptext=4;5;6\n" +
		"scrollbarcolor=7;8;9\nscrollbarthumbtextcolor=10;11;12\n" +
		"scrollbartrackcolor=13;14;15\nscrollbartracktextcolor=16;17;18\n"
	if err := os.WriteFile(filepath.Join(dir, "aliases"), []byte(aliases), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load("aliases")
	if err != nil {
		t.Fatal(err)
	}
	if got.Helpbgcolor != th.Helpbgcolor || got.Helpcolor != th.Helpcolor ||
		got.Scrollbarthumbcolor != th.Scrollbarthumbcolor ||
		got.Scrollbartrackcolor != th.Scrollbartrackcolor {
		t.Errorf("aliases resolved differently: got %+v, want help=%q/%q scroll=%q/%q",
			got, th.Helpbgcolor, th.Helpcolor, th.Scrollbarthumbcolor, th.Scrollbartrackcolor)
	}
}

func TestInvalidThemes(t *testing.T) {
	dir := setupDirs(t)
	cases := map[string]string{
		"badcolor":  "bgcolor=300;0;0\n",
		"badtriple": "bgcolor=1;2\n",
		"badhelp":   "helpfg=300;0;0\n",
		"badthumb":  "scrollbarthumb=1;2\n",
		"badtrack":  "scrollbartrackfg=x;1;1\n",
		"badborder": "border=circle\n",
		"badkey":    "colour=1;2;3\n",
		"badline":   "bgcolor\n",
	}
	for name, content := range cases {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(name); err == nil {
			t.Errorf("Load(%q) succeeded, want error", name)
		}
	}
	if _, err := Load("missing"); err == nil {
		t.Error("Load(\"missing\") succeeded, want error")
	}
	if _, err := Load("../etc/passwd"); err == nil {
		t.Error("path traversal succeeded, want error")
	}
}

func TestNames(t *testing.T) {
	dir := setupDirs(t)
	for _, name := range []string{"custom", ".hidden"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("bgcolor=1;2;3\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// The same name in a later directory must not be listed twice.
	xdgThemes := filepath.Join(dir, "xdg", "yoshinon", "themes")
	if err := os.MkdirAll(xdgThemes, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(xdgThemes, "custom"), []byte("bgcolor=4;5;6\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	names := Names()
	count := 0
	for _, name := range names {
		if name == "custom" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("Names() lists %q %d times: %v", "custom", count, names)
	}
	for _, want := range []string{"default", "dark", "light", "hacker", "custom"} {
		found := false
		for _, name := range names {
			if name == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Names() does not contain %q: %v", want, names)
		}
	}
	for _, name := range names {
		if name == ".hidden" {
			t.Errorf("Names() contains hidden file: %v", names)
		}
	}
}

func TestPrintList(t *testing.T) {
	dir := setupDirs(t)
	if err := os.WriteFile(filepath.Join(dir, "zzz"), []byte("bgcolor=1;2;3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := testutil.CaptureStdout(t, PrintList)
	for _, want := range []string{"default", "dark", "light", "hacker", "zzz"} {
		if !strings.Contains(out, want) {
			t.Errorf("PrintList output does not contain %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, ".hidden") {
		t.Errorf("PrintList contains hidden files:\n%s", out)
	}
}

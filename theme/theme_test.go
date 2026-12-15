// SPDX-License-Identifier: MIT
package theme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func setupDirs(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("YOSHINON_THEME_DIR", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "xdg"))
	t.Setenv("HOME", filepath.Join(dir, "home"))
	return dir
}

func TestBuiltinThemes(t *testing.T) {
	setupDirs(t)
	for _, name := range builtinOrder {
		th, err := Load(name)
		if err != nil {
			t.Fatalf("Load(%q): %v", name, err)
		}
		if th.Bgcolor == "" || th.Boxcolor == "" || th.Cursorcolor == "" || th.Border == "" {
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

func TestInvalidThemes(t *testing.T) {
	dir := setupDirs(t)
	cases := map[string]string{
		"badcolor":  "bgcolor=300;0;0\n",
		"badtriple": "bgcolor=1;2\n",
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

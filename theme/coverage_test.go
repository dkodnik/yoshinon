// SPDX-License-Identifier: MIT
package theme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRawResolveFallbacks(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	raw := rawTheme{
		bgcolor:     "1;2;3",
		boxbg:       "4;5;6",
		textcolor:   "7;8;9",
		cursorcolor: "10;11;12",
		border:      "rounded",
	}
	got := raw.resolve()
	want := Theme{
		Bgcolor:             bg("1;2;3"),
		Boxcolor:            bg("4;5;6") + fg("7;8;9"),
		Cursorcolor:         bg("10;11;12") + fg("7;8;9"),
		Helpbgcolor:         bg("4;5;6"),
		Helpcolor:           bg("4;5;6") + fg("7;8;9"),
		Scrollbarthumbcolor: bg("10;11;12") + fg("7;8;9"),
		Scrollbartrackcolor: bg("4;5;6") + fg("7;8;9"),
		Border:              "rounded",
	}
	if got != want {
		t.Errorf("resolve() = %+v, want %+v", got, want)
	}
}

func TestDirsHomeFallbackBranches(t *testing.T) {
	t.Setenv("YOSHINON_THEME_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	found := false
	for _, dir := range dirs() {
		if dir == filepath.Join(home, ".config", "yoshinon", "themes") {
			found = true
		}
	}
	if !found {
		t.Errorf("dirs() missing home theme dir: %v", dirs())
	}

	t.Setenv("HOME", "")
	for _, dir := range dirs() {
		if strings.Contains(dir, ".config") {
			t.Errorf("dirs() returned home dir without HOME: %v", dirs())
		}
	}
}

func TestLoadFileOpenAndScannerErrors(t *testing.T) {
	dir := t.TempDir()
	if _, err := loadFile(filepath.Join(dir, "missing")); err == nil {
		t.Error("loadFile(missing) succeeded")
	}
	long := filepath.Join(dir, "long")
	if err := os.WriteFile(long, []byte("bgcolor="+strings.Repeat("1", 70*1024)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadFile(long); err == nil {
		t.Error("loadFile with oversized line succeeded")
	}
}

func TestUserThemeCursorFG(t *testing.T) {
	dir := setupDirs(t)
	content := "cursorfg=20;21;22\nscrollbarthumbfg=23;24;25\nscrollbartrackfg=26;27;28\n"
	if err := os.WriteFile(filepath.Join(dir, "cursorfg"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load("cursorfg")
	if err != nil {
		t.Fatal(err)
	}
	def, err := Load("dark")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Cursorcolor, "38;2;20;21;22") {
		t.Errorf("Cursorcolor = %q", got.Cursorcolor)
	}
	if !strings.Contains(got.Scrollbarthumbcolor, "38;2;23;24;25") {
		t.Errorf("Scrollbarthumbcolor = %q", got.Scrollbarthumbcolor)
	}
	if !strings.Contains(got.Scrollbartrackcolor, "38;2;26;27;28") {
		t.Errorf("Scrollbartrackcolor = %q", got.Scrollbartrackcolor)
	}
	if got.Border != def.Border {
		t.Errorf("Border = %q, want inherited %q", got.Border, def.Border)
	}
}

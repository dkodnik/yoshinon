// SPDX-License-Identifier: MIT

package fselectdlg

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	i18n "yoshinon/i18n"
	"yoshinon/internal/testutil"
	"yoshinon/internal/tui"
)

var sgrPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plain(s string) string { return sgrPattern.ReplaceAllString(s, "") }

func step(m Model, msg tea.Msg) (Model, tea.Cmd) {
	u, c := m.Update(msg)
	return u.(Model), c
}

func sized(t *testing.T, cfg Config) Model {
	t.Helper()
	m := NewModel(cfg)
	updated, cmd := step(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if cmd != nil {
		t.Fatalf("valid initial window returned cmd")
	}
	return updated
}

func makeTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"sub", "adir"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"file.txt", "alpha.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func baseConfig(dir string) Config {
	return Config{
		Path:        dir + "/",
		Width:       50,
		Height:      10,
		Title:       "Select",
		Bgcolor:     "\033[1;48;2;1;2;3m",
		Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor: "\033[1;48;2;10;11;12m",
		Border:      "rounded",
	}
}

func TestCurrentDirForAndReadEntries(t *testing.T) {
	if err := i18n.Init(i18n.Options{Lang: "en"}); err != nil {
		t.Fatal(err)
	}
	dir := makeTree(t)
	if got := CurrentDirFor(""); got != "." {
		t.Errorf("empty CurrentDirFor = %q", got)
	}
	if got := CurrentDirFor(dir + "/"); got != filepath.Clean(dir) {
		t.Errorf("trailing slash CurrentDirFor = %q", got)
	}
	if got := CurrentDirFor(dir); got != filepath.Clean(dir) {
		t.Errorf("directory CurrentDirFor = %q", got)
	}
	if got := CurrentDirFor(filepath.Join(dir, "file.txt")); got != filepath.Clean(dir) {
		t.Errorf("file CurrentDirFor = %q", got)
	}
	if got := CurrentDirFor("missing.txt"); got != "." {
		t.Errorf("missing file CurrentDirFor = %q", got)
	}
	if got := CurrentDirFor("missing/nested.txt"); got != "missing" {
		t.Errorf("missing nested CurrentDirFor = %q", got)
	}

	if err := os.Symlink(filepath.Join(dir, "sub"), filepath.Join(dir, "linkdir")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(dir, "file.txt"), filepath.Join(dir, "linkfile")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "missing"), filepath.Join(dir, "broken")); err != nil {
		t.Fatal(err)
	}
	entries := ReadEntries(dir, false)
	var names []string
	byName := map[string]Entry{}
	for _, e := range entries {
		names = append(names, e.Name)
		byName[e.Name] = e
	}
	want := []string{"adir", "linkdir", "sub", "alpha.txt", "broken", "file.txt", "linkfile"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("entries = %v, want %v", names, want)
	}
	for _, name := range []string{"adir", "linkdir", "sub"} {
		if !byName[name].Dir {
			t.Errorf("entry %q not marked dir", name)
		}
	}
	for _, name := range []string{"alpha.txt", "broken", "file.txt", "linkfile"} {
		if byName[name].Dir {
			t.Errorf("entry %q marked dir", name)
		}
	}
	dirs := ReadEntries(dir, true)
	names = names[:0]
	for _, e := range dirs {
		names = append(names, e.Name)
		if !e.Dir {
			t.Errorf("dselect entry %q not dir", e.Name)
		}
	}
	if strings.Join(names, ",") != "adir,linkdir,sub" {
		t.Errorf("dselect entries = %v", names)
	}
	if got := ReadEntries(filepath.Join(dir, "missing"), false); got != nil {
		t.Errorf("missing dir entries = %+v", got)
	}
	if got := ReadEntries(filepath.Join(dir, "file.txt"), false); got != nil {
		t.Errorf("file-as-dir entries = %+v", got)
	}
}

func TestNewModelDefaultsButtonsAndPalette(t *testing.T) {
	if err := i18n.Init(i18n.Options{Lang: "en"}); err != nil {
		t.Fatal(err)
	}
	dir := makeTree(t)
	cfg := baseConfig(dir)
	m := NewModel(cfg)
	if m.focus != 0 || m.input.Value() != dir+"/" || !m.input.Focused() {
		t.Errorf("initial model focus=%d value=%q focused=%v", m.focus, m.input.Value(), m.input.Focused())
	}
	if m.listDir != filepath.Clean(dir) || len(m.entries) != 4 {
		t.Errorf("initial list dir=%q entries=%v", m.listDir, m.entries)
	}
	if m.StartupTooSmall() || m.Cancelled() || m.ExitCode() != 255 || m.Value() != "" {
		t.Errorf("initial state tooSmall=%v cancelled=%v exit=%d value=%q", m.StartupTooSmall(), m.Cancelled(), m.ExitCode(), m.Value())
	}
	if m.palette.Background != tui.Style(cfg.Bgcolor) || m.palette.Box != tui.Style(cfg.Boxcolor) ||
		m.palette.Cursor != tui.Style(cfg.Cursorcolor) {
		t.Errorf("palette overrides not applied: %+v", m.palette)
	}
	if NewModel(cfg).Init() != nil {
		t.Error("zero timeout Init returned a command")
	}
	cfg.Timeout = 1
	if NewModel(cfg).Init() == nil {
		t.Error("timeout Init returned nil")
	}
	cfg.Timeout = 0

	tests := []struct {
		name string
		mod  func(*Config)
		want int
	}{
		{"default", func(c *Config) {}, 0},
		{"ok", func(c *Config) { c.DefaultButton = "ok" }, 2},
		{"yes", func(c *Config) { c.DefaultButton = "yes" }, 2},
		{"no", func(c *Config) { c.DefaultButton = "no" }, 3},
		{"cancel", func(c *Config) { c.DefaultButton = "cancel" }, 3},
		{"unknown", func(c *Config) { c.DefaultButton = "weird" }, 2},
		{"extra without button", func(c *Config) { c.DefaultButton = "extra" }, 2},
		{"help without button", func(c *Config) { c.DefaultButton = "help" }, 2},
		{"extra with button", func(c *Config) { c.DefaultButton = "extra"; c.ExtraButton = true }, 3},
		{"cancel with extra", func(c *Config) { c.DefaultButton = "cancel"; c.ExtraButton = true }, 4},
		{"cancel no-cancel", func(c *Config) { c.DefaultButton = "cancel"; c.NoCancel = true }, 2},
		{"extra no-cancel", func(c *Config) { c.DefaultButton = "extra"; c.ExtraButton = true; c.NoCancel = true }, 3},
		{"defaultno", func(c *Config) { c.DefaultNo = true }, 3},
		{"defaultno extra", func(c *Config) { c.DefaultNo = true; c.ExtraButton = true }, 4},
		{"defaultno no-cancel", func(c *Config) { c.DefaultNo = true; c.NoCancel = true }, 0},
		{"defaultno ignored with default button", func(c *Config) { c.DefaultNo = true; c.DefaultButton = "ok" }, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := baseConfig(dir)
			tc.mod(&c)
			got := NewModel(c)
			if got.focus != tc.want {
				t.Errorf("focus = %d, want %d", got.focus, tc.want)
			}
			if got.input.Focused() != (tc.want == 0) {
				t.Errorf("focused = %v with focus %d", got.input.Focused(), got.focus)
			}
		})
	}

	if got := NewModel(baseConfig(dir)).focusCount(); got != 4 {
		t.Errorf("focusCount = %d, want 4", got)
	}
	extra := baseConfig(dir)
	extra.ExtraButton = true
	extra.ExtraLabel = "More"
	if got := NewModel(extra).focusCount(); got != 5 {
		t.Errorf("extra focusCount = %d, want 5", got)
	}
	noCancel := baseConfig(dir)
	noCancel.NoCancel = true
	nc := NewModel(noCancel)
	if got := nc.focusCount(); got != 3 {
		t.Errorf("no-cancel focusCount = %d, want 3", got)
	}
	if got := nc.buttonLabels(); strings.Join(got, ",") != "<OK>" {
		t.Errorf("no-cancel labels = %v", got)
	}
	nc.setFocus(2)
	updated, _ := step(nc, testutil.Key(tea.KeyTab))
	if got := updated; got.focus != 0 {
		t.Errorf("no-cancel tab wrap focus = %d, want 0", got.focus)
	}
	both := extra
	both.NoCancel = true
	if got := NewModel(both).focusCount(); got != 4 {
		t.Errorf("extra no-cancel focusCount = %d, want 4", got)
	}

	// setFocus wraps both ends and toggles input focus.
	fm := NewModel(baseConfig(dir))
	fm.setFocus(100)
	if fm.focus != 0 || !fm.input.Focused() {
		t.Errorf("setFocus high = %d focused=%v", fm.focus, fm.input.Focused())
	}
	fm.setFocus(-1)
	if fm.focus != 3 || fm.input.Focused() {
		t.Errorf("setFocus low = %d focused=%v", fm.focus, fm.input.Focused())
	}
	fm.setFocus(0)
	if fm.focus != 0 || !fm.input.Focused() {
		t.Errorf("setFocus 0 = %d focused=%v", fm.focus, fm.input.Focused())
	}

	// Label overrides and hidden border options are reflected in the view.
	custom := baseConfig(dir)
	custom.Title = "Files"
	custom.OKLabel = "Yep"
	custom.CancelLabel = "Nope"
	custom.ExtraButton = true
	custom.ExtraLabel = "More"
	custom.Border = "thick"
	view := plain(sized(t, custom).View().Content)
	for _, want := range []string{"Files", "<Yep>", "<More>", "<Nope>", "┏", "┓"} {
		if !strings.Contains(view, want) {
			t.Errorf("custom view missing %q:\n%s", want, view)
		}
	}
	noExtraLabel := baseConfig(dir)
	noExtraLabel.ExtraLabel = "More"
	if got := plain(sized(t, noExtraLabel).View().Content); strings.Contains(got, "<More>") {
		t.Errorf("extra label rendered without extra button:\n%s", got)
	}
}

func TestFittedSizeListRowsAndClampHelpers(t *testing.T) {
	dir := makeTree(t)
	small := NewModel(Config{Height: 2, Width: 0, Path: dir + "/"})
	if got := small.listRows(); got != 1 {
		t.Errorf("tiny listRows = %d, want 1", got)
	}
	if got := small.visibleRows(); got != 1 {
		t.Errorf("tiny visibleRows = %d, want 1", got)
	}
	base := NewModel(Config{Height: 10, Width: 50, Path: dir + "/"})
	if base.listRows() != 5 || base.visibleRows() != 4 {
		t.Errorf("10-row listRows=%d visibleRows=%d, want 5/4", base.listRows(), base.visibleRows())
	}
	// Once a screen is known, fitted dimensions drive both row counts.
	m := sized(t, baseConfig(dir))
	if m.listRows() != 5 || m.visibleRows() != 4 {
		t.Errorf("sized listRows=%d visibleRows=%d, want 5/4", m.listRows(), m.visibleRows())
	}
	shrunk, _ := step(m, tea.WindowSizeMsg{Width: 19, Height: 8})
	if shrunk.listRows() != 5 || shrunk.visibleRows() != 4 {
		t.Errorf("too-small fallback rows = %d/%d, want configured 5/4", shrunk.listRows(), shrunk.visibleRows())
	}
	// fallback clamps non-positive heights and widths to one.
	zero := NewModel(Config{})
	zero.sizeKnown = true
	if h, w := zero.fittedSize(); h != 1 || w != 1 {
		t.Errorf("fittedSize fallback = %d/%d, want 1/1", h, w)
	}

	// clampOffset keeps the selection visible with the navigation row count.
	cm := m
	cm.selected = 0
	cm.offset = 5
	cm.clampOffset()
	if cm.offset != 0 {
		t.Errorf("clampOffset above = %d, want 0", cm.offset)
	}
	cm.selected = 3
	cm.offset = 0
	cm.clampOffset()
	if cm.offset != 0 {
		t.Errorf("clampOffset within = %d, want 0", cm.offset)
	}
	cm.selected = 7
	cm.offset = 0
	cm.clampOffset()
	if cm.offset != 3 {
		t.Errorf("clampOffset below = %d, want 3", cm.offset)
	}
	cm.selected = -5
	cm.offset = -3
	cm.clampOffset()
	if cm.offset != 0 {
		t.Errorf("clampOffset negative offset = %d, want 0", cm.offset)
	}

	// refreshForPath clamps selection to the new entry list bounds.
	rm := m
	rm.selected = 100
	rm.refreshForPath()
	if rm.selected != len(rm.entries)-1 {
		t.Errorf("refresh high selected = %d, want %d", rm.selected, len(rm.entries)-1)
	}
	rm.selected = -5
	rm.refreshForPath()
	if rm.selected != 0 {
		t.Errorf("refresh low selected = %d, want 0", rm.selected)
	}
}

func TestKeyboardPathEditingListNavigationAndSelection(t *testing.T) {
	dir := makeTree(t)
	m := sized(t, baseConfig(dir))

	// j/k are ordinary path text while the input is focused.
	m, _ = step(m, testutil.KeyText("j"))
	m, _ = step(m, testutil.KeyText("k"))
	if m.focus != 0 || !strings.HasSuffix(m.input.Value(), "jk") {
		t.Errorf("path j/k = focus %d value %q", m.focus, m.input.Value())
	}
	// Left/right move inside the path input when focus is on the path.
	m, _ = step(m, testutil.Key(tea.KeyLeft))
	m, _ = step(m, testutil.KeyText("X"))
	if m.focus != 0 || !strings.HasSuffix(m.input.Value(), "jXk") {
		t.Errorf("path cursor editing = focus %d value %q", m.focus, m.input.Value())
	}
	// Space on the path is typed text, not selection acceptance.
	m, _ = step(m, testutil.KeyText(" "))
	if m.focus != 0 || !strings.HasSuffix(m.input.Value(), "jX k") {
		t.Errorf("path space = focus %d value %q", m.focus, m.input.Value())
	}
	// Up on the path does not move focus; down moves to the list.
	m, _ = step(m, testutil.Key(tea.KeyUp))
	if m.focus != 0 {
		t.Errorf("up on path focus = %d, want 0", m.focus)
	}
	m, _ = step(m, testutil.Key(tea.KeyDown))
	if m.focus != 1 {
		t.Errorf("down from path focus = %d, want 1", m.focus)
	}

	// Tab and Shift+Tab wrap through path, list, OK and Cancel.
	focus := NewModel(baseConfig(dir))
	focus, _ = step(focus, testutil.Key(tea.KeyTab))
	if focus.focus != 1 {
		t.Errorf("tab focus = %d, want 1", focus.focus)
	}
	focus, _ = step(focus, testutil.Key(tea.KeyTab))
	focus, _ = step(focus, testutil.Key(tea.KeyTab))
	if focus.focus != 3 {
		t.Errorf("tab to Cancel focus = %d, want 3", focus.focus)
	}
	focus, _ = step(focus, testutil.Key(tea.KeyTab))
	if focus.focus != 0 {
		t.Errorf("tab wrap focus = %d, want 0", focus.focus)
	}
	focus, _ = step(focus, testutil.ShiftTabKey())
	if focus.focus != 3 {
		t.Errorf("shift-tab wrap focus = %d, want 3", focus.focus)
	}
	// Without the Extra button left/right do not move button focus.
	focus, _ = step(focus, testutil.Key(tea.KeyLeft))
	if focus.focus != 3 {
		t.Errorf("left without extra changed focus to %d", focus.focus)
	}
	// Up/down move between buttons; up from OK moves to the list.
	focus, _ = step(focus, testutil.Key(tea.KeyUp))
	if focus.focus != 2 {
		t.Errorf("up to OK focus = %d, want 2", focus.focus)
	}
	focus, _ = step(focus, testutil.Key(tea.KeyDown))
	if focus.focus != 3 {
		t.Errorf("down to Cancel focus = %d, want 3", focus.focus)
	}
	focus, _ = step(focus, testutil.Key(tea.KeyUp))
	focus, _ = step(focus, testutil.Key(tea.KeyUp))
	if focus.focus != 1 {
		t.Errorf("up from OK focus = %d, want 1", focus.focus)
	}
	// Down on the list navigates rows rather than leaving the list.
	focus, _ = step(focus, testutil.Key(tea.KeyDown))
	if focus.focus != 1 {
		t.Errorf("down on list changed focus to %d, want 1", focus.focus)
	}
	focus, _ = step(focus, testutil.Key(tea.KeyTab))
	focus, _ = step(focus, testutil.Key(tea.KeyTab))
	if focus.focus != 3 {
		t.Errorf("tab to Cancel focus = %d, want 3", focus.focus)
	}
	focus, _ = step(focus, testutil.Key(tea.KeyDown))
	if focus.focus != 3 {
		t.Errorf("down on last button moved focus to %d", focus.focus)
	}

	// List navigation with j/k, arrows and page keys.
	lm := sized(t, baseConfig(dir))
	lm.focus = 1
	lm, _ = step(lm, testutil.Key(tea.KeyDown))
	if lm.selected != 1 {
		t.Errorf("list down selected = %d, want 1", lm.selected)
	}
	lm, _ = step(lm, testutil.Key(tea.KeyUp))
	if lm.selected != 0 {
		t.Errorf("list up selected = %d, want 0", lm.selected)
	}
	lm, _ = step(lm, testutil.Key(tea.KeyUp))
	if lm.selected != 0 {
		t.Errorf("list up at top = %d, want 0", lm.selected)
	}
	lm, _ = step(lm, testutil.KeyText("j"))
	if lm.selected != 1 {
		t.Errorf("list j selected = %d, want 1", lm.selected)
	}
	lm, _ = step(lm, testutil.KeyText("k"))
	if lm.selected != 0 {
		t.Errorf("list k selected = %d, want 0", lm.selected)
	}
	lm, _ = step(lm, testutil.KeyText("k"))
	if lm.selected != 0 {
		t.Errorf("list k at top = %d, want 0", lm.selected)
	}
	for i := 0; i < len(lm.entries)+2; i++ {
		lm, _ = step(lm, testutil.Key(tea.KeyDown))
	}
	if lm.selected != len(lm.entries)-1 {
		t.Errorf("list down clamp = %d, want %d", lm.selected, len(lm.entries)-1)
	}
	lm, _ = step(lm, testutil.Key(tea.KeyPgUp))
	if lm.selected != max(0, len(lm.entries)-1-lm.listRows()) {
		t.Errorf("pgup selected = %d", lm.selected)
	}
	lm, _ = step(lm, testutil.Key(tea.KeyPgDown))
	if lm.selected != len(lm.entries)-1 {
		t.Errorf("pgdown selected = %d, want %d", lm.selected, len(lm.entries)-1)
	}
	// j on the last button is a no-op; j/k navigate buttons from OK.
	lm.focus = 2
	lm, _ = step(lm, testutil.KeyText("k"))
	if lm.focus != 1 {
		t.Errorf("k from OK focus = %d, want 1", lm.focus)
	}
	lm.focus = 2
	lm, _ = step(lm, testutil.KeyText("j"))
	if lm.focus != 3 {
		t.Errorf("j from OK focus = %d, want 3", lm.focus)
	}
	lm, _ = step(lm, testutil.KeyText("j"))
	if lm.focus != 3 {
		t.Errorf("j from last focus = %d, want 3", lm.focus)
	}
	// Left on the list with Extra enabled still does not change focus.
	extra := sized(t, func() Config {
		c := baseConfig(dir)
		c.ExtraButton = true
		return c
	}())
	extra.focus = 1
	extra, _ = step(extra, testutil.Key(tea.KeyLeft))
	if extra.focus != 1 {
		t.Errorf("left on list with extra focus = %d", extra.focus)
	}
	// PgUp/PgDown outside the list fall through without changing focus.
	extra.focus = 0
	extra, _ = step(extra, testutil.Key(tea.KeyPgUp))
	extra, _ = step(extra, testutil.Key(tea.KeyPgDown))
	if extra.focus != 0 {
		t.Errorf("pg keys on path changed focus to %d", extra.focus)
	}

	// Space accepts the selected directory into the path and refreshes the list.
	sm := sized(t, baseConfig(dir))
	sm.focus = 1
	// Entries are dirs adir, sub followed by files. First selection is adir.
	if sm.entries[0].Name != "adir" || !sm.entries[0].Dir {
		t.Fatalf("first entry = %+v", sm.entries[0])
	}
	sm, _ = step(sm, testutil.KeyText(" "))
	wantDir := filepath.Join(dir, "adir") + "/"
	if sm.input.Value() != wantDir || sm.focus != 1 || sm.chosen || sm.listDir != filepath.Clean(filepath.Join(dir, "adir")) {
		t.Errorf("space select dir = value %q focus %d chosen %v listDir %q", sm.input.Value(), sm.focus, sm.chosen, sm.listDir)
	}
	// Accepting an empty directory leaves input unchanged.
	sm, _ = step(sm, testutil.KeyText(" "))
	if sm.input.Value() != wantDir || sm.focus != 1 || sm.chosen {
		t.Errorf("space in empty dir = value %q focus %d chosen %v", sm.input.Value(), sm.focus, sm.chosen)
	}
	// Enter in the list immediately accepts and quits even on an empty list
	// (returning the current path).
	em, cmd := step(sm, testutil.Key(tea.KeyEnter))
	if !em.chosen || em.cancel || em.ExitCode() != 0 || em.Value() != wantDir || cmd == nil {
		t.Errorf("enter on empty list = chosen %v cancel %v code %d value %q cmd %v", em.chosen, em.cancel, em.ExitCode(), em.Value(), cmd)
	}

	// Typing while the list is focused returns to the path and inserts text.
	tm := sized(t, baseConfig(dir))
	tm.focus = 1
	tm, _ = step(tm, testutil.KeyText("x"))
	if tm.focus != 0 || !strings.HasSuffix(tm.input.Value(), "x") {
		t.Errorf("typing in list = focus %d value %q", tm.focus, tm.input.Value())
	}
	// Non-printable keys on the list stay there.
	tm = sized(t, baseConfig(dir))
	tm.focus = 1
	tm, _ = step(tm, testutil.Key(tea.KeyLeft))
	if tm.focus != 1 {
		t.Errorf("left on list changed focus to %d", tm.focus)
	}
	// Space on a button is handled by the focused control, not the list.
	tm.focus = 2
	tm, _ = step(tm, testutil.KeyText(" "))
	if tm.focus != 2 || tm.chosen {
		t.Errorf("space on OK = focus %d chosen %v", tm.focus, tm.chosen)
	}

	// Enter on a selected file accepts it as the full path.
	fm := sized(t, baseConfig(dir))
	fm.focus = 1
	fm.selected = 2 // alpha.txt
	fm, cmd = step(fm, testutil.Key(tea.KeyEnter))
	wantFile := filepath.Join(dir, "alpha.txt")
	if !fm.chosen || fm.ExitCode() != 0 || fm.Value() != wantFile || cmd == nil {
		t.Errorf("enter on file = chosen %v code %d value %q cmd %v", fm.chosen, fm.ExitCode(), fm.Value(), cmd)
	}
}

func TestEmptyDirectoryKeys(t *testing.T) {
	empty := t.TempDir()
	m := sized(t, baseConfig(empty))
	m.focus = 1
	for _, msg := range []tea.Msg{
		testutil.Key(tea.KeyUp),
		testutil.Key(tea.KeyDown),
		testutil.Key(tea.KeyPgUp),
		testutil.Key(tea.KeyPgDown),
	} {
		m, _ = step(m, msg)
		if m.focus != 1 || m.selected != 0 {
			t.Errorf("empty list key %v = focus %d selected %d", msg, m.focus, m.selected)
		}
	}
	m, _ = step(m, testutil.KeyText(" "))
	if m.focus != 1 || m.chosen {
		t.Errorf("empty list space = focus %d chosen %v", m.focus, m.chosen)
	}
	for _, text := range []string{"k", "j"} {
		em := sized(t, baseConfig(empty))
		em.focus = 1
		em, _ = step(em, testutil.KeyText(text))
		if em.focus != 0 || !strings.HasSuffix(em.input.Value(), text) {
			t.Errorf("empty list %q = focus %d value %q", text, em.focus, em.input.Value())
		}
	}
	// Wheel over an empty list resets the timer but not selection/focus.
	em := sized(t, func() Config {
		c := baseConfig(empty)
		c.Timeout = 1
		return c
	}())
	em.focus = 1
	seq := em.timeoutSeq
	em, cmd := step(em, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if em.selected != 0 || em.focus != 1 || em.timeoutSeq != seq+1 || cmd == nil {
		t.Errorf("empty wheel = selected %d focus %d seq %d cmd %v", em.selected, em.focus, em.timeoutSeq, cmd)
	}
}

func TestExtraButtonNavigationAndExits(t *testing.T) {
	dir := makeTree(t)
	cfg := baseConfig(dir)
	cfg.ExtraButton = true
	cfg.ExtraLabel = "More"
	m := sized(t, cfg)
	if got := m.focusCount(); got != 5 {
		t.Fatalf("focusCount = %d, want 5", got)
	}
	m.focus = 2
	m, _ = step(m, testutil.Key(tea.KeyRight))
	if m.focus != 3 {
		t.Errorf("right from OK focus = %d, want 3", m.focus)
	}
	m, _ = step(m, testutil.Key(tea.KeyRight))
	if m.focus != 4 {
		t.Errorf("right from Extra focus = %d, want 4", m.focus)
	}
	m, _ = step(m, testutil.Key(tea.KeyRight))
	if m.focus != 0 {
		t.Errorf("right wrap from Cancel focus = %d, want 0", m.focus)
	}
	m.focus = 2
	m, _ = step(m, testutil.Key(tea.KeyLeft))
	if m.focus != 1 {
		t.Errorf("left from OK focus = %d, want 1", m.focus)
	}
	m.focus = 3
	m, _ = step(m, testutil.Key(tea.KeyLeft))
	if m.focus != 2 {
		t.Errorf("left from Extra focus = %d, want 2", m.focus)
	}
	// Left/right on the path still edit the input cursor.
	m.setFocus(0)
	m, _ = step(m, testutil.Key(tea.KeyLeft))
	m, _ = step(m, testutil.KeyText("Z"))
	if m.focus != 0 || !strings.Contains(m.input.Value(), "Z") {
		t.Errorf("left on path with extra = focus %d value %q", m.focus, m.input.Value())
	}
	// Up/down navigation through Extra.
	m.focus = 2
	m, _ = step(m, testutil.Key(tea.KeyDown))
	if m.focus != 3 {
		t.Errorf("down from OK focus = %d, want Extra 3", m.focus)
	}
	m, _ = step(m, testutil.Key(tea.KeyDown))
	if m.focus != 4 {
		t.Errorf("down from Extra focus = %d, want Cancel 4", m.focus)
	}
	m, _ = step(m, testutil.Key(tea.KeyUp))
	if m.focus != 3 {
		t.Errorf("up from Cancel focus = %d, want Extra 3", m.focus)
	}
	m, _ = step(m, testutil.Key(tea.KeyUp))
	if m.focus != 2 {
		t.Errorf("up from Extra focus = %d, want OK 2", m.focus)
	}
	m, _ = step(m, testutil.Key(tea.KeyDown))
	m, _ = step(m, testutil.Key(tea.KeyDown))
	m, _ = step(m, testutil.Key(tea.KeyDown))
	if m.focus != 4 {
		t.Errorf("down on last button focus = %d, want 4", m.focus)
	}

	// Enter on Extra chooses with exit code 3 and keeps the path value.
	em := sized(t, cfg)
	em.focus = 3
	em, cmd := step(em, testutil.Key(tea.KeyEnter))
	if !em.chosen || !em.extra || em.cancel || em.ExitCode() != 3 || em.Value() != dir+"/" || cmd == nil {
		t.Errorf("enter extra = chosen %v extra %v cancel %v code %d value %q cmd %v", em.chosen, em.extra, em.cancel, em.ExitCode(), em.Value(), cmd)
	}
	// Enter on Cancel cancels with code 1 and no value.
	cm := sized(t, cfg)
	cm.focus = 4
	cm, cmd = step(cm, testutil.Key(tea.KeyEnter))
	if !cm.cancel || !cm.Cancelled() || cm.cancelCode != 1 || cm.ExitCode() != 1 || cm.Value() != "" || cmd == nil {
		t.Errorf("enter cancel = cancel %v code %d value %q cmd %v", cm.cancel, cm.ExitCode(), cm.Value(), cmd)
	}
	// Enter on OK chooses with code 0 and keeps the path.
	ok := sized(t, cfg)
	ok.focus = 2
	ok, cmd = step(ok, testutil.Key(tea.KeyEnter))
	if !ok.chosen || ok.extra || ok.cancel || ok.ExitCode() != 0 || ok.Value() != dir+"/" || cmd == nil {
		t.Errorf("enter ok = chosen %v extra %v code %d value %q cmd %v", ok.chosen, ok.extra, ok.ExitCode(), ok.Value(), cmd)
	}
}

func TestExitCodesTimeoutCancelAndPaste(t *testing.T) {
	dir := makeTree(t)
	base := sized(t, func() Config {
		c := baseConfig(dir)
		c.Timeout = 1
		return c
	}())
	// Stale timeout is ignored before any input.
	if updated, cmd := step(base, tui.TimeoutMsg{Seq: 99}); cmd != nil || updated.Cancelled() {
		t.Errorf("stale timeout changed model: cancelled=%v cmd=%v", updated.Cancelled(), cmd)
	}
	// A key increments the sequence, resets the timer and makes old ticks stale.
	updated, cmd := step(base, testutil.KeyText("x"))
	seq := updated.timeoutSeq
	if seq != 1 || cmd == nil {
		t.Errorf("after key seq=%d cmd=%v", seq, cmd)
	}
	if stale, cmd := step(updated, tui.TimeoutMsg{Seq: seq - 1}); cmd != nil || stale.Cancelled() {
		t.Errorf("stale timeout after key changed model")
	}
	updated, cmd = step(updated, tui.TimeoutMsg{Seq: seq})
	if !updated.Cancelled() || updated.cancelCode != 255 || updated.ExitCode() != 255 || updated.Value() != "" || cmd == nil {
		t.Errorf("timeout = cancel %v code %d exit %d value %q cmd %v", updated.Cancelled(), updated.cancelCode, updated.ExitCode(), updated.Value(), cmd)
	}
	// Esc and Ctrl+C cancel with 255 and clear the value.
	for _, key := range []tea.KeyMsg{testutil.Key(tea.KeyEsc), testutil.CtrlKey('c')} {
		m, cmd := step(base, key)
		if !m.cancel || m.cancelCode != 255 || m.ExitCode() != 255 || m.Value() != "" || cmd == nil {
			t.Errorf("cancel key %v = cancel %v code %d exit %d value %q cmd %v", key, m.cancel, m.cancelCode, m.ExitCode(), m.Value(), cmd)
		}
	}
	// Key release events do not change state or reset the timeout.
	before := base
	released, cmd := step(base, tea.KeyReleaseMsg{Code: tea.KeyEnter})
	if cmd != nil || released.focus != before.focus || released.chosen || released.timeoutSeq != before.timeoutSeq {
		t.Errorf("key release changed state: focus %d chosen %v seq %d cmd %v", released.focus, released.chosen, released.timeoutSeq, cmd)
	}
	// Repeated key presses behave like normal presses.
	repeat := tea.KeyPressMsg{Code: 'x', Text: "x", IsRepeat: true}
	repeated, _ := step(base, repeat)
	if repeated.timeoutSeq != 1 || !strings.HasSuffix(repeated.input.Value(), "x") {
		t.Errorf("repeat key seq=%d value=%q", repeated.timeoutSeq, repeated.input.Value())
	}
	// Bracketed paste edits the path and refreshes the list when focused.
	pm := sized(t, baseConfig(dir))
	if err := os.WriteFile(filepath.Join(dir, "sub", "inside.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	pm.input.SetValue(dir + "/sub")
	pm.input.SetCursor(len([]rune(dir + "/sub")))
	pm, _ = step(pm, tea.PasteMsg{Content: "/"})
	if pm.input.Value() != dir+"/sub/" || len(pm.entries) != 1 || pm.entries[0].Name != "inside.txt" {
		t.Errorf("paste path = %q entries=%v", pm.input.Value(), pm.entries)
	}
	pm.focus = 1
	seq = pm.timeoutSeq
	pm, cmd = step(pm, tea.PasteMsg{Content: "ignored"})
	if pm.input.Value() != dir+"/sub/" || pm.focus != 1 || pm.timeoutSeq != seq || cmd != nil {
		t.Errorf("paste outside path changed state: focus %d value %q seq %d cmd %v", pm.focus, pm.input.Value(), pm.timeoutSeq, cmd)
	}
	// Dselect mode lists only directories.
	dsCfg := baseConfig(dir)
	dsCfg.Dselect = true
	ds := sized(t, dsCfg)
	for _, e := range ds.entries {
		if !e.Dir {
			t.Errorf("dselect model contains file entry %+v", e)
		}
	}
	if got := plain(ds.View().Content); strings.Contains(got, "alpha.txt") || strings.Contains(got, "file.txt") {
		t.Errorf("dselect view rendered regular files:\n%s", got)
	}
}

func TestMouseButtonsPathListWheelAndNoMouse(t *testing.T) {
	dir := makeTree(t)
	base := sized(t, func() Config {
		c := baseConfig(dir)
		c.Timeout = 1
		return c
	}())
	// View metadata.
	v := base.View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeCellMotion || !v.KeyboardEnhancements.ReportEventTypes {
		t.Errorf("view metadata = alt %v mouse %v keyboard %+v", v.AltScreen, v.MouseMode, v.KeyboardEnhancements)
	}
	// Geometry documented by the legacy tests: 24x80 terminal, 10x50 box.
	if rect, ok := base.pathRect(); !ok || rect != (tui.Rect{X: 16, Y: 9, Width: 48, Height: 1}) {
		t.Errorf("pathRect = %+v ok=%v", rect, ok)
	}
	if rect, ok := base.listRect(); !ok || rect != (tui.Rect{X: 16, Y: 11, Width: 48, Height: 4}) {
		t.Errorf("listRect = %+v ok=%v", rect, ok)
	}
	// Unsized models have no hit boxes and reject mouse input.
	unsized := NewModel(baseConfig(dir))
	if _, ok := unsized.pathRect(); ok {
		t.Error("unsized pathRect available")
	}
	if _, ok := unsized.listRect(); ok {
		t.Error("unsized listRect available")
	}
	if got := unsized.hitButton(17, 16); got != -1 {
		t.Errorf("unsized hitButton = %d, want -1", got)
	}
	if updated, cmd := step(unsized, tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 16}); cmd != nil || updated.focus != unsized.focus || updated.timeoutSeq != 0 {
		t.Errorf("unsized click changed state: cmd %v focus %d seq %d", cmd, updated.focus, updated.timeoutSeq)
	}

	// Single OK click focuses it and resets the timer; a second click activates.
	seq := base.timeoutSeq
	clicked, cmd := step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 16})
	if clicked.focus != 2 || clicked.chosen || clicked.timeoutSeq != seq+1 || cmd == nil {
		t.Errorf("single OK click = focus %d chosen %v seq %d cmd %v", clicked.focus, clicked.chosen, clicked.timeoutSeq, cmd)
	}
	doubled, cmd := step(clicked, tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 16})
	if !doubled.chosen || doubled.ExitCode() != 0 || doubled.Value() != dir+"/" || cmd == nil {
		t.Errorf("double OK click = chosen %v exit %d value %q cmd %v", doubled.chosen, doubled.ExitCode(), doubled.Value(), cmd)
	}
	// MouseNone is accepted as a left click.
	noneModel, _ := step(base, tea.MouseClickMsg{Button: tea.MouseNone, X: 17, Y: 16})
	if noneModel.focus != 2 {
		t.Errorf("MouseNone click focus = %d, want 2", noneModel.focus)
	}

	// Path click returns focus from a button.
	pm := base
	pm.focus = 3
	pm, _ = step(pm, tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 9})
	if pm.focus != 0 {
		t.Errorf("path click focus = %d, want 0", pm.focus)
	}
	// List row clicks select rows; blank rows and outside clicks do nothing.
	lm := base
	lm, _ = step(lm, tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 11})
	if lm.focus != 1 || lm.selected != 0 {
		t.Errorf("list row0 click = focus %d selected %d", lm.focus, lm.selected)
	}
	lm, _ = step(lm, tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 12})
	if lm.focus != 1 || lm.selected != 1 {
		t.Errorf("list row1 click = focus %d selected %d", lm.focus, lm.selected)
	}
	lm, _ = step(lm, tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 14}) // blank row (4 entries cover rows 11-14? row14 is index3)
	// Row 14 maps to entry index 3 (file.txt), while row 15 is blank below the list.
	lm, _ = step(lm, tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 15})
	if lm.focus != 1 || lm.selected != 3 {
		t.Errorf("blank list click changed selection: focus %d selected %d", lm.focus, lm.selected)
	}
	lm, _ = step(lm, tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1})
	if lm.focus != 1 || lm.selected != 3 {
		t.Errorf("outside click changed state: focus %d selected %d", lm.focus, lm.selected)
	}
	// Blank rows past the entry count are ignored.
	sm := sized(t, baseConfig(t.TempDir()))
	sm.focus = 2
	sm, _ = step(sm, tea.MouseClickMsg{Button: tea.MouseLeft, X: 20, Y: 11})
	if sm.focus != 2 || sm.selected != 0 {
		t.Errorf("empty list click = focus %d selected %d", sm.focus, sm.selected)
	}

	// Extra and Cancel button coordinates and double-click activation.
	extraCfg := baseConfig(dir)
	extraCfg.Timeout = 1
	extraCfg.ExtraButton = true
	extraCfg.ExtraLabel = "More"
	eb := sized(t, extraCfg)
	eb, _ = step(eb, tea.MouseClickMsg{Button: tea.MouseLeft, X: 36, Y: 16})
	if eb.focus != 3 {
		t.Errorf("Extra click focus = %d, want 3", eb.focus)
	}
	eb, cmd = step(eb, tea.MouseClickMsg{Button: tea.MouseLeft, X: 36, Y: 16})
	if !eb.chosen || !eb.extra || eb.ExitCode() != 3 || eb.Value() != dir+"/" || cmd == nil {
		t.Errorf("double Extra click = chosen %v extra %v exit %d value %q cmd %v", eb.chosen, eb.extra, eb.ExitCode(), eb.Value(), cmd)
	}
	cb := sized(t, extraCfg)
	cb, _ = step(cb, tea.MouseClickMsg{Button: tea.MouseLeft, X: 57, Y: 16})
	if cb.focus != 4 {
		t.Errorf("Cancel click focus = %d, want 4", cb.focus)
	}
	cb, cmd = step(cb, tea.MouseClickMsg{Button: tea.MouseLeft, X: 57, Y: 16})
	if !cb.cancel || cb.cancelCode != 1 || cb.chosen || cb.ExitCode() != 1 || cb.Value() != "" || cmd == nil {
		t.Errorf("double Cancel click = cancel %v code %d exit %d value %q cmd %v", cb.cancel, cb.cancelCode, cb.ExitCode(), cb.Value(), cmd)
	}

	// Right clicks and no-mouse mode are ignored.
	right, cmd := step(base, tea.MouseClickMsg{Button: tea.MouseRight, X: 17, Y: 16})
	if cmd != nil || right.focus != base.focus || right.timeoutSeq != base.timeoutSeq {
		t.Errorf("right click changed state: cmd %v focus %d seq %d", cmd, right.focus, right.timeoutSeq)
	}
	noMouseCfg := baseConfig(dir)
	noMouseCfg.NoMouse = true
	noMouseCfg.Timeout = 1
	nm := sized(t, noMouseCfg)
	if got := nm.View().MouseMode; got != tea.MouseModeNone {
		t.Errorf("NoMouse view mode = %v", got)
	}
	nmClick, cmd := step(nm, tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 16})
	if cmd != nil || nmClick.focus != nm.focus || nmClick.timeoutSeq != nm.timeoutSeq {
		t.Errorf("no-mouse click changed state")
	}
	nmWheel, cmd := step(nm, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if cmd != nil || nmWheel.selected != nm.selected || nmWheel.timeoutSeq != nm.timeoutSeq {
		t.Errorf("no-mouse wheel changed state")
	}

	// Mouse wheel scrolls selection and clamps at both ends; horizontal wheel
	// directions and unknown buttons do not move selection but reset the timer.
	wm := base
	seq = wm.timeoutSeq
	wm, cmd = step(wm, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if wm.selected != 1 || wm.timeoutSeq != seq+1 || cmd == nil {
		t.Errorf("wheel down = selected %d seq %d cmd %v", wm.selected, wm.timeoutSeq, cmd)
	}
	wm, _ = step(wm, tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if wm.selected != 0 {
		t.Errorf("wheel up = selected %d", wm.selected)
	}
	wm, _ = step(wm, tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if wm.selected != 0 {
		t.Errorf("wheel up clamp = selected %d", wm.selected)
	}
	for i := 0; i < len(wm.entries)+2; i++ {
		wm, _ = step(wm, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	}
	if wm.selected != len(wm.entries)-1 {
		t.Errorf("wheel down clamp = %d, want %d", wm.selected, len(wm.entries)-1)
	}
	seq = wm.timeoutSeq
	wm, _ = step(wm, tea.MouseWheelMsg{Button: tea.MouseWheelLeft})
	wm, _ = step(wm, tea.MouseWheelMsg{Button: tea.MouseWheelRight})
	wm, _ = step(wm, tea.MouseWheelMsg{Button: tea.MouseButton(0)})
	if wm.selected != len(wm.entries)-1 || wm.timeoutSeq != seq+3 {
		t.Errorf("nonzero-delta-less wheel = selected %d seq %d", wm.selected, wm.timeoutSeq)
	}

	// Clicking the scrollbar margin does not change focus or selection.
	scCfg := baseConfig(dir)
	scCfg.Width = 40
	scCfg.Scrollbar = true
	sc := sized(t, scCfg)
	sc.focus = 2
	sc, _ = step(sc, tea.MouseClickMsg{Button: tea.MouseLeft, X: 60, Y: 11})
	if sc.focus != 2 {
		t.Errorf("scrollbar click changed focus to %d", sc.focus)
	}
}

func TestResizeStartupTooSmallAndRecovery(t *testing.T) {
	dir := makeTree(t)
	cfg := baseConfig(dir)
	cfg.Timeout = 1

	startup := NewModel(cfg)
	updated, cmd := step(startup, tea.WindowSizeMsg{Width: 19, Height: 8})
	small := updated
	if cmd == nil || !small.StartupTooSmall() {
		t.Errorf("startup too small cmd=%v tooSmall=%v", cmd, small.StartupTooSmall())
	}
	if !strings.Contains(strings.ToLower(plain(small.View().Content)), "window") {
		t.Errorf("startup too-small view missing notice: %q", plain(small.View().Content))
	}

	// Runtime shrink renders the notice, accepts keys but ignores mouse input.
	m := sized(t, cfg)
	shrunk, cmd := step(m, tea.WindowSizeMsg{Width: 19, Height: 8})
	if cmd != nil || shrunk.StartupTooSmall() {
		t.Errorf("runtime shrink cmd=%v startupTooSmall=%v", cmd, shrunk.StartupTooSmall())
	}
	if !strings.Contains(strings.ToLower(plain(shrunk.View().Content)), "window") {
		t.Errorf("shrunk view missing notice:\n%s", plain(shrunk.View().Content))
	}
	beforeSeq := shrunk.timeoutSeq
	clicked, cmd := step(shrunk, tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 16})
	if cmd != nil || clicked.focus != shrunk.focus || clicked.timeoutSeq != beforeSeq {
		t.Errorf("shrunk click changed state: cmd %v focus %d seq %d", cmd, clicked.focus, clicked.timeoutSeq)
	}
	wheeled, cmd := step(shrunk, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if cmd != nil || wheeled.selected != shrunk.selected || wheeled.timeoutSeq != beforeSeq {
		t.Errorf("shrunk wheel changed state: cmd %v selected %d seq %d", cmd, wheeled.selected, wheeled.timeoutSeq)
	}
	keyed, cmd := step(shrunk, testutil.Key(tea.KeyTab))
	if keyed.focus != 1 || keyed.timeoutSeq != beforeSeq+1 || cmd == nil {
		t.Errorf("shrunk key focus=%d seq=%d cmd=%v", keyed.focus, keyed.timeoutSeq, cmd)
	}
	// Growing back restores the dialog.
	restored, cmd := step(shrunk, tea.WindowSizeMsg{Width: 80, Height: 24})
	if cmd != nil || restored.StartupTooSmall() {
		t.Errorf("restore resize cmd=%v startupTooSmall=%v", cmd, restored.StartupTooSmall())
	}
	if got := plain(restored.View().Content); !strings.Contains(got, "Select") || !strings.Contains(got, "adir/") || !strings.Contains(got, "file.txt") {
		t.Errorf("restored view missing entries:\n%s", got)
	}

	// Oversized requested boxes are fitted to the terminal; narrow boxes still render.
	big := baseConfig(dir)
	big.Height = 40
	big.Width = 100
	bigView := plain(sized(t, big).View().Content)
	if !strings.Contains(bigView, "Select") || !strings.Contains(bigView, "<OK>") || !strings.Contains(bigView, "file.txt") {
		t.Errorf("auto-fitted big view missing content:\n%s", bigView)
	}
	tiny := baseConfig(dir)
	tiny.Height = 4
	tiny.Width = 10
	if got := sized(t, tiny).View().Content; got == "" {
		t.Error("tiny Box View produced no output")
	}
	narrow := baseConfig(dir)
	narrow.Height = 10
	narrow.Width = 2
	if got := sized(t, narrow).View().Content; got == "" {
		t.Error("narrow View produced no output")
	}
	// Unsized view has no content.
	if got := NewModel(cfg).View().Content; got != "" {
		t.Errorf("unsized view content = %q, want empty", got)
	}
}

func TestViewContentCJKLongNamesScrollbarAndNoColor(t *testing.T) {
	dir := t.TempDir()
	longName := strings.Repeat("L", 80) + ".txt"
	cjkName := "日本語日本語日本語日本語.txt"
	for _, name := range []string{longName, cjkName, "short.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := baseConfig(dir)
	cfg.Width = 20
	cfg.Title = "Files"
	m := sized(t, cfg)
	v := m.View()
	raw := v.Content
	text := plain(raw)
	if !strings.Contains(text, "Files") || !strings.Contains(text, "short.txt") || !strings.Contains(text, "<OK>") || !strings.Contains(text, "<Cancel>") {
		t.Errorf("view missing title/entry/buttons:\n%s", text)
	}
	rect, ok := m.listRect()
	if !ok {
		t.Fatal("listRect unavailable")
	}
	clippedLong := tui.Clip(longName, rect.Width)
	clippedCJK := tui.Clip(cjkName, rect.Width)
	if !strings.Contains(text, clippedLong) || strings.Contains(text, longName) {
		t.Errorf("long name not clipped to %d cells (%q):\n%s", rect.Width, clippedLong, text)
	}
	if !strings.Contains(text, clippedCJK) || strings.Contains(text, cjkName) {
		t.Errorf("CJK name not clipped to %d cells (%q):\n%s", rect.Width, clippedCJK, text)
	}
	if tui.Width(clippedCJK) > rect.Width {
		t.Errorf("clipped CJK width = %d, limit %d", tui.Width(clippedCJK), rect.Width)
	}
	// Path entry clipping uses the inner width minus two cells.
	pathRect, _ := m.pathRect()
	clippedPath := tui.Clip(dir+"/", max(pathRect.Width-2, 1))
	if !strings.Contains(text, clippedPath) {
		t.Errorf("path not clipped to %d cells (%q)", pathRect.Width-2, clippedPath)
	}
	// Focus styles and custom palette colors reach the canvas.
	if !strings.Contains(raw, cfg.Cursorcolor) || !strings.Contains(raw, cfg.Bgcolor) || !strings.Contains(raw, cfg.Boxcolor) {
		t.Errorf("raw view missing configured palette styles")
	}
	// Unfocused path uses background color.
	unfocused := m
	unfocused.focus = 2
	if got := unfocused.drawPathRaw(); !strings.Contains(got, cfg.Bgcolor) {
		t.Errorf("unfocused path missing background style")
	}

	// Scrollbar on a long listing.
	longDir := t.TempDir()
	for i := 0; i < 10; i++ {
		if err := os.WriteFile(filepath.Join(longDir, fmt.Sprintf("F%02d.txt", i)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	scCfg := baseConfig(longDir)
	scCfg.Width = 40
	scCfg.Scrollbarthumbcolor = "\033[1;48;2;22;23;24m\033[1;38;2;25;26;27m"
	scCfg.Scrollbartrackcolor = "\033[1;48;2;28;29;30m\033[1;38;2;31;32;33m"
	scCfg.Scrollbar = true
	sc := sized(t, scCfg)
	scRows := strings.Split(plain(sc.View().Content), "\n")
	scRect, ok := sc.listRect()
	if !ok {
		t.Fatal("scrollbar listRect unavailable")
	}
	scFrame, ok := sc.frame()
	if !ok {
		t.Fatal("scrollbar frame unavailable")
	}
	barX := scFrame.Layout.Box.X + scFrame.Layout.Inner.Width
	if got := []rune(scRows[scRect.Y])[barX]; got != '█' {
		t.Errorf("top scrollbar row = %q, want thumb █", got)
	}
	if got := []rune(scRows[scRect.Y+1])[barX]; got != '░' {
		t.Errorf("second scrollbar row = %q, want track ░", got)
	}
	rawSc := sc.View().Content
	if !strings.Contains(rawSc, scCfg.Scrollbarthumbcolor) || !strings.Contains(rawSc, scCfg.Scrollbartrackcolor) {
		t.Errorf("scrollbar custom colors missing from view")
	}
	// Move to the end of the list and check thumb placement.
	sc.selected = len(sc.entries) - 1
	sc.offset = 0
	sc.clampOffset()
	if sc.offset != 5 {
		t.Fatalf("end offset = %d, want 5", sc.offset)
	}
	scRows = strings.Split(plain(sc.View().Content), "\n")
	if got := []rune(scRows[scRect.Y+2])[barX]; got != '█' {
		t.Errorf("bottom scrollbar thumb row = %q, want █", got)
	}
	if got := []rune(scRows[scRect.Y])[barX]; got != '░' {
		t.Errorf("top track row at bottom offset = %q, want ░", got)
	}
	// No scrollbar without the flag or when content fits.
	noBar := scCfg
	noBar.Scrollbar = false
	if got := plain(sized(t, noBar).View().Content); strings.Contains(got, "█") || strings.Contains(got, "░") {
		t.Errorf("scrollbar drawn without flag:\n%s", got)
	}
	fitDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(fitDir, "one.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	fitCfg := baseConfig(fitDir)
	fitCfg.Width = 40
	fitCfg.Scrollbar = true
	if got := plain(sized(t, fitCfg).View().Content); strings.Contains(got, "█") || strings.Contains(got, "░") {
		t.Errorf("scrollbar drawn for fitting content:\n%s", got)
	}

	// NO_COLOR theme output contains no true-colour SGR sequences.
	t.Setenv("NO_COLOR", "1")
	plainCfg := Config{Path: dir + "/", Width: 50, Height: 10, Title: "Plain"}
	noColor := sized(t, plainCfg)
	if got := noColor.View().Content; strings.Contains(got, "38;2;") || strings.Contains(got, "48;2;") {
		t.Errorf("NO_COLOR view contains true-colour SGR:\n%q", got)
	}
}

// drawPathRaw renders just the path row for style assertions.
func (m Model) drawPathRaw() string {
	frame, ok := m.frame()
	if !ok {
		return ""
	}
	c := tui.NewCanvas(frame.Layout.Screen.Width, frame.Layout.Screen.Height)
	m.drawPath(c, frame)
	return c.String()
}

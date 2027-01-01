// SPDX-License-Identifier: MIT

package listdlg

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	i18n "yoshinon/i18n"
	"yoshinon/internal/testutil"
	"yoshinon/internal/tui"
	"yoshinon/theme"
)

func baseConfig(kind Kind) Config {
	return Config{
		Kind:        kind,
		Tags:        []string{"a", "b", "c", "d", "e"},
		Items:       []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo"},
		Status:      []int{1, 0, 1, 0, 0},
		Width:       50,
		Height:      10,
		Listheight:  3,
		Message:     "Pick",
		Title:       "List",
		Bgcolor:     "\033[1;48;2;1;2;3m",
		Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor: "\033[1;48;2;10;11;12m",
		Border:      "rounded",
	}
}

func sized(t *testing.T, cfg Config, cols, rows int) Model {
	t.Helper()
	m := NewModel(cfg)
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: cols, Height: rows})
	if cmd != nil {
		t.Fatalf("valid WindowSizeMsg returned cmd")
	}
	return updated.(Model)
}

func apply(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	updated, cmd := m.Update(msg)
	return updated.(Model), cmd
}

func press(t *testing.T, m Model, text string) (Model, tea.Cmd) {
	t.Helper()
	return apply(t, m, testutil.KeyText(text))
}

func stripStyles(s string) string {
	return regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(s, "")
}

func TestConfigCopyColumnAlignmentAndDefaultItem(t *testing.T) {
	cfg := Config{
		Kind:            Checklist,
		Tags:            []string{"a", "b", "c"},
		Items:           []string{"Name|Alpha", "Longer|Bravo", "Short|C"},
		Status:          []int{1, 0, 1},
		HelpTexts:       []string{"hint a", "hint b", "hint c"},
		ColumnSeparator: "|",
		ItemHelp:        true,
		DefaultItem:     "c",
		Width:           50,
		Height:          10,
		Listheight:      2,
		Message:         "Pick",
	}
	m := sized(t, cfg, 80, 24)
	if m.cursor != 2 || m.windowStart() != 1 {
		t.Errorf("initial cursor/window = %d/%d, want 2/1", m.cursor, m.windowStart())
	}
	if got := m.itemAt(0); got != "Name   Alpha" {
		t.Errorf("aligned item 0 = %q, want %q", got, "Name   Alpha")
	}
	if got := m.itemAt(1); got != "Longer Bravo" {
		t.Errorf("aligned item 1 = %q, want %q", got, "Longer Bravo")
	}
	if got := m.itemAt(2); got != "Short  C    " {
		t.Errorf("aligned item 2 = %q, want %q", got, "Short  C    ")
	}

	// Mutating caller slices after construction must not affect the model.
	cfg.Tags[0] = "mutated-tag"
	cfg.Items[0] = "mutated-item"
	cfg.Status[0] = 0
	cfg.HelpTexts[0] = "mutated-help"
	if m.tagAt(0) != "a" || m.itemAt(0) != "Name   Alpha" || m.statusAt(0) != 1 {
		t.Errorf("caller slice mutation leaked into model: %q %q %d", m.tagAt(0), m.itemAt(0), m.statusAt(0))
	}
	if m.helpResultIfShown() != "hint c" {
		t.Errorf("copied help text not used")
	}
	if got := strings.Join(m.Selected(), ","); got != "a,c" {
		t.Errorf("initial selection = %q, want a,c", got)
	}

	// An unknown default item keeps the first row selected.
	cfg.DefaultItem = "missing"
	missing := sized(t, cfg, 80, 24)
	if missing.cursor != 0 {
		t.Errorf("unknown default item cursor = %d, want 0", missing.cursor)
	}

	// DefaultItem may point at the final row of a long list.
	long := baseConfig(Menu)
	long.Tags = make([]string, 10000)
	long.Items = make([]string, 10000)
	long.Status = nil
	for i := range long.Tags {
		long.Tags[i] = fmt.Sprintf("t%05d", i)
		long.Items[i] = fmt.Sprintf("Item %05d", i)
	}
	long.DefaultItem = "t09999"
	longModel := sized(t, long, 80, 24)
	if longModel.cursor != 9999 || longModel.windowStart() != 9997 {
		t.Errorf("tail default item = cursor %d window %d, want 9999/9997", longModel.cursor, longModel.windowStart())
	}
}

// helpResultIfShown is a small helper so the copy test can read the private
// help result without depending on focus changes.
func (m Model) helpResultIfShown() string {
	return m.helpResult()
}

func TestTenThousandRowsViewportNavigationAndScrollbar(t *testing.T) {
	const count = 10000
	cfg := baseConfig(Menu)
	cfg.Tags = make([]string, count)
	cfg.Items = make([]string, count)
	cfg.Status = nil
	for i := range cfg.Tags {
		cfg.Tags[i] = fmt.Sprintf("t%05d", i)
		cfg.Items[i] = fmt.Sprintf("Item %05d", i)
	}
	cfg.Tags[9] = "alpha"
	cfg.Scrollbar = true
	m := sized(t, cfg, 80, 24)

	view := m.View()
	if !view.AltScreen || view.MouseMode != tea.MouseModeCellMotion || !view.KeyboardEnhancements.ReportEventTypes {
		t.Errorf("View metadata = alt:%v mouse:%v keyboard:%+v", view.AltScreen, view.MouseMode, view.KeyboardEnhancements)
	}
	plain := stripStyles(view.Content)
	if !strings.Contains(plain, "t00000 Item 00000") {
		t.Errorf("initial view missing first row:\n%s", plain)
	}
	if strings.Contains(plain, "t00005 Item 00005") {
		t.Errorf("initial view rendered off-screen row:\n%s", plain)
	}

	m, _ = apply(t, m, testutil.Key(tea.KeyPgDown))
	if m.cursor != 3 || m.windowStart() > m.cursor || m.cursor >= m.windowStart()+m.listHeight {
		t.Errorf("PageDown cursor/window/height = %d/%d/%d", m.cursor, m.windowStart(), m.listHeight)
	}
	m, _ = apply(t, m, testutil.Key(tea.KeyEnd))
	if m.cursor != count-1 || m.windowStart() != count-m.listHeight {
		t.Errorf("End cursor/window = %d/%d, want %d/%d", m.cursor, m.windowStart(), count-1, count-m.listHeight)
	}
	plain = stripStyles(m.View().Content)
	if !strings.Contains(plain, "t09999 Item 09999") || strings.Contains(plain, "t00000 Item 00000") {
		t.Errorf("End view did not show final rows:\n%s", plain)
	}
	rows := strings.Split(plain, "\n")
	rect, ok := m.listRect()
	if !ok {
		t.Fatal("listRect not available")
	}
	barX := m.frameLayout().Box.X + m.frameLayout().Inner.Width
	if got := []rune(rows[rect.Y+rect.Height-1])[barX]; got != '█' {
		t.Errorf("scrollbar at bottom = %q, want thumb █", got)
	}
	if got := []rune(rows[rect.Y])[barX]; got != '░' {
		t.Errorf("scrollbar top at bottom offset = %q, want track ░", got)
	}

	m, _ = apply(t, m, testutil.Key(tea.KeyHome))
	if m.cursor != 0 || m.windowStart() != 0 {
		t.Errorf("Home cursor/window = %d/%d, want 0/0", m.cursor, m.windowStart())
	}
	m, _ = press(t, m, "a")
	if m.cursor != 9 {
		t.Errorf("first-letter hotkey cursor = %d, want 9", m.cursor)
	}
	m, _ = press(t, m, "z")
	if m.cursor != 9 {
		t.Errorf("unknown hotkey moved cursor to %d", m.cursor)
	}
}

func (m Model) frameLayout() tui.Layout {
	f, _ := m.frame()
	return f.Layout
}

func TestLongAndCJKRowsAreClippedByCellWidth(t *testing.T) {
	long := "abcdefghijklmnopqrstuvwxyz0123456789"
	cjk := "日本語日本語日本語日本語"
	cfg := baseConfig(Menu)
	cfg.Tags = []string{"a", "b", "c"}
	cfg.Items = []string{long, cjk, "short"}
	cfg.Status = nil
	cfg.Width = 18
	cfg.Height = 10
	cfg.Listheight = 3
	m := sized(t, cfg, 80, 24)
	if m.listWidth != 16 {
		t.Fatalf("listWidth = %d, want 16 (width-2)", m.listWidth)
	}
	plain := stripStyles(m.View().Content)
	clippedLong := tui.Clip("a "+long, m.listWidth-1)
	clippedCJK := tui.Clip("b "+cjk, m.listWidth-1)
	if !strings.Contains(plain, clippedLong) {
		t.Errorf("clipped long row missing (%q):\n%s", clippedLong, plain)
	}
	if strings.Contains(plain, long) {
		t.Errorf("unclipped long row rendered:\n%s", plain)
	}
	if !strings.Contains(plain, clippedCJK) {
		t.Errorf("clipped CJK row missing (%q):\n%s", clippedCJK, plain)
	}
	if strings.Contains(plain, cjk) {
		t.Errorf("unclipped CJK row rendered:\n%s", plain)
	}
	if tui.Width(clippedCJK) > m.listWidth-1 {
		t.Errorf("CJK clip width = %d, limit %d", tui.Width(clippedCJK), m.listWidth-1)
	}

	// Checklist rows reserve three marker cells before the clipped body.
	check := baseConfig(Checklist)
	check.Tags = []string{"a", "b"}
	check.Items = []string{cjk, "ok"}
	check.Status = []int{1, 0}
	check.Width = 20
	check.Listheight = 2
	cm := sized(t, check, 80, 24)
	if cm.listWidth != 15 {
		t.Errorf("checklist listWidth = %d, want 15 (width-5)", cm.listWidth)
	}
	checkPlain := stripStyles(cm.View().Content)
	if !strings.Contains(checkPlain, "[x]"+tui.Clip("a "+cjk, cm.listWidth-1)) {
		t.Errorf("checklist clipped CJK row missing:\n%s", checkPlain)
	}
}

func TestRowModesMarkersItemHelpAndHelpResults(t *testing.T) {
	cfg := baseConfig(Menu)
	cfg.Tags = []string{"aTag", "bTag"}
	cfg.Items = []string{"AlphaItem", "BravoItem"}
	cfg.Status = nil
	m := sized(t, cfg, 80, 24)
	plain := stripStyles(m.View().Content)
	if !strings.Contains(plain, "aTag AlphaItem") || !strings.Contains(plain, "bTag BravoItem") {
		t.Errorf("normal row body missing:\n%s", plain)
	}

	noItems := cfg
	noItems.NoItems = true
	plain = stripStyles(sized(t, noItems, 80, 24).View().Content)
	if !strings.Contains(plain, "aTag") || strings.Contains(plain, "AlphaItem") {
		t.Errorf("--no-items view:\n%s", plain)
	}
	noTags := cfg
	noTags.NoTags = true
	plain = stripStyles(sized(t, noTags, 80, 24).View().Content)
	if !strings.Contains(plain, "AlphaItem") || strings.Contains(plain, "aTag") {
		t.Errorf("--no-tags view:\n%s", plain)
	}
	both := cfg
	both.NoItems = true
	both.NoTags = true
	plain = stripStyles(sized(t, both, 80, 24).View().Content)
	if !strings.Contains(plain, "AlphaItem") || strings.Contains(plain, "aTag") {
		t.Errorf("--no-items --no-tags view should show descriptions:\n%s", plain)
	}

	check := sized(t, func() Config {
		c := baseConfig(Checklist)
		c.Tags = []string{"a", "b", "c"}
		c.Items = []string{"Alpha", "Bravo", "Charlie"}
		c.Status = []int{1, 0, 1}
		c.Listheight = 3
		return c
	}(), 80, 24)
	checkPlain := stripStyles(check.View().Content)
	for _, want := range []string{"[x]a Alpha", "[ ]b Bravo", "[x]c Charlie"} {
		if !strings.Contains(checkPlain, want) {
			t.Errorf("checklist marker/body %q missing:\n%s", want, checkPlain)
		}
	}
	radio := sized(t, func() Config {
		c := baseConfig(Radiolist)
		c.Tags = []string{"a", "b", "c"}
		c.Items = []string{"Alpha", "Bravo", "Charlie"}
		c.Status = []int{0, 1, 0}
		c.Listheight = 3
		return c
	}(), 80, 24)
	radioPlain := stripStyles(radio.View().Content)
	for _, want := range []string{"( )a Alpha", "(*)b Bravo", "( )c Charlie"} {
		if !strings.Contains(radioPlain, want) {
			t.Errorf("radiolist marker/body %q missing:\n%s", want, radioPlain)
		}
	}

	help := baseConfig(Menu)
	help.Tags = []string{"a", "b", "c"}
	help.Items = []string{"Alpha", "Bravo", "Charlie"}
	help.Status = nil
	help.ItemHelp = true
	help.HelpButton = true
	help.HelpLabel = "Info"
	help.HelpTexts = []string{"Hint Alpha", "Hint Bravo", "Hint Charlie"}
	hm := sized(t, help, 80, 24)
	if plain := stripStyles(hm.View().Content); !strings.Contains(plain, "Hint Alpha") || strings.Contains(plain, "Hint Bravo") {
		t.Errorf("initial item help view:\n%s", plain)
	}
	hm, _ = press(t, hm, "j")
	if plain := stripStyles(hm.View().Content); !strings.Contains(plain, "Hint Bravo") || strings.Contains(plain, "Hint Alpha") {
		t.Errorf("moved item help view:\n%s", plain)
	}
	// Tab from list to OK, Cancel, Help (three transitions) then Enter.
	hm, _ = apply(t, hm, testutil.Key(tea.KeyTab))
	hm, _ = apply(t, hm, testutil.Key(tea.KeyTab))
	hm, _ = apply(t, hm, testutil.Key(tea.KeyTab))
	if hm.focus != hm.helpFocusState() {
		t.Fatalf("focus = %d, want help state %d", hm.focus, hm.helpFocusState())
	}
	hm, cmd := apply(t, hm, testutil.Key(tea.KeyEnter))
	if cmd == nil || hm.ExitCode() != 2 || hm.HelpResult() != "Hint Bravo" {
		t.Errorf("Help exit = cmd %v code %d result %q", cmd, hm.ExitCode(), hm.HelpResult())
	}

	helpTags := help
	helpTags.HelpTags = true
	htm := sized(t, helpTags, 80, 24)
	htm, _ = press(t, htm, "j")
	htm, _ = apply(t, htm, testutil.Key(tea.KeyTab))
	htm, _ = apply(t, htm, testutil.Key(tea.KeyTab))
	htm, _ = apply(t, htm, testutil.Key(tea.KeyTab))
	htm, _ = apply(t, htm, testutil.Key(tea.KeyEnter))
	if htm.ExitCode() != 2 || htm.HelpResult() != "b" {
		t.Errorf("--help-tags exit = code %d result %q, want 2/b", htm.ExitCode(), htm.HelpResult())
	}
}

func TestAllButtonCombinationsAndFocusCodes(t *testing.T) {
	for mask := 0; mask < 16; mask++ {
		noOK := mask&1 != 0
		noCancel := mask&2 != 0
		extra := mask&4 != 0
		help := mask&8 != 0
		name := fmt.Sprintf("nook=%v nocancel=%v extra=%v help=%v", noOK, noCancel, extra, help)
		t.Run(name, func(t *testing.T) {
			cfg := baseConfig(Menu)
			cfg.NoOK = noOK
			cfg.NoCancel = noCancel
			cfg.ExtraButton = extra
			cfg.ExtraLabel = "More"
			cfg.HelpButton = help
			cfg.HelpLabel = "Info"
			m := sized(t, cfg, 80, 24)

			wantLabels := []string{}
			okShown := !(noOK && (extra || !noCancel || help))
			if okShown {
				wantLabels = append(wantLabels, "<OK>")
			}
			if extra {
				wantLabels = append(wantLabels, "<More>")
			}
			if !noCancel {
				wantLabels = append(wantLabels, "<Cancel>")
			}
			if help {
				wantLabels = append(wantLabels, "<Info>")
			}
			labels := m.buttonLabels()
			if strings.Join(labels, ",") != strings.Join(wantLabels, ",") {
				t.Errorf("labels = %v, want %v", labels, wantLabels)
			}
			if len(labels) != m.lastFocusState()-1 {
				t.Errorf("labels %d != focus states after list %d", len(labels), m.lastFocusState()-1)
			}
			view := stripStyles(m.View().Content)
			for _, label := range wantLabels {
				if !strings.Contains(view, label) {
					t.Errorf("view missing button %q:\n%s", label, view)
				}
			}

			// Every focus state is reachable by Tab and Enter produces the
			// matching exit code.
			codes := make([]int, 0, m.lastFocusState())
			cur := m
			for step := 0; step < m.lastFocusState(); step++ {
				if step > 0 {
					cur, _ = apply(t, cur, testutil.Key(tea.KeyTab))
				}
				exited, cmd := apply(t, cur, testutil.Key(tea.KeyEnter))
				if cmd == nil {
					t.Errorf("Enter at focus %d returned nil cmd", cur.focus)
				}
				codes = append(codes, exited.ExitCode())
			}
			wantCodes := []int{0}
			if okShown {
				wantCodes = append(wantCodes, 0)
			}
			if extra {
				wantCodes = append(wantCodes, 3)
			}
			if !noCancel {
				wantCodes = append(wantCodes, 1)
			}
			if help {
				wantCodes = append(wantCodes, 2)
			}
			if fmt.Sprint(codes) != fmt.Sprint(wantCodes) {
				t.Errorf("focus exit codes = %v, want %v", codes, wantCodes)
			}

			// Shift+Tab wraps backwards from the list to the final state.
			back, _ := apply(t, m, testutil.ShiftTabKey())
			if back.focus != m.lastFocusState() {
				t.Errorf("Shift+Tab from list focus = %d, want %d", back.focus, m.lastFocusState())
			}
		})
	}
}

func TestDefaultButtonDefaultNoVisitItemsAndShortcuts(t *testing.T) {
	cases := []struct {
		name string
		cfg  func(*Config)
		want int
	}{
		{"default ok", func(c *Config) { c.DefaultButton = "ok" }, 2},
		{"default cancel", func(c *Config) { c.DefaultButton = "cancel" }, 3},
		{"default extra", func(c *Config) { c.ExtraButton = true; c.DefaultButton = "extra" }, 3},
		{"default help", func(c *Config) { c.HelpButton = true; c.DefaultButton = "help" }, 4},
		{"unknown default falls back to first", func(c *Config) { c.DefaultButton = "missing" }, 2},
		{"visit-items overrides default", func(c *Config) { c.DefaultButton = "cancel"; c.VisitItems = true }, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := baseConfig(Menu)
			tc.cfg(&cfg)
			if got := sized(t, cfg, 80, 24).focus; got != tc.want {
				t.Errorf("initial focus = %d, want %d", got, tc.want)
			}
		})
	}

	defaultNo := baseConfig(Menu)
	defaultNo.DefaultNo = true
	m := sized(t, defaultNo, 80, 24)
	m, cmd := apply(t, m, testutil.Key(tea.KeyEnter))
	if cmd == nil || m.ExitCode() != 1 || m.focus != m.cancelFocusState() {
		t.Errorf("defaultno Enter = cmd %v code %d focus %d", cmd, m.ExitCode(), m.focus)
	}
	visit := defaultNo
	visit.VisitItems = true
	m = sized(t, visit, 80, 24)
	m, _ = apply(t, m, testutil.Key(tea.KeyEnter))
	if m.ExitCode() != 0 || m.Value() != "a" {
		t.Errorf("defaultno visit-items Enter = code %d value %q", m.ExitCode(), m.Value())
	}
	noCancel := defaultNo
	noCancel.NoCancel = true
	m = sized(t, noCancel, 80, 24)
	m, _ = apply(t, m, testutil.Key(tea.KeyEnter))
	if m.ExitCode() != 0 || m.Value() != "a" {
		t.Errorf("defaultno no-cancel Enter = code %d value %q", m.ExitCode(), m.Value())
	}

	// Space toggles checklist rows regardless of button focus.
	check := baseConfig(Checklist)
	check.Tags = []string{"a", "b", "c"}
	check.Items = []string{"Alpha", "Bravo", "Charlie"}
	check.Status = []int{0, 0, 0}
	cm := sized(t, check, 80, 24)
	cm, _ = apply(t, cm, testutil.Key(tea.KeyTab))
	if cm.focus != 2 {
		t.Fatalf("checklist Tab focus = %d, want 2", cm.focus)
	}
	cm, _ = press(t, cm, " ")
	if strings.Join(cm.Selected(), ",") != "a" {
		t.Errorf("space on button focus selected %v, want [a]", cm.Selected())
	}

	// Button hotkeys activate matching buttons only while button focus is
	// active; tag hotkeys move the list only while list focus is active.
	hot := baseConfig(Menu)
	hot.Tags = []string{"alpha", "bravo", "charlie"}
	hot.Items = []string{"Alpha", "Bravo", "Charlie"}
	hot.Status = nil
	hm := sized(t, hot, 80, 24)
	hm, _ = press(t, hm, "b")
	if hm.cursor != 1 {
		t.Errorf("list hotkey cursor = %d, want 1", hm.cursor)
	}
	hm, _ = apply(t, hm, testutil.Key(tea.KeyTab))
	hm, cmd = press(t, hm, "c")
	if hm.ExitCode() != 1 || cmd == nil || hm.Value() != "" {
		t.Errorf("button Cancel hotkey = code %d cmd %v value %q", hm.ExitCode(), cmd, hm.Value())
	}
	// While focused on a button, a list hotkey must not move the list.
	hm = sized(t, hot, 80, 24)
	hm, _ = apply(t, hm, testutil.Key(tea.KeyTab))
	hm, _ = press(t, hm, "b")
	if hm.cursor != 0 {
		t.Errorf("list hotkey moved cursor while on buttons: %d", hm.cursor)
	}
}

func TestMouseRowsButtonsWheelDoubleClickAndNoMouse(t *testing.T) {
	cfg := baseConfig(Menu)
	cfg.ExtraButton = true
	cfg.ExtraLabel = "More"
	cfg.HelpButton = true
	cfg.HelpLabel = "Info"
	cfg.Scrollbar = true
	cfg.Tags = []string{"a", "b", "c", "d", "e", "f", "g"}
	cfg.Items = []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot", "Golf"}
	cfg.Status = nil
	m := sized(t, cfg, 80, 24)

	rect, ok := m.listRect()
	if !ok {
		t.Fatal("listRect unavailable")
	}
	click := func(x, y int) tea.MouseClickMsg {
		return tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: y}
	}
	// Clicking the third visible row focuses the list and selects that row.
	m, _ = apply(t, m, click(rect.X+1, rect.Y+2))
	if m.cursor != 2 || m.focus != 1 {
		t.Errorf("row click = cursor %d focus %d, want 2/1", m.cursor, m.focus)
	}
	m, _ = apply(t, m, testutil.Key(tea.KeyEnter))
	if m.ExitCode() != 0 || m.Value() != "c" {
		t.Errorf("row click Enter = code %d value %q, want 0/c", m.ExitCode(), m.Value())
	}

	// Wheel moves the cursor; horizontal wheel is ignored.
	wm := sized(t, cfg, 80, 24)
	for i := 0; i < 4; i++ {
		wm, _ = apply(t, wm, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	}
	if wm.cursor != 4 {
		t.Errorf("wheel down 4 cursor = %d, want 4", wm.cursor)
	}
	wm, _ = apply(t, wm, tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if wm.cursor != 3 {
		t.Errorf("wheel up cursor = %d, want 3", wm.cursor)
	}
	wm, _ = apply(t, wm, tea.MouseWheelMsg{Button: tea.MouseWheelRight})
	if wm.cursor != 3 {
		t.Errorf("horizontal wheel moved cursor to %d", wm.cursor)
	}

	// Clicking a button focuses it and a second click at the same cell
	// activates it.
	frame, _ := m.frame()
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.buttonLabels())
	idx := -1
	for i, label := range row.Labels {
		if label.Label == "<Cancel>" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("Cancel button not laid out")
	}
	labelRect := row.Labels[idx].Rect
	bm := sized(t, cfg, 80, 24)
	bm, cmd := apply(t, bm, click(labelRect.X, labelRect.Y))
	if cmd != nil || bm.focus != idx+2 {
		t.Errorf("first button click = cmd %v focus %d, want nil/%d", cmd, bm.focus, idx+2)
	}
	bm, cmd = apply(t, bm, click(labelRect.X, labelRect.Y))
	if cmd == nil || bm.ExitCode() != 1 {
		t.Errorf("double click Cancel = cmd %v code %d, want quit/1", cmd, bm.ExitCode())
	}

	// Right clicks and clicks on the scrollbar leave focus/cursor unchanged.
	rm := sized(t, cfg, 80, 24)
	rm, _ = apply(t, rm, tea.MouseClickMsg{Button: tea.MouseRight, X: rect.X, Y: rect.Y})
	barX := frame.Layout.Box.X + frame.Layout.Inner.Width
	rm, _ = apply(t, rm, click(barX, rect.Y))
	if rm.cursor != 0 || rm.focus != 1 {
		t.Errorf("right/scrollbar click changed state: cursor %d focus %d", rm.cursor, rm.focus)
	}

	// --no-mouse ignores both clicks and wheel messages.
	noMouse := cfg
	noMouse.NoMouse = true
	nm := sized(t, noMouse, 80, 24)
	nm, _ = apply(t, nm, click(rect.X, rect.Y+2))
	nm, _ = apply(t, nm, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if nm.cursor != 0 || nm.focus != 1 {
		t.Errorf("--no-mouse mouse input changed state: cursor %d focus %d", nm.cursor, nm.focus)
	}
	if v := nm.View(); v.MouseMode != tea.MouseModeNone {
		t.Errorf("--no-mouse MouseMode = %v, want None", v.MouseMode)
	}

	// Mouse input is ignored while the terminal is too small.
	small := sized(t, cfg, 80, 24)
	small, _ = apply(t, small, tea.WindowSizeMsg{Width: 19, Height: 8})
	small, _ = apply(t, small, click(rect.X, rect.Y+2))
	small, _ = apply(t, small, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if small.cursor != 0 {
		t.Errorf("small screen click/wheel moved cursor to %d", small.cursor)
	}
	if !containsFirstWord(stripStyles(small.View().Content), i18n.T(i18n.MsgWindowSmall)) {
		t.Errorf("small screen view missing localized warning")
	}
}

func TestTimeoutResetKeyReleaseAndResize(t *testing.T) {
	cfg := baseConfig(Menu)
	cfg.Timeout = 5
	m := NewModel(cfg)
	if cmd := m.Init(); cmd == nil {
		t.Fatal("Init should arm timeout")
	}
	// Stale timeout generations are ignored.
	m, cmd := apply(t, m, tui.TimeoutMsg{Seq: 1})
	if cmd != nil || m.Cancelled() {
		t.Errorf("stale timeout = cmd %v cancelled %v", cmd, m.Cancelled())
	}
	m, cmd = apply(t, m, tui.TimeoutMsg{Seq: 0})
	if cmd == nil || !m.Cancelled() || m.ExitCode() != 255 || m.Value() != "" {
		t.Errorf("expired timeout = cmd %v cancelled %v code %d value %q", cmd, m.Cancelled(), m.ExitCode(), m.Value())
	}

	// Pressing a key resets the timeout generation; key release is ignored.
	m = sized(t, cfg, 80, 24)
	m, _ = apply(t, m, testutil.Key(tea.KeyDown))
	before := m.timeoutSeq
	if before != 1 {
		t.Errorf("after key press timeoutSeq = %d, want 1", before)
	}
	m, cmd = apply(t, m, tea.KeyReleaseMsg{Code: tea.KeyDown})
	if cmd != nil || m.cursor != 1 || m.timeoutSeq != before {
		t.Errorf("key release changed state: cmd %v cursor %d seq %d", cmd, m.cursor, m.timeoutSeq)
	}
	m, cmd = apply(t, m, tui.TimeoutMsg{Seq: 0})
	if m.Cancelled() || cmd != nil {
		t.Errorf("old timeout after key press was accepted")
	}
	// Repeated key presses are normal presses.
	repeat := tea.KeyPressMsg{Code: tea.KeyDown, IsRepeat: true}
	m, _ = apply(t, m, repeat)
	if m.cursor != 2 || m.timeoutSeq != 2 {
		t.Errorf("repeat down = cursor %d seq %d, want 2/2", m.cursor, m.timeoutSeq)
	}
	m, cmd = apply(t, m, tui.TimeoutMsg{Seq: 2})
	if !m.Cancelled() || cmd == nil {
		t.Errorf("current timeout ignored")
	}

	// Startup-too-small reports the condition and quits.
	small := NewModel(baseConfig(Menu))
	updated, cmd := small.Update(tea.WindowSizeMsg{Width: 19, Height: 8})
	small = updated.(Model)
	if cmd == nil || !small.StartupTooSmall() {
		t.Errorf("startup small = cmd %v startupTooSmall %v", cmd, small.StartupTooSmall())
	}
	if !containsFirstWord(stripStyles(small.View().Content), i18n.T(i18n.MsgWindowSmall)) {
		t.Errorf("startup small view missing localized warning")
	}

	// Runtime resize shrink and restore refits list dimensions while keeping
	// the selected row visible, and grows back cleanly.
	wide := baseConfig(Menu)
	wide.Listheight = 5
	wide.Tags = make([]string, 20)
	wide.Items = make([]string, 20)
	wide.Status = nil
	for i := range wide.Tags {
		wide.Tags[i] = fmt.Sprintf("t%02d", i)
		wide.Items[i] = fmt.Sprintf("Item %02d", i)
	}
	rm := sized(t, wide, 80, 24)
	rm, _ = apply(t, rm, testutil.Key(tea.KeyEnd))
	if rm.cursor != 19 || rm.listHeight != 5 {
		t.Fatalf("before resize cursor/height = %d/%d, want 19/5", rm.cursor, rm.listHeight)
	}
	rm, cmd = apply(t, rm, tea.WindowSizeMsg{Width: 30, Height: 12})
	if cmd != nil {
		t.Errorf("runtime resize returned cmd %v", cmd)
	}
	if rm.listHeight != 4 {
		t.Errorf("shrunk listHeight = %d, want 4", rm.listHeight)
	}
	if rm.cursor != 19 || rm.windowStart() > rm.cursor || rm.cursor >= rm.windowStart()+rm.listHeight {
		t.Errorf("shrunk cursor/window/height = %d/%d/%d", rm.cursor, rm.windowStart(), rm.listHeight)
	}
	plain := stripStyles(rm.View().Content)
	if !strings.Contains(plain, "t19 Item 19") {
		t.Errorf("shrunk view lost selected row:\n%s", plain)
	}
	rm, _ = apply(t, rm, tea.WindowSizeMsg{Width: 80, Height: 24})
	if rm.listHeight != 5 || rm.cursor != 19 || rm.windowStart() != 15 {
		t.Errorf("restored cursor/window/height = %d/%d/%d, want 19/15/5", rm.cursor, rm.windowStart(), rm.listHeight)
	}
	if plain := stripStyles(rm.View().Content); !strings.Contains(plain, "t19 Item 19") {
		t.Errorf("restored view lost selected row:\n%s", plain)
	}
}

func TestChecklistRadiolistStateAndResultParity(t *testing.T) {
	check := baseConfig(Checklist)
	check.Tags = []string{"a", "b", "c"}
	check.Items = []string{"Alpha", "Bravo", "Charlie"}
	check.Status = []int{1, 0, 0}
	cm := sized(t, check, 80, 24)
	if cm.Value() != "" {
		t.Errorf("checklist Value = %q, want empty", cm.Value())
	}
	if got := strings.Join(cm.Selected(), ","); got != "a" {
		t.Errorf("checklist initial selected = %q", got)
	}
	// Selected returns a fresh slice; mutating it does not change the model.
	sel := cm.Selected()
	sel[0] = "mutated"
	if got := strings.Join(cm.Selected(), ","); got != "a" {
		t.Errorf("Selected slice alias changed model state: %q", got)
	}
	cm, _ = press(t, cm, "j")
	cm, _ = press(t, cm, " ")
	if got := strings.Join(cm.Selected(), ","); got != "a,b" {
		t.Errorf("checklist toggle on = %q, want a,b", got)
	}
	cm, _ = apply(t, cm, testutil.Key(tea.KeyEnter))
	if cm.ExitCode() != 0 || cm.Value() != "" {
		t.Errorf("checklist OK = code %d value %q", cm.ExitCode(), cm.Value())
	}
	if got := strings.Join(cm.Selected(), ","); got != "a,b" {
		t.Errorf("checklist final selected = %q, want a,b", got)
	}

	empty := check
	empty.Status = []int{0, 0, 0}
	em := sized(t, empty, 80, 24)
	if selected := em.Selected(); selected == nil || len(selected) != 0 {
		t.Errorf("empty checklist Selected = %#v, want non-nil empty", selected)
	}

	cancel := check
	cancel.DefaultNo = true
	cn := sized(t, cancel, 80, 24)
	cn, _ = apply(t, cn, testutil.Key(tea.KeyEnter))
	if cn.ExitCode() != 1 || cn.Value() != "" {
		t.Errorf("checklist cancel = code %d value %q", cn.ExitCode(), cn.Value())
	}

	help := check
	help.HelpButton = true
	help.ItemHelp = true
	help.HelpTexts = []string{"Hint A", "Hint B", "Hint C"}
	hm := sized(t, help, 80, 24)
	hm, _ = press(t, hm, "j")
	hm, _ = apply(t, hm, testutil.Key(tea.KeyTab))
	hm, _ = apply(t, hm, testutil.Key(tea.KeyTab))
	hm, _ = apply(t, hm, testutil.Key(tea.KeyTab))
	hm, _ = apply(t, hm, testutil.Key(tea.KeyEnter))
	if hm.ExitCode() != 2 || hm.HelpResult() != "Hint B" {
		t.Errorf("checklist Help = code %d result %q, want 2/Hint B", hm.ExitCode(), hm.HelpResult())
	}
	if got := strings.Join(hm.Selected(), ","); got != "a" {
		t.Errorf("checklist Help state = %q, want a", got)
	}

	radio := baseConfig(Radiolist)
	radio.Tags = []string{"a", "b", "c"}
	radio.Items = []string{"Alpha", "Bravo", "Charlie"}
	radio.Status = []int{1, 0, 0}
	rm := sized(t, radio, 80, 24)
	if rm.Value() != "a" || strings.Join(rm.Selected(), ",") != "a" {
		t.Errorf("radiolist initial value/selected = %q/%v", rm.Value(), rm.Selected())
	}
	rm, _ = press(t, rm, "j")
	rm, _ = press(t, rm, " ")
	if rm.Value() != "b" || strings.Join(rm.Selected(), ",") != "b" {
		t.Errorf("radiolist after selecting b = value %q selected %v", rm.Value(), rm.Selected())
	}
	// Space on the already selected row keeps exactly one row selected.
	rm, _ = press(t, rm, " ")
	if rm.Value() != "b" || strings.Join(rm.Selected(), ",") != "b" {
		t.Errorf("radiolist re-select = value %q selected %v", rm.Value(), rm.Selected())
	}
	rm, _ = apply(t, rm, testutil.Key(tea.KeyEnter))
	if rm.ExitCode() != 0 || rm.Value() != "b" || strings.Join(rm.Selected(), ",") != "b" {
		t.Errorf("radiolist OK = code %d value %q selected %v", rm.ExitCode(), rm.Value(), rm.Selected())
	}

	// Radiolist with no initial selection reports an empty value but a
	// non-nil selected slice.
	none := radio
	none.Status = []int{0, 0, 0}
	nm := sized(t, none, 80, 24)
	if nm.Value() != "" || nm.Selected() == nil || len(nm.Selected()) != 0 {
		t.Errorf("radiolist empty = value %q selected %#v", nm.Value(), nm.Selected())
	}

	extra := radio
	extra.ExtraButton = true
	extra.DefaultButton = "extra"
	em2 := sized(t, extra, 80, 24)
	em2, _ = apply(t, em2, testutil.Key(tea.KeyEnter))
	if em2.ExitCode() != 3 || em2.Value() != "a" {
		t.Errorf("radiolist Extra = code %d value %q, want 3/a", em2.ExitCode(), em2.Value())
	}

	helpRadio := radio
	helpRadio.HelpButton = true
	helpRadio.ItemHelp = true
	helpRadio.HelpTexts = []string{"Hint A", "Hint B", "Hint C"}
	hrm := sized(t, helpRadio, 80, 24)
	hrm, _ = press(t, hrm, "j")
	hrm, _ = apply(t, hrm, testutil.Key(tea.KeyTab))
	hrm, _ = apply(t, hrm, testutil.Key(tea.KeyTab))
	hrm, _ = apply(t, hrm, testutil.Key(tea.KeyTab))
	hrm, _ = apply(t, hrm, testutil.Key(tea.KeyEnter))
	if hrm.ExitCode() != 2 || hrm.HelpResult() != "Hint B" || strings.Join(hrm.Selected(), ",") != "a" {
		t.Errorf("radiolist Help = code %d result %q selected %v", hrm.ExitCode(), hrm.HelpResult(), hrm.Selected())
	}
}

func TestAllThemesRenderListDialogs(t *testing.T) {
	borders := map[string]string{
		"default": "╭",
		"dark":    "╭",
		"light":   "╭",
		"hacker":  "┌",
	}
	for _, themeName := range []string{"default", "dark", "light", "hacker"} {
		t.Run(themeName, func(t *testing.T) {
			th, err := theme.Load(themeName)
			if err != nil {
				t.Fatalf("load theme %q: %v", themeName, err)
			}
			for _, kind := range []Kind{Menu, Checklist, Radiolist} {
				name := map[Kind]string{Menu: "menu", Checklist: "checklist", Radiolist: "radiolist"}[kind]
				t.Run(name, func(t *testing.T) {
					cfg := baseConfig(kind)
					cfg.Bgcolor = th.Bgcolor
					cfg.Boxcolor = th.Boxcolor
					cfg.Cursorcolor = th.Cursorcolor
					cfg.Helpbgcolor = th.Helpbgcolor
					cfg.Helpcolor = th.Helpcolor
					cfg.Scrollbarthumbcolor = th.Scrollbarthumbcolor
					cfg.Scrollbartrackcolor = th.Scrollbartrackcolor
					cfg.Border = th.Border
					cfg.Scrollbar = true
					cfg.ItemHelp = true
					cfg.HelpTexts = []string{"hint a", "hint b", "hint c", "hint d", "hint e"}
					m := sized(t, cfg, 80, 24)
					content := m.View().Content
					if !strings.Contains(content, borders[themeName]) {
						t.Errorf("theme %s content missing border glyph %q", themeName, borders[themeName])
					}
					for label, sgr := range map[string]string{
						"bg":     th.Bgcolor,
						"box":    th.Boxcolor,
						"cursor": th.Cursorcolor,
						"helpfg": th.Helpcolor,
					} {
						if !strings.Contains(content, colorFragment(sgr)) {
							t.Errorf("theme %s content missing %s color fragment %q", themeName, label, colorFragment(sgr))
						}
					}
					if !strings.Contains(content, tui.ScrollbarThumbCell) || !strings.Contains(content, tui.ScrollbarTrackCell) {
						t.Errorf("theme %s list scrollbar missing", themeName)
					}
				})
			}
		})
	}
}

// colorFragment extracts the first SGR parameter list without the escape
// prefix; the Canvas emits equivalent combined SGR sequences.
func colorFragment(sgr string) string {
	return regexp.MustCompile(`(?:38|48);2;[0-9]+;[0-9]+;[0-9]+`).FindString(sgr)
}

// containsFirstWord checks a wrapped localized message by its first word.
func containsFirstWord(plain, message string) bool {
	fields := strings.Fields(message)
	if len(fields) == 0 {
		return false
	}
	return strings.Contains(plain, fields[0])
}

// SPDX-License-Identifier: MIT

package formdlg

import (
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

func sampleItems() []Item {
	return []Item{
		{Label: "Name:", LabelY: 1, LabelX: 1, Value: "Alice", ItemY: 1, ItemX: 10, FieldLen: 10, InputLen: 10, Help: "Hint Name"},
		{Label: "Info:", LabelY: 2, LabelX: 1, Value: "fixed", ItemY: 2, ItemX: 10, FieldLen: 0, Help: "Hint Info"},
		{Label: "Age:", LabelY: 3, LabelX: 1, Value: "30", ItemY: 3, ItemX: 10, FieldLen: 5, InputLen: 5, Help: "Hint Age"},
	}
}

func baseConfig() Config {
	return Config{
		Message:             "Fill",
		Title:               "Form",
		Height:              12,
		Width:               50,
		Items:               sampleItems(),
		Bgcolor:             "\033[1;48;2;1;2;3m",
		Cursorcolor:         "\033[1;48;2;10;11;12m",
		Boxcolor:            "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Helpbgcolor:         "\033[1;48;2;13;14;15m",
		Helpcolor:           "\033[1;48;2;16;17;18m\033[1;38;2;19;20;21m",
		Scrollbarthumbcolor: "\033[1;48;2;22;23;24m\033[1;38;2;25;26;27m",
		Scrollbartrackcolor: "\033[1;48;2;28;29;30m\033[1;38;2;31;32;33m",
		Border:              "rounded",
	}
}

func sized(t *testing.T, cfg Config, cols, rows int) Model {
	t.Helper()
	m := NewModel(cfg)
	updated, cmd := step(m, tea.WindowSizeMsg{Width: cols, Height: rows})
	if cmd != nil {
		t.Fatalf("valid WindowSizeMsg returned cmd")
	}
	return updated
}

func step(m Model, msg tea.Msg) (Model, tea.Cmd) {
	u, c := m.Update(msg)
	return u.(Model), c
}

func key(s string) tea.Msg {
	switch s {
	case "enter":
		return testutil.Key(tea.KeyEnter)
	case "esc":
		return testutil.Key(tea.KeyEsc)
	case "tab":
		return testutil.Key(tea.KeyTab)
	case "shift+tab":
		return testutil.ShiftTabKey()
	case "up":
		return testutil.Key(tea.KeyUp)
	case "down":
		return testutil.Key(tea.KeyDown)
	case "left":
		return testutil.Key(tea.KeyLeft)
	case "right":
		return testutil.Key(tea.KeyRight)
	case "ctrl+p":
		return tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl}
	case "ctrl+n":
		return tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl}
	}
	return testutil.KeyText(s)
}

func TestFormHelpersDefaultsAndFocus(t *testing.T) {
	if err := i18n.Init(i18n.Options{Lang: "en"}); err != nil {
		t.Fatal(err)
	}
	if ordinate(0) != 0 || ordinate(-2) != 0 || ordinate(1) != 0 || ordinate(3) != 2 {
		t.Error("ordinate is wrong")
	}
	if displayWidth(Item{FieldLen: 4}) != 4 || displayWidth(Item{FieldLen: -3}) != 3 ||
		displayWidth(Item{Value: "abc"}) != 3 || displayWidth(Item{}) != 1 {
		t.Error("displayWidth is wrong")
	}
	if editable(Item{FieldLen: 0}) || editable(Item{FieldLen: -1}) || !editable(Item{FieldLen: 1}) {
		t.Error("editable is wrong")
	}

	m := NewModel(baseConfig())
	if m.focus != 0 || m.choice != 0 || !m.inputs[0].Focused() || m.inputs[2].Focused() {
		t.Errorf("initial state = focus %d choice %d focused0 %v", m.focus, m.choice, m.inputs[0].Focused())
	}
	if got := m.EditableValues(); len(got) != 2 || got[0] != "Alice" || got[1] != "30" {
		t.Errorf("initial editable values = %v", got)
	}
	if got := m.Values(); got != nil {
		t.Errorf("Values before selection = %v, want nil", got)
	}

	skipItems := []Item{
		{Label: "ro", FieldLen: 0},
		{Label: "ed", Value: "x", FieldLen: 4},
	}
	skip := NewModel(Config{Items: skipItems})
	if skip.focus != 1 || skip.choice != 1 {
		t.Errorf("initial skip = focus %d choice %d", skip.focus, skip.choice)
	}
	allRO := NewModel(Config{Items: []Item{{Label: "ro", FieldLen: 0}, {Label: "neg", FieldLen: -2}}})
	if allRO.focus != 2 || allRO.choice != 0 {
		t.Errorf("all read-only = focus %d choice %d", allRO.focus, allRO.choice)
	}
	widthItems := []Item{
		{Label: "neg", FieldLen: -5},
		{Label: "input", FieldLen: 6, InputLen: 0},
		{Label: "limit", FieldLen: 4, InputLen: 2},
	}
	wm := NewModel(Config{Items: widthItems})
	if wm.inputs[0].Width() != 5 || wm.inputs[1].CharLimit != 6 || wm.inputs[2].CharLimit != 2 {
		t.Errorf("widths/limits = %d %d %d", wm.inputs[0].Width(), wm.inputs[1].CharLimit, wm.inputs[2].CharLimit)
	}

	for _, tc := range []struct {
		name   string
		update func(*Config)
		want   int
	}{
		{"ok", func(c *Config) { c.DefaultButton = "ok" }, 3},
		{"yes", func(c *Config) { c.DefaultButton = "yes" }, 3},
		{"no", func(c *Config) { c.DefaultButton = "no" }, 4},
		{"cancel", func(c *Config) { c.DefaultButton = "cancel" }, 4},
		{"extra without button", func(c *Config) { c.DefaultButton = "extra" }, 3},
		{"help without button", func(c *Config) { c.DefaultButton = "help" }, 3},
		{"extra with button", func(c *Config) { c.DefaultButton = "extra"; c.ExtraButton = true }, 4},
		{"cancel with extra", func(c *Config) { c.DefaultButton = "cancel"; c.ExtraButton = true }, 5},
		{"help with help button", func(c *Config) { c.DefaultButton = "help"; c.HelpButton = true }, 5},
		{"help with extra and help", func(c *Config) {
			c.DefaultButton = "help"
			c.ExtraButton = true
			c.HelpButton = true
		}, 6},
		{"cancel no-cancel", func(c *Config) { c.DefaultButton = "cancel"; c.NoCancel = true }, 3},
		{"extra with extra and no-cancel", func(c *Config) {
			c.DefaultButton = "extra"
			c.ExtraButton = true
			c.NoCancel = true
		}, 4},
		{"defaultno", func(c *Config) { c.DefaultNo = true }, 4},
		{"defaultno no-cancel", func(c *Config) { c.DefaultNo = true; c.NoCancel = true }, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := baseConfig()
			tc.update(&cfg)
			if got := NewModel(cfg).focus; got != tc.want {
				t.Errorf("focus = %d, want %d", got, tc.want)
			}
		})
	}
	cfg := baseConfig()
	cfg.DefaultButton = "cancel"
	cfg.VisitItems = true
	if got := NewModel(cfg).focus; got != 0 {
		t.Errorf("visit-items focus = %d, want 0", got)
	}
	cfg.DefaultNo = true
	cfg.DefaultButton = ""
	if got := NewModel(cfg).focus; got != 0 {
		t.Errorf("visit-items defaultno focus = %d, want 0", got)
	}
	roVisit := baseConfig()
	roVisit.Items = []Item{{Label: "ro", FieldLen: 0}}
	roVisit.VisitItems = true
	if got := NewModel(roVisit).focus; got != 1 {
		t.Errorf("all read-only visit-items focus = %d, want 1", got)
	}

	m = NewModel(baseConfig())
	m.focusField(-1)
	m.focusField(len(m.items) + m.buttonCount())
	if m.focus != 0 {
		t.Errorf("focusField out of range changed focus to %d", m.focus)
	}
	m.focusField(len(m.items))
	if m.focus != len(m.items) || m.choice != 0 || m.inputs[0].Focused() {
		t.Errorf("focusField button = focus %d choice %d", m.focus, m.choice)
	}
	if got := m.cancelIndex(); got != len(m.items)+1 {
		t.Errorf("cancelIndex = %d", got)
	}
	noCancel := NewModel(Config{Items: sampleItems(), NoCancel: true})
	if got := noCancel.cancelIndex(); got != -1 {
		t.Errorf("cancelIndex no-cancel = %d, want -1", got)
	}
	if got := NewModel(Config{Items: sampleItems()}).helpIndex(); got != -1 {
		t.Errorf("helpIndex no help = %d, want -1", got)
	}
	full := NewModel(Config{Items: sampleItems(), HelpButton: true, ExtraButton: true})
	if got := full.helpIndex(); got != len(sampleItems())+3 {
		t.Errorf("helpIndex = %d", got)
	}
	if got := full.buttonCount(); got != 4 {
		t.Errorf("buttonCount = %d, want 4", got)
	}
}

func TestFormVisibleRowsAndScrollOffset(t *testing.T) {
	cfg := Config{Height: 12, Items: sampleItems()}
	m := NewModel(cfg)
	if got := m.formVisibleRows(); got != 8 {
		t.Errorf("default visible rows = %d, want 8", got)
	}
	m.cfg.FormHeight = 100
	if got := m.formVisibleRows(); got != 8 {
		t.Errorf("clamped visible rows = %d, want 8", got)
	}
	m.cfg.FormHeight = 3
	if got := m.formVisibleRows(); got != 3 {
		t.Errorf("explicit visible rows = %d, want 3", got)
	}
	m.cfg.FormHeight = 0
	if got := m.formVisibleRows(); got != 8 {
		t.Errorf("zero form height visible rows = %d, want 8", got)
	}
	m.cfg.Height = 3
	if got := m.formVisibleRows(); got != 1 {
		t.Errorf("small height visible rows = %d, want 1", got)
	}

	items := []Item{
		{Label: "A", LabelY: 2, ItemY: 1},
		{Label: "B", LabelY: 5, ItemY: 3},
		{Label: "C", LabelY: 0, ItemY: 0, FieldLen: 3},
		{Label: "D", LabelY: 0, ItemY: 4, FieldLen: 3},
	}
	m = NewModel(Config{Height: 12, FormHeight: 2, Items: items})
	if got := m.formContentRows(); got != 5 {
		t.Errorf("formContentRows = %d, want 5", got)
	}
	m.cfg.FormHeight = 20
	m.focus = 3
	if got := m.formScrollOffset(); got != 0 {
		t.Errorf("fitting offset = %d, want 0", got)
	}
	m.cfg.FormHeight = 2
	for _, tc := range []struct {
		focus, want int
	}{
		{0, 0},
		{2, 0},
		{3, 2},
		{len(items), 3},
	} {
		m.focus = tc.focus
		if got := m.formScrollOffset(); got != tc.want {
			t.Errorf("offset focus %d = %d, want %d", tc.focus, got, tc.want)
		}
	}
	empty := NewModel(Config{Height: 12, FormHeight: 2})
	if got := empty.formScrollOffset(); got != 0 {
		t.Errorf("empty offset = %d, want 0", got)
	}
}

func TestFormHelpTextAndResults(t *testing.T) {
	m := NewModel(baseConfig())
	if got := m.itemHelpText(); got != "" {
		t.Errorf("item help without flag = %q", got)
	}
	m.cfg.ItemHelp = true
	if got := m.itemHelpText(); got != "Hint Name" {
		t.Errorf("item help = %q", got)
	}
	if got := m.HelpResult(); got != "Hint Name" {
		t.Errorf("help result item help = %q", got)
	}
	m.cfg.HelpTags = true
	if got := m.HelpResult(); got != "Name:" {
		t.Errorf("help result help-tags = %q", got)
	}
	m.cfg.HelpTags = false
	m.cfg.ItemHelp = false
	if got := m.HelpResult(); got != "Name:" {
		t.Errorf("help result label = %q", got)
	}
	m.choice = -1
	if got := m.itemHelpText(); got != "" {
		t.Errorf("item help invalid choice = %q", got)
	}
	if got := m.HelpResult(); got != "" {
		t.Errorf("help result invalid choice = %q", got)
	}
	m.choice = 99
	if got := m.itemHelpText(); got != "" {
		t.Errorf("item help out of range = %q", got)
	}
	if got := m.HelpResult(); got != "" {
		t.Errorf("help result out of range = %q", got)
	}
}

func TestFormEditingNavigationAndExits(t *testing.T) {
	m := sized(t, baseConfig(), 80, 24)
	m, _ = step(m, key(" "))
	m, _ = step(m, key("B"))
	if got := m.inputs[0].Value(); got != "Alice B" {
		t.Errorf("typed value = %q", got)
	}
	// Input limit is enforced.
	for i := 0; i < 10; i++ {
		m, _ = step(m, key("x"))
	}
	if got := m.inputs[0].Value(); len(got) != 10 || got != "Alice Bxxx" {
		t.Errorf("limited value = %q", got)
	}

	// Paste and key release handling.
	seq := m.timeoutSeq
	var cmd tea.Cmd
	m, _ = step(m, tea.KeyReleaseMsg{Code: tea.KeyEnter})
	if m.timeoutSeq != seq || m.chosen || m.focus != 0 {
		t.Errorf("key release changed model: %+v", m)
	}
	m, _ = step(m, tea.PasteMsg{Content: "!"})
	if m.timeoutSeq != seq+1 || m.inputs[0].Value() != "Alice Bxxx" {
		// The input is full, so the paste is clipped; timeout still resets.
		t.Errorf("paste seq=%d want %d value=%q", m.timeoutSeq, seq+1, m.inputs[0].Value())
	}
	m = sized(t, baseConfig(), 80, 24)
	m.focusField(1)
	m, _ = step(m, tea.PasteMsg{Content: "ignored"})
	if m.inputs[1].Value() != "fixed" {
		t.Errorf("paste edited read-only field: %q", m.inputs[1].Value())
	}
	m.focusField(len(m.items))
	seq = m.timeoutSeq
	m, cmd = step(m, tea.PasteMsg{Content: "ignored"})
	if cmd != nil || m.timeoutSeq != seq || m.inputs[0].Value() != "Alice" {
		t.Errorf("paste on button changed model")
	}

	// Down/tab skip read-only fields and traverse buttons.
	m = sized(t, baseConfig(), 80, 24)
	m, _ = step(m, key("down"))
	if m.focus != 2 {
		t.Errorf("down focus = %d, want 2", m.focus)
	}
	m, _ = step(m, key("tab"))
	if m.focus != len(m.items) {
		t.Errorf("tab to OK focus = %d", m.focus)
	}
	// Left/right without extra/help do not move button focus.
	m, _ = step(m, key("right"))
	if m.focus != len(m.items) {
		t.Errorf("right without extra/help = %d", m.focus)
	}
	m, _ = step(m, key("tab"))
	if m.focus != len(m.items)+1 {
		t.Errorf("tab to Cancel focus = %d", m.focus)
	}
	m, cmd = step(m, key("enter"))
	if !m.cancel || m.cancelCode != 1 || cmd == nil || m.ExitCode() != 1 || !m.Cancelled() ||
		m.Values() != nil || m.HelpState() != nil || m.EditableValues() == nil {
		t.Errorf("cancel enter = cancel %v code %d cmd %v exit %d", m.cancel, m.cancelCode, cmd, m.ExitCode())
	}
	// Clear the cancel result to continue exercising navigation on the model.
	m.cancel = false
	m.cancelCode = 0
	m, _ = step(m, key("up"))
	if m.focus != len(m.items) {
		t.Errorf("up from Cancel = %d", m.focus)
	}
	m, _ = step(m, key("up"))
	if m.focus != 2 {
		t.Errorf("up from OK = %d", m.focus)
	}
	m, _ = step(m, key("up"))
	if m.focus != 0 {
		t.Errorf("up skipping read-only = %d", m.focus)
	}
	m, _ = step(m, key("up"))
	if m.focus != len(m.items) {
		t.Errorf("up from first field wraps to OK = %d", m.focus)
	}
	m, _ = step(m, key("ctrl+p"))
	if m.focus != 2 {
		t.Errorf("ctrl+p from OK = %d", m.focus)
	}
	m, _ = step(m, key("down"))
	if m.focus != len(m.items) {
		t.Errorf("last field down = %d", m.focus)
	}
	m, _ = step(m, key("ctrl+n"))
	if m.focus != len(m.items)+1 {
		t.Errorf("ctrl+n OK = %d", m.focus)
	}
	m, _ = step(m, key("ctrl+n"))
	if m.focus != 0 {
		t.Errorf("ctrl+n last button wraps = %d", m.focus)
	}
	m, _ = step(m, key("shift+tab"))
	if m.focus != len(m.items)+1 {
		t.Errorf("shift+tab wrap = %d", m.focus)
	}
	m, _ = step(m, key("down"))
	if m.focus != 0 {
		t.Errorf("down from last button wraps = %d", m.focus)
	}

	// Enter while editing accepts.
	m, cmd = step(m, key("enter"))
	if !m.chosen || m.ExitCode() != 0 || cmd == nil || m.Values() == nil ||
		len(m.Values()) != 2 || m.HelpState() != nil || m.HelpResult() != "Name:" {
		t.Errorf("field enter = chosen %v exit %d cmd %v values %v", m.chosen, m.ExitCode(), cmd, m.Values())
	}
	// Extra and help selection values.
	m, _ = step(m, key("down"))
	m.extra = true
	if got := m.ExitCode(); got != 3 {
		t.Errorf("extra exit = %d", got)
	}
	m.extra = false
	m.help = true
	if got := m.ExitCode(); got != 2 || m.HelpState() == nil || m.Values() != nil {
		t.Errorf("help exit = %d state %v values %v", got, m.HelpState(), m.Values())
	}
	if got := m.HelpResult(); got != "Age:" {
		t.Errorf("help result = %q", got)
	}
	m.help = false

	// Escape and timeout cancel with 255.
	m, cmd = step(m, key("esc"))
	if !m.cancel || m.ExitCode() != 255 || cmd == nil || m.Values() != nil {
		t.Errorf("esc = cancel %v exit %d cmd %v", m.cancel, m.ExitCode(), cmd)
	}
	timer := sized(t, baseConfig(), 80, 24)
	timer.cfg.Timeout = 1
	if timer.Init() == nil {
		t.Error("Init did not start timer")
	}
	timer, _ = step(timer, key("x"))
	seq = timer.timeoutSeq
	if updated, cmd := step(timer, tui.TimeoutMsg{Seq: seq - 1}); cmd != nil || updated.cancel {
		t.Errorf("stale timeout changed model")
	}
	timer, cmd = step(timer, tui.TimeoutMsg{Seq: seq})
	if !timer.cancel || timer.ExitCode() != 255 || cmd == nil {
		t.Errorf("timeout = cancel %v exit %d cmd %v", timer.cancel, timer.ExitCode(), cmd)
	}
	if seq == 0 {
		t.Error("key press did not advance timeout sequence")
	}

	// Unknown key while focused on a button or read-only field still resets
	// the timer without changing focus.
	timer = sized(t, baseConfig(), 80, 24)
	timer.cfg.Timeout = 1
	timer.focus = len(timer.items)
	timer, cmd = step(timer, key("x"))
	if timer.focus != len(timer.items) || cmd == nil {
		t.Errorf("key on button focus=%d cmd=%v", timer.focus, cmd)
	}
	timer.focus = 1
	timer, cmd = step(timer, key("x"))
	if timer.focus != 1 || cmd == nil {
		t.Errorf("key on read-only focus=%d cmd=%v", timer.focus, cmd)
	}
	// Left/right on a field edit the cursor, not focus.
	timer.focus = 0
	timer, _ = step(timer, key("left"))
	if timer.focus != 0 || timer.inputs[0].Position() != len([]rune(timer.inputs[0].Value()))-1 {
		t.Errorf("left on field focus=%d pos=%d", timer.focus, timer.inputs[0].Position())
	}
	// Unknown key on editable field forwards to input.
	timer, _ = step(timer, key("Z"))
	if !strings.Contains(timer.inputs[0].Value(), "Z") {
		t.Errorf("typed Z = %q", timer.inputs[0].Value())
	}

	// All read-only form accepts on Enter with a non-nil empty slice.
	ro := sized(t, Config{Message: "RO", Height: 12, Width: 50, Items: []Item{{Label: "Only", Value: "fixed"}}}, 80, 24)
	ro, _ = step(ro, key("enter"))
	if ro.focus != 1 || ro.ExitCode() != 0 || ro.Values() == nil || len(ro.Values()) != 0 {
		t.Errorf("read-only enter = focus %d exit %d values %#v", ro.focus, ro.ExitCode(), ro.Values())
	}
}

func TestFormExtraButtonHelpAndNoCancel(t *testing.T) {
	cfg := baseConfig()
	cfg.ExtraButton = true
	cfg.ExtraLabel = "More"
	cfg.HelpButton = true
	cfg.HelpLabel = "Details"
	cfg.ItemHelp = true
	m := sized(t, cfg, 80, 24)
	if got := m.buttonLabels(); len(got) != 4 || got[1] != "<More>" || got[2] != "<Cancel>" || got[3] != "<Details>" {
		t.Errorf("button labels = %v", got)
	}
	for _, want := range []int{2, 3, 4, 5, 6, 0} {
		m, _ = step(m, key("tab"))
		if m.focus != want {
			t.Errorf("tab focus = %d, want %d", m.focus, want)
		}
	}
	if got := m.itemHelpText(); got != "Hint Name" {
		t.Errorf("help text on button = %q, want retained item help", got)
	}
	// Moving between fields updates the item help line.
	m.focus = 0
	m.choice = 0
	if got := m.itemHelpText(); got != "Hint Name" {
		t.Errorf("item help name = %q", got)
	}
	m, _ = step(m, key("tab"))
	if got := m.itemHelpText(); got != "Hint Age" {
		t.Errorf("item help age = %q", got)
	}
	// Left/right navigate buttons when Extra or Help exists.
	m.focus = len(m.items)
	m, _ = step(m, key("right"))
	if m.focus != m.extraIndex() {
		t.Errorf("right from OK = %d", m.focus)
	}
	m, _ = step(m, key("left"))
	if m.focus != len(m.items) {
		t.Errorf("left back to OK = %d", m.focus)
	}
	m.focus = len(m.items)
	m, _ = step(m, key("down"))
	if m.focus != m.extraIndex() {
		t.Errorf("down from OK = %d", m.focus)
	}
	m, _ = step(m, key("down"))
	if m.focus != m.cancelIndex() {
		t.Errorf("down from Extra = %d", m.focus)
	}
	m, _ = step(m, key("down"))
	if m.focus != m.helpIndex() {
		t.Errorf("down from Cancel = %d", m.focus)
	}
	m, _ = step(m, key("up"))
	if m.focus != m.cancelIndex() {
		t.Errorf("up from Help = %d", m.focus)
	}
	var cmd tea.Cmd
	m, cmd = step(m, key("enter"))
	if !m.cancel || cmd == nil {
		t.Errorf("cancel enter = %+v", m)
	}
	extraModel := sized(t, cfg, 80, 24)
	extraModel.focus = extraModel.extraIndex()
	extraModel, cmd = step(extraModel, key("enter"))
	if !extraModel.extra || !extraModel.chosen || cmd == nil || extraModel.ExitCode() != 3 ||
		len(extraModel.Values()) != 2 || extraModel.Values()[0] != "Alice" {
		t.Errorf("extra enter = extra %v chosen %v exit %d values %v",
			extraModel.extra, extraModel.chosen, extraModel.ExitCode(), extraModel.Values())
	}
	helpModel := sized(t, cfg, 80, 24)
	helpModel.focus = helpModel.helpIndex()
	helpModel, cmd = step(helpModel, key("enter"))
	if !helpModel.help || !helpModel.chosen || cmd == nil || helpModel.ExitCode() != 2 ||
		helpModel.HelpResult() != "Hint Name" || len(helpModel.HelpState()) != 2 {
		t.Errorf("help enter = help %v chosen %v exit %d result %q state %v",
			helpModel.help, helpModel.chosen, helpModel.ExitCode(), helpModel.HelpResult(), helpModel.HelpState())
	}

	// Extra label is ignored unless the extra button is enabled.
	cfg = baseConfig()
	cfg.ExtraLabel = "More"
	noExtra := sized(t, cfg, 80, 24)
	if got := plain(noExtra.View().Content); strings.Contains(got, "<More>") {
		t.Errorf("extra label rendered without extra button:\n%s", got)
	}

	// NoCancel with Extra: only OK and Extra exist.
	cfg = baseConfig()
	cfg.ExtraButton = true
	cfg.NoCancel = true
	nc := sized(t, cfg, 80, 24)
	if got := nc.buttonCount(); got != 2 {
		t.Errorf("no-cancel buttonCount = %d, want 2", got)
	}
	for _, want := range []int{2, 3, 4, 0} {
		nc, _ = step(nc, key("tab"))
		if nc.focus != want {
			t.Errorf("no-cancel tab focus = %d, want %d", nc.focus, want)
		}
	}
	nc.focus = 3
	nc, _ = step(nc, key("down"))
	if nc.focus != 4 {
		t.Errorf("no-cancel down from OK = %d", nc.focus)
	}
	nc, _ = step(nc, key("down"))
	if nc.focus != 0 {
		t.Errorf("no-cancel down from Extra = %d", nc.focus)
	}
	nc, _ = step(nc, key("shift+tab"))
	if nc.focus != 4 {
		t.Errorf("no-cancel shift-tab = %d", nc.focus)
	}
	if got := plain(nc.View().Content); !strings.Contains(got, "<OK>") || !strings.Contains(got, "<Extra>") ||
		strings.Contains(got, "<Cancel>") {
		t.Errorf("no-cancel view buttons wrong:\n%s", got)
	}
	// NoCancel without extra acts like only OK.
	onlyOK := sized(t, Config{Message: "Only", Height: 12, Width: 50, Items: sampleItems()[2:], NoCancel: true}, 80, 24)
	if got := onlyOK.buttonCount(); got != 1 {
		t.Errorf("only OK buttonCount = %d", got)
	}
	onlyOK.focus = len(onlyOK.items)
	onlyOK, _ = step(onlyOK, key("down"))
	if onlyOK.focus != 0 {
		t.Errorf("only OK down wrap = %d", onlyOK.focus)
	}
	onlyOK.focus = 99
	onlyOK, cmd = step(onlyOK, key("enter"))
	if !onlyOK.chosen || cmd == nil {
		t.Errorf("no-cancel activate with unknown focus = %+v", onlyOK)
	}
}

func TestFormViewContentScrollbarCursorAndMouse(t *testing.T) {
	m := sized(t, baseConfig(), 80, 24)
	v := m.View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeCellMotion || !v.KeyboardEnhancements.ReportEventTypes {
		t.Errorf("view metadata = alt %v mouse %v keyboard %+v", v.AltScreen, v.MouseMode, v.KeyboardEnhancements)
	}
	text := plain(v.Content)
	for _, want := range []string{"Fill", "Form", "Name:", "Alice", "Info:", "fixed", "Age:", "30", "<OK>", "<Cancel>"} {
		if !strings.Contains(text, want) {
			t.Errorf("view missing %q:\n%s", want, text)
		}
	}
	if v.Cursor == nil || v.Cursor.X != 25+5 || v.Cursor.Y != 9 {
		t.Errorf("field cursor = %+v, want x=30 y=9", v.Cursor)
	}
	// Focus on a button hides the field cursor and highlights the button.
	m.focus = len(m.items)
	v = m.View()
	if v.Cursor != nil {
		t.Errorf("button focus cursor = %+v", v.Cursor)
	}
	if got := plain(v.Content); !strings.Contains(got, "<OK>") {
		t.Errorf("button focus view missing OK")
	}
	// Long value scrolls within the focused field and clamps cursor offset.
	long := sized(t, Config{
		Message: "Long", Height: 12, Width: 50,
		Items: []Item{{Label: "L:", Value: "abcdefghij", FieldLen: 6, InputLen: 20}},
	}, 80, 24)
	for i := 0; i < 10; i++ {
		long, _ = step(long, key("z"))
	}
	if v := long.View(); v.Cursor == nil || v.Cursor.X < 0 || v.Cursor.X > 25+6 {
		t.Errorf("long cursor = %+v", v.Cursor)
	}
	if got := plain(long.View().Content); strings.Contains(got, "abcdefghijzzzzzzzzzz") {
		t.Errorf("long value not clipped:\n%s", got)
	}

	// View handles offscreen/negative/oversized label and field placements.
	edge := sized(t, Config{
		Message: "Edge", Title: "T", Height: 12, Width: 50,
		Items: []Item{
			{Label: "", LabelY: 1, LabelX: 1, ItemY: 1, ItemX: 1, Value: "v", FieldLen: 0},
			{Label: "Offscreen", LabelY: 100, LabelX: 1, ItemY: 100, ItemX: 1, Value: "x", FieldLen: 4},
			{Label: "Right", LabelY: 2, LabelX: 200, ItemY: 2, ItemX: 200, Value: "x", FieldLen: 100},
			{Label: "Neg", LabelY: -5, LabelX: -5, ItemY: -5, ItemX: -5, Value: "x", FieldLen: -3},
			{Label: "Clip", LabelY: 3, LabelX: 1, ItemY: 3, ItemX: 49, Value: "abcdef", FieldLen: 100},
		},
		ExtraButton: true, ExtraLabel: "More", HelpButton: true, HelpLabel: "Docs",
		ItemHelp: true, Scrollbar: true, FormHeight: 2,
	}, 80, 24)
	edge.focus = len(edge.items) + 2
	edge.choice = len(edge.items)
	if got := edge.View().Content; got == "" {
		t.Error("edge view produced no content")
	}
	// Legacy minimum screen size still renders, and window sizes clamp layout.
	tiny := sized(t, baseConfig(), 20, 9)
	if tiny.View().Content == "" {
		t.Error("minimum-size view produced no content")
	}
	narrow := sized(t, Config{Message: "N", Height: 12, Width: 2, Items: sampleItems()}, 80, 24)
	if narrow.View().Content == "" {
		t.Error("narrow dialog view produced no content")
	}
	if got := plain(narrow.View().Content); strings.Contains(got, "Name:") {
		// Labels are clipped to the tiny inner width, but the dialog still
		// renders.
		t.Logf("narrow view = %q", got)
	}

	// Scrollbar appears only when enabled and overflowing.
	scrollCfg := baseConfig()
	scrollCfg.Scrollbar = true
	scrollCfg.FormHeight = 2
	sm := sized(t, scrollCfg, 80, 24)
	sm.focus = 2
	stext := plain(sm.View().Content)
	if !strings.Contains(stext, tui.ScrollbarThumbCell) || !strings.Contains(stext, tui.ScrollbarTrackCell) {
		t.Errorf("overflowing form missing scrollbar:\n%s", stext)
	}
	lineTop := strings.Split(stext, "\n")
	// Track occupies the right margin, starting at the form base row (9).
	trackCol := 15 + 50
	var cells []string
	for _, line := range lineTop {
		runes := []rune(line)
		if len(runes) > trackCol {
			cell := string(runes[trackCol])
			if cell == tui.ScrollbarThumbCell || cell == tui.ScrollbarTrackCell {
				cells = append(cells, cell)
			}
		}
	}
	if len(cells) != 2 || cells[0] != tui.ScrollbarTrackCell || cells[1] != tui.ScrollbarThumbCell {
		t.Errorf("scrollbar cells = %v, want track then thumb", cells)
	}
	noScroll := baseConfig()
	noScroll.FormHeight = 2
	nsm := sized(t, noScroll, 80, 24)
	if got := plain(nsm.View().Content); strings.Contains(got, tui.ScrollbarThumbCell) ||
		strings.Contains(got, tui.ScrollbarTrackCell) {
		t.Errorf("form without --scrollbar drew scrollbar:\n%s", got)
	}
	fitting := baseConfig()
	fitting.Scrollbar = true
	fitting.FormHeight = 8
	fm := sized(t, fitting, 80, 24)
	if got := plain(fm.View().Content); strings.Contains(got, tui.ScrollbarThumbCell) ||
		strings.Contains(got, tui.ScrollbarTrackCell) {
		t.Errorf("fitting form drew scrollbar:\n%s", got)
	}

	// Item help line renders when enabled and only for valid focused items.
	helpCfg := baseConfig()
	helpCfg.ItemHelp = true
	hm := sized(t, helpCfg, 80, 24)
	if got := plain(hm.View().Content); !strings.Contains(got, "Hint Name") {
		t.Errorf("item help line missing:\n%s", got)
	}
	hm.cfg.ItemHelp = false
	if got := plain(hm.View().Content); strings.Contains(got, "Hint Name") {
		t.Errorf("item help rendered without flag:\n%s", got)
	}

	// Mouse: disabled, non-left and outside clicks are ignored.
	base := sized(t, baseConfig(), 80, 24)
	noMouseCfg := baseConfig()
	noMouseCfg.NoMouse = true
	nm := sized(t, noMouseCfg, 80, 24)
	if nm.View().MouseMode != tea.MouseModeNone {
		t.Errorf("no-mouse view mode = %v", nm.View().MouseMode)
	}
	if updated, cmd := step(nm, tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 17}); cmd != nil || updated.focus != 0 {
		t.Errorf("no-mouse click changed model: %+v cmd=%v", updated, cmd)
	}
	if updated, cmd := step(base, tea.MouseClickMsg{Button: tea.MouseRight, X: 17, Y: 17}); cmd != nil || updated.focus != 0 {
		t.Errorf("right click changed model: %+v cmd=%v", updated, cmd)
	}
	if updated, _ := step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1}); updated.focus != 0 {
		t.Errorf("outside click changed focus to %d", updated.focus)
	}
	if updated, _ := step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 25, Y: 10}); updated.focus != 0 {
		t.Errorf("read-only field click changed focus to %d", updated.focus)
	}
	// Clicking editable field focuses it.
	clicked, _ := step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 25, Y: 9})
	if clicked.focus != 0 || clicked.timeoutSeq != 1 {
		t.Errorf("field click focus=%d seq=%d", clicked.focus, clicked.timeoutSeq)
	}
	// Field 2 is on row 11.
	clicked, _ = step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 25, Y: 11})
	if clicked.focus != 2 {
		t.Errorf("second field click focus = %d", clicked.focus)
	}
	// Click OK then double click activates.
	okClicked, _ := step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 17})
	if okClicked.focus != len(base.items) {
		t.Errorf("OK click focus = %d", okClicked.focus)
	}
	okClicked, cmd := step(okClicked, tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 17})
	if !okClicked.chosen || okClicked.ExitCode() != 0 || cmd == nil {
		t.Errorf("double click OK = chosen %v exit %d cmd %v", okClicked.chosen, okClicked.ExitCode(), cmd)
	}

	// Extra/help button labels and double clicks.
	extraCfg := baseConfig()
	extraCfg.ExtraButton = true
	extraCfg.ExtraLabel = "More"
	extraCfg.HelpButton = true
	extraCfg.HelpLabel = "Docs"
	eb := sized(t, extraCfg, 80, 24)
	updated, _ := step(eb, tea.MouseClickMsg{Button: tea.MouseLeft, X: 29, Y: 17})
	if updated.focus != eb.extraIndex() {
		t.Errorf("click Extra focus = %d", updated.focus)
	}
	updated, cmd = step(updated, tea.MouseClickMsg{Button: tea.MouseLeft, X: 29, Y: 17})
	if !updated.extra || !updated.chosen || cmd == nil {
		t.Errorf("double click Extra = %+v cmd=%v", updated, cmd)
	}
	updated, _ = step(eb, tea.MouseClickMsg{Button: tea.MouseLeft, X: 59, Y: 17})
	if updated.focus != eb.helpIndex() {
		t.Errorf("click Help focus = %d", updated.focus)
	}
	updated, cmd = step(updated, tea.MouseClickMsg{Button: tea.MouseLeft, X: 59, Y: 17})
	if !updated.help || !updated.chosen || cmd == nil {
		t.Errorf("double click Help = %+v cmd=%v", updated, cmd)
	}
	updated, _ = step(eb, tea.MouseClickMsg{Button: tea.MouseLeft, X: 43, Y: 17})
	if updated.focus != eb.cancelIndex() {
		t.Errorf("click Cancel focus = %d", updated.focus)
	}
	updated, _ = step(updated, tea.MouseClickMsg{Button: tea.MouseLeft, X: 43, Y: 17})
	if !updated.cancel || updated.cancelCode != 1 {
		t.Errorf("double click Cancel = %+v", updated)
	}
}

func TestFormResizeStartupTooSmallAndNoColor(t *testing.T) {
	// Before the first WindowSizeMsg the view is empty and has no cursor.
	unsized := NewModel(baseConfig())
	if got := unsized.View().Content; got != "" {
		t.Errorf("unsized view = %q, want empty", got)
	}
	if unsized.View().Cursor != nil {
		t.Error("unsized view has cursor")
	}

	// Startup too small sets the flag and quits.
	small := NewModel(baseConfig())
	updated, cmd := step(small, tea.WindowSizeMsg{Width: 19, Height: 9})
	if !updated.StartupTooSmall() || cmd == nil || updated.View().Cursor != nil {
		t.Errorf("startup small = tooSmall %v cmd %v cursor %v", updated.StartupTooSmall(), cmd, updated.View().Cursor)
	}
	if got := plain(updated.View().Content); !strings.Contains(got, "window") || !strings.Contains(got, "small") {
		t.Errorf("startup small view = %q", got)
	}

	// Runtime shrink shows the notice but does not set StartupTooSmall and
	// restores cleanly. Mouse and input are ignored while small.
	m := sized(t, baseConfig(), 80, 24)
	shrunk, cmd := step(m, tea.WindowSizeMsg{Width: 19, Height: 9})
	if cmd != nil || shrunk.StartupTooSmall() {
		t.Errorf("runtime shrink cmd=%v tooSmall=%v", cmd, shrunk.StartupTooSmall())
	}
	if got := plain(shrunk.View().Content); !strings.Contains(got, "window") {
		t.Errorf("runtime shrink view = %q", got)
	}
	if shrunk.View().Cursor != nil {
		t.Error("cursor visible while too small")
	}
	if u, _ := step(shrunk, tea.MouseClickMsg{Button: tea.MouseLeft, X: 17, Y: 17}); u.focus != shrunk.focus {
		t.Error("mouse accepted while too small")
	}
	restored, _ := step(shrunk, tea.WindowSizeMsg{Width: 80, Height: 24})
	if got := plain(restored.View().Content); !strings.Contains(got, "Name:") || restored.View().Cursor == nil {
		t.Errorf("restored view missing content/cursor:\n%s", got)
	}

	// Init starts the timeout timer only when configured.
	noTimeout := NewModel(baseConfig())
	if cmd := noTimeout.Init(); cmd != nil {
		t.Error("Init started timeout with zero seconds")
	}

	// NO_COLOR removes true-color SGR sequences from the view.
	t.Setenv("NO_COLOR", "1")
	nc := sized(t, Config{Message: "Fill", Title: "Form", Height: 12, Width: 50, Items: sampleItems()}, 80, 24)
	content := nc.View().Content
	if strings.Contains(content, "38;2;") || strings.Contains(content, "48;2;") {
		t.Errorf("NO_COLOR view contains true-color SGR:\n%q", content)
	}
	if !strings.Contains(plain(content), "Name:") || !strings.Contains(plain(content), "<OK>") {
		t.Errorf("NO_COLOR view missing text:\n%s", plain(content))
	}
}

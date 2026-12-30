// SPDX-License-Identifier: MIT

package inputdlg

import (
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	i18n "yoshinon/i18n"
	"yoshinon/internal/testutil"
	"yoshinon/internal/tui"
)

func cfgFor(kind Kind) Config {
	return Config{
		Kind:        kind,
		Width:       40,
		Height:      8,
		Message:     "Enter a value",
		Title:       "Input",
		Bgcolor:     "\033[1;48;2;1;2;3m",
		Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor: "\033[1;48;2;10;11;12m",
		Border:      "rounded",
	}
}

func sized(t *testing.T, cfg Config, rows, cols int) Model {
	t.Helper()
	m := NewModel(cfg)
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: cols, Height: rows})
	if cmd != nil {
		t.Fatalf("valid initial window returned cmd")
	}
	return updated.(Model)
}

func apply(m Model, msg tea.Msg) (Model, tea.Cmd) {
	updated, cmd := m.Update(msg)
	return updated.(Model), cmd
}

func keyPress(text string) tea.KeyPressMsg {
	runes := []rune(text)
	var code rune
	if len(runes) > 0 {
		code = runes[0]
	}
	return tea.KeyPressMsg{Code: code, Text: text}
}

func TestNewModelDefaultsAndPalette(t *testing.T) {
	cfg := cfgFor(Normal)
	m := NewModel(cfg)
	if m.focus != 0 || m.input.CharLimit != 36 || m.input.Value() != "" {
		t.Errorf("initial model = focus %d limit %d value %q", m.focus, m.input.CharLimit, m.input.Value())
	}
	if !m.input.Focused() {
		t.Error("text field should start focused")
	}
	if m.palette.Background != tui.Style(cfg.Bgcolor) || m.palette.Box != tui.Style(cfg.Boxcolor) ||
		m.palette.Cursor != tui.Style(cfg.Cursorcolor) {
		t.Errorf("palette overrides not applied: %+v", m.palette)
	}
	if m.StartupTooSmall() || m.Cancelled() || m.ExitCode() != 0 || m.Value() != "" {
		t.Errorf("unexpected initial state")
	}

	cfg.MaxInput = 3
	if got := NewModel(cfg).input.CharLimit; got != 3 {
		t.Errorf("max input CharLimit = %d, want 3", got)
	}
	cfg.MaxInput = 0
	cfg.Width = 4
	if got := NewModel(cfg).input.CharLimit; got != 0 {
		t.Errorf("narrow CharLimit = %d, want 0", got)
	}
}

func TestButtonsAndNook(t *testing.T) {
	cfg := cfgFor(Normal)
	if got := NewModel(cfg).buttonLabels(); len(got) != 2 || got[0] != "<OK>" || got[1] != "<Cancel>" {
		t.Errorf("default labels = %v", got)
	}
	cfg.NoOK = true
	if got := NewModel(cfg).buttonLabels(); len(got) != 1 || got[0] != "<Cancel>" {
		t.Errorf("nook labels = %v", got)
	}
	cfg.ExtraButton = true
	cfg.ExtraLabel = "More"
	if got := NewModel(cfg).buttonLabels(); len(got) != 2 || got[0] != "<More>" || got[1] != "<Cancel>" {
		t.Errorf("nook+extra labels = %v", got)
	}
	cfg.NoCancel = true
	if got := NewModel(cfg).buttonLabels(); len(got) != 1 || got[0] != "<More>" {
		t.Errorf("nook+extra+no-cancel labels = %v", got)
	}

	cfg = cfgFor(Normal)
	cfg.NoOK = true
	cfg.NoCancel = true
	if got := NewModel(cfg).buttonLabels(); len(got) != 1 || got[0] != "<OK>" {
		t.Errorf("nook+no-cancel should keep OK: %v", got)
	}
	cfg = cfgFor(Password)
	cfg.NoOK = true
	if got := NewModel(cfg).buttonLabels(); len(got) != 2 || got[0] != "<OK>" {
		t.Errorf("passwordbox should always keep OK: %v", got)
	}
	cfg = cfgFor(Normal)
	cfg.OKLabel = "Save"
	cfg.CancelLabel = "Back"
	cfg.ExtraButton = true
	cfg.ExtraLabel = "Help"
	cfg.NoCancel = true
	if got := NewModel(cfg).buttonLabels(); len(got) != 2 || got[0] != "<Save>" || got[1] != "<Help>" {
		t.Errorf("custom labels = %v", got)
	}
}

func TestInitialFocusAndExitCodes(t *testing.T) {
	tests := []struct {
		name       string
		adjust     func(*Config)
		wantFocus  int
		wantCode   int
		wantLabels int
	}{
		{"default", func(*Config) {}, 0, 0, 2},
		{"defaultno", func(c *Config) { c.DefaultNo = true }, 2, 1, 2},
		{"defaultno no-cancel", func(c *Config) { c.DefaultNo = true; c.NoCancel = true }, 1, 0, 1},
		{"default button ok", func(c *Config) { c.DefaultButton = "yes" }, 1, 0, 2},
		{"default button cancel", func(c *Config) { c.DefaultButton = "no" }, 2, 1, 2},
		{"default button extra", func(c *Config) { c.DefaultButton = "extra"; c.ExtraButton = true }, 2, 3, 3},
		{"default button missing extra", func(c *Config) { c.DefaultButton = "extra" }, 1, 0, 2},
		{"default button help", func(c *Config) { c.DefaultButton = "help" }, 1, 0, 2},
		{"default cancel hidden", func(c *Config) { c.DefaultButton = "cancel"; c.NoCancel = true }, 1, 0, 1},
		{"nook ok fallback cancel", func(c *Config) { c.NoOK = true; c.DefaultButton = "ok" }, 1, 1, 1},
		{"nook ok fallback extra", func(c *Config) { c.NoOK = true; c.ExtraButton = true; c.DefaultButton = "ok" }, 1, 3, 2},
		{"nook no-cancel keeps ok", func(c *Config) { c.NoOK = true; c.NoCancel = true; c.DefaultButton = "ok" }, 1, 0, 1},
		{"password defaultno", func(c *Config) { c.Kind = Password; c.DefaultNo = true }, 2, 1, 2},
		{"password extra", func(c *Config) { c.Kind = Password; c.ExtraButton = true; c.DefaultButton = "extra" }, 2, 3, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := cfgFor(Normal)
			tc.adjust(&cfg)
			m := NewModel(cfg)
			if m.focus != tc.wantFocus {
				t.Errorf("focus = %d, want %d", m.focus, tc.wantFocus)
			}
			if len(m.buttons()) != tc.wantLabels {
				t.Errorf("button count = %d, want %d", len(m.buttons()), tc.wantLabels)
			}
			if got := m.ExitCode(); got != tc.wantCode {
				t.Errorf("exit code = %d, want %d", got, tc.wantCode)
			}
			if tc.wantCode != 0 && tc.wantCode != 3 && m.Value() != "" {
				t.Errorf("value on exit %d = %q, want empty", tc.wantCode, m.Value())
			}
		})
	}
}

func TestTypingPasteUnicodeAndMaxInput(t *testing.T) {
	cfg := cfgFor(Normal)
	cfg.MaxInput = 3
	m := sized(t, cfg, 24, 80)
	m, _ = apply(m, keyPress("abcdef"))
	if got := m.input.Value(); got != "abc" {
		t.Fatalf("typed value = %q, want abc", got)
	}
	m, _ = apply(m, tea.PasteMsg{Content: "zzz"})
	if got := m.input.Value(); got != "abc" {
		t.Fatalf("paste past max input = %q", got)
	}
	m, _ = apply(m, testutil.Key(tea.KeyBackspace))
	m, _ = apply(m, tea.PasteMsg{Content: "12345"})
	if got := m.input.Value(); got != "ab1" {
		t.Fatalf("paste after delete = %q, want ab1", got)
	}

	// Repeated key presses are processed as normal presses.
	m = sized(t, cfgFor(Normal), 24, 80)
	repeat := tea.KeyPressMsg{Code: 'a', Text: "a", IsRepeat: true}
	m, _ = apply(m, repeat)
	if got := m.input.Value(); got != "a" {
		t.Errorf("repeat key value = %q, want a", got)
	}
	// Key release events are ignored completely.
	before := m.timeoutSeq
	m, cmd := apply(m, tea.KeyReleaseMsg{Code: 'b', Text: "b"})
	if m.input.Value() != "a" || m.timeoutSeq != before || cmd != nil {
		t.Errorf("key release changed state: value=%q seq=%d cmd=%v", m.input.Value(), m.timeoutSeq, cmd)
	}

	// CJK input uses display widths for rendering and cursor placement.
	m = sized(t, cfgFor(Normal), 24, 80)
	m, _ = apply(m, keyPress("你好"))
	if got := m.input.Value(); got != "你好" {
		t.Fatalf("CJK value = %q", got)
	}
	field := m.fieldRect(mustFrame(t, m))
	text, offset := m.fieldDisplay(field.Width)
	if text != "你好" || offset != 4 {
		t.Errorf("CJK display = %q offset %d, want 你好 and 4", text, offset)
	}
	cur := m.View().Cursor
	if cur == nil || cur.X != field.X+4 || cur.Y != field.Y {
		t.Errorf("CJK cursor = %#v, want (%d,%d)", cur, field.X+4, field.Y)
	}

	// Password masking counts runes, preserving 1.x CJK masking.
	pw := sized(t, cfgFor(Password), 24, 80)
	pw, _ = apply(pw, tea.PasteMsg{Content: "你好"})
	if got := pw.input.Value(); got != "你好" {
		t.Fatalf("password value = %q", got)
	}
	field = pw.fieldRect(mustFrame(t, pw))
	text, offset = pw.fieldDisplay(field.Width)
	if text != "**" || offset != 2 {
		t.Errorf("password display = %q offset %d, want ** and 2", text, offset)
	}
	if strings.Contains(pw.content(), "你好") {
		t.Error("password content leaked the typed value")
	}
	if cur := pw.View().Cursor; cur == nil || cur.X != field.X+2 || cur.Y != field.Y {
		t.Errorf("password cursor = %#v", cur)
	}
}

func TestPasteIgnoredWhileButtonFocused(t *testing.T) {
	m := sized(t, cfgFor(Normal), 24, 80)
	m, _ = apply(m, testutil.Key(tea.KeyTab))
	if m.focus == 0 {
		t.Fatal("tab did not move focus to a button")
	}
	m, cmd := apply(m, tea.PasteMsg{Content: "secret"})
	if m.input.Value() != "" || cmd != nil {
		t.Errorf("paste on button: value=%q cmd=%v", m.input.Value(), cmd)
	}
}

func TestFieldDisplayClippingAndWideRunes(t *testing.T) {
	m := NewModel(cfgFor(Normal))
	m.input.CharLimit = 0
	m.input.SetValue(strings.Repeat("a", 50))
	text, offset := m.fieldDisplay(38)
	if tui.Width(text) != 37 || offset != 37 || text != strings.Repeat("a", 37) {
		t.Errorf("long ascii display width=%d offset=%d len=%d", tui.Width(text), offset, len(text))
	}

	m = NewModel(cfgFor(Normal))
	m.input.CharLimit = 0
	m.input.SetValue("你好世界")
	m.input.CursorEnd()
	text, offset = m.fieldDisplay(5)
	if text != "世界" || tui.Width(text) != 4 || offset != 4 {
		t.Errorf("wide rune clipping = %q width %d offset %d", text, tui.Width(text), offset)
	}
	m.input.SetCursor(1)
	text, offset = m.fieldDisplay(5)
	if text != "你好" || offset != 2 {
		t.Errorf("wide cursor mid-text = %q offset %d", text, offset)
	}
	m.input.SetCursor(0)
	text, offset = m.fieldDisplay(5)
	if text != "你好" || tui.Width(text) != 4 || offset != 0 {
		t.Errorf("wide cursor start = %q width %d offset %d", text, tui.Width(text), offset)
	}
	text, offset = m.fieldDisplay(6)
	if text != "你好世" || tui.Width(text) != 6 || offset != 0 {
		t.Errorf("wide cursor full width = %q width %d offset %d", text, tui.Width(text), offset)
	}
	if text, offset := m.fieldDisplay(0); text != "" || offset != 0 {
		t.Errorf("zero width display = %q %d", text, offset)
	}

	// Password masking scrolls one mask cell per rune.
	pw := NewModel(cfgFor(Password))
	pw.input.SetValue("你好")
	pw.input.CursorEnd()
	text, offset = pw.fieldDisplay(2)
	if text != "*" || offset != 1 {
		t.Errorf("password clipping = %q offset %d", text, offset)
	}
}

func TestFirstResizeRefitsInitialValue(t *testing.T) {
	cfg := cfgFor(Normal)
	cfg.Width = 80
	cfg.Init = strings.Repeat("x", 30)
	m := NewModel(cfg)
	if got := len([]rune(m.input.Value())); got != 30 {
		t.Fatalf("pre-resize initial value length = %d", got)
	}
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 20, Height: 10})
	if cmd != nil {
		t.Fatalf("resize returned cmd %v", cmd)
	}
	m = updated.(Model)
	if got := len([]rune(m.input.Value())); got != 12 {
		t.Errorf("fitted initial value length = %d, want 12", got)
	}
	if m.input.CharLimit != 12 || m.input.Width() != 13 {
		t.Errorf("fitted input limit=%d width=%d, want 12/13", m.input.CharLimit, m.input.Width())
	}

	cfg = cfgFor(Normal)
	cfg.Width = 80
	cfg.Init = strings.Repeat("y", 30)
	cfg.MaxInput = 20
	m = NewModel(cfg)
	if got := len([]rune(m.input.Value())); got != 20 {
		t.Fatalf("max-input initial value length = %d, want 20", got)
	}
	updated, _ = m.Update(tea.WindowSizeMsg{Width: 20, Height: 10})
	m = updated.(Model)
	if got := len([]rune(m.input.Value())); got != 20 {
		t.Errorf("max-input fitted value length = %d, want 20", got)
	}
	if m.input.CharLimit != 20 {
		t.Errorf("max-input fitted CharLimit = %d, want 20", m.input.CharLimit)
	}
}

func TestFocusNavigationAndKeys(t *testing.T) {
	cfg := cfgFor(Normal)
	cfg.ExtraButton = true
	m := sized(t, cfg, 24, 80)

	// Tab cycles field -> OK -> Extra -> Cancel -> field.
	for _, want := range []int{1, 2, 3, 0} {
		m, _ = apply(m, testutil.Key(tea.KeyTab))
		if m.focus != want {
			t.Errorf("tab focus = %d, want %d", m.focus, want)
		}
	}
	m, _ = apply(m, testutil.ShiftTabKey())
	if m.focus != 3 {
		t.Errorf("shift+tab wrap focus = %d, want 3", m.focus)
	}
	// Arrows move between buttons only when ExtraButton is configured.
	m, _ = apply(m, testutil.Key(tea.KeyLeft))
	if m.focus != 2 {
		t.Errorf("left focus = %d, want 2", m.focus)
	}
	m, _ = apply(m, testutil.Key(tea.KeyLeft))
	if m.focus != 1 {
		t.Errorf("left focus = %d, want 1", m.focus)
	}
	m, _ = apply(m, testutil.Key(tea.KeyLeft))
	if m.focus != 1 {
		t.Errorf("left clamp focus = %d, want 1", m.focus)
	}
	m, _ = apply(m, testutil.Key(tea.KeyDown))
	if m.focus != 2 {
		t.Errorf("down focus = %d, want 2", m.focus)
	}
	m, _ = apply(m, testutil.Key(tea.KeyRight))
	if m.focus != 3 {
		t.Errorf("right focus = %d, want 3", m.focus)
	}
	m, _ = apply(m, testutil.Key(tea.KeyUp))
	if m.focus != 2 {
		t.Errorf("up focus = %d, want 2", m.focus)
	}

	// Typing on buttons is ignored.
	m, _ = apply(m, keyPress("x"))
	if m.input.Value() != "" {
		t.Errorf("button focus accepted text %q", m.input.Value())
	}
	// Without the extra button, arrows do nothing on buttons.
	plain := sized(t, cfgFor(Normal), 24, 80)
	plain, _ = apply(plain, testutil.Key(tea.KeyTab))
	plain, _ = apply(plain, testutil.Key(tea.KeyRight))
	if plain.focus != 1 {
		t.Errorf("arrow without extra button changed focus to %d", plain.focus)
	}
	// Arrows on the field edit the text cursor.
	plain, _ = apply(plain, testutil.ShiftTabKey())
	if plain.focus != 0 {
		t.Fatalf("shift+tab did not return to field: %d", plain.focus)
	}
	plain, _ = apply(plain, keyPress("ab"))
	plain, _ = apply(plain, testutil.Key(tea.KeyLeft))
	if plain.input.Position() != 1 {
		t.Errorf("left on field moved to %d, want 1", plain.input.Position())
	}
	plain, _ = apply(plain, testutil.Key(tea.KeyUp))
	if plain.focus != 0 {
		t.Errorf("up on field changed focus to %d", plain.focus)
	}
}

func TestEnterEscapeAndTimeoutResults(t *testing.T) {
	m := sized(t, cfgFor(Normal), 24, 80)
	m, _ = apply(m, keyPress("value"))
	m, cmd := apply(m, testutil.Key(tea.KeyEnter))
	if cmd == nil || m.ExitCode() != 0 || m.Value() != "value" || m.Cancelled() {
		t.Errorf("enter on field: cmd=%v code=%d value=%q cancelled=%v", cmd, m.ExitCode(), m.Value(), m.Cancelled())
	}
	// Enter on OK also returns the edited value.
	m, _ = apply(m, testutil.Key(tea.KeyTab))
	m, cmd = apply(m, testutil.Key(tea.KeyEnter))
	if cmd == nil || m.ExitCode() != 0 || m.Value() != "value" {
		t.Errorf("enter on OK: cmd=%v code=%d value=%q", cmd, m.ExitCode(), m.Value())
	}
	// Enter on Extra returns code 3 with the value.
	m = sized(t, func() Config { c := cfgFor(Normal); c.ExtraButton = true; return c }(), 24, 80)
	m, _ = apply(m, keyPress("val"))
	m, _ = apply(m, testutil.Key(tea.KeyTab))
	m, _ = apply(m, testutil.Key(tea.KeyTab))
	m, cmd = apply(m, testutil.Key(tea.KeyEnter))
	if cmd == nil || m.ExitCode() != 3 || m.Value() != "val" {
		t.Errorf("enter on extra: cmd=%v code=%d value=%q", cmd, m.ExitCode(), m.Value())
	}
	// Enter on Cancel returns code 1 and an empty result.
	m = sized(t, cfgFor(Normal), 24, 80)
	m, _ = apply(m, keyPress("val"))
	m, _ = apply(m, testutil.Key(tea.KeyTab))
	m, _ = apply(m, testutil.Key(tea.KeyTab))
	m, cmd = apply(m, testutil.Key(tea.KeyEnter))
	if cmd == nil || m.ExitCode() != 1 || m.Value() != "" {
		t.Errorf("enter on cancel: cmd=%v code=%d value=%q", cmd, m.ExitCode(), m.Value())
	}
	for _, key := range []tea.KeyMsg{testutil.Key(tea.KeyEsc), testutil.CtrlKey('c')} {
		m = sized(t, cfgFor(Normal), 24, 80)
		m, cmd = apply(m, key)
		if cmd == nil || !m.Cancelled() || m.ExitCode() != 255 || m.Value() != "" {
			t.Errorf("key %v cancel: cmd=%v cancelled=%v code=%d value=%q", key, cmd, m.Cancelled(), m.ExitCode(), m.Value())
		}
	}
}

func TestTimeoutResetOnInput(t *testing.T) {
	cfg := cfgFor(Normal)
	cfg.Timeout = 5
	m := NewModel(cfg)
	if cmd := m.Init(); cmd == nil {
		t.Fatal("Init with timeout returned nil")
	}
	m = sized(t, cfg, 24, 80)
	m, cmd := apply(m, tui.TimeoutMsg{Seq: 0})
	if cmd == nil || !m.Cancelled() || m.ExitCode() != 255 {
		t.Errorf("timeout did not cancel: cmd=%v cancelled=%v", cmd, m.Cancelled())
	}

	m = sized(t, cfg, 24, 80)
	m, cmd = apply(m, keyPress("x"))
	if m.timeoutSeq != 1 || cmd == nil {
		t.Errorf("typing reset: seq=%d cmd=%v", m.timeoutSeq, cmd)
	}
	m, cmd = apply(m, tui.TimeoutMsg{Seq: 0})
	if m.Cancelled() || cmd != nil {
		t.Errorf("stale timeout accepted: cancelled=%v cmd=%v", m.Cancelled(), cmd)
	}
	m, _ = apply(m, tea.PasteMsg{Content: "y"})
	if m.timeoutSeq != 2 {
		t.Errorf("paste seq = %d, want 2", m.timeoutSeq)
	}
	m, cmd = apply(m, tui.TimeoutMsg{Seq: 1})
	if m.Cancelled() || cmd != nil {
		t.Errorf("stale paste timeout accepted: cancelled=%v cmd=%v", m.Cancelled(), cmd)
	}
	m, _ = apply(m, tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
	if m.timeoutSeq != 3 {
		t.Errorf("mouse click seq = %d, want 3", m.timeoutSeq)
	}
	m, cmd = apply(m, tui.TimeoutMsg{Seq: 3})
	if cmd == nil || !m.Cancelled() {
		t.Errorf("current timeout not accepted: cmd=%v cancelled=%v", cmd, m.Cancelled())
	}
}

func TestViewGeometryCursorAndResize(t *testing.T) {
	m := NewModel(cfgFor(Normal))
	if m.View().Cursor != nil {
		t.Error("cursor should be hidden before the first WindowSizeMsg")
	}
	m = sized(t, cfgFor(Normal), 24, 80)
	v := m.View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeCellMotion || !v.KeyboardEnhancements.ReportEventTypes {
		t.Errorf("view metadata = alt:%v mouse:%v keyboard:%+v", v.AltScreen, v.MouseMode, v.KeyboardEnhancements)
	}
	field := m.fieldRect(mustFrame(t, m))
	if field != (tui.Rect{X: 22, Y: 13, Width: 38, Height: 1}) {
		t.Errorf("field rect = %s", field)
	}
	if v.Cursor == nil || v.Cursor.X != field.X || v.Cursor.Y != field.Y {
		t.Errorf("initial cursor = %#v, want (%d,%d)", v.Cursor, field.X, field.Y)
	}
	if v.Cursor.Color != (color.RGBA{R: 10, G: 11, B: 12, A: 255}) {
		t.Errorf("cursor color = %#v", v.Cursor.Color)
	}
	for _, want := range []string{"Enter a value", "Input", "<OK>", "<Cancel>", "╭"} {
		if !strings.Contains(m.content(), want) {
			t.Errorf("content missing %q", want)
		}
	}

	// Cursor hides when focus moves to a button.
	m, _ = apply(m, testutil.Key(tea.KeyTab))
	if m.View().Cursor != nil {
		t.Error("cursor should hide when a button is focused")
	}
	m, _ = apply(m, testutil.ShiftTabKey())
	if m.View().Cursor == nil {
		t.Error("cursor should return when the field regains focus")
	}

	// Runtime shrink shows the localized notice and disables cursor/hits.
	m, cmd := apply(m, tea.WindowSizeMsg{Width: 19, Height: 8})
	if cmd != nil || m.StartupTooSmall() {
		t.Errorf("runtime shrink cmd=%v startupTooSmall=%v", cmd, m.StartupTooSmall())
	}
	if got := m.content(); !strings.Contains(got, "window is too") || !strings.Contains(got, "small!") {
		t.Errorf("too-small content missing %q: %q", i18n.T(i18n.MsgWindowSmall), got)
	}
	if m.View().Cursor != nil {
		t.Error("cursor visible while too small")
	}
	if _, cmd := apply(m, tea.MouseClickMsg{Button: tea.MouseLeft, X: field.X + 1, Y: field.Y}); cmd != nil {
		t.Error("field click while too small was accepted")
	}
	m, _ = apply(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if !strings.Contains(m.content(), "Enter a value") || m.View().Cursor == nil {
		t.Error("dialog did not restore after growing")
	}

	noMouse := cfgFor(Normal)
	noMouse.NoMouse = true
	if got := sized(t, noMouse, 24, 80).View().MouseMode; got != tea.MouseModeNone {
		t.Errorf("NoMouse view mode = %v", got)
	}
}

func mustFrame(t *testing.T, m Model) tui.Frame {
	t.Helper()
	frame, ok := m.frame()
	if !ok {
		t.Fatal("model frame unavailable")
	}
	return frame
}

func TestStartupTooSmall(t *testing.T) {
	m := NewModel(cfgFor(Normal))
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 19, Height: 8})
	got := updated.(Model)
	if cmd == nil || !got.StartupTooSmall() {
		t.Errorf("startup too small: cmd=%v tooSmall=%v", cmd, got.StartupTooSmall())
	}
	if got.View().Cursor != nil {
		t.Error("cursor shown for startup too-small")
	}
}

func TestMouseFieldButtonFocusAndNoMouse(t *testing.T) {
	m := sized(t, cfgFor(Normal), 24, 80)
	frame := mustFrame(t, m)
	field := m.fieldRect(frame)
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.buttonLabels())
	if len(row.Labels) != 2 || row.Labels[0].Label != "<OK>" || row.Labels[1].Label != "<Cancel>" {
		t.Fatalf("button row = %+v", row)
	}
	okRect, cancelRect := row.Labels[0].Rect, row.Labels[1].Rect
	if okRect.Y != 15 || cancelRect.Y != 15 || cancelRect.X != 52 {
		t.Errorf("button geometry ok=%s cancel=%s", okRect, cancelRect)
	}

	// Clicking the field returns focus from Cancel.
	m, _ = apply(m, tea.MouseClickMsg{Button: tea.MouseLeft, X: cancelRect.X + 1, Y: cancelRect.Y})
	if m.focus != 2 || m.ExitCode() != 1 || m.Cancelled() {
		t.Errorf("cancel click focus=%d code=%d", m.focus, m.ExitCode())
	}
	if m.input.Focused() {
		t.Error("input should blur when a button gains focus")
	}
	m, cmd := apply(m, tea.MouseClickMsg{Button: tea.MouseLeft, X: field.X + 1, Y: field.Y})
	if m.focus != 0 || !m.input.Focused() || cmd != nil {
		t.Errorf("field click focus=%d focused=%v cmd=%v", m.focus, m.input.Focused(), cmd)
	}
	// Clicking OK focuses it; double-click confirms.
	m, cmd = apply(m, tea.MouseClickMsg{Button: tea.MouseLeft, X: okRect.X + 1, Y: okRect.Y})
	if m.focus != 1 || m.ExitCode() != 0 || cmd != nil {
		t.Errorf("OK click focus=%d code=%d cmd=%v", m.focus, m.ExitCode(), cmd)
	}
	m, cmd = apply(m, tea.MouseClickMsg{Button: tea.MouseLeft, X: okRect.X + 1, Y: okRect.Y})
	if cmd == nil {
		t.Error("double click OK did not quit")
	}
	// Clicking outside does not change focus; right clicks are ignored.
	m = sized(t, cfgFor(Normal), 24, 80)
	m, _ = apply(m, testutil.Key(tea.KeyTab))
	m, cmd = apply(m, tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
	if m.focus != 1 || cmd != nil {
		t.Errorf("outside click focus=%d cmd=%v", m.focus, cmd)
	}
	m, cmd = apply(m, tea.MouseClickMsg{Button: tea.MouseRight, X: field.X + 1, Y: field.Y})
	if m.focus != 1 || cmd != nil {
		t.Errorf("right click focus=%d cmd=%v", m.focus, cmd)
	}

	// --no-mouse ignores clicks.
	noMouseCfg := cfgFor(Normal)
	noMouseCfg.NoMouse = true
	nm := sized(t, noMouseCfg, 24, 80)
	nm, cmd = apply(nm, tea.MouseClickMsg{Button: tea.MouseLeft, X: cancelRect.X + 1, Y: cancelRect.Y})
	if nm.focus != 0 || cmd != nil {
		t.Errorf("no-mouse click focus=%d cmd=%v", nm.focus, cmd)
	}
}

func TestNoColorCursorKeepsDefaultColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	cfg := Config{Width: 40, Height: 8, Message: "M"}
	m := sized(t, cfg, 24, 80)
	v := m.View()
	if v.Cursor == nil || v.Cursor.Color != nil {
		t.Errorf("NO_COLOR cursor = %#v, want non-nil with nil color", v.Cursor)
	}
	if strings.Contains(m.content(), "38;2") || strings.Contains(m.content(), "48;2") {
		t.Errorf("NO_COLOR content has true-color escapes: %q", m.content())
	}
}

func TestMessageTabStaysInViewContent(t *testing.T) {
	cfg := cfgFor(Normal)
	cfg.Message = "a\tb"
	m := sized(t, cfg, 24, 80)
	if !strings.Contains(m.View().Content, "a\tb") {
		t.Errorf("View.Content lost the raw message tab: %q", m.View().Content)
	}
}

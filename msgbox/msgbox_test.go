// SPDX-License-Identifier: MIT
package msgbox

import (
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
	"yoshinon/internal/tui"
)

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

func plain(s string) string { return ansiRE.ReplaceAllString(s, "") }

func baseConfig() Msgbox_config {
	return Msgbox_config{
		Height: 10, Width: 40, Message: "Hello, world", Title: "Title",
		Border:      "rounded",
		Bgcolor:     "\033[1;48;2;1;2;3m",
		Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor: "\033[1;48;2;10;11;12m",
	}
}

func sized(t *testing.T, cfg Msgbox_config, width, height int) Model {
	t.Helper()
	m := NewModel(cfg)
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	if cmd != nil {
		t.Fatalf("valid initial size returned cmd %v", cmd)
	}
	return updated.(Model)
}

func buttonRow(m Model) tui.ButtonRow {
	frame, _ := m.frame()
	return tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.buttonLabels())
}

func TestUpdateKeys(t *testing.T) {
	cfg := baseConfig()
	tests := []struct {
		name      string
		key       tea.KeyMsg
		cancelled bool
		quit      bool
	}{
		{"enter", testutil.Key(tea.KeyEnter), false, true},
		{"escape", testutil.Key(tea.KeyEsc), true, true},
		{"ctrl+c", testutil.CtrlKey('c'), true, true},
		{"other key", testutil.KeyText("x"), false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			updated, cmd := NewModel(cfg).Update(test.key)
			got := updated.(Model)
			if got.Cancelled() != test.cancelled {
				t.Errorf("Cancelled = %v, want %v", got.Cancelled(), test.cancelled)
			}
			if (cmd != nil) != test.quit {
				t.Errorf("quit command = %v, want %v", cmd != nil, test.quit)
			}
		})
	}
}

func TestViewContentAndMetadata(t *testing.T) {
	cfg := baseConfig()
	cfg.OKLabel = "Got it"
	m := sized(t, cfg, 80, 24)
	v := m.View()
	for _, want := range []string{"Hello, world", "Title", "<Got it>", "48;2;4;5;6", "48;2;1;2;3", "48;2;10;11;12"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("View content does not contain %q", want)
		}
	}
	if !v.AltScreen {
		t.Error("msgbox View.AltScreen = false, want true")
	}
	if v.MouseMode != tea.MouseModeCellMotion {
		t.Errorf("View.MouseMode = %v, want cell motion", v.MouseMode)
	}
	cfg.NoMouse = true
	if got := sized(t, cfg, 80, 24).View().MouseMode; got != tea.MouseModeNone {
		t.Errorf("no-mouse View.MouseMode = %v, want none", got)
	}
}

func TestInitAndTimeoutReset(t *testing.T) {
	if cmd := NewModel(Msgbox_config{Timeout: 0}).Init(); cmd != nil {
		t.Errorf("disabled timeout Init = %v, want nil", cmd)
	}
	if cmd := NewModel(Msgbox_config{Timeout: 2}).Init(); cmd == nil {
		t.Error("enabled timeout Init returned nil")
	}
	m := NewModel(Msgbox_config{Timeout: 5})
	updated, cmd := m.Update(testutil.KeyText("x"))
	got := updated.(Model)
	if cmd == nil || got.timeoutSeq != 1 {
		t.Fatalf("key did not reschedule timeout: seq=%d cmd=%v", got.timeoutSeq, cmd)
	}
	updated, cmd = got.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if updated.(Model).timeoutSeq != 1 || cmd != nil {
		t.Errorf("resize changed timeout: %+v cmd=%v", updated.(Model), cmd)
	}
	updated, cmd = updated.(Model).Update(tui.TimeoutMsg{Seq: 0})
	if updated.(Model).Cancelled() || cmd != nil {
		t.Errorf("stale timeout was not ignored: %+v cmd=%v", updated.(Model), cmd)
	}
	updated, cmd = updated.(Model).Update(tui.TimeoutMsg{Seq: 1})
	if got := updated.(Model); !got.Cancelled() || cmd == nil || got.ExitCode() != 255 {
		t.Errorf("current timeout = %+v cmd=%v exit=%d", got, cmd, got.ExitCode())
	}
}

func TestFocusAndExtraButton(t *testing.T) {
	cfg := baseConfig()
	cfg.ExtraButton = true
	cfg.ExtraLabel = "More"
	m := NewModel(cfg)
	if m.buttonCount() != 2 || len(m.buttonLabels()) != 2 {
		t.Fatalf("extra button labels/count = %d/%d", len(m.buttonLabels()), m.buttonCount())
	}
	if got := NewModel(baseConfig()).buttonCount(); got != 1 {
		t.Errorf("buttonCount without extra = %d, want 1", got)
	}
	tests := []struct {
		name  string
		start int
		key   tea.KeyMsg
		want  int
	}{
		{"right", 0, testutil.Key(tea.KeyRight), 1},
		{"right at end", 1, testutil.Key(tea.KeyRight), 1},
		{"left", 1, testutil.Key(tea.KeyLeft), 0},
		{"left at start", 0, testutil.Key(tea.KeyLeft), 0},
		{"tab", 0, testutil.Key(tea.KeyTab), 1},
		{"tab wraps", 1, testutil.Key(tea.KeyTab), 0},
		{"shift+tab", 0, testutil.ShiftTabKey(), 1},
		{"down", 0, testutil.Key(tea.KeyDown), 1},
		{"up", 1, testutil.Key(tea.KeyUp), 0},
		{"other", 0, testutil.KeyText("x"), 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := NewModel(cfg)
			model.status = test.start
			updated, cmd := model.Update(test.key)
			if got := updated.(Model); got.status != test.want {
				t.Errorf("status = %d, want %d", got.status, test.want)
			}
			if cmd != nil {
				t.Errorf("unexpected command: %v", cmd)
			}
		})
	}
	v := sized(t, cfg, 80, 24).View()
	for _, want := range []string{"<OK>", "<More>"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("extra View does not contain %q", want)
		}
	}
	cfg.ExtraButton = false
	if strings.Contains(sized(t, cfg, 80, 24).View().Content, "<More>") {
		t.Error("extra label rendered without ExtraButton")
	}
}

func TestExitCodesAndDefaults(t *testing.T) {
	cfg := baseConfig()
	cfg.ExtraButton = true
	for status, want := range map[int]int{0: 0, 1: 3, 2: 3} {
		m := NewModel(cfg)
		m.status = status
		if got := m.ExitCode(); got != want {
			t.Errorf("status %d: ExitCode = %d, want %d", status, got, want)
		}
	}
	m := NewModel(cfg)
	m.cancelled = true
	if got := m.ExitCode(); got != 255 {
		t.Errorf("cancelled ExitCode = %d, want 255", got)
	}
	if got := NewModel(baseConfig()).ExitCode(); got != 0 {
		t.Errorf("OK ExitCode = %d, want 0", got)
	}

	tests := []struct {
		name  string
		setup func(*Msgbox_config)
		want  int
	}{
		{"default", func(*Msgbox_config) {}, 0},
		{"defaultno", func(c *Msgbox_config) { c.DefaultNo = true }, 0},
		{"ok", func(c *Msgbox_config) { c.DefaultButton = "ok" }, 0},
		{"yes", func(c *Msgbox_config) { c.DefaultButton = "yes" }, 0},
		{"cancel without button", func(c *Msgbox_config) { c.DefaultButton = "cancel" }, 0},
		{"no without button", func(c *Msgbox_config) { c.DefaultButton = "no" }, 0},
		{"extra without button", func(c *Msgbox_config) { c.DefaultButton = "extra" }, 0},
		{"extra with button", func(c *Msgbox_config) { c.DefaultButton = "extra"; c.ExtraButton = true }, 1},
		{"help without button", func(c *Msgbox_config) { c.DefaultButton = "help" }, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := baseConfig()
			test.setup(&cfg)
			if got := NewModel(cfg).status; got != test.want {
				t.Errorf("status = %d, want %d", got, test.want)
			}
		})
	}
}

func TestMouseClickAndDoubleClick(t *testing.T) {
	cfg := baseConfig()
	cfg.ExtraButton = true
	cfg.ExtraLabel = "More"
	cfg.Timeout = 5
	m := sized(t, cfg, 80, 24)
	now := time.Unix(100, 0)
	m.clicks.Now = func() time.Time { return now }
	row := buttonRow(m)
	if len(row.Labels) != 2 {
		t.Fatalf("button row labels = %d, want 2", len(row.Labels))
	}
	click := func(idx int) tea.MouseClickMsg {
		r := row.Labels[idx].Rect
		return tea.MouseClickMsg{Button: tea.MouseLeft, X: r.X + r.Width/2, Y: r.Y}
	}
	extraClick := click(1)
	okClick := click(0)

	updated, cmd := m.Update(extraClick)
	got := updated.(Model)
	if got.status != 1 || cmd == nil || got.timeoutSeq != 1 {
		t.Errorf("first Extra click = status %d cmd %v seq %d", got.status, cmd, got.timeoutSeq)
	}
	updated, cmd = got.Update(tea.MouseClickMsg{Button: tea.MouseRight, X: extraClick.X, Y: extraClick.Y})
	if updated.(Model).status != 1 || cmd != nil {
		t.Errorf("right click changed model: %+v cmd=%v", updated.(Model), cmd)
	}
	updated, cmd = got.Update(okClick)
	if got := updated.(Model); got.status != 0 || cmd == nil {
		t.Errorf("OK click = status %d cmd %v", got.status, cmd)
	}
	// Same cell within the double-click window quits with Extra selected.
	updated, cmd = got.Update(extraClick)
	got = updated.(Model)
	now = now.Add(100 * time.Millisecond)
	updated, cmd = got.Update(extraClick)
	got = updated.(Model)
	if got.status != 1 || cmd == nil || got.ExitCode() != 3 {
		t.Errorf("double click Extra = %+v cmd %v exit=%d", got, cmd, got.ExitCode())
	}
	// A second click after the interval is only another single click.
	slowCfg := cfg
	slowCfg.Timeout = 0
	slow := sized(t, slowCfg, 80, 24)
	slow.clicks.Now = func() time.Time { return now }
	first, cmd := slow.Update(okClick)
	if cmd != nil {
		t.Errorf("slow first click cmd = %v", cmd)
	}
	now = now.Add(600 * time.Millisecond)
	updated, cmd = first.(Model).Update(okClick)
	if got := updated.(Model); got.status != 0 || got.Cancelled() || cmd != nil {
		t.Errorf("slow second click quit: %+v cmd=%v", got, cmd)
	}
	// --no-mouse ignores clicks completely and does not reset the timer.
	cfg.NoMouse = true
	noMouse := sized(t, cfg, 80, 24)
	updated, cmd = noMouse.Update(extraClick)
	if got := updated.(Model); got.status != 0 || cmd != nil || got.timeoutSeq != 0 {
		t.Errorf("no-mouse click = %+v cmd=%v", got, cmd)
	}
	// Clicks outside the buttons still reset the timeout but do not focus.
	updated, cmd = m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1})
	if got := updated.(Model); got.status != 0 || cmd == nil || got.timeoutSeq != 1 {
		t.Errorf("outside click = %+v cmd=%v", got, cmd)
	}
}

func TestResizeAndTooSmall(t *testing.T) {
	m := NewModel(baseConfig())
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 20, Height: 8})
	got := updated.(Model)
	if cmd == nil || !got.StartupTooSmall() || !strings.Contains(plain(got.View().Content), "window") {
		t.Fatalf("startup small = %+v cmd=%v view=%q", got, cmd, got.View().Content)
	}
	// Infobox exits after its first size and reports small terminals too.
	info := NewInfoboxModel(baseConfig())
	updated, cmd = info.Update(tea.WindowSizeMsg{Width: 20, Height: 8})
	if got := updated.(Model); cmd == nil || !got.StartupTooSmall() {
		t.Errorf("small infobox = %+v cmd=%v", got, cmd)
	}

	m = sized(t, baseConfig(), 80, 24)
	updated, cmd = m.Update(tea.WindowSizeMsg{Width: 20, Height: 8})
	got = updated.(Model)
	if cmd != nil || got.StartupTooSmall() {
		t.Fatalf("runtime shrink quit or flagged startup: %+v cmd=%v", got, cmd)
	}
	smallView := plain(got.View().Content)
	if !strings.Contains(smallView, "window is too small") {
		t.Errorf("runtime shrink view lacks notice: %q", smallView)
	}
	row := buttonRow(m)
	click := tea.MouseClickMsg{Button: tea.MouseLeft, X: row.Labels[0].Rect.X + 1, Y: row.Labels[0].Rect.Y}
	if updated, cmd := got.Update(click); updated.(Model).status != 0 || cmd != nil {
		t.Errorf("hit while too small changed model: %+v cmd=%v", updated.(Model), cmd)
	}
	// Growing back restores the dialog.
	updated, cmd = got.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	got = updated.(Model)
	if cmd != nil || strings.Contains(plain(got.View().Content), "window is too small") {
		t.Errorf("grow did not restore: cmd=%v view=%q", cmd, got.View().Content)
	}
	if !strings.Contains(plain(got.View().Content), "Hello, world") {
		t.Error("restored view lacks message")
	}
}

func TestInfobox(t *testing.T) {
	m := NewInfoboxModel(Msgbox_config{
		Height: 8, Width: 40, Message: "Info message", Title: "Info",
		Border: "double", Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
	})
	if cmd := m.Init(); cmd != nil {
		t.Errorf("Infobox Init = %v, want nil", cmd)
	}
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	got := updated.(Model)
	if cmd == nil {
		t.Error("Infobox did not schedule its post-render quit")
	}
	v := got.View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeNone {
		t.Errorf("Infobox view metadata = alt:%v mouse:%v", v.AltScreen, v.MouseMode)
	}
	updated, cmd = got.Update(infoboxRenderedMsg{})
	got = updated.(Model)
	if cmd == nil {
		t.Error("Infobox did not request quit after rendering")
	}
	v = got.View()
	if v.AltScreen || v.MouseMode != tea.MouseModeNone {
		t.Errorf("persisted Infobox metadata = alt:%v mouse:%v", v.AltScreen, v.MouseMode)
	}
	for _, want := range []string{"Info message", "Info", "╔", "20;21;22", "23;24;25"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("Infobox content lacks %q", want)
		}
	}
	if strings.Contains(v.Content, "<OK>") {
		t.Error("Infobox rendered buttons")
	}
	if updated, cmd := got.Update(testutil.KeyText("x")); cmd != nil || updated.(Model).Cancelled() {
		t.Error("Infobox reacted to key input")
	}
	if updated, cmd := got.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1}); cmd != nil || updated.(Model).status != 0 {
		t.Error("Infobox reacted to mouse input")
	}
}

func TestAutoFitSize(t *testing.T) {
	m := sized(t, Msgbox_config{Height: 20, Width: 80, Message: "Tiny", Title: "Fit"}, 20, 10)
	frame, ok := m.frame()
	if !ok {
		t.Fatal("frame rejected 10x20")
	}
	if frame.Layout.Inner.Width != 16 || frame.Layout.Inner.Height != 6 {
		t.Errorf("fitted inner = %dx%d, want 16x6", frame.Layout.Inner.Width, frame.Layout.Inner.Height)
	}
	for _, want := range []string{"Tiny", "Fit", "<OK>"} {
		if !strings.Contains(plain(m.View().Content), want) {
			t.Errorf("fitted view lacks %q", want)
		}
	}
}

func TestNoColorModelContent(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := sized(t, Msgbox_config{Height: 10, Width: 40, Message: "Plain", Title: "Title"}, 80, 24)
	out := m.View().Content
	if strings.Contains(out, "38;2") || strings.Contains(out, "48;2") {
		t.Errorf("NO_COLOR model emitted true-color SGRs: %q", out)
	}
	if !strings.Contains(out, "\033[7m") || !strings.Contains(plain(out), "Plain") {
		t.Errorf("NO_COLOR model lost focus or text: %q", out)
	}
}

func TestRunMsgboxAndInfobox(t *testing.T) {
	var code int
	out := testutil.RunWithPTYMarker(t, 24, 80, "Function message", "\r", func() {
		code = RunMsgbox(Msgbox_config{Height: 8, Width: 40, Message: "Function message", Title: "Function title"})
	})
	if code != 0 {
		t.Errorf("RunMsgbox OK = %d, want 0", code)
	}
	for _, want := range []string{"Function message", "Function title", "<OK>", "\033[?1049h", "\033[?1049l", "\033[?1002h", "\033[?1006h"} {
		if !strings.Contains(out, want) {
			t.Errorf("RunMsgbox output does not contain %q", want)
		}
	}

	out = testutil.RunWithPTYMarker(t, 24, 80, "Info function", "", func() {
		code = RunInfobox(Msgbox_config{Height: 8, Width: 40, Message: "Info function", Title: "Info"})
	})
	if code != 0 {
		t.Errorf("RunInfobox = %d, want 0", code)
	}
	for _, want := range []string{"Info function", "Info"} {
		if !strings.Contains(out, want) {
			t.Errorf("RunInfobox output does not contain %q", want)
		}
	}
	if strings.Contains(out, "\033[?1002h") {
		t.Errorf("RunInfobox enabled mouse tracking:\n%q", out)
	}

	out = testutil.RunWithPTYMarker(t, 24, 80, "<More>", "\t\r", func() {
		code = RunMsgbox(Msgbox_config{
			Height: 8, Width: 40, Message: "Extra?", Title: "Msgbox",
			ExtraButton: true, ExtraLabel: "More",
		})
	})
	if code != 3 {
		t.Errorf("RunMsgbox Extra = %d, want 3", code)
	}
	for _, want := range []string{"<OK>", "<More>"} {
		if !strings.Contains(out, want) {
			t.Errorf("extra output does not contain %q", want)
		}
	}

	code = -1
	out = testutil.RunWithPTYMarker(t, 24, 80, "Colored", "\r", func() {
		code = RunMsgbox(Msgbox_config{
			Height: 8, Width: 40, Message: "Colored", Title: "Colors",
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m", Border: "double",
		})
	})
	if code != 0 {
		t.Errorf("colored RunMsgbox = %d, want 0", code)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "26;27;28", "╔"} {
		if !strings.Contains(out, want) {
			t.Errorf("colored output does not contain %q", want)
		}
	}

	code = -1
	out = testutil.RunWithPTYMarker(t, 10, 20, "Tiny", "\r", func() {
		code = RunMsgbox(Msgbox_config{Height: 20, Width: 80, Message: "Tiny", Title: "Fit"})
	})
	if code != 0 {
		t.Errorf("auto-fit RunMsgbox = %d, want 0", code)
	}
	for _, want := range []string{"Tiny", "Fit", "<OK>"} {
		if !strings.Contains(out, want) {
			t.Errorf("auto-fit output does not contain %q", want)
		}
	}
}

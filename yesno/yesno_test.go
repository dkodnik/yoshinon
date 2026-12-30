// SPDX-License-Identifier: MIT
package yesno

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

func baseConfig() Yesno_config {
	return Yesno_config{
		Height: 10, Width: 40, Message: "Continue?", Title: "Question",
		Border:      "rounded",
		Bgcolor:     "\033[1;48;2;1;2;3m",
		Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor: "\033[1;48;2;10;11;12m",
	}
}

func sized(t *testing.T, cfg Yesno_config, width, height int) Model {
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

func TestUpdateStatus(t *testing.T) {
	cfg := baseConfig()
	tests := []struct {
		name   string
		start  int
		key    tea.KeyMsg
		status int
	}{
		{"right", 0, testutil.Key(tea.KeyRight), 1},
		{"right at end", 1, testutil.Key(tea.KeyRight), 1},
		{"left", 1, testutil.Key(tea.KeyLeft), 0},
		{"left at start", 0, testutil.Key(tea.KeyLeft), 0},
		{"tab", 0, testutil.Key(tea.KeyTab), 1},
		{"tab back", 1, testutil.Key(tea.KeyTab), 0},
		{"shift+tab", 0, testutil.ShiftTabKey(), 1},
		{"up at start", 0, testutil.Key(tea.KeyUp), 0},
		{"down", 0, testutil.Key(tea.KeyDown), 1},
		{"other", 0, testutil.KeyText("x"), 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			m := NewModel(cfg)
			m.status = test.start
			updated, cmd := m.Update(test.key)
			if got := updated.(Model); got.status != test.status {
				t.Errorf("status = %d, want %d", got.status, test.status)
			}
			if cmd != nil {
				t.Errorf("unexpected command: %v", cmd)
			}
		})
	}
}

func TestUpdateStatusWithExtraButton(t *testing.T) {
	cfg := baseConfig()
	cfg.ExtraButton = true
	cfg.ExtraLabel = "More"
	tests := []struct {
		name   string
		start  int
		key    tea.KeyMsg
		status int
	}{
		{"right", 0, testutil.Key(tea.KeyRight), 1},
		{"right to no", 1, testutil.Key(tea.KeyRight), 2},
		{"right at end", 2, testutil.Key(tea.KeyRight), 2},
		{"left", 2, testutil.Key(tea.KeyLeft), 1},
		{"left at start", 0, testutil.Key(tea.KeyLeft), 0},
		{"tab", 0, testutil.Key(tea.KeyTab), 1},
		{"tab to no", 1, testutil.Key(tea.KeyTab), 2},
		{"tab wraps", 2, testutil.Key(tea.KeyTab), 0},
		{"shift+tab wraps", 0, testutil.ShiftTabKey(), 2},
		{"shift+tab", 2, testutil.ShiftTabKey(), 1},
		{"down", 0, testutil.Key(tea.KeyDown), 1},
		{"up at start", 0, testutil.Key(tea.KeyUp), 0},
		{"other", 1, testutil.KeyText("x"), 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			m := NewModel(cfg)
			m.status = test.start
			updated, cmd := m.Update(test.key)
			if got := updated.(Model); got.status != test.status {
				t.Errorf("status = %d, want %d", got.status, test.status)
			}
			if cmd != nil {
				t.Errorf("unexpected command: %v", cmd)
			}
		})
	}
	if m := NewModel(cfg); m.buttonCount() != 3 || len(m.buttonLabels()) != 3 {
		t.Errorf("extra labels/count = %d/%d, want 3/3", len(m.buttonLabels()), m.buttonCount())
	}
	if m := NewModel(baseConfig()); m.buttonCount() != 2 {
		t.Errorf("buttonCount = %d, want 2", m.buttonCount())
	}
}

func TestUpdateQuit(t *testing.T) {
	for _, test := range []struct {
		name      string
		key       tea.KeyMsg
		cancelled bool
	}{
		{"enter", testutil.Key(tea.KeyEnter), false},
		{"escape", testutil.Key(tea.KeyEsc), true},
		{"ctrl+c", testutil.CtrlKey('c'), true},
	} {
		t.Run(test.name, func(t *testing.T) {
			updated, cmd := NewModel(baseConfig()).Update(test.key)
			got := updated.(Model)
			if cmd == nil {
				t.Error("expected quit command")
			}
			if got.Cancelled() != test.cancelled {
				t.Errorf("Cancelled = %v, want %v", got.Cancelled(), test.cancelled)
			}
		})
	}
}

func TestViewContentAndMetadata(t *testing.T) {
	cfg := baseConfig()
	cfg.YesLabel = "Sure"
	cfg.NoLabel = "Nope"
	m := sized(t, cfg, 80, 24)
	v := m.View()
	for _, want := range []string{"Continue?", "Question", "<Sure>", "<Nope>", "48;2;4;5;6", "48;2;1;2;3"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("View content does not contain %q", want)
		}
	}
	if !v.AltScreen {
		t.Error("yesno View.AltScreen = false, want true")
	}
	if v.MouseMode != tea.MouseModeCellMotion {
		t.Errorf("View.MouseMode = %v, want cell motion", v.MouseMode)
	}
	cfg.NoMouse = true
	if got := sized(t, cfg, 80, 24).View().MouseMode; got != tea.MouseModeNone {
		t.Errorf("no-mouse View.MouseMode = %v, want none", got)
	}
}

func TestTimeoutUpdate(t *testing.T) {
	if cmd := NewModel(Yesno_config{Timeout: 0}).Init(); cmd != nil {
		t.Errorf("disabled timeout Init = %v, want nil", cmd)
	}
	if cmd := NewModel(Yesno_config{Timeout: 2}).Init(); cmd == nil {
		t.Error("enabled timeout Init returned nil")
	}
	updated, cmd := NewModel(Yesno_config{Timeout: 5}).Update(tui.TimeoutMsg{Seq: 0})
	if !updated.(Model).Cancelled() || cmd == nil || updated.(Model).ExitCode() != 255 {
		t.Error("timeout did not cancel and quit")
	}
	m := NewModel(Yesno_config{Timeout: 5})
	updated, cmd = m.Update(testutil.KeyText("x"))
	got := updated.(Model)
	if got.timeoutSeq != 1 || got.Cancelled() || cmd == nil {
		t.Fatalf("key did not advance timer: %+v, cmd=%v", got, cmd)
	}
	updated, cmd = got.Update(tui.TimeoutMsg{Seq: 0})
	if got := updated.(Model); got.Cancelled() || cmd != nil {
		t.Errorf("stale timeout should be ignored: %+v, cmd=%v", got, cmd)
	}
	updated, cmd = got.Update(tui.TimeoutMsg{Seq: 1})
	if got := updated.(Model); !got.Cancelled() || cmd == nil {
		t.Error("current timeout did not cancel and quit")
	}
}

func TestExitCode(t *testing.T) {
	cfg := baseConfig()
	for status, want := range map[int]int{0: 0, 1: 1, 2: 1} {
		m := NewModel(cfg)
		m.status = status
		if got := m.ExitCode(); got != want {
			t.Errorf("two buttons status %d: ExitCode = %d, want %d", status, got, want)
		}
	}
	cfg.ExtraButton = true
	for status, want := range map[int]int{0: 0, 1: 3, 2: 1, 3: 1} {
		m := NewModel(cfg)
		m.status = status
		if got := m.ExitCode(); got != want {
			t.Errorf("extra button status %d: ExitCode = %d, want %d", status, got, want)
		}
	}
	m := NewModel(baseConfig())
	m.cancelled = true
	if got := m.ExitCode(); got != 255 {
		t.Errorf("cancelled ExitCode = %d, want 255", got)
	}
}

func TestExtraButtonView(t *testing.T) {
	cfg := baseConfig()
	cfg.ExtraButton = true
	cfg.ExtraLabel = "More"
	m := sized(t, cfg, 80, 24)
	for _, want := range []string{"<Yes>", "<More>", "<No>"} {
		if !strings.Contains(m.View().Content, want) {
			t.Errorf("View output does not contain %q", want)
		}
	}
	cfg.ExtraButton = false
	if strings.Contains(sized(t, cfg, 80, 24).View().Content, "<More>") {
		t.Errorf("extra label rendered without --extra-button")
	}
}

func TestDefaultButtonStatus(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*Yesno_config)
		want  int
	}{
		{"default", func(*Yesno_config) {}, 0},
		{"defaultno", func(c *Yesno_config) { c.DefaultNo = true }, 1},
		{"defaultno extra", func(c *Yesno_config) { c.DefaultNo = true; c.ExtraButton = true }, 2},
		{"ok", func(c *Yesno_config) { c.DefaultButton = "ok" }, 0},
		{"yes", func(c *Yesno_config) { c.DefaultButton = "yes" }, 0},
		{"no", func(c *Yesno_config) { c.DefaultButton = "no" }, 1},
		{"cancel", func(c *Yesno_config) { c.DefaultButton = "cancel" }, 1},
		{"cancel extra", func(c *Yesno_config) { c.DefaultButton = "cancel"; c.ExtraButton = true }, 2},
		{"extra without button", func(c *Yesno_config) { c.DefaultButton = "extra" }, 0},
		{"extra with button", func(c *Yesno_config) { c.DefaultButton = "extra"; c.ExtraButton = true }, 1},
		{"help without button", func(c *Yesno_config) { c.DefaultButton = "help" }, 0},
		{"defaultno overridden by ok", func(c *Yesno_config) { c.DefaultNo = true; c.DefaultButton = "ok" }, 0},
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

func TestMouseClick(t *testing.T) {
	cfg := baseConfig()
	cfg.NoMouse = false
	m := sized(t, cfg, 80, 24)
	row := buttonRow(m)
	now := time.Unix(100, 0)
	m.clicks.Now = func() time.Time { return now }
	clickYes := tea.MouseClickMsg{Button: tea.MouseLeft, X: row.Labels[0].Rect.X + 1, Y: row.Labels[0].Rect.Y}
	clickNo := tea.MouseClickMsg{Button: tea.MouseLeft, X: row.Labels[1].Rect.X + 1, Y: row.Labels[1].Rect.Y}

	updated, cmd := m.Update(clickNo)
	if got := updated.(Model); got.status != 1 {
		t.Errorf("click No status = %d, want 1", got.status)
	}
	if cmd != nil {
		t.Errorf("single click returned a command: %v", cmd)
	}
	now = now.Add(50 * time.Millisecond)
	updated, cmd = updated.(Model).Update(clickNo)
	if got := updated.(Model); got.status != 1 || cmd == nil {
		t.Errorf("double click No: status=%d cmd=%v, want 1 and quit", got.status, cmd)
	}
	// Double-clicking Yes activates with exit 0.
	updated, _ = m.Update(clickYes)
	now = now.Add(50 * time.Millisecond)
	updated, cmd = updated.(Model).Update(clickYes)
	if got := updated.(Model); got.status != 0 || cmd == nil {
		t.Errorf("double click Yes: status=%d cmd=%v, want 0 and quit", got.status, cmd)
	}
	// Right clicks are ignored.
	updated, cmd = m.Update(tea.MouseClickMsg{Button: tea.MouseRight, X: clickNo.X, Y: clickNo.Y})
	if got := updated.(Model); got.status != 0 || cmd != nil {
		t.Errorf("right click changed status: %+v cmd=%v", got, cmd)
	}
	// --no-mouse ignores even a left click and does not reset the timeout.
	cfg.NoMouse = true
	noMouse := sized(t, cfg, 80, 24)
	updated, cmd = noMouse.Update(clickNo)
	if got := updated.(Model); got.status != 0 || cmd != nil || got.timeoutSeq != 0 {
		t.Errorf("no-mouse click changed status: %+v cmd=%v", got, cmd)
	}
	// Clicks outside the buttons reset the timeout counter without changing focus.
	updated, cmd = m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1})
	if got := updated.(Model); got.status != 0 || got.timeoutSeq != 1 || cmd != nil {
		t.Errorf("outside click = %+v cmd=%v", got, cmd)
	}
}

func TestResizeAndTooSmall(t *testing.T) {
	updated, cmd := NewModel(baseConfig()).Update(tea.WindowSizeMsg{Width: 20, Height: 8})
	got := updated.(Model)
	if cmd == nil || !got.StartupTooSmall() || !strings.Contains(plain(got.View().Content), "window") {
		t.Fatalf("startup small = %+v cmd=%v view=%q", got, cmd, got.View().Content)
	}
	m := sized(t, baseConfig(), 80, 24)
	updated, cmd = m.Update(tea.WindowSizeMsg{Width: 20, Height: 8})
	got = updated.(Model)
	if cmd != nil || got.StartupTooSmall() {
		t.Fatalf("runtime shrink quit or flagged startup: %+v cmd=%v", got, cmd)
	}
	if !strings.Contains(plain(got.View().Content), "window is too small") {
		t.Errorf("runtime shrink view lacks notice: %q", got.View().Content)
	}
	row := buttonRow(m)
	click := tea.MouseClickMsg{Button: tea.MouseLeft, X: row.Labels[1].Rect.X + 1, Y: row.Labels[1].Rect.Y}
	if updated, cmd := got.Update(click); updated.(Model).status != 0 || cmd != nil {
		t.Errorf("hit while too small changed model: %+v cmd=%v", updated.(Model), cmd)
	}
	updated, cmd = got.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	got = updated.(Model)
	if cmd != nil || strings.Contains(plain(got.View().Content), "window is too small") {
		t.Errorf("grow did not restore: cmd=%v view=%q", cmd, got.View().Content)
	}
	if !strings.Contains(plain(got.View().Content), "Continue?") {
		t.Error("restored view lacks message")
	}
}

func TestAutoFitAndNoColor(t *testing.T) {
	m := sized(t, Yesno_config{Height: 20, Width: 80, Message: "Small?", Title: "Fit"}, 20, 10)
	frame, ok := m.frame()
	if !ok || frame.Layout.Inner.Width != 16 || frame.Layout.Inner.Height != 6 {
		t.Fatalf("fitted frame = %+v, ok=%v", frame.Layout, ok)
	}
	for _, want := range []string{"Small?", "Fit", "<Yes>", "<No>"} {
		if !strings.Contains(plain(m.View().Content), want) {
			t.Errorf("fitted view lacks %q", want)
		}
	}
	t.Setenv("NO_COLOR", "1")
	m = sized(t, Yesno_config{Height: 10, Width: 40, Message: "Plain", Title: "Question"}, 80, 24)
	out := m.View().Content
	if strings.Contains(out, "38;2") || strings.Contains(out, "48;2") {
		t.Errorf("NO_COLOR model emitted true-color SGRs: %q", out)
	}
	if !strings.Contains(out, "\033[7m") || !strings.Contains(plain(out), "Plain") {
		t.Errorf("NO_COLOR model lost focus or text: %q", out)
	}
}

func TestRunYesnoFunction(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"ok", "\r", 0},
		{"cancel", "\x1b", 255},
		{"tab then ok", "\t\r", 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got int
			out := testutil.RunWithPTYMarker(t, 24, 80, "Function?", test.input, func() {
				got = Yesno(Yesno_config{Height: 8, Width: 40, Message: "Function?", Title: "Yesno"})
			})
			if got != test.want {
				t.Errorf("Yesno = %d, want %d", got, test.want)
			}
			if !strings.Contains(out, "Function?") {
				t.Errorf("Yesno output does not contain the message:\n%s", out)
			}
		})
	}

	var got int
	out := testutil.RunWithPTYMarker(t, 24, 80, "Colored?", "\r", func() {
		got = Yesno(Yesno_config{
			Height: 8, Width: 40, Message: "Colored?", Title: "Colors",
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m", Border: "thick",
		})
	})
	if got != 0 {
		t.Errorf("Yesno = %d, want 0", got)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "26;27;28", "┏"} {
		if !strings.Contains(out, want) {
			t.Errorf("Yesno with colors does not contain %q", want)
		}
	}

	got = -1
	out = testutil.RunWithPTYMarker(t, 10, 20, "Small?", "\r", func() {
		got = Yesno(Yesno_config{Height: 20, Width: 80, Message: "Small?", Title: "Fit"})
	})
	if got != 0 {
		t.Errorf("Yesno = %d, want 0", got)
	}
	for _, want := range []string{"Small?", "Fit", "<Yes>", "<No>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Yesno output does not contain %q", want)
		}
	}

	got = -1
	out = testutil.RunWithPTYMarker(t, 24, 80, "<More>", "\t\r", func() {
		got = Yesno(Yesno_config{
			Height: 8, Width: 40, Message: "Extra?", Title: "Yesno",
			ExtraButton: true, ExtraLabel: "More",
		})
	})
	if got != 3 {
		t.Errorf("Yesno Extra = %d, want 3", got)
	}
	for _, want := range []string{"<Yes>", "<More>", "<No>"} {
		if !strings.Contains(out, want) {
			t.Errorf("Yesno output does not contain %q", want)
		}
	}

	got = -1
	out = testutil.RunWithPTYMarker(t, 24, 80, "Extra?", "\r", func() {
		got = Yesno(Yesno_config{
			Height: 8, Width: 40, Message: "Extra?", Title: "Yesno",
			ExtraButton: true, DefaultNo: true,
		})
	})
	if got != 1 {
		t.Errorf("Yesno defaultno = %d, want 1", got)
	}
}

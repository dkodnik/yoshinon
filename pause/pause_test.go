// SPDX-License-Identifier: MIT
package pause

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

func baseConfig() Pause_config {
	return Pause_config{
		Height: 8, Width: 40, Message: "Wait", Title: "Pause", Seconds: 5,
		Border:      "rounded",
		Bgcolor:     "\033[1;48;2;1;2;3m",
		Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor: "\033[1;48;2;10;11;12m",
	}
}

func sized(t *testing.T, cfg Pause_config, width, height int) Model {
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
	return tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.labels())
}

func TestBar(t *testing.T) {
	if got := bar(5, 5, 5); got != "█████" {
		t.Errorf("bar full = %q", got)
	}
	if got := bar(5, 0, 5); got != "░░░░░" {
		t.Errorf("bar empty = %q", got)
	}
	if got := bar(4, 2, 4); got != "██░░" {
		t.Errorf("bar half = %q", got)
	}
	if got := bar(0, 1, 1); got != "" {
		t.Errorf("zero width bar = %q", got)
	}
	if got := bar(5, 2, 0); got != "░░░░░" {
		t.Errorf("bar total 0 = %q", got)
	}
	if got := bar(5, -1, 5); got != "░░░░░" {
		t.Errorf("bar negative = %q", got)
	}
	if got := bar(5, 10, 5); got != "█████" {
		t.Errorf("bar overfull = %q", got)
	}
}

func TestUpdateAndKeys(t *testing.T) {
	cfg := baseConfig()
	m := NewModel(cfg)
	if cmd := m.Init(); cmd == nil {
		t.Fatal("Init did not start the countdown")
	}
	updated, cmd := m.Update(tickMsg{})
	if got := updated.(Model); got.remaining != 4 || cmd == nil {
		t.Errorf("tick did not count down: %+v cmd=%v", got, cmd)
	}
	updated, cmd = (Model{remaining: 2}).Update(tickMsg{})
	if got := updated.(Model); got.remaining != 1 || cmd == nil {
		t.Errorf("tick to 1 = %+v cmd=%v", got, cmd)
	}
	updated, cmd = (Model{remaining: 1}).Update(tickMsg{})
	if got := updated.(Model); got.remaining != 0 || cmd == nil || got.ExitCode() != 0 {
		t.Errorf("last tick = %+v cmd=%v exit=%d", got, cmd, got.ExitCode())
	}
	updated, cmd = (Model{remaining: 0}).Update(tickMsg{})
	if got := updated.(Model); got.remaining != 0 || cmd == nil {
		t.Errorf("tick at zero = %+v cmd=%v", got, cmd)
	}

	for _, key := range []tea.KeyMsg{
		testutil.Key(tea.KeyTab),
		testutil.ShiftTabKey(),
		testutil.Key(tea.KeyLeft),
		testutil.Key(tea.KeyRight),
		testutil.Key(tea.KeyUp),
		testutil.Key(tea.KeyDown),
	} {
		updated, cmd = NewModel(cfg).Update(key)
		if got := updated.(Model); got.button != 1 || cmd != nil {
			t.Errorf("nav key %v = button %d cmd %v, want 1 and no cmd", key, got.button, cmd)
		}
	}
	updated, cmd = m.Update(testutil.Key(tea.KeyEnter))
	if got := updated.(Model); got.Cancelled() || got.ExitCode() != 0 || cmd == nil {
		t.Errorf("OK enter = %+v cmd=%v", got, cmd)
	}
	updated, _ = m.Update(testutil.Key(tea.KeyTab))
	updated, cmd = updated.(Model).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(Model); !got.Cancelled() || got.ExitCode() != 1 || cmd == nil {
		t.Errorf("cancel enter = %+v cmd=%v exit=%d", got, cmd, got.ExitCode())
	}
	updated, cmd = m.Update(testutil.Key(tea.KeyEsc))
	if got := updated.(Model); !got.Cancelled() || got.ExitCode() != 255 || cmd == nil {
		t.Errorf("esc = %+v cmd=%v", got, cmd)
	}
	updated, cmd = m.Update(testutil.CtrlKey('c'))
	if got := updated.(Model); !got.Cancelled() || got.ExitCode() != 255 || cmd == nil {
		t.Errorf("ctrl+c = %+v cmd=%v", got, cmd)
	}
	updated, cmd = m.Update(testutil.KeyText("x"))
	if got := updated.(Model); got.button != 0 || got.Cancelled() || cmd != nil {
		t.Errorf("other key = %+v cmd=%v", got, cmd)
	}

	cfg.NoCancel = true
	updated, cmd = NewModel(cfg).Update(testutil.Key(tea.KeyTab))
	if got := updated.(Model); got.button != 0 || cmd != nil {
		t.Errorf("tab with no_cancel = %+v cmd=%v", got, cmd)
	}
	updated, cmd = NewModel(cfg).Update(testutil.Key(tea.KeyEnter))
	if got := updated.(Model); got.Cancelled() || got.ExitCode() != 0 || cmd == nil {
		t.Errorf("no-cancel enter = %+v cmd=%v", got, cmd)
	}
}

func TestDefaultButtonIndex(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*Pause_config)
		want  int
	}{
		{"default", func(*Pause_config) {}, 0},
		{"ok", func(c *Pause_config) { c.DefaultButton = "ok" }, 0},
		{"yes", func(c *Pause_config) { c.DefaultButton = "yes" }, 0},
		{"no", func(c *Pause_config) { c.DefaultButton = "no" }, 1},
		{"cancel", func(c *Pause_config) { c.DefaultButton = "cancel" }, 1},
		{"extra without button", func(c *Pause_config) { c.DefaultButton = "extra" }, 0},
		{"help without button", func(c *Pause_config) { c.DefaultButton = "help" }, 0},
		{"defaultno", func(c *Pause_config) { c.DefaultNo = true }, 1},
		{"cancel no-cancel", func(c *Pause_config) { c.DefaultButton = "cancel"; c.NoCancel = true }, 0},
		{"defaultno no-cancel", func(c *Pause_config) { c.DefaultNo = true; c.NoCancel = true }, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := baseConfig()
			test.setup(&cfg)
			if got := NewModel(cfg).button; got != test.want {
				t.Errorf("button = %d, want %d", got, test.want)
			}
		})
	}
	cfg := baseConfig()
	cfg.DefaultButton = "cancel"
	if got := defaultButtonIndex(cfg); got != 1 {
		t.Errorf("defaultButtonIndex(cancel) = %d, want 1", got)
	}
	cfg.NoCancel = true
	if got := defaultButtonIndex(cfg); got != 0 {
		t.Errorf("defaultButtonIndex(cancel, no-cancel) = %d, want 0", got)
	}
	zero := baseConfig()
	zero.Seconds = 0
	if m := NewModel(zero); m.remaining != 1 || m.total != 1 {
		t.Errorf("zero seconds = remaining %d total %d, want 1/1", m.remaining, m.total)
	}
	neg := baseConfig()
	neg.Seconds = -3
	if m := NewModel(neg); m.remaining != 1 || m.total != 1 {
		t.Errorf("negative seconds = remaining %d total %d, want 1/1", m.remaining, m.total)
	}
}

func TestViewAndMetadata(t *testing.T) {
	cfg := baseConfig()
	m := sized(t, cfg, 80, 24)
	v := m.View()
	for _, want := range []string{"Wait", "Pause", "<OK>", "<Cancel>", "5", "█", "48;2;4;5;6", "48;2;10;11;12"} {
		if !strings.Contains(v.Content, want) && !strings.Contains(plain(v.Content), want) {
			t.Errorf("pause view does not contain %q", want)
		}
	}
	if !v.AltScreen {
		t.Error("pause View.AltScreen = false, want true")
	}
	if v.MouseMode != tea.MouseModeCellMotion {
		t.Errorf("View.MouseMode = %v, want cell motion", v.MouseMode)
	}
	cfg.NoMouse = true
	if got := sized(t, cfg, 80, 24).View().MouseMode; got != tea.MouseModeNone {
		t.Errorf("no-mouse View.MouseMode = %v, want none", got)
	}

	// The bar sits two rows above the button row, starting at ButtonX.
	frame, _ := m.frame()
	rows := strings.Split(plain(v.Content), "\n")
	barRow := frame.Layout.ButtonY - 2
	if barRow < 0 || barRow >= len(rows) {
		t.Fatalf("bar row %d outside %d rows", barRow, len(rows))
	}
	if !strings.Contains(rows[barRow], "█") || !strings.Contains(rows[barRow], "5") {
		t.Errorf("bar row %d = %q", barRow, rows[barRow])
	}
	if !strings.Contains(rows[frame.Layout.ButtonY], "<OK>") {
		t.Errorf("button row %d = %q", frame.Layout.ButtonY, rows[frame.Layout.ButtonY])
	}

	// NoCancel hides Cancel and clamped active index still highlights OK.
	cfg = baseConfig()
	cfg.NoCancel = true
	m = sized(t, cfg, 80, 24)
	m.button = 1
	out := plain(m.View().Content)
	if !strings.Contains(out, "<OK>") || strings.Contains(out, "<Cancel>") {
		t.Errorf("no-cancel view = %q", out)
	}

	// Narrow auto-fit layout clamps bar width inside the box.
	cfg = baseConfig()
	cfg.Width = 80
	cfg.Height = 20
	m = sized(t, cfg, 20, 10)
	frame, ok := m.frame()
	if !ok || frame.Layout.Inner.Width != 16 || frame.Layout.Inner.Height != 6 {
		t.Fatalf("fitted pause frame = %+v ok=%v", frame.Layout, ok)
	}
	for i, row := range strings.Split(plain(m.View().Content), "\n") {
		if tui.Width(row) != 20 {
			t.Errorf("fitted row %d width = %d, want 20: %q", i, tui.Width(row), row)
		}
	}
}

func TestMouseAndCountdown(t *testing.T) {
	cfg := baseConfig()
	m := sized(t, cfg, 80, 24)
	now := time.Unix(100, 0)
	m.clicks.Now = func() time.Time { return now }
	row := buttonRow(m)
	click := func(idx int) tea.MouseClickMsg {
		r := row.Labels[idx].Rect
		return tea.MouseClickMsg{Button: tea.MouseLeft, X: r.X + r.Width/2, Y: r.Y}
	}
	cancelClick := click(1)
	okClick := click(0)

	updated, cmd := m.Update(cancelClick)
	got := updated.(Model)
	if got.button != 1 || cmd != nil {
		t.Errorf("single Cancel click = button %d cmd %v", got.button, cmd)
	}
	updated, cmd = m.Update(tea.MouseClickMsg{Button: tea.MouseRight, X: cancelClick.X, Y: cancelClick.Y})
	if got := updated.(Model); got.button != 0 || cmd != nil {
		t.Errorf("right click changed button: %+v cmd=%v", got, cmd)
	}
	now = now.Add(100 * time.Millisecond)
	updated, cmd = got.Update(cancelClick)
	if got := updated.(Model); !got.Cancelled() || got.ExitCode() != 1 || cmd == nil {
		t.Errorf("double-click Cancel = %+v cmd=%v exit=%d", got, cmd, got.ExitCode())
	}
	// A slow second click is only another single click.
	first, _ := m.Update(okClick)
	now = now.Add(600 * time.Millisecond)
	updated, cmd = first.(Model).Update(okClick)
	if got := updated.(Model); got.button != 0 || got.Cancelled() || cmd != nil {
		t.Errorf("slow OK click = %+v cmd=%v", got, cmd)
	}
	// Double-click OK activates.
	first, _ = m.Update(okClick)
	now = now.Add(100 * time.Millisecond)
	updated, cmd = first.(Model).Update(okClick)
	if got := updated.(Model); got.Cancelled() || got.ExitCode() != 0 || cmd == nil {
		t.Errorf("double-click OK = %+v cmd=%v", got, cmd)
	}
	// --no-mouse ignores clicks, right clicks do not focus, outside clicks do not focus.
	cfg.NoMouse = true
	noMouse := sized(t, cfg, 80, 24)
	updated, cmd = noMouse.Update(cancelClick)
	if got := updated.(Model); got.button != 0 || cmd != nil {
		t.Errorf("no-mouse click = %+v cmd=%v", got, cmd)
	}
	updated, cmd = m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1})
	if got := updated.(Model); got.button != 0 || cmd != nil {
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
	if updated, cmd := got.Update(click); updated.(Model).button != 0 || cmd != nil {
		t.Errorf("hit while too small changed model: %+v cmd=%v", updated.(Model), cmd)
	}
	updated, cmd = got.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	got = updated.(Model)
	if cmd != nil || strings.Contains(plain(got.View().Content), "window is too small") {
		t.Errorf("grow did not restore: cmd=%v view=%q", cmd, got.View().Content)
	}
	if !strings.Contains(plain(got.View().Content), "Wait") {
		t.Error("restored view lacks message")
	}
}

func TestNoColorAndRunPause(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := sized(t, Pause_config{Height: 8, Width: 40, Message: "Plain", Seconds: 3}, 80, 24)
	out := m.View().Content
	if strings.Contains(out, "38;2") || strings.Contains(out, "48;2") {
		t.Errorf("NO_COLOR model emitted true-color SGRs: %q", out)
	}
	if !strings.Contains(out, "\033[7m") || !strings.Contains(plain(out), "Plain") {
		t.Errorf("NO_COLOR model lost focus or text: %q", out)
	}
	t.Setenv("NO_COLOR", "")

	cfg := baseConfig()
	run := func(input string, modify func(*Pause_config)) (int, string) {
		c := cfg
		if modify != nil {
			modify(&c)
		}
		var code int
		out := testutil.RunWithPTYMarker(t, 30, 100, "Wait", input, func() {
			code = RunPause(c)
		})
		return code, out
	}
	if code, _ := run("\r", nil); code != 0 {
		t.Errorf("RunPause OK = %d, want 0", code)
	}
	if code, _ := run("\t\r", nil); code != 1 {
		t.Errorf("RunPause cancel = %d, want 1", code)
	}
	if code, _ := run("\x1b", nil); code != 255 {
		t.Errorf("RunPause esc = %d, want 255", code)
	}
	if code, _ := run("\r", func(c *Pause_config) { c.Seconds = 0 }); code != 0 {
		t.Errorf("RunPause zero seconds = %d, want 0", code)
	}
	if code, _ := run("\r", func(c *Pause_config) { c.Seconds = -3 }); code != 0 {
		t.Errorf("RunPause negative seconds = %d, want 0", code)
	}
	if code, _ := run("\r", func(c *Pause_config) { c.DefaultNo = true }); code != 1 {
		t.Errorf("RunPause defaultno = %d, want 1", code)
	}
	if code, _ := run("\r", func(c *Pause_config) { c.DefaultButton = "cancel" }); code != 1 {
		t.Errorf("RunPause default cancel = %d, want 1", code)
	}
	if code, _ := run("\r", func(c *Pause_config) { c.NoCancel = true; c.DefaultNo = true }); code != 0 {
		t.Errorf("RunPause no-cancel defaultno = %d, want 0", code)
	}
	if code, out := run("\r", func(c *Pause_config) {
		c.NoMouse = true
		c.OKLabel = "Yep"
		c.CancelLabel = "Nope"
		c.Border = "thick"
		c.Bgcolor = "\033[1;48;2;20;21;22m"
		c.Boxcolor = "\033[1;48;2;23;24;25m"
		c.Cursorcolor = "\033[1;48;2;26;27;28m"
	}); code != 0 {
		t.Errorf("RunPause no-mouse = %d, want 0", code)
	} else {
		for _, want := range []string{"<Yep>", "<Nope>", "┏", "20;21;22", "23;24;25", "26;27;28"} {
			if !strings.Contains(out, want) {
				t.Errorf("RunPause custom output does not contain %q", want)
			}
		}
		if strings.Contains(out, "\033[?1002h") || strings.Contains(out, "\033[?1006h") {
			t.Errorf("RunPause --no-mouse enabled tracking:\n%q", out)
		}
	}

	// Pause wrapper success path.
	testutil.RunWithPTYMarker(t, 30, 100, "Wait", "\r", func() {
		Pause(Pause_config{Message: "Wait", Height: 8, Width: 40, Seconds: 5})
	})

	// A one-second countdown completes on its own.
	start := time.Now()
	code, out := run("", func(c *Pause_config) { c.Seconds = 1 })
	if code != 0 {
		t.Errorf("RunPause countdown = %d, want 0", code)
	}
	if time.Since(start) < 800*time.Millisecond {
		t.Errorf("pause countdown finished too early: %v", time.Since(start))
	}
	if !strings.Contains(out, "Wait") {
		t.Errorf("countdown output lacks message: %q", out)
	}
}

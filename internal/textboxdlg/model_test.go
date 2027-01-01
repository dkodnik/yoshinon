// SPDX-License-Identifier: MIT

package textboxdlg

import (
	"fmt"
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

func sized(t *testing.T, cfg Config) Model {
	t.Helper()
	m := NewModel(cfg)
	updated, _ := step(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	return updated
}

func step(m Model, msg tea.Msg) (Model, tea.Cmd) {
	u, c := m.Update(msg)
	return u.(Model), c
}

func sampleLines(n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("L%02d content line", i+1)
	}
	return lines
}

func TestSplitTextAndSliceColumns(t *testing.T) {
	if err := i18n.Init(i18n.Options{Lang: "en"}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", []string{""}},
		{"newline only", "\n", []string{""}},
		{"crlf and trailing newline", "one\r\ntwo\n", []string{"one", "two"}},
		{"bare cr", "one\rtwo", []string{"one", "two"}},
		{"no trailing newline", "one\ntwo", []string{"one", "two"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := SplitText(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("SplitText(%q) = %#v, want %#v", tc.in, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("SplitText(%q)[%d] = %q, want %q", tc.in, i, got[i], tc.want[i])
				}
			}
		})
	}
	tests := []struct {
		s      string
		offset int
		width  int
		want   string
	}{
		{"abcdef", 0, 3, "abc"},
		{"abcdef", 2, 3, "cde"},
		{"abcdef", 10, 3, ""},
		{"abcdef", 0, 0, ""},
		{"你a", 1, 2, " a"},
	}
	for _, test := range tests {
		if got := sliceColumns(test.s, test.offset, test.width); got != test.want {
			t.Errorf("sliceColumns(%q,%d,%d) = %q, want %q", test.s, test.offset, test.width, got, test.want)
		}
	}
	if got := sliceColumns("\u0301a", 0, 2); got == "" {
		t.Error("sliceColumns combining rune returned empty")
	}
}

func TestNewModelTabsCopyAndDefaults(t *testing.T) {
	lines := []string{"a\tb", "ab\tcd"}
	m := NewModel(Config{Width: 50, Height: 10, Lines: lines, TabCorrect: true, TabLen: 4})
	if got := m.lines[0]; got != "a   b" {
		t.Errorf("expanded line 0 = %q", got)
	}
	if got := m.lines[1]; got != "ab  cd" {
		t.Errorf("expanded line 1 = %q", got)
	}
	if lines[0] != "a\tb" {
		t.Errorf("NewModel mutated caller lines: %q", lines[0])
	}
	m = NewModel(Config{Width: 50, Height: 10, Lines: []string{"a\tb"}, TabCorrect: true, TabLen: 0})
	if got := m.lines[0]; got != "a       b" {
		t.Errorf("default tab width = %q", got)
	}
	m = NewModel(Config{Width: 2, Height: 2, Lines: []string{"long"}})
	if m.pageRows() != 1 || m.maxScrollY() != 0 {
		t.Errorf("tiny defaults pageRows=%d maxScrollY=%d", m.pageRows(), m.maxScrollY())
	}
	empty := NewModel(Config{Width: 20, Height: 6})
	if got := empty.maxScrollY(); got != 0 {
		t.Errorf("empty maxScrollY = %d", got)
	}
	updated, _ := step(empty, tea.WindowSizeMsg{Width: 80, Height: 24})
	if updated.View().Content == "" {
		t.Error("empty model rendered no view")
	}
}

func TestViewportKeyboardNavigationAndExits(t *testing.T) {
	base := sized(t, Config{Width: 40, Height: 10, Title: "Viewer", Lines: sampleLines(10)})
	if base.pageRows() != 7 || base.maxScrollY() != 3 {
		t.Fatalf("page geometry rows=%d max=%d", base.pageRows(), base.maxScrollY())
	}
	m := base
	for _, tc := range []struct {
		key  tea.Msg
		want int
	}{
		{testutil.Key(tea.KeyDown), 1},
		{testutil.KeyText("j"), 2},
		{testutil.Key(tea.KeyUp), 1},
		{testutil.KeyText("k"), 0},
		{testutil.Key(tea.KeyPgDown), 3},
		{testutil.KeyText(" "), 3},
		{testutil.KeyText("n"), 3},
		{testutil.Key(tea.KeyPgUp), 0},
		{testutil.KeyText("b"), 0},
		{testutil.Key(tea.KeyEnd), 3},
		{testutil.KeyText("G"), 3},
		{testutil.Key(tea.KeyHome), 0},
		{testutil.KeyText("g"), 0},
		{testutil.Key(tea.KeyUp), 0},
	} {
		m, _ = step(m, tc.key)
		if got := m.scrollY(); got != tc.want {
			t.Errorf("after key %v scrollY=%d, want %d", tc.key, got, tc.want)
		}
	}
	// Horizontal scrolling: left clamps at zero, right keeps incrementing,
	// and 0 resets the offset as in the 1.x model.
	m, _ = step(m, testutil.Key(tea.KeyLeft))
	if m.scrollX != 0 {
		t.Errorf("left at zero = %d", m.scrollX)
	}
	for _, want := range []int{1, 2} {
		m, _ = step(m, testutil.Key(tea.KeyRight))
		if m.scrollX != want {
			t.Errorf("right scrollX=%d, want %d", m.scrollX, want)
		}
	}
	m, _ = step(m, testutil.KeyText("l"))
	if m.scrollX != 3 {
		t.Errorf("l scrollX=%d, want 3", m.scrollX)
	}
	m, _ = step(m, testutil.KeyText("h"))
	if m.scrollX != 2 {
		t.Errorf("h scrollX=%d, want 2", m.scrollX)
	}
	m, _ = step(m, testutil.KeyText("0"))
	if m.scrollX != 0 {
		t.Errorf("0 scrollX=%d", m.scrollX)
	}
	// Tab and Shift+Tab are accepted no-ops and still reset the timer.
	seq := m.timeoutSeq
	m, _ = step(m, testutil.Key(tea.KeyTab))
	if m.scrollY() != 0 || m.timeoutSeq != seq+1 {
		t.Errorf("tab changed state: scroll=%d seq=%d", m.scrollY(), m.timeoutSeq)
	}
	m, _ = step(m, testutil.ShiftTabKey())
	if m.scrollY() != 0 || m.timeoutSeq != seq+2 {
		t.Errorf("shift-tab changed state: scroll=%d seq=%d", m.scrollY(), m.timeoutSeq)
	}
	// Initial exit code is unconfirmed, Enter accepts and Esc/Ctrl+C cancel.
	if got := base.ExitCode(); got != 255 {
		t.Errorf("initial exit code = %d, want 255", got)
	}
	accepted, cmd := step(base, testutil.Key(tea.KeyEnter))
	if got := accepted; !got.chosen || got.Cancelled() || got.ExitCode() != 0 || cmd == nil {
		t.Errorf("enter = chosen %v cancelled %v exit %d cmd %v", got.chosen, got.Cancelled(), got.ExitCode(), cmd)
	}
	escaped, cmd := step(base, testutil.Key(tea.KeyEsc))
	if got := escaped; !got.cancelled || !got.Cancelled() || got.ExitCode() != 255 || cmd == nil {
		t.Errorf("esc = cancelled %v exit %d cmd %v", got.cancelled, got.ExitCode(), cmd)
	}
	ctrlc, cmd := step(base, testutil.CtrlKey('c'))
	if got := ctrlc; !got.cancelled || got.ExitCode() != 255 || cmd == nil {
		t.Errorf("ctrl+c = cancelled %v exit %d cmd %v", got.cancelled, got.ExitCode(), cmd)
	}
}

func TestViewContentHorizontalCJKAndScrollbar(t *testing.T) {
	base := sized(t, Config{
		Width: 16, Height: 10, Title: "Notes",
		Lines:     []string{"你好世界abcdef", "L02", "L03", "L04", "L05", "L06", "L07", "L08", "L09", "L10"},
		Scrollbar: true,
	})
	v := base.View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeCellMotion || !v.KeyboardEnhancements.ReportEventTypes {
		t.Errorf("view metadata = alt %v mouse %v keyboard %+v", v.AltScreen, v.MouseMode, v.KeyboardEnhancements)
	}
	text := plain(v.Content)
	for _, want := range []string{"Notes", "你好", "<OK>", tui.ScrollbarThumbCell, tui.ScrollbarTrackCell} {
		if !strings.Contains(text, want) {
			t.Errorf("view missing %q:\n%s", want, text)
		}
	}
	// Horizontal scroll clips a wide rune at the left edge using spaces.
	scrolled := base
	scrolled.scrollX = 1
	if got := plain(scrolled.View().Content); !strings.Contains(got, " 好") {
		t.Errorf("horizontally scrolled CJK view missing padded rune:\n%s", got)
	}
	// The scrollbar occupies the right margin column at the content rows.
	scrollBase := sized(t, Config{Width: 40, Height: 10, Lines: sampleLines(10), Scrollbar: true})
	rows := strings.Split(plain(scrollBase.View().Content), "\n")
	if len(rows) != 24 {
		t.Fatalf("view rows = %d, want 24", len(rows))
	}
	if got := []rune(rows[9])[60]; got != []rune(tui.ScrollbarThumbCell)[0] {
		t.Errorf("scrollbar thumb cell at (60,9) = %q", got)
	}
	if got := []rune(rows[13])[60]; got != []rune(tui.ScrollbarTrackCell)[0] {
		t.Errorf("scrollbar track cell at (60,13) = %q", got)
	}
	// Fitting content and Scrollbar=false draw no indicator.
	noBar := sized(t, Config{Width: 40, Height: 10, Lines: []string{"only", "two"}, Scrollbar: true})
	if got := plain(noBar.View().Content); strings.Contains(got, tui.ScrollbarThumbCell) || strings.Contains(got, tui.ScrollbarTrackCell) {
		t.Errorf("fitting content drew scrollbar:\n%s", got)
	}
	flagOff := sized(t, Config{Width: 40, Height: 10, Lines: sampleLines(10)})
	if got := plain(flagOff.View().Content); strings.Contains(got, tui.ScrollbarThumbCell) || strings.Contains(got, tui.ScrollbarTrackCell) {
		t.Errorf("scrollbar drawn without flag:\n%s", got)
	}
	// Scrolled to the bottom keeps the thumb visible at the end of the track.
	atEnd := scrollBase
	atEnd.viewport.SetYOffset(atEnd.maxScrollY())
	endRows := strings.Split(plain(atEnd.View().Content), "\n")
	if got := []rune(endRows[15])[60]; got != []rune(tui.ScrollbarThumbCell)[0] {
		t.Errorf("bottom scrollbar thumb cell at (60,15) = %q", got)
	}
}

func TestMouseWheelButtonResizeTimeoutAndNoColor(t *testing.T) {
	base := sized(t, Config{Width: 40, Height: 10, Lines: sampleLines(10), Timeout: 1})
	down := tea.MouseWheelMsg{Button: tea.MouseWheelDown}
	up := tea.MouseWheelMsg{Button: tea.MouseWheelUp}
	right := tea.MouseWheelMsg{Button: tea.MouseWheelRight}
	left := tea.MouseWheelMsg{Button: tea.MouseWheelLeft}
	m := base
	for _, want := range []int{1, 2, 3, 3} {
		m, _ = step(m, down)
		if m.scrollY() != want {
			t.Errorf("wheel down scrollY=%d, want %d", m.scrollY(), want)
		}
	}
	m, _ = step(m, up)
	if m.scrollY() != 2 {
		t.Errorf("wheel up scrollY=%d, want 2", m.scrollY())
	}
	m, _ = step(m, right)
	if m.scrollX != 1 {
		t.Errorf("wheel right scrollX=%d, want 1", m.scrollX)
	}
	m, _ = step(m, left)
	if m.scrollX != 0 {
		t.Errorf("wheel left scrollX=%d, want 0", m.scrollX)
	}
	// OK button is at x=39,y=16 for a 40x10 box on an 80x24 terminal.
	okClick := tea.MouseClickMsg{Button: tea.MouseLeft, X: 39, Y: 16}
	clicked, _ := step(base, okClick)
	if clicked.chosen || clicked.clicks.X != 39 || clicked.timeoutSeq != base.timeoutSeq+1 {
		t.Errorf("single click = chosen %v seq %d tracker X=%d", clicked.chosen, clicked.timeoutSeq, clicked.clicks.X)
	}
	double, cmd := step(clicked, okClick)
	if !double.chosen || double.ExitCode() != 0 || cmd == nil {
		t.Errorf("double click = chosen %v exit %d cmd %v", double.chosen, double.ExitCode(), cmd)
	}
	// Right clicks and clicks elsewhere do not activate OK.
	if updated, cmd := step(base, tea.MouseClickMsg{Button: tea.MouseRight, X: 39, Y: 16}); cmd != nil || updated.chosen {
		t.Errorf("right click = chosen %v cmd %v", updated.chosen, cmd)
	}
	if updated, _ := step(base, tea.MouseClickMsg{Button: tea.MouseLeft, X: 1, Y: 1}); updated.chosen || updated.timeoutSeq != base.timeoutSeq+1 {
		t.Errorf("outside click = chosen %v seq %d", updated.chosen, updated.timeoutSeq)
	}
	// No-mouse blocks clicks and wheel scrolling.
	noMouse := sized(t, Config{Width: 40, Height: 10, Lines: sampleLines(10), NoMouse: true})
	if noMouse.View().MouseMode != tea.MouseModeNone {
		t.Errorf("no-mouse view mode = %v", noMouse.View().MouseMode)
	}
	if updated, cmd := step(noMouse, down); cmd != nil || updated.scrollY() != 0 {
		t.Errorf("no-mouse wheel changed model: scroll=%d cmd=%v", updated.scrollY(), cmd)
	}
	if updated, cmd := step(noMouse, okClick); cmd != nil || updated.chosen {
		t.Errorf("no-mouse click changed model: chosen=%v cmd=%v", updated.chosen, cmd)
	}
	// Timeout generation handling and reset.
	keyed, cmd := step(base, testutil.KeyText("x"))
	if cmd == nil {
		t.Fatal("key press did not arm timeout")
	}
	seq := keyed.timeoutSeq
	if updated, cmd := step(keyed, tui.TimeoutMsg{Seq: seq - 1}); cmd != nil || updated.cancelled {
		t.Errorf("stale timeout changed model: %+v cmd=%v", updated, cmd)
	}
	timedOut, cmd := step(keyed, tui.TimeoutMsg{Seq: seq})
	if !timedOut.cancelled || timedOut.ExitCode() != 255 || cmd == nil {
		t.Errorf("timeout = cancelled %v exit %d cmd %v", timedOut.cancelled, timedOut.ExitCode(), cmd)
	}
	// Key release is ignored and does not reset or advance state.
	before := base
	released, cmd := step(base, tea.KeyReleaseMsg{Code: tea.KeyEnter})
	if cmd != nil || released.chosen || released.scrollY() != before.scrollY() || released.timeoutSeq != before.timeoutSeq {
		t.Errorf("key release changed model: %+v cmd=%v", released, cmd)
	}
	if updated, cmd := step(base, struct{ X int }{}); cmd != nil || updated.scrollY() != before.scrollY() {
		t.Errorf("unknown message changed model: %+v cmd=%v", updated, cmd)
	}
	// Startup too small.
	small := NewModel(Config{Width: 50, Height: 12, Lines: []string{"hello"}})
	smallModel, cmd := step(small, tea.WindowSizeMsg{Width: 19, Height: 9})
	if !smallModel.StartupTooSmall() || cmd == nil || !strings.Contains(plain(smallModel.View().Content), "window") {
		t.Errorf("startup small = flag %v cmd %v content %q", smallModel.StartupTooSmall(), cmd, plain(smallModel.View().Content))
	}
	// Runtime shrink shows the notice, blocks mouse input, then restores.
	shrunk, _ := step(base, tea.WindowSizeMsg{Width: 19, Height: 9})
	if !strings.Contains(plain(shrunk.View().Content), "window") {
		t.Errorf("runtime shrink notice missing:\n%s", plain(shrunk.View().Content))
	}
	if updated, cmd := step(shrunk, okClick); cmd != nil || updated.chosen {
		t.Errorf("mouse accepted while too small")
	}
	if updated, cmd := step(shrunk, down); cmd != nil || updated.scrollY() != base.scrollY() {
		t.Errorf("wheel accepted while too small")
	}
	restored, _ := step(shrunk, tea.WindowSizeMsg{Width: 80, Height: 24})
	if got := plain(restored.View().Content); !strings.Contains(got, "L01 content line") || strings.Contains(got, "window") {
		t.Errorf("restored view wrong:\n%s", got)
	}
	// Resize refits dimensions and page rows.
	large := sized(t, Config{Width: 80, Height: 20, Lines: sampleLines(30)})
	resized, _ := step(large, tea.WindowSizeMsg{Width: 40, Height: 12})
	if resized.height != 8 || resized.width != 36 || resized.pageRows() != 5 {
		t.Errorf("resized geometry = %dx%d rows=%d, want 36x8 rows=5", resized.width, resized.height, resized.pageRows())
	}
	if resized.View().Content == "" {
		t.Error("resized view empty")
	}
	// NO_COLOR emits no true-colour SGR sequences with theme defaults.
	t.Setenv("NO_COLOR", "1")
	nc := sized(t, Config{Width: 40, Height: 10, Lines: []string{"hello"}})
	if got := nc.View().Content; strings.Contains(got, "38;2;") || strings.Contains(got, "48;2;") {
		t.Errorf("NO_COLOR view contains true-colour SGR:\n%q", got)
	}
}

func TestInitAndGeometryHelpers(t *testing.T) {
	if got := NewModel(Config{}).Init(); got != nil {
		t.Error("zero timeout Init returned a command")
	}
	m := NewModel(Config{Width: 40, Height: 10, Timeout: 1, Lines: sampleLines(10)})
	if m.Init() == nil {
		t.Error("timeout Init returned nil")
	}
	if got := m.Cancelled(); got {
		t.Error("new model reports cancelled")
	}
	// hitButton returns -1 before a size is known.
	if got := m.hitButton(39, 16); got != -1 {
		t.Errorf("hitButton before sizing = %d, want -1", got)
	}
	if got := m.View().Content; got != "" {
		t.Errorf("unsized view content = %q, want empty", got)
	}
}

func TestLargeFileScrollingAndResize(t *testing.T) {
	const total = 5000
	lines := make([]string, total)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %06d %s", i, strings.Repeat("x", 30))
	}
	m := sized(t, Config{Width: 50, Height: 12, Lines: lines, Scrollbar: true})
	if got, want := m.maxScrollY(), total-m.pageRows(); got != want {
		t.Fatalf("maxScrollY = %d, want %d", got, want)
	}
	top := plain(m.View().Content)
	if !strings.Contains(top, "line 000000") {
		t.Errorf("initial view missing first line")
	}
	if strings.Contains(top, "line 004999") {
		t.Errorf("initial view unexpectedly contains last line")
	}
	m, _ = step(m, testutil.Key(tea.KeyPgDown))
	if got := m.scrollY(); got != 9 {
		t.Errorf("page down scrollY = %d, want 9", got)
	}
	m, _ = step(m, testutil.Key(tea.KeyEnd))
	if got := m.scrollY(); got != total-m.pageRows() {
		t.Errorf("end scrollY = %d, want %d", got, total-m.pageRows())
	}
	bottom := plain(m.View().Content)
	if !strings.Contains(bottom, "line 004999") {
		t.Errorf("end view missing last line")
	}
	if strings.Contains(bottom, "line 000000") {
		t.Errorf("end view still contains first line")
	}
	// Shrinking keeps the current top line and clips to the new rows.
	resized, _ := step(m, tea.WindowSizeMsg{Width: 30, Height: 12})
	if got := resized.scrollY(); got != total-m.pageRows() {
		t.Errorf("shrunk scrollY = %d, want preserved %d", got, total-m.pageRows())
	}
	if resized.pageRows() != 5 {
		t.Errorf("shrunk pageRows = %d, want 5", resized.pageRows())
	}
	if got := plain(resized.View().Content); !strings.Contains(got, "line 004991") || strings.Contains(got, "line 004999") {
		t.Errorf("shrunk view did not clip around preserved offset")
	}
	// Growing back clamps an offset that would otherwise pass the new end.
	small := NewModel(Config{Width: 50, Height: 12, Lines: lines})
	small, _ = step(small, tea.WindowSizeMsg{Width: 30, Height: 12})
	small, _ = step(small, testutil.Key(tea.KeyEnd))
	if got := small.scrollY(); got != total-5 {
		t.Errorf("small end scrollY = %d, want %d", got, total-5)
	}
	grown, _ := step(small, tea.WindowSizeMsg{Width: 80, Height: 24})
	if want := total - grown.pageRows(); grown.scrollY() != want {
		t.Errorf("grown scrollY = %d, want clamped %d", grown.scrollY(), want)
	}
	if got := plain(grown.View().Content); !strings.Contains(got, "line 004999") {
		t.Errorf("grown view missing last line")
	}
	m, _ = step(m, testutil.Key(tea.KeyHome))
	if got := m.scrollY(); got != 0 {
		t.Errorf("home scrollY = %d, want 0", got)
	}
}

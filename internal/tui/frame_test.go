// SPDX-License-Identifier: MIT

package tui

import (
	"strings"
	"testing"

	"yoshinon/theme"
)

func themeTheme(bg, box, cursor, helpBG, helpFG, thumb, track, border string) theme.Theme {
	return theme.Theme{
		Bgcolor: bg, Boxcolor: box, Cursorcolor: cursor,
		Helpbgcolor: helpBG, Helpcolor: helpFG,
		Scrollbarthumbcolor: thumb, Scrollbartrackcolor: track,
		Border: border,
	}
}

func testPalette() Palette {
	return Palette{
		Background:     Style("\033[44m"),
		Box:            Style("\033[43m\033[30m"),
		Cursor:         Style("\033[42m\033[30m"),
		HelpBackground: Style("\033[43m"),
		HelpText:       Style("\033[43m\033[30m"),
		ScrollThumb:    Style("\033[42m\033[30m"),
		ScrollTrack:    Style("\033[43m\033[30m"),
		Border:         "rounded",
	}
}

func renderPlainGrid(t *testing.T, frame Frame, p Palette, title, message string, labels []string, active int) []string {
	t.Helper()
	c := frame.NewCanvas(p)
	frame.Paint(c, p, title)
	frame.PaintMessage(c, p, message)
	buttons := LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, labels)
	buttons.DrawActive(c, p, active)
	grid := strings.Split(stripANSI(c.String()), "\n")
	if len(grid) != frame.Layout.Screen.Height {
		t.Fatalf("rendered %d rows, want %d", len(grid), frame.Layout.Screen.Height)
	}
	for i, row := range grid {
		if got := Width(row); got != frame.Layout.Screen.Width {
			t.Fatalf("row %d width = %d, want %d: %q", i, got, frame.Layout.Screen.Width, row)
		}
	}
	return grid
}

func TestFrameSnapshotLargeScreen(t *testing.T) {
	frame, ok := NewFrame(Size{Width: 80, Height: 24}, 8, 40, "rounded")
	if !ok {
		t.Fatal("NewFrame rejected 80x24")
	}
	grid := renderPlainGrid(t, frame, testPalette(), "Title", "Hello", []string{"<OK>", "<Cancel>"}, 0)
	snapshot := []string{
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 20) + "╭" + strings.Repeat("─", 16) + " Title " + strings.Repeat("─", 17) + "╮" + strings.Repeat(" ", 18),
		strings.Repeat(" ", 20) + "│" + strings.Repeat(" ", 40) + "│" + strings.Repeat(" ", 18),
		strings.Repeat(" ", 21) + strings.Repeat(" ", 18) + "Hello" + strings.Repeat(" ", 17) + "│" + strings.Repeat(" ", 18), // replaced below
		strings.Repeat(" ", 20) + "│" + strings.Repeat(" ", 40) + "│" + strings.Repeat(" ", 18),
		strings.Repeat(" ", 20) + "│" + strings.Repeat(" ", 40) + "│" + strings.Repeat(" ", 18),
		strings.Repeat(" ", 20) + "│" + strings.Repeat(" ", 40) + "│" + strings.Repeat(" ", 18),
		strings.Repeat(" ", 20) + "│" + strings.Repeat(" ", 40) + "│" + strings.Repeat(" ", 18),
		strings.Repeat(" ", 20) + "│" + strings.Repeat(" ", 1) + "<OK>" + strings.Repeat(" ", 26) + "<Cancel>" + strings.Repeat(" ", 1) + "│" + strings.Repeat(" ", 18),
		strings.Repeat(" ", 20) + "│" + strings.Repeat(" ", 40) + "│" + strings.Repeat(" ", 18),
		strings.Repeat(" ", 20) + "╰" + strings.Repeat("─", 40) + "╯" + strings.Repeat(" ", 18),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
		strings.Repeat(" ", 80),
	}
	// Row 10 has the left border and centered message; build it explicitly.
	snapshot[10] = strings.Repeat(" ", 20) + "│" + strings.Repeat(" ", 18) + "Hello" + strings.Repeat(" ", 17) + "│" + strings.Repeat(" ", 18)
	for i := range snapshot {
		if grid[i] != snapshot[i] {
			t.Errorf("snapshot row %d differs:\ngot  %q\nwant %q", i, grid[i], snapshot[i])
		}
	}
}

func TestFrameSnapshotMinimumScreen(t *testing.T) {
	frame, ok := NewFrame(Size{Width: 20, Height: 9}, 20, 80, "rounded")
	if !ok {
		t.Fatal("NewFrame rejected 20x9")
	}
	grid := renderPlainGrid(t, frame, testPalette(), "Hi", "Ok", []string{"<OK>"}, 0)
	snapshot := []string{
		strings.Repeat(" ", 20),
		strings.Repeat(" ", 20),
		strings.Repeat(" ", 2) + "╭" + strings.Repeat("─", 6) + " Hi " + strings.Repeat("─", 6) + "╮",
		strings.Repeat(" ", 2) + "│" + strings.Repeat(" ", 16) + "│",
		strings.Repeat(" ", 2) + "│" + strings.Repeat(" ", 7) + "Ok" + strings.Repeat(" ", 7) + "│",
		strings.Repeat(" ", 2) + "│" + strings.Repeat(" ", 16) + "│",
		strings.Repeat(" ", 2) + "│" + strings.Repeat(" ", 6) + "<OK>" + strings.Repeat(" ", 6) + "│",
		strings.Repeat(" ", 2) + "│" + strings.Repeat(" ", 16) + "│",
		strings.Repeat(" ", 2) + "╰" + strings.Repeat("─", 16) + "╯",
	}
	for i := range snapshot {
		if grid[i] != snapshot[i] {
			t.Errorf("minimum snapshot row %d differs:\ngot  %q\nwant %q", i, grid[i], snapshot[i])
		}
	}
}

func TestFrameHiddenBorderKeepsBoxCells(t *testing.T) {
	frame, ok := NewFrame(Size{Width: 80, Height: 24}, 8, 40, "hidden")
	if !ok {
		t.Fatal("NewFrame failed")
	}
	p := testPalette()
	c := frame.NewCanvas(p)
	frame.Paint(c, p, "")
	const glyphs = "╭╮╰╯─│┌┐└┘┏┓┗┛━┃╔╗╚╝═║"
	plain := strings.Join(c.Plain(), "\n")
	if strings.ContainsAny(plain, glyphs) {
		t.Fatalf("hidden border emitted visible glyphs: %q", plain)
	}
	// The hidden border still paints the full box area in the box style.
	styled := c.String()
	if !strings.Contains(styled, string(p.Box)) {
		t.Fatalf("hidden border did not use the box style: %q", styled)
	}
	rows := strings.Split(styled, "\n")
	if len(rows) != 24 {
		t.Fatalf("frame rendered %d rows", len(rows))
	}
	for row := 8; row < 18; row++ {
		if got := Width(stripANSI(rows[row])); got != 80 {
			t.Errorf("hidden row %d width = %d", row, got)
		}
	}
}

func TestFrameMessageWrappingAndTitleOverlay(t *testing.T) {
	frame, _ := NewFrame(Size{Width: 30, Height: 12}, 8, 20, "normal")
	p := testPalette()
	c := frame.NewCanvas(p)
	frame.Paint(c, p, "A title wider than needed")
	frame.PaintMessage(c, p, "alpha beta gamma delta epsilon")
	plain := c.Plain()
	joined := strings.Join(plain, "\n")
	for _, want := range []string{"A title", "alpha beta gamma", "delta epsilon"} {
		if !strings.Contains(joined, want) {
			t.Errorf("wrapped message/title missing %q:\n%s", want, joined)
		}
	}
	// Border name falls back to rounded for unknown/invalid values.
	f, ok := NewFrame(Size{Width: 30, Height: 12}, 8, 20, "unknown")
	if !ok || f.Border != roundedBorder {
		t.Errorf("unknown border = %+v, %v", f.Border, ok)
	}
}

func TestFrameViewAndHelp(t *testing.T) {
	frame, _ := NewFrame(Size{Width: 30, Height: 12}, 8, 20, "double")
	p := testPalette()
	buttons := LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, []string{"<OK>", "<No>"})
	view := frame.View(p, "T", "Body", buttons)
	if !strings.Contains(stripANSI(view), "Body") {
		t.Fatalf("View did not contain the message: %q", view)
	}
	c := frame.NewCanvas(p)
	DrawHelp(c, frame.Layout.Help, "Help for Alpha", p.HelpBackground, p.HelpText)
	if got := c.Plain()[frame.Layout.Help.Y]; !strings.Contains(got, " Help for Alpha") {
		t.Errorf("help row = %q", got)
	}
	// Long help text is clipped to width-1 and empty help clears the row.
	DrawHelp(c, frame.Layout.Help, strings.Repeat("x", 100), p.HelpBackground, p.HelpText)
	if got := Width(c.Plain()[frame.Layout.Help.Y]); got != 30 {
		t.Errorf("clipped help width = %d", got)
	}
	DrawHelp(c, frame.Layout.Help, "", p.HelpBackground, p.HelpText)
	if got := strings.TrimSpace(c.Plain()[frame.Layout.Help.Y]); got != "" {
		t.Errorf("empty help did not clear the row: %q", got)
	}
	DrawHelp(nil, frame.Layout.Help, "x", p.HelpBackground, p.HelpText)
	DrawHelp(c, Rect{}, "x", p.HelpBackground, p.HelpText)
	var nilFrame Frame
	nilFrame.Paint(c, p, "x")
	nilFrame.PaintMessage(c, p, "x")
}

func TestDefaultPaletteNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	p := DefaultPalette()
	if p.Border != "rounded" {
		t.Errorf("default border = %q", p.Border)
	}
	frame, _ := NewFrame(Size{Width: 20, Height: 9}, 8, 16, p.Border)
	c := frame.NewCanvas(p)
	frame.Paint(c, p, "Title")
	frame.PaintMessage(c, p, "Body")
	row := LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, []string{"<OK>"})
	row.DrawActive(c, p, 0)
	if p.Cursor != Style("\033[7m") || p.HelpText != Style("\033[1m") || p.ScrollThumb != Style("\033[7m") {
		t.Errorf("NO_COLOR palette lost emphasis styles: %+v", p)
	}
	out := c.String()
	if strings.Contains(out, "38;2") || strings.Contains(out, "48;2") {
		t.Fatalf("NO_COLOR palette emitted true-color SGRs: %q", out)
	}
	if !strings.Contains(out, "\033[7m") || !strings.Contains(out, "\033[0m") {
		t.Errorf("NO_COLOR focus/reset sequences missing: %q", out)
	}
}

func TestPaletteOverridesAndDefault(t *testing.T) {
	base := PaletteFromTheme(themeTheme("A", "B", "C", "D", "E", "F", "G", "thick"))
	if base.Border != "thick" || base.Background != "A" || base.Box != "B" || base.Cursor != "C" ||
		base.HelpBackground != "D" || base.HelpText != "E" || base.ScrollThumb != "F" || base.ScrollTrack != "G" {
		t.Fatalf("PaletteFromTheme = %+v", base)
	}
	merged := base.WithOverrides(themeTheme("", "BB", "", "", "EE", "", "GG", ""))
	if merged.Background != "A" || merged.Box != "BB" || merged.Cursor != "C" ||
		merged.HelpBackground != "D" || merged.HelpText != "EE" || merged.ScrollThumb != "F" ||
		merged.ScrollTrack != "GG" || merged.Border != "thick" {
		t.Fatalf("WithOverrides = %+v", merged)
	}
	merged = merged.WithOverrides(themeTheme("", "", "", "", "", "", "", "double"))
	if merged.Border != "double" {
		t.Errorf("border override = %q", merged.Border)
	}
	empty := PaletteFromTheme(themeTheme("", "", "", "", "", "", "", ""))
	if empty.Border != "rounded" {
		t.Errorf("empty theme border = %q", empty.Border)
	}
}

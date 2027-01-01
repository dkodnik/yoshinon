// SPDX-License-Identifier: MIT

// Package textboxdlg implements the pure Bubble Tea model used by the textbox
// and scrolltext file viewer.
package textboxdlg

import (
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/mattn/go-runewidth"

	i18n "yoshinon/i18n"
	"yoshinon/internal/tabtext"
	"yoshinon/internal/tui"
	"yoshinon/theme"
)

// Config carries the explicit widget configuration. Lines contains the raw
// file lines already split from their line terminators; tab expansion is
// applied by NewModel when TabCorrect is set.
type Config struct {
	Width               int
	Height              int
	Title               string
	Bgcolor             string
	Cursorcolor         string
	Boxcolor            string
	Scrollbarthumbcolor string
	Scrollbartrackcolor string
	Border              string
	OKLabel             string
	Lines               []string
	TabCorrect          bool
	TabLen              int
	Timeout             int
	NoMouse             bool
	Scrollbar           bool
}

// Model is the pure Bubble Tea model for the textbox viewer.
type Model struct {
	cfg             Config
	lines           []string
	palette         tui.Palette
	viewport        viewport.Model
	scrollX         int
	height          int
	width           int
	screen          tui.Size
	sizeKnown       bool
	startupTooSmall bool
	chosen          bool
	cancelled       bool
	timeoutSeq      int
	clicks          tui.ClickTracker
}

// SplitText normalizes CRLF/CR line endings and splits file data into logical
// lines using the legacy textbox rules (empty files keep one empty line and a
// final newline does not produce an extra row).
func SplitText(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if text == "" {
		return []string{""}
	}
	lines := strings.Split(text, "\n")
	if len(lines) > 1 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func pageRowsFor(height int) int {
	rows := height - 3
	if rows < 1 {
		rows = 1
	}
	return rows
}

// NewModel builds a textbox model from explicit configuration.
func NewModel(cfg Config) Model {
	copied := cfg
	copied.Lines = append([]string(nil), cfg.Lines...)
	if cfg.TabCorrect {
		for i := range copied.Lines {
			copied.Lines[i] = tabtext.Expand(copied.Lines[i], cfg.TabLen)
		}
	}
	palette := tui.DefaultPalette().WithOverrides(theme.Theme{
		Bgcolor:             cfg.Bgcolor,
		Boxcolor:            cfg.Boxcolor,
		Cursorcolor:         cfg.Cursorcolor,
		Scrollbarthumbcolor: cfg.Scrollbarthumbcolor,
		Scrollbartrackcolor: cfg.Scrollbartrackcolor,
		Border:              cfg.Border,
	})
	vp := viewport.New()
	vp.SoftWrap = false
	vp.MouseWheelEnabled = false
	m := Model{
		cfg:      copied,
		lines:    copied.Lines,
		palette:  palette,
		viewport: vp,
		height:   max(1, cfg.Height),
		width:    max(1, cfg.Width),
	}
	m.refit()
	return m
}

func (m *Model) refit() {
	height, width, ok := m.fitSize()
	if !ok {
		return
	}
	m.height = height
	m.width = width
	y := m.viewport.YOffset()
	m.viewport.SoftWrap = false
	m.viewport.MouseWheelEnabled = false
	m.viewport.SetContentLines(append([]string(nil), m.lines...))
	m.viewport.SetHeight(pageRowsFor(height))
	m.viewport.SetWidth(max(1, width-2))
	m.viewport.SetYOffset(y)
}

func (m Model) fitSize() (int, int, bool) {
	if m.sizeKnown {
		return tui.FitSize(m.screen.Height, m.screen.Width, m.cfg.Height, m.cfg.Width)
	}
	return max(1, m.cfg.Height), max(1, m.cfg.Width), true
}

func (m Model) pageRows() int {
	return pageRowsFor(m.height)
}

func (m Model) maxScrollY() int {
	top := len(m.lines) - m.pageRows()
	if top < 0 {
		return 0
	}
	return top
}

func (m Model) scrollY() int {
	return m.viewport.YOffset()
}

// sliceColumns returns the visible part of s starting at cell column offset.
func sliceColumns(s string, offset, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	col := 0
	used := 0
	for _, r := range s {
		w := runewidth.RuneWidth(r)
		if w == 0 {
			w = 1
		}
		if col+w <= offset {
			col += w
			continue
		}
		if col < offset {
			// A wide rune starting before the window is represented by spaces.
			pad := col + w - offset
			if pad > 0 {
				b.WriteString(strings.Repeat(" ", pad))
				used += pad
				col += w
				continue
			}
		}
		if used+w > width {
			break
		}
		b.WriteRune(r)
		used += w
		col += w
	}
	return b.String()
}

// Init starts the inactivity timer.
func (m Model) Init() tea.Cmd {
	return tui.TimeoutCmd(m.cfg.Timeout, 0)
}

// StartupTooSmall reports that the initial terminal was below the minimum.
func (m Model) StartupTooSmall() bool { return m.startupTooSmall }

// Cancelled reports whether Esc, Ctrl+C or the timeout closed the viewer.
func (m Model) Cancelled() bool { return m.cancelled }

// ExitCode returns 0 after Enter/OK and 255 for Esc, Ctrl+C, timeout or an
// unconfirmed exit.
func (m Model) ExitCode() int {
	if m.cancelled {
		return 255
	}
	if m.chosen {
		return 0
	}
	return 255
}

func (m Model) activate() (tea.Model, tea.Cmd) {
	m.chosen = true
	return m, tea.Quit
}

func (m Model) buttonLabels() []string {
	return []string{i18n.Label(m.cfg.OKLabel, i18n.MsgOK)}
}

// Update handles keyboard, mouse, timer and resize messages. Release events
// are deliberately ignored; repeated key presses are normal presses.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		first := !m.sizeKnown
		m.screen = tui.Size{Width: msg.Width, Height: msg.Height}
		m.sizeKnown = true
		if first && m.screen.ScreenTooSmall() {
			m.startupTooSmall = true
			return m, tea.Quit
		}
		m.refit()
		return m, nil
	case tui.TimeoutMsg:
		if msg.Seq == m.timeoutSeq {
			m.cancelled = true
			return m, tea.Quit
		}
		return m, nil
	case tea.KeyPressMsg:
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		switch msg.String() {
		case "enter":
			return m.activate()
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "up", "k":
			m.viewport.SetYOffset(m.viewport.YOffset() - 1)
		case "down", "j":
			m.viewport.SetYOffset(m.viewport.YOffset() + 1)
		case "pgup", "b":
			m.viewport.SetYOffset(m.viewport.YOffset() - m.pageRows())
		case "pgdown", " ", "n":
			m.viewport.SetYOffset(m.viewport.YOffset() + m.pageRows())
		case "home", "g":
			m.viewport.SetYOffset(0)
		case "end", "G":
			m.viewport.SetYOffset(m.maxScrollY())
		case "left", "h":
			if m.scrollX > 0 {
				m.scrollX--
			}
		case "right", "l":
			m.scrollX++
		case "0":
			m.scrollX = 0
		case "tab", "shift+tab":
			// Only the OK button is present, so Tab keeps it active.
		}
		return m, timer
	case tea.MouseClickMsg:
		if m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() || !tui.IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		double := m.clicks.Click(msg)
		if idx := m.hitButton(msg.X, msg.Y); idx >= 0 && double {
			return m.activate()
		}
		return m, timer
	case tea.MouseWheelMsg:
		if m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		dx, dy := tui.WheelDirection(msg)
		m.viewport.SetYOffset(m.viewport.YOffset() + dy)
		m.scrollX += dx
		if m.scrollX < 0 {
			m.scrollX = 0
		}
		return m, timer
	}
	return m, nil
}

func (m Model) frame() (tui.Frame, bool) {
	return tui.NewFrame(m.screen, m.cfg.Height, m.cfg.Width, m.palette.Border)
}

func (m Model) contentRect(frame tui.Frame) tui.Rect {
	return tui.Rect{
		X:      frame.Layout.Inner.X,
		Y:      frame.Layout.MessageY,
		Width:  max(1, frame.Layout.Inner.Width-2),
		Height: m.pageRows(),
	}
}

func (m Model) hitButton(x, y int) int {
	frame, ok := m.frame()
	if !ok {
		return -1
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.buttonLabels())
	return row.Hit(x, y)
}

// View renders the complete viewer and Bubble Tea view metadata.
func (m Model) View() tea.View {
	v := tea.NewView(m.content())
	v.AltScreen = true
	if m.cfg.NoMouse {
		v.MouseMode = tea.MouseModeNone
	} else {
		v.MouseMode = tea.MouseModeCellMotion
	}
	v.KeyboardEnhancements.ReportEventTypes = true
	return v
}

func (m Model) content() string {
	if m.screen.ScreenTooSmall() {
		return tui.TooSmallContent(m.screen, m.palette, i18n.T(i18n.MsgWindowSmall))
	}
	frame, ok := m.frame()
	if !ok {
		return ""
	}
	p := m.palette
	c := frame.NewCanvas(p)
	frame.Paint(c, p, m.cfg.Title)
	m.drawLines(c, frame)
	if m.cfg.Scrollbar {
		m.drawScrollbar(c, frame)
	}
	m.drawButtons(c, frame)
	return c.String()
}

func (m Model) drawLines(c *tui.Canvas, frame tui.Frame) {
	rect := m.contentRect(frame)
	if rect.Width <= 0 || rect.Height <= 0 {
		return
	}
	start := m.scrollY()
	for row := 0; row < rect.Height; row++ {
		idx := start + row
		text := ""
		if idx >= 0 && idx < len(m.lines) {
			text = sliceColumns(m.lines[idx], m.scrollX, rect.Width)
		}
		c.FillRect(tui.Rect{X: rect.X, Y: rect.Y + row, Width: rect.Width, Height: 1}, m.palette.Background)
		c.Write(rect.X, rect.Y+row, text, m.palette.Background)
	}
}

func (m Model) drawScrollbar(c *tui.Canvas, frame tui.Frame) {
	rect := m.contentRect(frame)
	if rect.Height <= 0 {
		return
	}
	track := tui.Rect{
		X:      frame.Layout.Box.X + frame.Layout.Inner.Width,
		Y:      rect.Y,
		Width:  1,
		Height: rect.Height,
	}
	bar := tui.LayoutScrollbar(track, len(m.lines), rect.Height, m.scrollY())
	bar.Draw(c, m.palette.ScrollThumb, m.palette.ScrollTrack)
}

func (m Model) drawButtons(c *tui.Canvas, frame tui.Frame) {
	labels := m.buttonLabels()
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, labels)
	row.DrawActive(c, m.palette, 0)
}

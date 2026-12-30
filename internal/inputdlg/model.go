// SPDX-License-Identifier: MIT

// Package inputdlg implements the pure Bubble Tea models shared by the
// inputbox and passwordbox widgets.
package inputdlg

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	"yoshinon/internal/tui"
	"yoshinon/theme"
)

// Kind selects inputbox or passwordbox behaviour.
type Kind int

const (
	// Normal renders the typed value directly.
	Normal Kind = iota
	// Password masks every input rune with an asterisk.
	Password
)

// Config carries the explicit widget configuration. Models never consult
// package-level option globals.
type Config struct {
	Kind          Kind
	Init          string
	Width         int
	Height        int
	Listheight    int
	Message       string
	Title         string
	Bgcolor       string
	Cursorcolor   string
	Boxcolor      string
	Border        string
	OKLabel       string
	CancelLabel   string
	ExtraButton   bool
	ExtraLabel    string
	NoCancel      bool
	NoOK          bool
	DefaultNo     bool
	DefaultButton string
	MaxInput      int
	Timeout       int
	NoMouse       bool
}

type dialogButton struct {
	label string
	code  int
}

// Model is the pure Bubble Tea model for a text input dialog.
type Model struct {
	cfg             Config
	palette         tui.Palette
	input           textinput.Model
	screen          tui.Size
	sizeKnown       bool
	startupTooSmall bool
	focus           int // 0 = text field, 1..n = visible button index+1
	cancelled       bool
	timeoutSeq      int
	clicks          tui.ClickTracker
}

// NewModel builds an input dialog model with explicit config, palette and
// initial focus.
func NewModel(cfg Config) Model {
	palette := tui.DefaultPalette().WithOverrides(theme.Theme{
		Bgcolor:     cfg.Bgcolor,
		Boxcolor:    cfg.Boxcolor,
		Cursorcolor: cfg.Cursorcolor,
		Border:      cfg.Border,
	})
	m := Model{cfg: cfg, palette: palette}
	buttons := m.buttons()
	m.focus = initialFocus(cfg, buttons)
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = ""
	ti.SetVirtualCursor(false)
	if cfg.Kind == Password {
		ti.EchoMode = textinput.EchoPassword
	}
	ti.CharLimit = charLimit(cfg, cfg.Width)
	ti.SetWidth(max(1, cfg.Width-3))
	if cfg.Kind == Normal && cfg.Init != "" {
		ti.SetValue(cfg.Init)
	}
	m.input = ti
	m.syncInputFocus()
	return m
}

func charLimit(cfg Config, width int) int {
	if cfg.MaxInput > 0 {
		return cfg.MaxInput
	}
	return width - 4
}

func (m Model) okShown() bool {
	if m.cfg.Kind == Password {
		return true
	}
	return !(m.cfg.NoOK && (m.cfg.ExtraButton || !m.cfg.NoCancel))
}

func (m Model) buttons() []dialogButton {
	var buttons []dialogButton
	if m.okShown() {
		buttons = append(buttons, dialogButton{label: i18n.Label(m.cfg.OKLabel, i18n.MsgOK), code: buttoncode.OK})
	}
	if m.cfg.ExtraButton {
		buttons = append(buttons, dialogButton{label: i18n.Label(m.cfg.ExtraLabel, i18n.MsgExtra), code: buttoncode.Extra})
	}
	if !m.cfg.NoCancel {
		buttons = append(buttons, dialogButton{label: i18n.Label(m.cfg.CancelLabel, i18n.MsgCancel), code: buttoncode.Cancel})
	}
	return buttons
}

func (m Model) buttonLabels() []string {
	btns := m.buttons()
	labels := make([]string, len(btns))
	for i, b := range btns {
		labels[i] = b.label
	}
	return labels
}

func initialFocus(cfg Config, buttons []dialogButton) int {
	if len(buttons) == 0 {
		return 0
	}
	if cfg.DefaultButton != "" {
		resolved := make([]buttoncode.Button, len(buttons))
		for i, b := range buttons {
			resolved[i] = buttoncode.Button{Code: b.code, Index: i}
		}
		return buttoncode.Resolve(cfg.DefaultButton, resolved, 0) + 1
	}
	if cfg.DefaultNo {
		if cfg.NoCancel {
			return 1
		}
		for i, b := range buttons {
			if b.code == buttoncode.Cancel {
				return i + 1
			}
		}
		return 1
	}
	return 0
}

func (m *Model) syncInputFocus() {
	if m.focus == 0 {
		m.input.Focus()
	} else {
		m.input.Blur()
	}
}

func (m *Model) setFocus(focus int) {
	m.focus = focus
	m.syncInputFocus()
}

// Init starts the inactivity timer.
func (m Model) Init() tea.Cmd {
	return tui.TimeoutCmd(m.cfg.Timeout, 0)
}

// StartupTooSmall reports that the initial terminal was below the minimum.
func (m Model) StartupTooSmall() bool { return m.startupTooSmall }

// Cancelled reports whether Esc, Ctrl+C or the timeout closed the dialog.
func (m Model) Cancelled() bool { return m.cancelled }

// ExitCode returns 0 for OK/field confirmation, 3 for Extra, 1 for Cancel and
// 255 for Esc/Ctrl+C/timeout.
func (m Model) ExitCode() int {
	if m.cancelled {
		return 255
	}
	if m.focus > 0 {
		buttons := m.buttons()
		if m.focus <= len(buttons) {
			return buttons[m.focus-1].code
		}
	}
	return 0
}

// Value returns the edited text for OK/Extra exits and an empty string when
// the dialog was cancelled.
func (m Model) Value() string {
	code := m.ExitCode()
	if code != buttoncode.OK && code != buttoncode.Extra {
		return ""
	}
	return m.input.Value()
}

func (m Model) cycleFocus(delta int) int {
	count := len(m.buttons())
	total := count + 1
	if m.focus < 0 || m.focus > count {
		return 0
	}
	focus := (m.focus + delta) % total
	if focus < 0 {
		focus += total
	}
	return focus
}

func (m Model) moveButtonFocus(key string) int {
	count := len(m.buttons())
	if m.focus < 1 || m.focus > count || count == 0 {
		return m.focus
	}
	index := m.focus - 1
	switch key {
	case "left", "up":
		if index > 0 {
			index--
		}
	case "right", "down":
		if index < count-1 {
			index++
		}
	}
	return index + 1
}

func (m Model) hitButton(x, y int) int {
	frame, ok := m.frame()
	if !ok {
		return -1
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.buttonLabels())
	return row.Hit(x, y)
}

func (m Model) fieldRect(frame tui.Frame) tui.Rect {
	width := frame.Layout.Inner.Width - 2
	if width < 0 {
		width = 0
	}
	rect := frame.Layout.ListRect(m.cfg.Listheight, width)
	rect.Height = 1
	return rect
}

func (m Model) hitField(x, y int) bool {
	frame, ok := m.frame()
	if !ok {
		return false
	}
	return m.fieldRect(frame).Contains(x, y)
}

func (m Model) frame() (tui.Frame, bool) {
	return tui.NewFrame(m.screen, m.cfg.Height, m.cfg.Width, m.palette.Border)
}

func (m *Model) refitInput(first bool) {
	_, width, ok := tui.FitSize(m.screen.Height, m.screen.Width, m.cfg.Height, m.cfg.Width)
	if !ok {
		return
	}
	m.input.CharLimit = charLimit(m.cfg, width)
	m.input.SetWidth(max(1, width-3))
	if first && m.cfg.MaxInput <= 0 {
		m.input.SetValue(m.input.Value())
	}
}

// Update handles keyboard, paste, mouse, timer and resize messages. Release
// events are deliberately ignored; repeated key presses are normal presses.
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
		m.refitInput(first)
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
		case "tab":
			m.setFocus(m.cycleFocus(1))
			return m, timer
		case "shift+tab":
			m.setFocus(m.cycleFocus(-1))
			return m, timer
		case "enter":
			return m, tea.Quit
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "left", "right", "up", "down":
			if m.focus > 0 {
				if m.cfg.ExtraButton {
					m.setFocus(m.moveButtonFocus(msg.String()))
				}
				return m, timer
			}
		}
		if m.focus == 0 {
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, tea.Batch(cmd, timer)
		}
		return m, timer
	case tea.PasteMsg:
		if m.focus != 0 {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, tea.Batch(cmd, timer)
	case tea.MouseClickMsg:
		if m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() || !tui.IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		double := m.clicks.Click(msg)
		if index := m.hitButton(msg.X, msg.Y); index >= 0 {
			m.setFocus(index + 1)
			if double {
				return m, tea.Quit
			}
			return m, timer
		}
		if m.hitField(msg.X, msg.Y) {
			m.setFocus(0)
		}
		return m, timer
	}
	return m, nil
}

// fieldDisplay computes the visible field text and the caret's cell offset
// within the field. Password fields mask each input rune with one asterisk;
// normal fields use the same display-width helpers as Canvas clipping.
func (m Model) fieldDisplay(width int) (string, int) {
	if width <= 0 {
		return "", 0
	}
	runes := []rune(m.input.Value())
	pos := m.input.Position()
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}
	widths := make([]int, len(runes))
	for i, r := range runes {
		if m.cfg.Kind == Password {
			widths[i] = 1
		} else {
			widths[i] = tui.Width(string(r))
		}
	}
	// Reserve the last cell when the caret is at the end of the text so the
	// real terminal cursor (which occupies one cell) stays inside the field.
	maxOffset := width - 1
	if maxOffset < 0 {
		maxOffset = 0
	}
	start := pos
	prefix := 0
	for i := pos - 1; i >= 0; i-- {
		if prefix+widths[i] > maxOffset {
			break
		}
		prefix += widths[i]
		start = i
	}
	var b strings.Builder
	used := 0
	for i := start; i < len(runes); i++ {
		w := widths[i]
		if used+w > width {
			break
		}
		if m.cfg.Kind == Password {
			b.WriteByte('*')
		} else {
			b.WriteRune(runes[i])
		}
		used += w
	}
	cursorOffset := 0
	for i := start; i < pos; i++ {
		cursorOffset += widths[i]
	}
	if cursorOffset > maxOffset {
		cursorOffset = maxOffset
	}
	return b.String(), cursorOffset
}

// View renders the complete dialog and Bubble Tea view metadata.
func (m Model) View() tea.View {
	v := tea.NewView(m.content())
	v.AltScreen = true
	if m.cfg.NoMouse {
		v.MouseMode = tea.MouseModeNone
	} else {
		v.MouseMode = tea.MouseModeCellMotion
	}
	v.KeyboardEnhancements.ReportEventTypes = true
	if m.focus == 0 && m.sizeKnown && !m.screen.ScreenTooSmall() {
		if frame, ok := m.frame(); ok {
			field := m.fieldRect(frame)
			if field.Width > 0 {
				_, offset := m.fieldDisplay(field.Width)
				v.Cursor = tui.NewCursor(field.X+offset, field.Y, m.palette.Cursor)
			}
		}
	}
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
	frame.PaintMessage(c, p, m.cfg.Message)

	field := m.fieldRect(frame)
	if field.Width > 0 {
		c.FillRect(field, p.Background)
		text, _ := m.fieldDisplay(field.Width)
		if text != "" {
			c.Write(field.X, field.Y, text, p.Background)
		}
	}
	labels := m.buttonLabels()
	active := -1
	if m.focus > 0 && m.focus <= len(labels) {
		active = m.focus - 1
	}
	buttons := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, labels)
	buttons.DrawActive(c, p, active)
	return c.String()
}

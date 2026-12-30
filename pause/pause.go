// SPDX-License-Identifier: MIT

// Package pause implements the dialog --pause countdown box.
package pause

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	yoshinonerror "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	"yoshinon/internal/tui"
	"yoshinon/theme"
)

type Pause_config struct {
	Message       string
	Height        int
	Width         int
	Seconds       int
	Title         string
	Bgcolor       string
	Cursorcolor   string
	Boxcolor      string
	Border        string
	OKLabel       string
	CancelLabel   string
	NoCancel      bool
	DefaultNo     bool
	DefaultButton string
	Input         *os.File
	NoMouse       bool
}

type tickMsg struct{}

// Model is the pure Bubble Tea model for the countdown pause dialog.
type Model struct {
	cfg             Pause_config
	palette         tui.Palette
	screen          tui.Size
	sizeKnown       bool
	startupTooSmall bool
	remaining       int
	total           int
	button          int // 0 = OK, 1 = Cancel
	cancelled       bool
	cancelCode      int
	clicks          tui.ClickTracker
}

// NewModel builds a pause model and applies the configured initial focus.
func NewModel(m Pause_config) Model {
	palette := tui.DefaultPalette().WithOverrides(theme.Theme{
		Bgcolor:     m.Bgcolor,
		Boxcolor:    m.Boxcolor,
		Cursorcolor: m.Cursorcolor,
		Border:      m.Border,
	})
	seconds := m.Seconds
	if seconds <= 0 {
		seconds = 1
	}
	button := 0
	if m.DefaultButton != "" {
		button = defaultButtonIndex(m)
	} else if m.DefaultNo && !m.NoCancel {
		button = 1
	}
	return Model{
		cfg:       m,
		palette:   palette,
		remaining: seconds,
		total:     seconds,
		button:    button,
	}
}

func defaultButtonIndex(m Pause_config) int {
	buttons := []buttoncode.Button{{Code: buttoncode.OK, Index: 0}}
	if !m.NoCancel {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: 1})
	}
	return buttoncode.Resolve(m.DefaultButton, buttons, 0)
}

func nextTick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
}

// Init starts the one-second countdown.
func (m Model) Init() tea.Cmd {
	return nextTick()
}

// StartupTooSmall reports that the initial terminal was below the minimum.
func (m Model) StartupTooSmall() bool { return m.startupTooSmall }

// Cancelled reports whether Esc/Ctrl+C or the Cancel button closed the dialog.
func (m Model) Cancelled() bool { return m.cancelled }

// ExitCode returns 0 when the countdown or OK completes, 1 for Cancel and 255
// for Esc/Ctrl+C.
func (m Model) ExitCode() int {
	if m.cancelled {
		if m.cancelCode != 0 {
			return m.cancelCode
		}
		return 255
	}
	return 0
}

func (m Model) labels() []string {
	labels := []string{i18n.Label(m.cfg.OKLabel, i18n.MsgOK)}
	if !m.cfg.NoCancel {
		labels = append(labels, i18n.Label(m.cfg.CancelLabel, i18n.MsgCancel))
	}
	return labels
}

func (m Model) activate() (tea.Model, tea.Cmd) {
	if m.button == 1 && !m.cfg.NoCancel {
		m.cancelled = true
		m.cancelCode = 1
	}
	return m, tea.Quit
}

// Update handles countdown ticks, input and resize messages.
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
		return m, nil
	case tickMsg:
		if m.remaining <= 1 {
			m.remaining = 0
			return m, tea.Quit
		}
		m.remaining--
		return m, nextTick()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "tab", "shift+tab", "left", "right", "up", "down":
			if !m.cfg.NoCancel {
				if m.button == 0 {
					m.button = 1
				} else {
					m.button = 0
				}
			}
		case "enter":
			return m.activate()
		case "esc", "ctrl+c":
			m.cancelled = true
			m.cancelCode = 255
			return m, tea.Quit
		}
	case tea.MouseClickMsg:
		if m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() || !tui.IsLeftClick(msg) {
			return m, nil
		}
		double := m.clicks.Click(msg)
		if idx := m.hitButton(msg.X, msg.Y); idx >= 0 {
			m.button = idx
			if double {
				return m.activate()
			}
		}
	}
	return m, nil
}

func (m Model) frame() (tui.Frame, bool) {
	return tui.NewFrame(m.screen, m.cfg.Height, m.cfg.Width, m.palette.Border)
}

func (m Model) hitButton(x, y int) int {
	frame, ok := m.frame()
	if !ok {
		return -1
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.labels())
	return row.Hit(x, y)
}

func bar(width, remaining, total int) string {
	if width < 1 {
		return ""
	}
	filled := 0
	if total > 0 {
		filled = remaining * width / total
	}
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

// View renders the complete countdown dialog and Bubble Tea view metadata.
func (m Model) View() tea.View {
	v := tea.NewView(m.content())
	v.AltScreen = true
	if m.cfg.NoMouse {
		v.MouseMode = tea.MouseModeNone
	} else {
		v.MouseMode = tea.MouseModeCellMotion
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

	innerWidth := frame.Layout.Inner.Width - 4
	if innerWidth < 5 {
		innerWidth = 5
	}
	barWidth := innerWidth - 6
	if barWidth < 1 {
		barWidth = 1
	}
	row := frame.Layout.ButtonY - 2
	if row < 0 {
		row = 0
	}
	line := bar(barWidth, m.remaining, m.total) + fmt.Sprintf(" %3d", m.remaining)
	line = tui.Clip(line, innerWidth)
	padding := innerWidth - tui.Width(line)
	if padding < 0 {
		padding = 0
	}
	c.Write(frame.Layout.ButtonX, row, line+strings.Repeat(" ", padding), p.Cursor)

	labels := m.labels()
	active := m.button
	if active < 0 || active >= len(labels) {
		active = 0
	}
	buttons := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, labels)
	buttons.DrawActive(c, p, active)
	return c.String()
}

// RunPause shows the countdown and returns its dialog exit status
// (0 finished/OK, 1 Cancel, 255 Esc).
func RunPause(m Pause_config) int {
	result, err := tui.RunProgram(NewModel(m), tui.ProgramConfig{Input: m.Input})
	res, ok := result.(Model)
	if !ok {
		yoshinonerror.Error(i18n.T(i18n.MsgWindowSmall))
	}
	if res.StartupTooSmall() {
		yoshinonerror.Error(i18n.T(i18n.MsgWindowSmall))
	}
	if err != nil {
		yoshinonerror.Error(err.Error())
	}
	return res.ExitCode()
}

func Pause(m Pause_config) {
	if code := RunPause(m); code != 0 {
		os.Exit(code)
	}
}

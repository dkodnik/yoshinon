// SPDX-License-Identifier: MIT
/*
 *
 * This file is part of yoshinon, with ABSOLUTELY NO WARRANTY.
 *
 * MIT License
 *
 * Copyright (c) 2023 Moe-hacker
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 *
 *
 *
 */
package yesno

import (
	"os"

	tea "charm.land/bubbletea/v2"

	yoshinonerror "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	"yoshinon/internal/tui"
	"yoshinon/theme"
)

type Yesno_config struct {
	Width         int
	Height        int
	Message       string
	Title         string
	Bgcolor       string
	Cursorcolor   string
	Boxcolor      string
	Border        string
	YesLabel      string
	NoLabel       string
	ExtraButton   bool
	ExtraLabel    string
	DefaultNo     bool
	DefaultButton string
	Timeout       int
	Input         *os.File
	NoMouse       bool
}

// Model is the pure Bubble Tea model for the yes/no dialog.
type Model struct {
	cfg             Yesno_config
	palette         tui.Palette
	screen          tui.Size
	sizeKnown       bool
	startupTooSmall bool
	status          int
	cancelled       bool
	timeoutSeq      int
	clicks          tui.ClickTracker
}

// NewModel builds a yes/no model with its configured default button.
func NewModel(m Yesno_config) Model {
	palette := tui.DefaultPalette().WithOverrides(theme.Theme{
		Bgcolor:     m.Bgcolor,
		Boxcolor:    m.Boxcolor,
		Cursorcolor: m.Cursorcolor,
		Border:      m.Border,
	})
	return Model{cfg: m, palette: palette, status: initialStatus(m)}
}

func (m Model) buttonCount() int {
	if m.cfg.ExtraButton {
		return 3
	}
	return 2
}

func (m Model) buttonLabels() []string {
	if m.cfg.ExtraButton {
		return []string{
			i18n.Label(m.cfg.YesLabel, i18n.MsgYes),
			i18n.Label(m.cfg.ExtraLabel, i18n.MsgExtra),
			i18n.Label(m.cfg.NoLabel, i18n.MsgNo),
		}
	}
	return []string{
		i18n.Label(m.cfg.YesLabel, i18n.MsgYes),
		i18n.Label(m.cfg.NoLabel, i18n.MsgNo),
	}
}

func initialStatus(m Yesno_config) int {
	buttons := []buttoncode.Button{{Code: buttoncode.OK, Index: 0}}
	if m.ExtraButton {
		buttons = append(buttons,
			buttoncode.Button{Code: buttoncode.Extra, Index: 1},
			buttoncode.Button{Code: buttoncode.Cancel, Index: 2},
		)
	} else {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: 1})
	}
	if m.DefaultButton != "" {
		return buttoncode.Resolve(m.DefaultButton, buttons, 0)
	}
	if m.DefaultNo {
		if m.ExtraButton {
			return 2
		}
		return 1
	}
	return 0
}

// Init starts the inactivity timer.
func (m Model) Init() tea.Cmd {
	return tui.TimeoutCmd(m.cfg.Timeout, 0)
}

// StartupTooSmall reports that the initial terminal was below the minimum.
func (m Model) StartupTooSmall() bool { return m.startupTooSmall }

// Cancelled reports whether Esc, Ctrl+C or the timeout closed the dialog.
func (m Model) Cancelled() bool { return m.cancelled }

// ExitCode returns 0 for Yes, 3 for Extra and 1 for No/Cancel, or 255 when
// cancelled or timed out.
func (m Model) ExitCode() int {
	if m.cancelled {
		return 255
	}
	if m.cfg.ExtraButton {
		switch tui.ClampButtonIndex(m.status, 3) {
		case 0:
			return 0
		case 1:
			return 3
		default:
			return 1
		}
	}
	if tui.ClampButtonIndex(m.status, 2) == 0 {
		return 0
	}
	return 1
}

// Update handles input, timers and resize messages.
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
	case tui.TimeoutMsg:
		if msg.Seq == m.timeoutSeq {
			m.cancelled = true
			return m, tea.Quit
		}
		return m, nil
	case tea.KeyPressMsg:
		m.timeoutSeq++
		switch msg.String() {
		case "enter":
			return m, tea.Quit
		case "tab", "shift+tab", "left", "right", "up", "down":
			m.status, _ = tui.MoveButtonFocus(m.status, m.buttonCount(), msg.String())
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		}
		return m, tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
	case tea.MouseClickMsg:
		if m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() || !tui.IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		double := m.clicks.Click(msg)
		if idx := m.hitButton(msg.X, msg.Y); idx >= 0 {
			m.status = idx
			if double {
				return m, tea.Quit
			}
		}
		return m, timer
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
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.buttonLabels())
	return row.Hit(x, y)
}

// View renders the complete dialog content and Bubble Tea view metadata.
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
	c := frame.NewCanvas(m.palette)
	frame.Paint(c, m.palette, m.cfg.Title)
	frame.PaintMessage(c, m.palette, m.cfg.Message)
	labels := m.buttonLabels()
	active := tui.ClampButtonIndex(m.status, len(labels))
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, labels)
	row.DrawActive(c, m.palette, active)
	return c.String()
}

// Yesno shows the yes/no dialog and returns its dialog exit status
// (0 Yes, 1 No, 3 Extra, 255 Esc/timeout).
func Yesno(m Yesno_config) int {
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

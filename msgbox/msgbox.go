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
package msgbox

import (
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	yoshinonerror "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	"yoshinon/internal/tui"
	"yoshinon/theme"
)

type Msgbox_config struct {
	Width         int
	Height        int
	Message       string
	Title         string
	Bgcolor       string
	Cursorcolor   string
	Boxcolor      string
	Border        string
	OKLabel       string
	ExtraButton   bool
	ExtraLabel    string
	DefaultNo     bool
	DefaultButton string
	Timeout       int
	Input         *os.File
	NoMouse       bool
}

// Model is the pure Bubble Tea model for msgbox and infobox. All geometry,
// colours and labels come from the copied config; View has no terminal side
// effects and the renderer owns the alternate screen, cursor and mouse modes.
type Model struct {
	cfg             Msgbox_config
	palette         tui.Palette
	infobox         bool
	screen          tui.Size
	sizeKnown       bool
	startupTooSmall bool
	status          int
	cancelled       bool
	timeoutSeq      int
	infoboxPersist  bool
	clicks          tui.ClickTracker
}

type infoboxRenderedMsg struct{}

// NewModel builds a message-box model with the shared button geometry.
func NewModel(m Msgbox_config) Model {
	model := baseModel(m)
	model.status = initialStatus(m)
	return model
}

// NewInfoboxModel builds the non-blocking infobox variant. It renders the
// frame and message once the terminal size is known, then quits.
func NewInfoboxModel(m Msgbox_config) Model {
	model := baseModel(m)
	model.infobox = true
	return model
}

func baseModel(m Msgbox_config) Model {
	palette := tui.DefaultPalette().WithOverrides(theme.Theme{
		Bgcolor:     m.Bgcolor,
		Boxcolor:    m.Boxcolor,
		Cursorcolor: m.Cursorcolor,
		Border:      m.Border,
	})
	return Model{cfg: m, palette: palette}
}

func (m Model) buttonCount() int {
	if m.cfg.ExtraButton {
		return 2
	}
	return 1
}

func (m Model) buttonLabels() []string {
	if m.cfg.ExtraButton {
		return []string{
			i18n.Label(m.cfg.OKLabel, i18n.MsgOK),
			i18n.Label(m.cfg.ExtraLabel, i18n.MsgExtra),
		}
	}
	return []string{i18n.Label(m.cfg.OKLabel, i18n.MsgOK)}
}

func initialStatus(m Msgbox_config) int {
	buttons := []buttoncode.Button{{Code: buttoncode.OK, Index: 0}}
	if m.ExtraButton {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Extra, Index: 1})
	}
	if m.DefaultButton != "" {
		return buttoncode.Resolve(m.DefaultButton, buttons, 0)
	}
	if m.DefaultNo {
		return buttoncode.Resolve("cancel", buttons, 0)
	}
	return 0
}

// Init starts the inactivity timer for an interactive message box.
func (m Model) Init() tea.Cmd {
	if m.infobox {
		return nil
	}
	return tui.TimeoutCmd(m.cfg.Timeout, 0)
}

// StartupTooSmall reports that the initial terminal was below the minimum
// 9x20 size and the runner should print the localized error with status 1.
func (m Model) StartupTooSmall() bool { return m.startupTooSmall }

// Cancelled reports whether Esc, Ctrl+C or the timeout closed the dialog.
func (m Model) Cancelled() bool { return m.cancelled }

// ExitCode returns the dialog exit status: 0 for OK, 3 for Extra and 255 for
// cancellation/timeout.
func (m Model) ExitCode() int {
	if m.cancelled {
		return 255
	}
	if m.cfg.ExtraButton && tui.ClampButtonIndex(m.status, 2) == 1 {
		return 3
	}
	return 0
}

// Update handles rendering-independent input, timers and resize messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		first := !m.sizeKnown
		m.screen = tui.Size{Width: msg.Width, Height: msg.Height}
		m.sizeKnown = true
		if m.infobox {
			if first {
				if m.screen.ScreenTooSmall() {
					m.startupTooSmall = true
					return m, tea.Quit
				}
				// Let Bubble Tea render the first frame on the alternate
				// screen, then redraw it inline so the infobox remains
				// visible after the program exits, like the 1.x renderer.
				return m, tea.Tick(50*time.Millisecond, func(time.Time) tea.Msg {
					return infoboxRenderedMsg{}
				})
			}
			return m, nil
		}
		if first && m.screen.ScreenTooSmall() {
			m.startupTooSmall = true
			return m, tea.Quit
		}
		return m, nil
	case infoboxRenderedMsg:
		if m.infobox {
			m.infoboxPersist = true
			return m, tea.Quit
		}
		return m, nil
	case tui.TimeoutMsg:
		if m.infobox {
			return m, nil
		}
		if msg.Seq == m.timeoutSeq {
			m.cancelled = true
			return m, tea.Quit
		}
		return m, nil
	case tea.KeyPressMsg:
		if m.infobox {
			return m, nil
		}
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
		if m.infobox || m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() || !tui.IsLeftClick(msg) {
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
	if m.infobox {
		return -1
	}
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
	v.AltScreen = !m.infobox || !m.infoboxPersist
	if m.infobox || m.cfg.NoMouse {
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
	if !m.infobox {
		labels := m.buttonLabels()
		active := tui.ClampButtonIndex(m.status, len(labels))
		row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, labels)
		row.DrawActive(c, m.palette, active)
	}
	return c.String()
}

// RunMsgbox shows the message box and returns its dialog exit status
// (0 OK, 3 Extra, 255 Esc/timeout). A terminal below 9x20 exits with the
// localized error and status 1.
func RunMsgbox(m Msgbox_config) int {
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

func Msgbox(m Msgbox_config) {
	if code := RunMsgbox(m); code != 0 {
		os.Exit(code)
	}
}

// RunInfobox draws the box and message once and returns immediately without
// waiting for input.
func RunInfobox(m Msgbox_config) int {
	result, err := tui.RunProgram(NewInfoboxModel(m), tui.ProgramConfig{DisableInput: true})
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
	return 0
}

// Infobox draws the box and message and returns immediately, without waiting
// for a key press.
func Infobox(m Msgbox_config) {
	if code := RunInfobox(m); code != 0 {
		os.Exit(code)
	}
}

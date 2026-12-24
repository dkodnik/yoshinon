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
	"fmt"
	"os"
	"syscall"
	. "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	. "yoshinon/ui"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/sys/unix"
)

var (
	width          int
	height         int
	message        string
	title          string
	border         string
	yes_label      string
	no_label       string
	extra_label    string
	extra_button   bool
	default_no     bool
	default_button string
	timeout_secs   int
	no_mouse       bool
	bgcolor        = "\033[1;48;2;100;149;237m"
	cursorcolor    = "\033[1;48;2;152;245;225m"
	boxcolor       = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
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

type model struct {
	status     int
	cancelled  bool
	timeoutSeq int
	clicks     ClickTracker
}

func buttonCount() int {
	if extra_button {
		return 3
	}
	return 2
}

func buttonLabels() []string {
	if extra_button {
		return []string{
			i18n.Label(yes_label, i18n.MsgYes),
			i18n.Label(extra_label, i18n.MsgExtra),
			i18n.Label(no_label, i18n.MsgNo),
		}
	}
	return []string{
		i18n.Label(yes_label, i18n.MsgYes),
		i18n.Label(no_label, i18n.MsgNo),
	}
}

func (m model) exitCode() int {
	if extra_button {
		switch ClampButtonIndex(m.status, 3) {
		case 0:
			return 0
		case 1:
			return 3
		default:
			return 1
		}
	}
	if ClampButtonIndex(m.status, 2) == 0 {
		return 0
	}
	return 1
}

func (m model) Init() tea.Cmd {
	// See ui.go
	Draw_borders(bgcolor, boxcolor, border, height, width)
	EnableMouse(no_mouse)
	return TimeoutCmd(timeout_secs, 0)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case TimeoutMsg:
		if msg.Seq == m.timeoutSeq {
			m.cancelled = true
			return m, tea.Quit
		}
		return m, nil
	case tea.KeyMsg:
		m.timeoutSeq++
		switch msg.String() {
		case "enter":
			return m, tea.Quit
		case "tab", "shift+tab", "left", "right", "up", "down":
			m.status, _ = MoveButtonFocus(m.status, buttonCount(), msg.String())
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		}
		return m, TimeoutCmd(timeout_secs, m.timeoutSeq)
	case tea.MouseClickMsg:
		if no_mouse || !IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		labels := buttonLabels()
		double := m.clicks.Click(msg)
		wsrow, wscol := TermSize()
		row := (wsrow-height)/2 + height
		col := (wscol-width)/2 + 3
		if idx := HitButton(width, labels, row, col, msg.X, msg.Y); idx >= 0 {
			m.status = idx
			if double {
				return m, tea.Quit
			}
		}
		return m, timer
	}
	return m, nil
}

func (m model) View() tea.View {
	fmt.Fprint(os.Stderr, "\033[1H"+bgcolor)
	ws, err := unix.IoctlGetWinsize(syscall.Stderr, unix.TIOCGWINSZ)
	if err != nil {
		panic(err)
	}
	wsrow := int(ws.Row)
	wscol := int(ws.Col)
	control := ""
	row := (wsrow-height)/2 + 3
	col := ((wscol / 2) - Width(message)/2) + 2
	control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
	// See ui.go
	Show_message(message, title, boxcolor, width, height)
	row = (wsrow-height)/2 + height
	col = (wscol-width)/2 + 3
	control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
	labels := buttonLabels()
	active := ClampButtonIndex(m.status, len(labels))
	fmt.Fprint(os.Stderr, control+RenderButtons(width, labels, active, boxcolor, cursorcolor))
	return tea.NewView(boxcolor)
}

func initialStatus() int {
	buttons := []buttoncode.Button{{Code: buttoncode.OK, Index: 0}}
	if extra_button {
		buttons = append(buttons,
			buttoncode.Button{Code: buttoncode.Extra, Index: 1},
			buttoncode.Button{Code: buttoncode.Cancel, Index: 2},
		)
	} else {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: 1})
	}
	if default_button != "" {
		return buttoncode.Resolve(default_button, buttons, 0)
	}
	if default_no {
		return buttonCount() - 1
	}
	return 0
}

func Yesno(m Yesno_config) int {
	height = m.Height
	width = m.Width
	message = m.Message
	if m.Bgcolor != "" {
		bgcolor = m.Bgcolor
	}
	if m.Boxcolor != "" {
		boxcolor = m.Boxcolor
	}
	if m.Cursorcolor != "" {
		cursorcolor = m.Cursorcolor
	}
	if m.Border == "" {
		m.Border = "rounded"
	}
	border = m.Border
	title = m.Title
	yes_label = m.YesLabel
	no_label = m.NoLabel
	extra_button = m.ExtraButton
	extra_label = m.ExtraLabel
	default_no = m.DefaultNo
	default_button = m.DefaultButton
	timeout_secs = m.Timeout
	no_mouse = m.NoMouse
	// Check window size.
	ws, err := unix.IoctlGetWinsize(syscall.Stderr, unix.TIOCGWINSZ)
	if err != nil {
		panic(err)
	}
	wsrow := int(ws.Row)
	wscol := int(ws.Col)
	var ok bool
	height, width, ok = FitSize(wsrow, wscol, height, width)
	if !ok {
		Error(i18n.T(i18n.MsgWindowSmall))
		os.Exit(1)
	}
	start := initialStatus()
	p := NewProgram(model{status: start}, m.Input)
	r, _ := p.Run()
	DisableMouse(no_mouse)
	fmt.Fprint(os.Stderr, "\033[?25h\033c")
	if r.(model).cancelled {
		return 255
	}
	return r.(model).exitCode()
}

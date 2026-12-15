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

package inputbox

import (
	"fmt"
	"os"
	"syscall"
	. "yoshinon/error"
	i18n "yoshinon/i18n"
	. "yoshinon/ui"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"golang.org/x/sys/unix"
)

var (
	_init       string
	width       int
	height      int
	listheight  int
	message     string
	title       string
	border      string
	bgcolor     = "\033[1;48;2;100;149;237m"
	cursorcolor = "\033[1;48;2;152;245;225m"
	boxcolor    = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
)

type Inputbox_config struct {
	Init        string
	Width       int
	Height      int
	Listheight  int
	Message     string
	Title       string
	Bgcolor     string
	Cursorcolor string
	Boxcolor    string
	Border      string
}
type model struct {
	textInput textinput.Model
	// For yesno buttons.
	yesno     int
	cancelled bool
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = ""
	ti.Prompt = ""
	ti.Focus()
	ti.CharLimit = width - 4
	ti.SetWidth(20)
	if _init != "" {
		ti.SetValue(_init)
	}
	return model{
		textInput: ti,
		yesno:     0,
	}
}
func (m model) Init() tea.Cmd {
	if _init != "" {
		m.textInput.SetValue(_init)
	}
	// See ui.go
	Draw_borders(bgcolor, boxcolor, border, height, width)
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			if m.yesno < 3 {
				m.yesno++
			} else {
				m.yesno = 1
			}
		case "enter":
			return m, tea.Quit
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "left", "right":
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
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
	row = ((wsrow / 2) - (listheight / 2)) + 2
	col = ((wscol - width) / 2) + 3
	control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
	space := ""
	for i := Width(m.textInput.Value()); i < width-3; i++ {
		space += " "
	}
	fmt.Fprint(os.Stderr, control+bgcolor+m.textInput.Value()+cursorcolor+" "+bgcolor+space+boxcolor)
	row = (wsrow-height)/2 + height
	col = (wscol-width)/2 + 3
	control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
	space = ""
	for i := 0; i < width-2-Width(i18n.Button(i18n.MsgOK))-Width(i18n.Button(i18n.MsgCancel)); i++ {
		space += " "
	}
	if m.yesno == 2 {
		fmt.Fprint(os.Stderr, cursorcolor+control+i18n.Button(i18n.MsgOK)+"\033[0m"+boxcolor+space+i18n.Button(i18n.MsgCancel)+"\n")
	} else if m.yesno == 3 {
		fmt.Fprint(os.Stderr, "\033[0m"+control+boxcolor+i18n.Button(i18n.MsgOK)+space+cursorcolor+i18n.Button(i18n.MsgCancel)+"\n")
	} else {
		fmt.Fprint(os.Stderr, control+boxcolor+i18n.Button(i18n.MsgOK)+space+i18n.Button(i18n.MsgCancel)+"\n")
	}
	v := tea.NewView(boxcolor)
	v.AltScreen = true
	return v
}

func Inputbox(m Inputbox_config) string {
	height = m.Height
	width = m.Width
	listheight = m.Listheight
	message = m.Message
	title = m.Title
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
	if m.Init != "" {
		_init = m.Init
	}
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
	p := tea.NewProgram(initialModel(), tea.WithOutput(os.Stderr))
	r, _ := p.Run()
	fmt.Fprint(os.Stderr, "\033[?25h\033c")
	if r.(model).cancelled {
		os.Exit(255)
	}
	if r.(model).yesno == 3 {
		os.Exit(1)
	}
	return r.(model).textInput.Value()
}

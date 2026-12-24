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
	"yoshinon/internal/buttoncode"
	. "yoshinon/ui"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"golang.org/x/sys/unix"
)

var (
	_init          string
	width          int
	height         int
	listheight     int
	message        string
	title          string
	border         string
	ok_label       string
	cancel_label   string
	extra_label    string
	no_cancel      bool
	no_ok          bool
	extra_button   bool
	default_no     bool
	default_button string
	max_input      int
	timeout_secs   int
	no_mouse       bool
	bgcolor        = "\033[1;48;2;100;149;237m"
	cursorcolor    = "\033[1;48;2;152;245;225m"
	boxcolor       = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
)

type Inputbox_config struct {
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
	Input         *os.File
	NoMouse       bool
}
type model struct {
	textInput textinput.Model
	// For yesno buttons.
	yesno      int
	cancelled  bool
	timeoutSeq int
	clicks     ClickTracker
}

// okShown reports whether the OK button is rendered.  Like dialog, --nook is
// ignored when no other button would remain.
func okShown() bool {
	return !(no_ok && (extra_button || !no_cancel))
}

func lastFocusState() int {
	last := 1
	if okShown() {
		last++
	}
	if extra_button {
		last++
	}
	if !no_cancel {
		last++
	}
	return last
}

func extraFocusState() int {
	state := 2
	if okShown() {
		state++
	}
	return state
}

func cancelFocusState() int {
	state := 2
	if okShown() {
		state++
	}
	if extra_button {
		state++
	}
	return state
}

func cycleFocus(state, delta int) int {
	last := lastFocusState()
	if state < 1 || state > last {
		return 1
	}
	state += delta
	if state > last {
		state = 1
	}
	if state < 1 {
		state = last
	}
	return state
}

func moveButtonFocus(state int, key string) int {
	last := lastFocusState()
	if state < 2 || state > last {
		return state
	}
	switch key {
	case "left", "up":
		if state > 2 {
			state--
		}
	case "right", "down":
		if state < last {
			state++
		}
	}
	return state
}

func isExtraFocus(state int) bool {
	return extra_button && state == extraFocusState()
}

func isCancelFocus(state int) bool {
	return !no_cancel && state == cancelFocusState()
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = ""
	ti.Prompt = ""
	ti.Focus()
	limit := width - 4
	if max_input > 0 {
		limit = max_input
	}
	ti.CharLimit = limit
	ti.SetWidth(20)
	if _init != "" {
		ti.SetValue(_init)
	}
	start := 1
	if default_button != "" {
		buttons := make([]buttoncode.Button, 0, 3)
		if okShown() {
			buttons = append(buttons, buttoncode.Button{Code: buttoncode.OK, Index: 2})
		}
		if extra_button {
			buttons = append(buttons, buttoncode.Button{Code: buttoncode.Extra, Index: extraFocusState()})
		}
		if !no_cancel {
			buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: cancelFocusState()})
		}
		start = buttoncode.Resolve(default_button, buttons, 2)
	} else if default_no {
		if no_cancel {
			start = 2
		} else {
			start = cancelFocusState()
		}
	}
	return model{
		textInput: ti,
		yesno:     start,
	}
}
func (m model) Init() tea.Cmd {
	if _init != "" {
		m.textInput.SetValue(_init)
	}
	// See ui.go
	Draw_borders(bgcolor, boxcolor, border, height, width)
	EnableMouse(no_mouse)
	return tea.Batch(textinput.Blink, TimeoutCmd(timeout_secs, 0))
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
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		switch msg.String() {
		case "tab":
			m.yesno = cycleFocus(m.yesno, 1)
			return m, timer
		case "shift+tab":
			m.yesno = cycleFocus(m.yesno, -1)
			return m, timer
		case "enter":
			return m, tea.Quit
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "left", "right":
			if extra_button && m.yesno >= 2 {
				m.yesno = moveButtonFocus(m.yesno, msg.String())
			}
			return m, timer
		case "up", "down":
			if extra_button && m.yesno >= 2 {
				m.yesno = moveButtonFocus(m.yesno, msg.String())
				return m, timer
			}
		}
		var cmd tea.Cmd
		if m.yesno == 1 {
			m.textInput, cmd = m.textInput.Update(msg)
		}
		return m, tea.Batch(cmd, timer)
	case tea.MouseClickMsg:
		if no_mouse || !IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		labels := []string{}
		if okShown() {
			labels = append(labels, i18n.Label(ok_label, i18n.MsgOK))
		}
		if extra_button {
			labels = append(labels, i18n.Label(extra_label, i18n.MsgExtra))
		}
		if !no_cancel {
			labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
		}
		double := m.clicks.Click(msg)
		wsrow, wscol := TermSize()
		row := (wsrow-height)/2 + height
		col := (wscol-width)/2 + 3
		if idx := HitButton(width, labels, row, col, msg.X, msg.Y); idx >= 0 {
			m.yesno = idx + 2
			if double {
				return m, tea.Quit
			}
			return m, timer
		}
		fieldRow := ((wsrow / 2) - (listheight / 2)) + 2
		fieldCol := ((wscol - width) / 2) + 3
		if HitRect(fieldRow, fieldCol, 1, width-2, msg.X, msg.Y) {
			m.yesno = 1
			m.textInput.Focus()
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
	row = ((wsrow / 2) - (listheight / 2)) + 2
	col = ((wscol - width) / 2) + 3
	control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
	value := Clip(m.textInput.Value(), width-4)
	space := ""
	for i := Width(value); i < width-3; i++ {
		space += " "
	}
	fmt.Fprint(os.Stderr, control+bgcolor+value+cursorcolor+" "+bgcolor+space+boxcolor)
	row = (wsrow-height)/2 + height
	col = (wscol-width)/2 + 3
	control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
	labels := []string{}
	if okShown() {
		labels = append(labels, i18n.Label(ok_label, i18n.MsgOK))
	}
	if extra_button {
		labels = append(labels, i18n.Label(extra_label, i18n.MsgExtra))
	}
	if !no_cancel {
		labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
	}
	active := -1
	if m.yesno >= 2 && m.yesno <= lastFocusState() {
		active = m.yesno - 2
	}
	fmt.Fprint(os.Stderr, control+RenderButtons(width, labels, active, boxcolor, cursorcolor))
	return tea.NewView(boxcolor)
}

// RunInputbox shows the input box and returns its value with the dialog exit
// status (0 OK, 3 Extra, 1 Cancel, 255 Esc/timeout).
func RunInputbox(m Inputbox_config) (string, int) {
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
	_init = m.Init
	ok_label = m.OKLabel
	cancel_label = m.CancelLabel
	extra_button = m.ExtraButton
	extra_label = m.ExtraLabel
	no_cancel = m.NoCancel
	no_ok = m.NoOK
	default_no = m.DefaultNo
	default_button = m.DefaultButton
	max_input = m.MaxInput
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
	p := NewProgram(initialModel(), m.Input)
	r, _ := p.Run()
	DisableMouse(no_mouse)
	fmt.Fprint(os.Stderr, "\033[?25h\033c")
	res := r.(model)
	if res.cancelled {
		return "", 255
	}
	if isCancelFocus(res.yesno) {
		return "", 1
	}
	code := 0
	if isExtraFocus(res.yesno) {
		code = 3
	}
	return res.textInput.Value(), code
}

func Inputbox(m Inputbox_config) string {
	value, code := RunInputbox(m)
	if code != 0 {
		os.Exit(code)
	}
	return value
}

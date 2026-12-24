// SPDX-License-Identifier: MIT

// Package timebox implements the dialog --timebox time picker.
package timebox

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/sys/unix"
	. "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	"yoshinon/internal/strftime"
	. "yoshinon/ui"
)

type Timebox_config struct {
	Message       string
	Height        int
	Width         int
	Hour          int
	Minute        int
	Second        int
	TimeFormat    string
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
	Timeout       int
	Input         *os.File
	NoMouse       bool
}

var (
	width          int
	height         int
	message        string
	title          string
	border         string
	ok_label       string
	cancel_label   string
	no_cancel      bool
	default_no     bool
	default_button string
	time_format    string
	timeout_secs   int
	no_mouse       bool
	bgcolor        = "\033[1;48;2;100;149;237m"
	cursorcolor    = "\033[1;48;2;152;245;225m"
	boxcolor       = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
)

type model struct {
	hour, minute, second int
	focus                int // 0 hour, 1 minute, 2 second, 3 OK, 4 Cancel
	chosen               bool
	cancel               bool
	cancelCode           int
	timeoutSeq           int
	clicks               ClickTracker
}

func wrap(v, max int) int {
	if max <= 0 {
		return 0
	}
	v %= max
	if v < 0 {
		v += max
	}
	return v
}

func (m *model) adjust(delta int) {
	switch m.focus {
	case 0:
		m.hour = wrap(m.hour+delta, 24)
	case 1:
		m.minute = wrap(m.minute+delta, 60)
	case 2:
		m.second = wrap(m.second+delta, 60)
	}
}

func defaultFocusState() int {
	buttons := []buttoncode.Button{{Code: buttoncode.OK, Index: 3}}
	if !no_cancel {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: 4})
	}
	return buttoncode.Resolve(default_button, buttons, 3)
}

func (m model) Init() tea.Cmd {
	Draw_borders(bgcolor, boxcolor, border, height, width)
	EnableMouse(no_mouse)
	return TimeoutCmd(timeout_secs, 0)
}

func (m model) activate() (tea.Model, tea.Cmd) {
	if m.focus == 4 && !no_cancel {
		m.cancel = true
		m.cancelCode = 1
	} else {
		m.chosen = true
	}
	return m, tea.Quit
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case TimeoutMsg:
		if msg.Seq == m.timeoutSeq {
			m.cancel = true
			m.cancelCode = 255
			return m, tea.Quit
		}
		return m, nil
	case tea.KeyMsg:
		m.timeoutSeq++
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		key := msg.String()
		maxFocus := 4
		if no_cancel {
			maxFocus = 3
		}
		switch key {
		case "enter":
			return m.activate()
		case "esc", "ctrl+c":
			m.cancel = true
			m.cancelCode = 255
			return m, tea.Quit
		case "tab":
			if m.focus >= maxFocus {
				m.focus = 0
			} else {
				m.focus++
			}
		case "shift+tab":
			if m.focus == 0 {
				m.focus = maxFocus
			} else {
				m.focus--
			}
		case "left", "h", "down", "j", "-":
			if m.focus < 3 {
				m.adjust(-1)
			} else if m.focus > 3 {
				m.focus--
			} else {
				m.focus = 2
			}
		case "right", "l", "up", "k", "+":
			if m.focus < 3 {
				m.adjust(1)
			} else if m.focus < maxFocus {
				m.focus++
			} else {
				m.focus = 0
			}
		}
		return m, timer
	case tea.MouseClickMsg:
		if no_mouse || !IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		double := m.clicks.Click(msg)
		wsrow, wscol := TermSize()
		buttonRow := (wsrow-height)/2 + height
		buttonCol := (wscol-width)/2 + 3
		labels := []string{i18n.Label(ok_label, i18n.MsgOK)}
		if !no_cancel {
			labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
		}
		if idx := HitButton(width, labels, buttonRow, buttonCol, msg.X, msg.Y); idx >= 0 {
			m.focus = 3 + idx
			if double {
				return m.activate()
			}
			return m, timer
		}
		topRow := max((wsrow-height)/2+1, 1)
		innerCol := (wscol-width)/2 + 2
		if innerCol < 1 {
			innerCol = 1
		}
		innerWidth := width - 2
		if innerWidth < 1 {
			innerWidth = 1
		}
		left := max((innerWidth-14)/2, 0)
		timeRow := topRow + 4
		if msg.Y+1 == timeRow {
			start := innerCol + left
			if HitRect(timeRow, start, 1, 4, msg.X, msg.Y) {
				m.focus = 0
			} else if HitRect(timeRow, start+5, 1, 4, msg.X, msg.Y) {
				m.focus = 1
			} else if HitRect(timeRow, start+10, 1, 4, msg.X, msg.Y) {
				m.focus = 2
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
	Show_message(message, title, boxcolor, width, height)
	topRow := max((wsrow-height)/2+1, 1)
	innerCol := (wscol-width)/2 + 2
	if innerCol < 1 {
		innerCol = 1
	}
	innerWidth := width - 2
	if innerWidth < 1 {
		innerWidth = 1
	}
	row := topRow + 4
	parts := []string{
		fmt.Sprintf(" %02d ", m.hour),
		fmt.Sprintf(" %02d ", m.minute),
		fmt.Sprintf(" %02d ", m.second),
	}
	var line strings.Builder
	for i, part := range parts {
		if i > 0 {
			line.WriteString(":")
		}
		if m.focus == i {
			line.WriteString(cursorcolor + part + "\033[0m" + bgcolor)
		} else {
			line.WriteString(part)
		}
	}
	const plainWidth = 14
	text := line.String()
	left := max((innerWidth-plainWidth)/2, 0)
	padding := innerWidth - plainWidth - left
	if padding < 0 {
		padding = 0
	}
	fmt.Fprintf(os.Stderr, "\033[%d;%dH%s%s%s%s\033[0m%s", row, innerCol, bgcolor, strings.Repeat(" ", left), text, strings.Repeat(" ", padding), boxcolor)
	row = (wsrow-height)/2 + height
	col := (wscol-width)/2 + 3
	labels := []string{i18n.Label(ok_label, i18n.MsgOK)}
	if !no_cancel {
		labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
	}
	active := -1
	if m.focus == 3 {
		active = 0
	} else if m.focus == 4 && !no_cancel {
		active = 1
	}
	fmt.Fprint(os.Stderr, fmt.Sprintf("\033[%d;%dH", row, col)+RenderButtons(width, labels, active, boxcolor, cursorcolor))
	return tea.NewView(boxcolor)
}

// RunTimebox shows the time picker and returns the formatted time with the
// dialog exit status (0 OK, 1 Cancel, 255 Esc/timeout).
func RunTimebox(m Timebox_config) (string, int) {
	now := time.Now()
	hour := m.Hour
	if hour < 0 {
		hour = now.Hour()
	}
	minute := m.Minute
	if minute < 0 {
		minute = now.Minute()
	}
	second := m.Second
	if second < 0 {
		second = now.Second()
	}
	hour = wrap(hour, 24)
	minute = wrap(minute, 60)
	second = wrap(second, 60)
	height = m.Height
	width = m.Width
	message = m.Message
	title = m.Title
	time_format = m.TimeFormat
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
	ok_label = m.OKLabel
	cancel_label = m.CancelLabel
	no_cancel = m.NoCancel
	default_no = m.DefaultNo
	default_button = m.DefaultButton
	timeout_secs = m.Timeout
	no_mouse = m.NoMouse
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
	initial := model{hour: hour, minute: minute, second: second}
	if default_button != "" {
		initial.focus = defaultFocusState()
	} else if default_no && !no_cancel {
		initial.focus = 4
	}
	p := NewProgram(initial, m.Input)
	r, _ := p.Run()
	DisableMouse(no_mouse)
	fmt.Fprint(os.Stderr, "\033[?25h\033c")
	res := r.(model)
	if res.cancel || !res.chosen {
		if res.cancelCode == 0 {
			res.cancelCode = 255
		}
		return "", res.cancelCode
	}
	out := ""
	if time_format != "" {
		now := time.Now()
		t := time.Date(now.Year(), now.Month(), now.Day(), res.hour, res.minute, res.second, 0, time.Local)
		out = strftime.Format(t, time_format)
	}
	if out == "" {
		out = fmt.Sprintf("%02d:%02d:%02d", res.hour, res.minute, res.second)
	}
	return out, 0
}

func Timebox(m Timebox_config) string {
	value, code := RunTimebox(m)
	if code != 0 {
		os.Exit(code)
	}
	return value
}

// SPDX-License-Identifier: MIT

// Package pause implements the dialog --pause countdown box.
package pause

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
	. "yoshinon/ui"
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
	seconds_orig   int
	no_mouse       bool
	bgcolor        = "\033[1;48;2;100;149;237m"
	cursorcolor    = "\033[1;48;2;152;245;225m"
	boxcolor       = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
)

type tickMsg struct{}

type model struct {
	remaining  int
	button     int // 0 = OK, 1 = Cancel
	cancelled  bool
	cancelCode int
	clicks     ClickTracker
}

func defaultButtonIndex() int {
	buttons := []buttoncode.Button{{Code: buttoncode.OK, Index: 0}}
	if !no_cancel {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: 1})
	}
	return buttoncode.Resolve(default_button, buttons, 0)
}

func (m model) Init() tea.Cmd {
	Draw_borders(bgcolor, boxcolor, border, height, width)
	EnableMouse(no_mouse)
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m model) activate() (tea.Model, tea.Cmd) {
	if m.button == 1 {
		m.cancelled = true
		m.cancelCode = 1
	}
	return m, tea.Quit
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		if m.remaining <= 1 {
			m.remaining = 0
			return m, tea.Quit
		}
		m.remaining--
		return m, tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "shift+tab", "left", "right", "up", "down":
			if !no_cancel {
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
		if no_mouse || !IsLeftClick(msg) {
			return m, nil
		}
		double := m.clicks.Click(msg)
		wsrow, wscol := TermSize()
		row := (wsrow-height)/2 + height
		col := (wscol-width)/2 + 3
		labels := []string{i18n.Label(ok_label, i18n.MsgOK)}
		if !no_cancel {
			labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
		}
		if idx := HitButton(width, labels, row, col, msg.X, msg.Y); idx >= 0 {
			m.button = idx
			if double {
				return m.activate()
			}
		}
	}
	return m, nil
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

func (m model) View() tea.View {
	fmt.Fprint(os.Stderr, "\033[1H"+bgcolor)
	ws, err := unix.IoctlGetWinsize(syscall.Stderr, unix.TIOCGWINSZ)
	if err != nil {
		panic(err)
	}
	wsrow := int(ws.Row)
	wscol := int(ws.Col)
	Show_message(message, title, boxcolor, width, height)
	innerWidth := width - 4
	if innerWidth < 5 {
		innerWidth = 5
	}
	barWidth := innerWidth - 6
	if barWidth < 1 {
		barWidth = 1
	}
	row := (wsrow-height)/2 + height - 2
	if row < 1 {
		row = 1
	}
	col := (wscol-width)/2 + 3
	line := bar(barWidth, m.remaining, seconds_orig) + fmt.Sprintf(" %3d", m.remaining)
	line = Clip(line, innerWidth)
	padding := innerWidth - Width(line)
	if padding < 0 {
		padding = 0
	}
	fmt.Fprint(os.Stderr, fmt.Sprintf("\033[%d;%dH", row, col)+cursorcolor+line+strings.Repeat(" ", padding)+"\033[0m"+boxcolor)
	row = (wsrow-height)/2 + height
	labels := []string{i18n.Label(ok_label, i18n.MsgOK)}
	if !no_cancel {
		labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
	}
	active := m.button
	if active >= len(labels) {
		active = 0
	}
	fmt.Fprint(os.Stderr, fmt.Sprintf("\033[%d;%dH", row, col)+RenderButtons(width, labels, active, boxcolor, cursorcolor))
	return tea.NewView(boxcolor)
}

// RunPause shows the countdown and returns its dialog exit status
// (0 finished/OK, 1 Cancel, 255 Esc).
func RunPause(m Pause_config) int {
	height = m.Height
	width = m.Width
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
	ok_label = m.OKLabel
	cancel_label = m.CancelLabel
	no_cancel = m.NoCancel
	default_no = m.DefaultNo
	default_button = m.DefaultButton
	no_mouse = m.NoMouse
	seconds := m.Seconds
	if seconds <= 0 {
		seconds = 1
	}
	seconds_orig = seconds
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
	initial := model{remaining: seconds}
	if default_button != "" {
		initial.button = defaultButtonIndex()
	} else if default_no && !no_cancel {
		initial.button = 1
	}
	p := NewProgram(initial, m.Input)
	r, _ := p.Run()
	DisableMouse(no_mouse)
	fmt.Fprint(os.Stderr, "\033[?25h\033c")
	res := r.(model)
	if res.cancelled {
		if res.cancelCode == 0 {
			res.cancelCode = 255
		}
		return res.cancelCode
	}
	return 0
}

func Pause(m Pause_config) {
	if code := RunPause(m); code != 0 {
		os.Exit(code)
	}
}

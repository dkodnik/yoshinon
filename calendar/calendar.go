// SPDX-License-Identifier: MIT

// Package calendar implements the dialog --calendar date picker.
package calendar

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

type Calendar_config struct {
	Message       string
	Height        int
	Width         int
	Day           int
	Month         int
	Year          int
	DateFormat    string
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
	date_format    string
	timeout_secs   int
	no_mouse       bool
	bgcolor        = "\033[1;48;2;100;149;237m"
	cursorcolor    = "\033[1;48;2;152;245;225m"
	boxcolor       = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
)

type model struct {
	date       time.Time
	focus      int // 0 day, 1 month, 2 year, 3 OK, 4 Cancel
	chosen     bool
	cancel     bool
	cancelCode int
	timeoutSeq int
	clicks     ClickTracker
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
}

func dateWithClamp(year int, month time.Month, day int) time.Time {
	if day < 1 {
		day = 1
	}
	if maxDay := daysInMonth(year, month); day > maxDay {
		day = maxDay
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

func clampDate(t time.Time) time.Time {
	return dateWithClamp(t.Year(), t.Month(), t.Day())
}

func (m *model) shiftMonth(delta int) {
	base := time.Date(m.date.Year(), m.date.Month()+time.Month(delta), 1, 0, 0, 0, 0, time.Local)
	m.date = dateWithClamp(base.Year(), base.Month(), m.date.Day())
}

func (m *model) adjust(delta int) {
	switch m.focus {
	case 0:
		m.date = m.date.AddDate(0, 0, delta)
	case 1:
		m.shiftMonth(delta)
	case 2:
		m.date = dateWithClamp(m.date.Year()+delta, m.date.Month(), m.date.Day())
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
		case "left", "h":
			if m.focus < 3 {
				m.adjust(-1)
			} else if m.focus > 3 {
				m.focus--
			} else {
				m.focus = 2
			}
		case "right", "l":
			if m.focus < 3 {
				m.adjust(1)
			} else if m.focus < maxFocus {
				m.focus++
			} else {
				m.focus = 0
			}
		case "up", "k":
			if m.focus == 0 {
				m.adjust(-7)
			} else if m.focus < 3 {
				m.adjust(-1)
			} else {
				m.focus--
				if m.focus < 0 {
					m.focus = maxFocus
				}
			}
		case "down", "j":
			if m.focus == 0 {
				m.adjust(7)
			} else if m.focus < 3 {
				m.adjust(1)
			} else if m.focus < maxFocus {
				m.focus++
			} else {
				m.focus = 0
			}
		case "pgup":
			m.shiftMonth(-1)
		case "pgdown":
			m.shiftMonth(1)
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
		cellWidth := 4
		gridWidth := cellWidth * 7
		if gridWidth > innerWidth {
			gridWidth = innerWidth
		}
		gridCol := innerCol + max((innerWidth-gridWidth)/2, 0)
		if msg.Y+1 == topRow+3 {
			if msg.X+1 >= innerCol && msg.X+1 < innerCol+18 {
				m.focus = 1
				return m, timer
			}
			if msg.X+1 >= innerCol+19 && msg.X+1 < innerCol+28 {
				m.focus = 2
				return m, timer
			}
		}
		weekTop := topRow + 5
		if msg.Y+1 >= weekTop && msg.X+1 >= gridCol && msg.X+1 < gridCol+gridWidth {
			weekRow := msg.Y + 1 - weekTop
			cell := (msg.X + 1 - gridCol) / cellWidth
			if weekRow >= 0 && weekRow < 6 && cell >= 0 && cell < 7 {
				first := time.Date(m.date.Year(), m.date.Month(), 1, 0, 0, 0, 0, time.Local)
				day := 1 - int(first.Weekday()) + weekRow*7 + cell
				totalDays := daysInMonth(m.date.Year(), m.date.Month())
				if day >= 1 && day <= totalDays {
					m.date = dateWithClamp(m.date.Year(), m.date.Month(), day)
					m.focus = 0
				}
			}
		}
		return m, timer
	}
	return m, nil
}

func padCenter(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if Width(s) > width {
		s = Clip(s, width)
	}
	pad := width - Width(s)
	left := pad / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", pad-left)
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
	// Calendar grid is 7 cells of width 4 (3 letters plus a space) = 28 cols.
	const cellWidth = 4
	gridWidth := cellWidth * 7
	if gridWidth > innerWidth {
		gridWidth = innerWidth
	}
	gridCol := innerCol + max((innerWidth-gridWidth)/2, 0)
	writeLine := func(r int, text, color string) {
		text = Clip(text, innerWidth)
		padding := innerWidth - Width(text)
		if padding < 0 {
			padding = 0
		}
		fmt.Fprintf(os.Stderr, "\033[%d;%dH%s%s%s\033[0m%s", r, innerCol, color, text, strings.Repeat(" ", padding), boxcolor)
	}
	row := topRow + 3
	monthText := i18n.MonthName(int(m.date.Month()))
	yearText := fmt.Sprintf("%d", m.date.Year())
	if m.focus == 1 {
		left := max((innerWidth-Width(monthText))/2, 0)
		writeLine(row, strings.Repeat(" ", left)+monthText, cursorcolor)
	} else if m.focus == 2 {
		offset := 19 + max((9-Width(yearText))/2, 0)
		writeLine(row, strings.Repeat(" ", offset)+yearText, cursorcolor)
	} else {
		header := padCenter(monthText, 18) + " " + padCenter(yearText, 9)
		writeLine(row, header, bgcolor)
	}
	row++
	week := ""
	for d := 0; d < 7; d++ {
		week += padCenter(i18n.WeekdayShort(d), cellWidth)
	}
	writeLine(row, week, boxcolor)
	row++
	first := time.Date(m.date.Year(), m.date.Month(), 1, 0, 0, 0, 0, time.Local)
	startWeekday := int(first.Weekday())
	totalDays := daysInMonth(m.date.Year(), m.date.Month())
	day := 1 - startWeekday
	for weekRow := 0; weekRow < 6; weekRow++ {
		if row > topRow+height-3 {
			break
		}
		// Clear the row first so old highlights disappear.
		writeLine(row, "", bgcolor)
		for d := 0; d < 7; d++ {
			if day >= 1 && day <= totalDays {
				cellCol := gridCol + d*cellWidth
				if cellCol+cellWidth <= innerCol+innerWidth {
					text := fmt.Sprintf("%3d ", day)
					if day == m.date.Day() && m.focus == 0 {
						fmt.Fprintf(os.Stderr, "\033[%d;%dH%s%s\033[0m%s", row, cellCol, cursorcolor, text, bgcolor)
					} else {
						fmt.Fprintf(os.Stderr, "\033[%d;%dH%s%s", row, cellCol, bgcolor, text)
					}
				}
			}
			day++
		}
		row++
	}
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

// nowFunc is replaced in tests to exercise date defaults deterministically.
var nowFunc = time.Now

// RunCalendar shows the calendar and returns the formatted date with the
// dialog exit status (0 OK, 1 Cancel, 255 Esc/timeout).
func RunCalendar(m Calendar_config) (string, int) {
	now := nowFunc()
	year := m.Year
	if year <= 0 {
		year = now.Year()
	}
	month := m.Month
	if month < 1 || month > 12 {
		month = int(now.Month())
	}
	day := m.Day
	if day < 1 || day > daysInMonth(year, time.Month(month)) {
		if m.Day > 0 {
			day = daysInMonth(year, time.Month(month))
		} else {
			day = now.Day()
			if day > daysInMonth(year, time.Month(month)) {
				day = daysInMonth(year, time.Month(month))
			}
		}
	}
	height = m.Height
	width = m.Width
	message = m.Message
	title = m.Title
	date_format = m.DateFormat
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
	initial := model{date: time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)}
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
	if date_format != "" {
		out = strftime.Format(res.date, date_format)
	}
	if out == "" {
		out = fmt.Sprintf("%02d/%02d/%d", res.date.Day(), int(res.date.Month()), res.date.Year())
	}
	return out, 0
}

func Calendar(m Calendar_config) string {
	value, code := RunCalendar(m)
	if code != 0 {
		os.Exit(code)
	}
	return value
}

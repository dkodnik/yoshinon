// SPDX-License-Identifier: MIT

// Package pickerdlg implements the pure Bubble Tea models shared by the
// calendar and timebox widgets.
package pickerdlg

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	"yoshinon/internal/strftime"
	"yoshinon/internal/tui"
	"yoshinon/theme"
)

// Kind selects calendar or timebox behaviour.
type Kind int

const (
	// Calendar selects a date from a month grid.
	Calendar Kind = iota
	// Timebox selects an hour, minute and second.
	Timebox
)

// Config carries the explicit widget configuration. Models never consult
// package-level option globals; Now injects the clock used for defaults and
// time formatting.
type Config struct {
	Kind          Kind
	Width         int
	Height        int
	Message       string
	Title         string
	Day           int
	Month         int
	Year          int
	Hour          int
	Minute        int
	Second        int
	DateFormat    string
	TimeFormat    string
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
	NoMouse       bool
	Now           time.Time
}

// Model is the pure Bubble Tea model for calendar and timebox dialogs.
type Model struct {
	cfg             Config
	palette         tui.Palette
	screen          tui.Size
	sizeKnown       bool
	startupTooSmall bool
	clock           time.Time

	// Calendar state.
	date time.Time

	// Timebox state.
	hour, minute, second int

	// Shared selection/focus state: 0..2 are grid cells/fields, 3 is OK and
	// 4 is Cancel.
	focus        int
	chosen       bool
	cancelButton bool
	cancelled    bool
	timeoutSeq   int
	clicks       tui.ClickTracker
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

// NewModel builds a picker model from explicit configuration.
func NewModel(cfg Config) Model {
	now := cfg.Now
	if now.IsZero() {
		now = time.Now()
	}
	palette := tui.DefaultPalette().WithOverrides(theme.Theme{
		Bgcolor:     cfg.Bgcolor,
		Boxcolor:    cfg.Boxcolor,
		Cursorcolor: cfg.Cursorcolor,
		Border:      cfg.Border,
	})
	m := Model{cfg: cfg, palette: palette, clock: now}
	if cfg.Kind == Calendar {
		year := cfg.Year
		if year <= 0 {
			year = now.Year()
		}
		month := cfg.Month
		if month < 1 || month > 12 {
			month = int(now.Month())
		}
		day := cfg.Day
		if day < 1 || day > daysInMonth(year, time.Month(month)) {
			if cfg.Day > 0 {
				day = daysInMonth(year, time.Month(month))
			} else {
				day = now.Day()
				if day > daysInMonth(year, time.Month(month)) {
					day = daysInMonth(year, time.Month(month))
				}
			}
		}
		m.date = time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)
	} else {
		hour := cfg.Hour
		if hour < 0 {
			hour = now.Hour()
		}
		minute := cfg.Minute
		if minute < 0 {
			minute = now.Minute()
		}
		second := cfg.Second
		if second < 0 {
			second = now.Second()
		}
		m.hour = wrap(hour, 24)
		m.minute = wrap(minute, 60)
		m.second = wrap(second, 60)
	}
	m.focus = initialFocus(cfg)
	return m
}

func initialFocus(cfg Config) int {
	if cfg.DefaultButton != "" {
		buttons := []buttoncode.Button{{Code: buttoncode.OK, Index: 3}}
		if !cfg.NoCancel {
			buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: 4})
		}
		return buttoncode.Resolve(cfg.DefaultButton, buttons, 3)
	}
	if cfg.DefaultNo && !cfg.NoCancel {
		return 4
	}
	return 0
}

func (m Model) buttonLabels() []string {
	labels := []string{i18n.Label(m.cfg.OKLabel, i18n.MsgOK)}
	if !m.cfg.NoCancel {
		labels = append(labels, i18n.Label(m.cfg.CancelLabel, i18n.MsgCancel))
	}
	return labels
}

// Init starts the inactivity timer.
func (m Model) Init() tea.Cmd {
	return tui.TimeoutCmd(m.cfg.Timeout, 0)
}

// StartupTooSmall reports that the initial terminal was below the minimum.
func (m Model) StartupTooSmall() bool { return m.startupTooSmall }

// Cancelled reports whether Esc, Ctrl+C or the timeout closed the dialog.
func (m Model) Cancelled() bool { return m.cancelled || m.cancelButton }

// ExitCode returns 0 for OK, 1 for Cancel and 255 for Esc/Ctrl+C/timeout.
func (m Model) ExitCode() int {
	if m.cancelled {
		return 255
	}
	if m.cancelButton {
		return 1
	}
	if m.chosen {
		return 0
	}
	return 255
}

// Date returns the currently selected calendar date.
func (m Model) Date() time.Time { return m.date }

// HourMinuteSecond returns the currently selected time components.
func (m Model) HourMinuteSecond() (int, int, int) { return m.hour, m.minute, m.second }

// Value returns the formatted date or time for an accepted dialog and an empty
// string for cancel exits.
func (m Model) Value() string {
	if m.ExitCode() != 0 {
		return ""
	}
	if m.cfg.Kind == Calendar {
		out := ""
		if m.cfg.DateFormat != "" {
			out = strftime.Format(m.date, m.cfg.DateFormat)
		}
		if out == "" {
			out = fmt.Sprintf("%02d/%02d/%d", m.date.Day(), int(m.date.Month()), m.date.Year())
		}
		return out
	}
	out := ""
	if m.cfg.TimeFormat != "" {
		t := time.Date(m.clock.Year(), m.clock.Month(), m.clock.Day(), m.hour, m.minute, m.second, 0, time.Local)
		out = strftime.Format(t, m.cfg.TimeFormat)
	}
	if out == "" {
		out = fmt.Sprintf("%02d:%02d:%02d", m.hour, m.minute, m.second)
	}
	return out
}

func (m *Model) shiftMonth(delta int) {
	base := time.Date(m.date.Year(), m.date.Month()+time.Month(delta), 1, 0, 0, 0, 0, time.Local)
	m.date = dateWithClamp(base.Year(), base.Month(), m.date.Day())
}

func (m *Model) adjustDate(delta int) {
	switch m.focus {
	case 0:
		m.date = m.date.AddDate(0, 0, delta)
	case 1:
		m.shiftMonth(delta)
	case 2:
		m.date = dateWithClamp(m.date.Year()+delta, m.date.Month(), m.date.Day())
	}
}

func (m *Model) adjustTime(delta int) {
	switch m.focus {
	case 0:
		m.hour = wrap(m.hour+delta, 24)
	case 1:
		m.minute = wrap(m.minute+delta, 60)
	case 2:
		m.second = wrap(m.second+delta, 60)
	}
}

func (m Model) activate() (tea.Model, tea.Cmd) {
	if m.focus == 4 && !m.cfg.NoCancel {
		m.cancelButton = true
	} else {
		m.chosen = true
	}
	return m, tea.Quit
}

func (m Model) maxFocus() int {
	if m.cfg.NoCancel {
		return 3
	}
	return 4
}

func (m Model) frame() (tui.Frame, bool) {
	return tui.NewFrame(m.screen, m.cfg.Height, m.cfg.Width, m.palette.Border)
}

func (m Model) innerWidth(frame tui.Frame) int {
	return max(1, frame.Layout.Inner.Width-2)
}

func (m Model) innerX(frame tui.Frame) int {
	return frame.Layout.Inner.X
}

func (m Model) hitButton(x, y int) int {
	frame, ok := m.frame()
	if !ok {
		return -1
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.buttonLabels())
	return row.Hit(x, y)
}

func (m Model) timeFieldRects(frame tui.Frame) [3]tui.Rect {
	var rects [3]tui.Rect
	innerW := m.innerWidth(frame)
	left := max((innerW-14)/2, 0)
	start := m.innerX(frame) + left
	y := frame.Layout.MessageY + 2
	for i := range rects {
		rects[i] = tui.Rect{X: start + i*5, Y: y, Width: 4, Height: 1}
	}
	return rects
}

func (m Model) calendarGrid(frame tui.Frame) (gridCol, gridWidth, weekTop int) {
	innerW := m.innerWidth(frame)
	gridWidth = 4 * 7
	if gridWidth > innerW {
		gridWidth = innerW
	}
	gridCol = m.innerX(frame) + max((innerW-gridWidth)/2, 0)
	weekTop = frame.Layout.MessageY + 3
	return gridCol, gridWidth, weekTop
}

// Update handles keyboard, mouse, timer and resize messages. Release events
// are deliberately ignored; repeated key presses are normal presses.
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
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		key := msg.String()
		maxFocus := m.maxFocus()
		switch key {
		case "enter":
			return m.activate()
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "tab":
			if m.focus >= maxFocus {
				m.focus = 0
			} else {
				m.focus++
			}
		case "shift+tab":
			if m.focus <= 0 {
				m.focus = maxFocus
			} else {
				m.focus--
			}
		default:
			if m.cfg.Kind == Calendar {
				m.updateCalendarKey(key, maxFocus)
			} else {
				m.updateTimeboxKey(key, maxFocus)
			}
		}
		return m, timer
	case tea.MouseClickMsg:
		if m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() || !tui.IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		double := m.clicks.Click(msg)
		if idx := m.hitButton(msg.X, msg.Y); idx >= 0 {
			m.focus = 3 + idx
			if double {
				return m.activate()
			}
			return m, timer
		}
		if m.cfg.Kind == Calendar {
			if frame, ok := m.frame(); ok {
				m.hitCalendar(msg.X, msg.Y, frame)
			}
		} else if frame, ok := m.frame(); ok {
			for i, rect := range m.timeFieldRects(frame) {
				if rect.Contains(msg.X, msg.Y) {
					m.focus = i
					break
				}
			}
		}
		return m, timer
	}
	return m, nil
}

func (m *Model) updateCalendarKey(key string, maxFocus int) {
	switch key {
	case "left", "h":
		if m.focus < 3 {
			m.adjustDate(-1)
		} else if m.focus > 3 {
			m.focus--
		} else {
			m.focus = 2
		}
	case "right", "l":
		if m.focus < 3 {
			m.adjustDate(1)
		} else if m.focus < maxFocus {
			m.focus++
		} else {
			m.focus = 0
		}
	case "up", "k":
		if m.focus == 0 {
			m.adjustDate(-7)
		} else if m.focus < 3 {
			m.adjustDate(-1)
		} else {
			m.focus--
			if m.focus < 0 {
				m.focus = maxFocus
			}
		}
	case "down", "j":
		if m.focus == 0 {
			m.adjustDate(7)
		} else if m.focus < 3 {
			m.adjustDate(1)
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
}

func (m *Model) updateTimeboxKey(key string, maxFocus int) {
	switch key {
	case "left", "h", "down", "j", "-":
		if m.focus < 3 {
			m.adjustTime(-1)
		} else if m.focus > 3 {
			m.focus--
		} else {
			m.focus = 2
		}
	case "right", "l", "up", "k", "+":
		if m.focus < 3 {
			m.adjustTime(1)
		} else if m.focus < maxFocus {
			m.focus++
		} else {
			m.focus = 0
		}
	}
}

func (m *Model) hitCalendar(x, y int, frame tui.Frame) {
	innerX := m.innerX(frame)
	innerW := m.innerWidth(frame)
	headerY := frame.Layout.MessageY + 1
	if y == headerY {
		if x >= innerX && x < innerX+18 {
			m.focus = 1
			return
		}
		if x >= innerX+19 && x < innerX+28 {
			m.focus = 2
			return
		}
	}
	gridCol, gridWidth, weekTop := m.calendarGrid(frame)
	if y < weekTop || x < gridCol || x >= gridCol+gridWidth {
		return
	}
	if innerW <= 0 {
		return
	}
	weekRow := y - weekTop
	cell := (x - gridCol) / 4
	if weekRow < 0 || weekRow >= 6 || cell < 0 || cell >= 7 {
		return
	}
	first := time.Date(m.date.Year(), m.date.Month(), 1, 0, 0, 0, 0, time.Local)
	day := 1 - int(first.Weekday()) + weekRow*7 + cell
	totalDays := daysInMonth(m.date.Year(), m.date.Month())
	if day >= 1 && day <= totalDays {
		m.date = dateWithClamp(m.date.Year(), m.date.Month(), day)
		m.focus = 0
	}
}

func padCenter(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if tui.Width(s) > width {
		s = tui.Clip(s, width)
	}
	pad := width - tui.Width(s)
	left := pad / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", pad-left)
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
	if m.cfg.Kind == Calendar {
		m.drawCalendar(c, frame)
	} else {
		m.drawTimebox(c, frame)
	}
	m.drawButtons(c, frame)
	return c.String()
}

func (m Model) writeInnerLine(c *tui.Canvas, frame tui.Frame, row int, text string, style tui.Style) {
	innerX := m.innerX(frame)
	innerW := m.innerWidth(frame)
	c.FillRect(tui.Rect{X: innerX, Y: row, Width: innerW, Height: 1}, style)
	c.Write(innerX, row, tui.Clip(text, innerW), style)
}

func (m Model) drawCalendar(c *tui.Canvas, frame tui.Frame) {
	p := m.palette
	innerX := m.innerX(frame)
	innerW := m.innerWidth(frame)
	row := frame.Layout.MessageY + 1
	monthText := i18n.MonthName(int(m.date.Month()))
	yearText := fmt.Sprintf("%d", m.date.Year())
	switch m.focus {
	case 1:
		left := max((innerW-tui.Width(monthText))/2, 0)
		m.writeInnerLine(c, frame, row, strings.Repeat(" ", left)+monthText, p.Cursor)
	case 2:
		offset := 19 + max((9-tui.Width(yearText))/2, 0)
		m.writeInnerLine(c, frame, row, strings.Repeat(" ", offset)+yearText, p.Cursor)
	default:
		header := padCenter(monthText, 18) + " " + padCenter(yearText, 9)
		m.writeInnerLine(c, frame, row, header, p.Background)
	}
	row++
	week := ""
	for d := 0; d < 7; d++ {
		week += padCenter(i18n.WeekdayShort(d), 4)
	}
	m.writeInnerLine(c, frame, row, week, p.Box)
	row++
	first := time.Date(m.date.Year(), m.date.Month(), 1, 0, 0, 0, 0, time.Local)
	startWeekday := int(first.Weekday())
	totalDays := daysInMonth(m.date.Year(), m.date.Month())
	day := 1 - startWeekday
	gridCol, _, _ := m.calendarGrid(frame)
	for weekRow := 0; weekRow < 6; weekRow++ {
		if row > frame.Layout.Box.Y+frame.Layout.Inner.Height-3 {
			break
		}
		m.writeInnerLine(c, frame, row, "", p.Background)
		for d := 0; d < 7; d++ {
			if day >= 1 && day <= totalDays {
				cellX := gridCol + d*4
				if cellX+4 <= innerX+innerW {
					text := fmt.Sprintf("%3d ", day)
					style := p.Background
					if day == m.date.Day() && m.focus == 0 {
						style = p.Cursor
					}
					c.Write(cellX, row, text, style)
				}
			}
			day++
		}
		row++
	}
}

func (m Model) drawTimebox(c *tui.Canvas, frame tui.Frame) {
	p := m.palette
	innerX := m.innerX(frame)
	innerW := m.innerWidth(frame)
	row := frame.Layout.MessageY + 2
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
		line.WriteString(part)
	}
	const plainWidth = 14
	left := max((innerW-plainWidth)/2, 0)
	padding := innerW - plainWidth - left
	if padding < 0 {
		padding = 0
	}
	text := strings.Repeat(" ", left) + line.String() + strings.Repeat(" ", padding)
	m.writeInnerLine(c, frame, row, text, p.Background)
	if m.focus >= 0 && m.focus < 3 {
		x := innerX + left + m.focus*5
		c.Write(x, row, parts[m.focus], p.Cursor)
	}
}

func (m Model) drawButtons(c *tui.Canvas, frame tui.Frame) {
	labels := m.buttonLabels()
	active := -1
	if m.focus == 3 {
		active = 0
	} else if m.focus == 4 && !m.cfg.NoCancel {
		active = 1
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, labels)
	row.DrawActive(c, m.palette, active)
}

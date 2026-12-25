// SPDX-License-Identifier: MIT

// Package textbox implements the dialog --textbox / --scrolltext file viewer.
package textbox

import (
	"fmt"
	"os"
	"strings"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"github.com/mattn/go-runewidth"
	"golang.org/x/sys/unix"
	. "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/tabtext"
	. "yoshinon/ui"
)

type Textbox_config struct {
	File                string
	Height              int
	Width               int
	Title               string
	Bgcolor             string
	Cursorcolor         string
	Boxcolor            string
	Scrollbarthumbcolor string
	Scrollbartrackcolor string
	Border              string
	OKLabel             string
	TabCorrect          bool
	TabLen              int
	Timeout             int
	Input               *os.File
	NoMouse             bool
	Scrollbar           bool
}

var (
	file                string
	lines               []string
	width               int
	height              int
	title               string
	border              string
	ok_label            string
	timeout_secs        int
	no_mouse            bool
	scrollbar           bool
	bgcolor             = "\033[1;48;2;100;149;237m"
	cursorcolor         = "\033[1;48;2;152;245;225m"
	boxcolor            = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
	scrollbarthumbcolor = "\033[1;48;2;152;245;225m\033[1;38;2;0;0;0m"
	scrollbartrackcolor = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
)

type model struct {
	scrollY    int
	scrollX    int
	cancelled  bool
	timeoutSeq int
	clicks     ClickTracker
}

func pageRows() int {
	rows := height - 3
	if rows < 1 {
		rows = 1
	}
	return rows
}

func maxScrollY() int {
	max := len(lines) - pageRows()
	if max < 0 {
		return 0
	}
	return max
}

// sliceColumns returns the visible part of s starting at cell column offset.
func sliceColumns(s string, offset, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	col := 0
	used := 0
	for _, r := range s {
		w := runewidth.RuneWidth(r)
		if w == 0 {
			w = 1
		}
		if col+w <= offset {
			col += w
			continue
		}
		if col < offset {
			// A wide rune starting before the window is represented by spaces.
			pad := col + w - offset
			if pad > 0 {
				b.WriteString(strings.Repeat(" ", pad))
				used += pad
				col += w
				continue
			}
		}
		if used+w > width {
			break
		}
		b.WriteRune(r)
		used += w
		col += w
	}
	return b.String()
}

func (m model) Init() tea.Cmd {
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
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		switch msg.String() {
		case "enter":
			return m, tea.Quit
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "up", "k":
			if m.scrollY > 0 {
				m.scrollY--
			}
		case "down", "j":
			if m.scrollY < maxScrollY() {
				m.scrollY++
			}
		case "pgup", "b":
			m.scrollY -= pageRows()
			if m.scrollY < 0 {
				m.scrollY = 0
			}
		case "pgdown", " ", "n":
			m.scrollY += pageRows()
			if m.scrollY > maxScrollY() {
				m.scrollY = maxScrollY()
			}
		case "home", "g":
			m.scrollY = 0
		case "end", "G":
			m.scrollY = maxScrollY()
		case "left", "h":
			if m.scrollX > 0 {
				m.scrollX--
			}
		case "right", "l":
			m.scrollX++
		case "0":
			m.scrollX = 0
		case "tab", "shift+tab":
			// Only the EXIT/OK button is present, so Tab simply keeps it active.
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
		row := (wsrow-height)/2 + height
		col := (wscol-width)/2 + 3
		labels := []string{i18n.Label(ok_label, i18n.MsgOK)}
		if idx := HitButton(width, labels, row, col, msg.X, msg.Y); idx >= 0 && double {
			return m, tea.Quit
		}
		return m, timer
	case tea.MouseWheelMsg:
		if no_mouse {
			return m, nil
		}
		m.timeoutSeq++
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		dx, dy := WheelDirection(msg)
		m.scrollY += dy
		if m.scrollY < 0 {
			m.scrollY = 0
		}
		if m.scrollY > maxScrollY() {
			m.scrollY = maxScrollY()
		}
		m.scrollX += dx
		if m.scrollX < 0 {
			m.scrollX = 0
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
	topRow := max((wsrow-height)/2+1, 1)
	innerCol := (wscol-width)/2 + 2
	if innerCol < 1 {
		innerCol = 1
	}
	innerWidth := width - 2
	if innerWidth < 1 {
		innerWidth = 1
	}
	Show_message("", title, boxcolor, width, height)
	rows := pageRows()
	for i := 0; i < rows; i++ {
		idx := m.scrollY + i
		text := ""
		if idx < len(lines) {
			text = sliceColumns(lines[idx], m.scrollX, innerWidth)
		}
		padding := innerWidth - Width(text)
		if padding < 0 {
			padding = 0
		}
		row := topRow + 2 + i
		control := fmt.Sprintf("\033[%d;%dH", row, innerCol)
		fmt.Fprint(os.Stderr, control+bgcolor+text+strings.Repeat(" ", padding)+"\033[0m"+boxcolor)
	}
	if scrollbar {
		rightCol := (wscol-width)/2 + width + 1
		DrawScrollbar(rightCol, topRow+2, rows, len(lines), rows, m.scrollY, scrollbarthumbcolor, scrollbartrackcolor)
	}
	row := (wsrow-height)/2 + height
	col := (wscol-width)/2 + 3
	labels := []string{i18n.Label(ok_label, i18n.MsgOK)}
	fmt.Fprint(os.Stderr, fmt.Sprintf("\033[%d;%dH", row, col)+RenderButtons(width, labels, 0, boxcolor, cursorcolor))
	return tea.NewView(boxcolor)
}

func read_lines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		Error(i18n.Tf(i18n.MsgCannotReadFile, path))
		os.Exit(1)
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if text == "" {
		return []string{""}
	}
	lines = strings.Split(text, "\n")
	// Drop the empty element produced by a final newline, but keep a single
	// empty line for files that only contain a newline.
	if len(lines) > 1 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// RunTextbox shows the file viewer and returns its dialog exit status
// (0 OK, 255 Esc/timeout).
func RunTextbox(m Textbox_config) int {
	file = m.File
	height = m.Height
	width = m.Width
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
	if m.Scrollbarthumbcolor != "" {
		scrollbarthumbcolor = m.Scrollbarthumbcolor
	}
	if m.Scrollbartrackcolor != "" {
		scrollbartrackcolor = m.Scrollbartrackcolor
	}
	if m.Border == "" {
		m.Border = "rounded"
	}
	border = m.Border
	ok_label = m.OKLabel
	timeout_secs = m.Timeout
	no_mouse = m.NoMouse
	scrollbar = m.Scrollbar
	lines = read_lines(file)
	if m.TabCorrect {
		for i := range lines {
			lines[i] = tabtext.Expand(lines[i], m.TabLen)
		}
	}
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
	p := NewProgram(model{}, m.Input)
	r, _ := p.Run()
	DisableMouse(no_mouse)
	fmt.Fprint(os.Stderr, "\033[?25h\033c")
	if r.(model).cancelled {
		return 255
	}
	return 0
}

func Textbox(m Textbox_config) {
	if code := RunTextbox(m); code != 0 {
		os.Exit(code)
	}
}

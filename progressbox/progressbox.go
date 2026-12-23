// SPDX-License-Identifier: MIT

// Package progressbox implements dialog --progressbox: it displays lines from
// standard input inside a scrolling box and exits when the input ends.
package progressbox

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
	. "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/tabtext"
	. "yoshinon/ui"
)

type Progressbox_config struct {
	Message     string
	Height      int
	Width       int
	Title       string
	Bgcolor     string
	Cursorcolor string
	Boxcolor    string
	Border      string
	TabCorrect  bool
}

var (
	width    int
	height   int
	message  string
	title    string
	border   string
	bgcolor  = "\033[1;48;2;100;149;237m"
	boxcolor = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
)

func innerRows() int {
	rows := height - 3
	if rows < 1 {
		rows = 1
	}
	return rows
}

func render(lines []string, wsrow, wscol int) {
	Draw_borders(bgcolor, boxcolor, border, height, width)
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
	rows := innerRows()
	start := 0
	if len(lines) > rows {
		start = len(lines) - rows
	}
	contentRow := topRow + 2
	if message != "" {
		contentRow++
	}
	for i := 0; i < rows; i++ {
		text := ""
		if start+i < len(lines) {
			text = Clip(lines[start+i], innerWidth)
		}
		padding := innerWidth - Width(text)
		if padding < 0 {
			padding = 0
		}
		row := contentRow + i
		fmt.Fprintf(os.Stderr, "\033[%d;%dH%s%s%s\033[0m%s", row, innerCol, bgcolor, text, strings.Repeat(" ", padding), boxcolor)
	}
}

func Progressbox(m Progressbox_config) {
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
	if m.Border == "" {
		m.Border = "rounded"
	}
	border = m.Border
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
	// The first render happens before reading so an empty stream still shows
	// the box and the caller's message.
	lines := make([]string, 0, innerRows())
	render(lines, wsrow, wscol)
	reader := bufio.NewReader(os.Stdin)
	for {
		line, readErr := reader.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimSuffix(line, "\n")
			line = strings.TrimSuffix(line, "\r")
			if m.TabCorrect {
				line = tabtext.Correct(line)
			}
			lines = append(lines, line)
			if len(lines) > innerRows() {
				lines = lines[len(lines)-innerRows():]
			}
			render(lines, wsrow, wscol)
		}
		if readErr != nil {
			if readErr != io.EOF {
				fmt.Fprint(os.Stderr, "\033[?25h\033c")
				Error(readErr.Error())
				os.Exit(1)
			}
			break
		}
	}
	fmt.Fprint(os.Stderr, "\033[?25h\033c")
}

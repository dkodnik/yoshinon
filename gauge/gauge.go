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

package gauge

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"syscall"
	. "yoshinon/error"
	i18n "yoshinon/i18n"
	. "yoshinon/ui"

	"golang.org/x/sys/unix"
)

type Gauge_config struct {
	Width       int
	Height      int
	Message     string
	Title       string
	Bgcolor     string
	Cursorcolor string
	Boxcolor    string
	Border      string
}

var (
	width       int
	height      int
	message     string
	title       string
	border      string
	bgcolor     = "\033[1;48;2;100;149;237m"
	cursorcolor = "\033[1;48;2;0;135;115m\033[1;38;2;0;0;0m"
	boxcolor    = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
)

func draw_gauge(per int) {
	if per < 0 {
		per = 0
	}
	if per > 100 {
		per = 100
	}
	gauge := ""
	i := per * (width - 3) / 100
	for j := 0; j < i; j++ {
		gauge += "█"
	}
	for j := i; j < (width - 4); j++ {
		gauge += "░"
	}
	ws, err := unix.IoctlGetWinsize(syscall.Stderr, unix.TIOCGWINSZ)
	if err != nil {
		panic(err)
	}
	wsrow := int(ws.Row)
	wscol := int(ws.Col)
	row := wsrow/2 + height/2
	col := ((wscol / 2) - (width / 2)) + 2
	control := "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
	fmt.Fprint(os.Stderr, control+cursorcolor+gauge+boxcolor+strconv.Itoa(per)+"%")
}

// read_percent reads one percentage value from reader.  Blank lines are
// skipped; io.EOF is returned when the input stream is exhausted.
func read_percent(reader *bufio.Reader) (int, error) {
	for {
		var b strings.Builder
		for {
			r, _, err := reader.ReadRune()
			if err != nil {
				if err == io.EOF {
					if b.Len() == 0 {
						return 0, io.EOF
					}
					break
				}
				return 0, err
			}
			if r == '\n' {
				break
			}
			if r == '\r' {
				continue
			}
			b.WriteRune(r)
		}
		text := strings.TrimSpace(b.String())
		if text == "" {
			continue
		}
		per, err := strconv.Atoi(text)
		if err != nil {
			return 0, err
		}
		return per, nil
	}
}
func show_gauge() {
	stat, err := os.Stdin.Stat()
	if err != nil {
		Error(i18n.T(i18n.MsgNoStdin))
	}
	if stat.Mode()&os.ModeNamedPipe == 0 && stat.Size() == 0 {
		Error(i18n.T(i18n.MsgNoPipe))
	}
	// See ui.go
	Draw_borders(bgcolor, boxcolor, border, height, width)
	Show_message(message, title, boxcolor, width, height)
	// A single reader must be reused, otherwise buffered data is lost when
	// the input is written in one go.
	reader := bufio.NewReader(os.Stdin)
	last := -1
	for {
		per, err := read_percent(reader)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprint(os.Stderr, "\033[?25h\033c")
			Error(i18n.T(i18n.MsgNotNumber))
		}
		if per != last {
			draw_gauge(per)
			last = per
		}
		if per >= 100 {
			break
		}
	}
	fmt.Fprint(os.Stderr, "\033[?25h\033c")
}
func Gauge(m Gauge_config) {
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
	show_gauge()
}

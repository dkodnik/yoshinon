// SPDX-License-Identifier: MIT

// Package textbox implements the dialog --textbox / --scrolltext file viewer
// on top of the shared pure textbox-dialog model and the Bubble Tea renderer.
package textbox

import (
	"os"

	yoshinonerror "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/textboxdlg"
	"yoshinon/internal/tui"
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

func read_lines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		yoshinonerror.Error(i18n.Tf(i18n.MsgCannotReadFile, path))
		return nil
	}
	return textboxdlg.SplitText(string(data))
}

func model(m Textbox_config, lines []string) textboxdlg.Model {
	return textboxdlg.NewModel(textboxdlg.Config{
		Width:               m.Width,
		Height:              m.Height,
		Title:               m.Title,
		Bgcolor:             m.Bgcolor,
		Cursorcolor:         m.Cursorcolor,
		Boxcolor:            m.Boxcolor,
		Scrollbarthumbcolor: m.Scrollbarthumbcolor,
		Scrollbartrackcolor: m.Scrollbartrackcolor,
		Border:              m.Border,
		OKLabel:             m.OKLabel,
		Lines:               lines,
		TabCorrect:          m.TabCorrect,
		TabLen:              m.TabLen,
		Timeout:             m.Timeout,
		NoMouse:             m.NoMouse,
		Scrollbar:           m.Scrollbar,
	})
}

// RunTextbox shows the file viewer and returns its dialog exit status
// (0 OK, 255 Esc/timeout). A terminal below 9x20 exits with the localized
// error and status 1; unreadable files keep the localized read error and
// status 1.
func RunTextbox(m Textbox_config) int {
	lines := read_lines(m.File)
	result, err := tui.RunProgram(model(m, lines), tui.ProgramConfig{Input: m.Input})
	res, ok := result.(textboxdlg.Model)
	if !ok || res.StartupTooSmall() {
		yoshinonerror.Error(i18n.T(i18n.MsgWindowSmall))
	}
	if err != nil {
		yoshinonerror.Error(err.Error())
	}
	return res.ExitCode()
}

func Textbox(m Textbox_config) {
	if code := RunTextbox(m); code != 0 {
		os.Exit(code)
	}
}

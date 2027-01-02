// SPDX-License-Identifier: MIT

// Package fselect implements the dialog --fselect and --dselect selectors on
// top of the shared pure file-selector model and the Bubble Tea renderer.
package fselect

import (
	"os"

	yoshinonerror "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/fselectdlg"
	"yoshinon/internal/tui"
)

type Fselect_config struct {
	Path                string
	Height              int
	Width               int
	Title               string
	Dselect             bool
	Bgcolor             string
	Cursorcolor         string
	Boxcolor            string
	Scrollbarthumbcolor string
	Scrollbartrackcolor string
	Border              string
	OKLabel             string
	CancelLabel         string
	ExtraButton         bool
	ExtraLabel          string
	NoCancel            bool
	DefaultNo           bool
	DefaultButton       string
	Timeout             int
	Input               *os.File
	NoMouse             bool
	Scrollbar           bool
}

func model(m Fselect_config) fselectdlg.Model {
	return fselectdlg.NewModel(fselectdlg.Config{
		Path:                m.Path,
		Width:               m.Width,
		Height:              m.Height,
		Title:               m.Title,
		Dselect:             m.Dselect,
		Bgcolor:             m.Bgcolor,
		Cursorcolor:         m.Cursorcolor,
		Boxcolor:            m.Boxcolor,
		Scrollbarthumbcolor: m.Scrollbarthumbcolor,
		Scrollbartrackcolor: m.Scrollbartrackcolor,
		Border:              m.Border,
		OKLabel:             m.OKLabel,
		CancelLabel:         m.CancelLabel,
		ExtraButton:         m.ExtraButton,
		ExtraLabel:          m.ExtraLabel,
		NoCancel:            m.NoCancel,
		DefaultNo:           m.DefaultNo,
		DefaultButton:       m.DefaultButton,
		Timeout:             m.Timeout,
		NoMouse:             m.NoMouse,
		Scrollbar:           m.Scrollbar,
	})
}

// RunFselect shows the file/directory selector and returns the chosen path with
// the dialog exit status (0 OK, 3 Extra, 1 Cancel, 255 Esc/timeout). A terminal
// below 9x20 exits with the localized error and status 1.
func RunFselect(m Fselect_config) (string, int) {
	result, err := tui.RunProgram(model(m), tui.ProgramConfig{Input: m.Input})
	res, ok := result.(fselectdlg.Model)
	if !ok || res.StartupTooSmall() {
		yoshinonerror.Error(i18n.T(i18n.MsgWindowSmall))
	}
	if err != nil {
		yoshinonerror.Error(err.Error())
	}
	return res.Value(), res.ExitCode()
}

func Fselect(m Fselect_config) string {
	value, code := RunFselect(m)
	if code != 0 {
		os.Exit(code)
	}
	return value
}

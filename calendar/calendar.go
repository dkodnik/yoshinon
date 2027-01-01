// SPDX-License-Identifier: MIT

// Package calendar implements the dialog --calendar date picker on top of the
// shared pure picker-dialog model and the Bubble Tea renderer.
package calendar

import (
	"os"
	"time"

	yoshinonerror "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/pickerdlg"
	"yoshinon/internal/tui"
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

func model(m Calendar_config) pickerdlg.Model {
	return pickerdlg.NewModel(pickerdlg.Config{
		Kind:          pickerdlg.Calendar,
		Width:         m.Width,
		Height:        m.Height,
		Message:       m.Message,
		Title:         m.Title,
		Day:           m.Day,
		Month:         m.Month,
		Year:          m.Year,
		DateFormat:    m.DateFormat,
		Bgcolor:       m.Bgcolor,
		Cursorcolor:   m.Cursorcolor,
		Boxcolor:      m.Boxcolor,
		Border:        m.Border,
		OKLabel:       m.OKLabel,
		CancelLabel:   m.CancelLabel,
		NoCancel:      m.NoCancel,
		DefaultNo:     m.DefaultNo,
		DefaultButton: m.DefaultButton,
		Timeout:       m.Timeout,
		NoMouse:       m.NoMouse,
		Now:           time.Now(),
	})
}

// RunCalendar shows the calendar and returns the formatted date with the
// dialog exit status (0 OK, 1 Cancel, 255 Esc/timeout). A terminal below 9x20
// exits with the localized error and status 1.
func RunCalendar(m Calendar_config) (string, int) {
	result, err := tui.RunProgram(model(m), tui.ProgramConfig{Input: m.Input})
	res, ok := result.(pickerdlg.Model)
	if !ok || res.StartupTooSmall() {
		yoshinonerror.Error(i18n.T(i18n.MsgWindowSmall))
	}
	if err != nil {
		yoshinonerror.Error(err.Error())
	}
	return res.Value(), res.ExitCode()
}

func Calendar(m Calendar_config) string {
	value, code := RunCalendar(m)
	if code != 0 {
		os.Exit(code)
	}
	return value
}

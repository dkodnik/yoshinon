// SPDX-License-Identifier: MIT

// Package timebox implements the dialog --timebox time picker on top of the
// shared pure picker-dialog model and the Bubble Tea renderer.
package timebox

import (
	"os"
	"time"

	yoshinonerror "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/pickerdlg"
	"yoshinon/internal/tui"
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

func model(m Timebox_config) pickerdlg.Model {
	return pickerdlg.NewModel(pickerdlg.Config{
		Kind:          pickerdlg.Timebox,
		Width:         m.Width,
		Height:        m.Height,
		Message:       m.Message,
		Title:         m.Title,
		Hour:          m.Hour,
		Minute:        m.Minute,
		Second:        m.Second,
		TimeFormat:    m.TimeFormat,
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

// RunTimebox shows the time picker and returns the formatted time with the
// dialog exit status (0 OK, 1 Cancel, 255 Esc/timeout). A terminal below 9x20
// exits with the localized error and status 1.
func RunTimebox(m Timebox_config) (string, int) {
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

func Timebox(m Timebox_config) string {
	value, code := RunTimebox(m)
	if code != 0 {
		os.Exit(code)
	}
	return value
}

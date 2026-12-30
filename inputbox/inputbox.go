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

// Package inputbox implements the dialog --inputbox widget on top of the
// shared pure input-dialog model and the Bubble Tea renderer.
package inputbox

import (
	"os"

	yoshinonerror "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/inputdlg"
	"yoshinon/internal/tui"
)

type Inputbox_config struct {
	Init          string
	Width         int
	Height        int
	Listheight    int
	Message       string
	Title         string
	Bgcolor       string
	Cursorcolor   string
	Boxcolor      string
	Border        string
	OKLabel       string
	CancelLabel   string
	ExtraButton   bool
	ExtraLabel    string
	NoCancel      bool
	NoOK          bool
	DefaultNo     bool
	DefaultButton string
	MaxInput      int
	Timeout       int
	Input         *os.File
	NoMouse       bool
}

func model(m Inputbox_config) inputdlg.Model {
	return inputdlg.NewModel(inputdlg.Config{
		Kind:          inputdlg.Normal,
		Init:          m.Init,
		Width:         m.Width,
		Height:        m.Height,
		Listheight:    m.Listheight,
		Message:       m.Message,
		Title:         m.Title,
		Bgcolor:       m.Bgcolor,
		Cursorcolor:   m.Cursorcolor,
		Boxcolor:      m.Boxcolor,
		Border:        m.Border,
		OKLabel:       m.OKLabel,
		CancelLabel:   m.CancelLabel,
		ExtraButton:   m.ExtraButton,
		ExtraLabel:    m.ExtraLabel,
		NoCancel:      m.NoCancel,
		NoOK:          m.NoOK,
		DefaultNo:     m.DefaultNo,
		DefaultButton: m.DefaultButton,
		MaxInput:      m.MaxInput,
		Timeout:       m.Timeout,
		NoMouse:       m.NoMouse,
	})
}

// RunInputbox shows the input box and returns its value with the dialog exit
// status (0 OK, 3 Extra, 1 Cancel, 255 Esc/timeout). A terminal below 9x20
// exits with the localized error and status 1.
func RunInputbox(m Inputbox_config) (string, int) {
	result, err := tui.RunProgram(model(m), tui.ProgramConfig{Input: m.Input})
	res, ok := result.(inputdlg.Model)
	if !ok || res.StartupTooSmall() {
		yoshinonerror.Error(i18n.T(i18n.MsgWindowSmall))
	}
	if err != nil {
		yoshinonerror.Error(err.Error())
	}
	return res.Value(), res.ExitCode()
}

func Inputbox(m Inputbox_config) string {
	value, code := RunInputbox(m)
	if code != 0 {
		os.Exit(code)
	}
	return value
}

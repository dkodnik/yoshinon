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

// Package gauge implements the dialog --gauge streaming progress dialog on top
// of the pure gaugedlg model and the Bubble Tea renderer.
package gauge

import (
	"errors"
	"os"

	tea "charm.land/bubbletea/v2"

	yoshinonerror "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/gaugedlg"
	"yoshinon/internal/tui"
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
	Timeout     int
	NoMouse     bool
	Input       *os.File
}

func validateStdin(input *os.File) {
	stat, err := input.Stat()
	if err != nil {
		yoshinonerror.Error(i18n.T(i18n.MsgNoStdin))
	}
	if stat.Mode()&os.ModeNamedPipe == 0 && stat.Size() == 0 {
		yoshinonerror.Error(i18n.T(i18n.MsgNoPipe))
	}
}

func sameFile(a, b *os.File) bool {
	if a == nil || b == nil {
		return false
	}
	ai, aerr := a.Stat()
	bi, berr := b.Stat()
	if aerr != nil || berr != nil {
		return false
	}
	return os.SameFile(ai, bi)
}

func modelConfig(m Gauge_config, input *os.File) gaugedlg.Config {
	return gaugedlg.Config{
		Width:       m.Width,
		Height:      m.Height,
		Message:     m.Message,
		Title:       m.Title,
		Bgcolor:     m.Bgcolor,
		Cursorcolor: m.Cursorcolor,
		Boxcolor:    m.Boxcolor,
		Border:      m.Border,
		Timeout:     m.Timeout,
		NoMouse:     m.NoMouse,
		Reader:      input,
	}
}

// RunGauge shows the streaming progress bar and returns its dialog exit status
// (0 at EOF/100%, 255 for Esc/Ctrl+C/timeout). Stdin validation, small-window
// and invalid-number errors print localized messages and exit with status 1.
func RunGauge(m Gauge_config) int {
	input := os.Stdin
	validateStdin(input)
	model := gaugedlg.NewModel(modelConfig(m, input))
	programCfg := tui.ProgramConfig{DisableInput: true}
	if m.Input != nil && !sameFile(m.Input, input) {
		programCfg.Input = m.Input
		programCfg.DisableInput = false
	}
	result, err := tui.RunProgram(model, programCfg)
	res, ok := result.(gaugedlg.Model)
	if ok {
		_ = res.Close()
	} else {
		_ = model.Close()
	}
	if errors.Is(err, tea.ErrInterrupted) {
		// With stdin reserved for progress data Bubble Tea runs without an
		// input reader, so Ctrl+C arrives as SIGINT rather than a key press.
		// Treat it like the Esc/Ctrl+C key cancellation path.
		return 255
	}
	if !ok || res.StartupTooSmall() {
		yoshinonerror.Error(i18n.T(i18n.MsgWindowSmall))
	}
	if err != nil {
		yoshinonerror.Error(err.Error())
	}
	if res.InvalidInput() {
		yoshinonerror.Error(i18n.T(i18n.MsgNotNumber))
	}
	return res.ExitCode()
}

func Gauge(m Gauge_config) {
	if code := RunGauge(m); code != 0 {
		os.Exit(code)
	}
}

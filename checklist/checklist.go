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

// Package checklist implements the dialog --checklist widget on top of the
// shared pure list-dialog model and the Bubble Tea renderer.
package checklist

import (
	"os"

	yoshinonerror "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/listdlg"
	"yoshinon/internal/tui"
)

type Checklist_config struct {
	Tags                []string
	Items               []string
	Status              []int
	Width               int
	Height              int
	Listheight          int
	Message             string
	Title               string
	Bgcolor             string
	Cursorcolor         string
	Boxcolor            string
	Helpbgcolor         string
	Helpcolor           string
	Scrollbarthumbcolor string
	Scrollbartrackcolor string
	Border              string
	OKLabel             string
	CancelLabel         string
	ExtraButton         bool
	ExtraLabel          string
	HelpButton          bool
	HelpLabel           string
	NoCancel            bool
	NoOK                bool
	DefaultNo           bool
	DefaultButton       string
	DefaultItem         string
	VisitItems          bool
	ColumnSeparator     string
	ItemHelp            bool
	HelpTags            bool
	HelpTexts           []string
	NoItems             bool
	NoTags              bool
	Timeout             int
	Input               *os.File
	NoMouse             bool
	Scrollbar           bool
}

func model(m Checklist_config) listdlg.Model {
	return listdlg.NewModel(listdlg.Config{
		Kind:                listdlg.Checklist,
		Tags:                m.Tags,
		Items:               m.Items,
		Status:              m.Status,
		Width:               m.Width,
		Height:              m.Height,
		Listheight:          m.Listheight,
		Message:             m.Message,
		Title:               m.Title,
		Bgcolor:             m.Bgcolor,
		Cursorcolor:         m.Cursorcolor,
		Boxcolor:            m.Boxcolor,
		Helpbgcolor:         m.Helpbgcolor,
		Helpcolor:           m.Helpcolor,
		Scrollbarthumbcolor: m.Scrollbarthumbcolor,
		Scrollbartrackcolor: m.Scrollbartrackcolor,
		Border:              m.Border,
		OKLabel:             m.OKLabel,
		CancelLabel:         m.CancelLabel,
		ExtraButton:         m.ExtraButton,
		ExtraLabel:          m.ExtraLabel,
		HelpButton:          m.HelpButton,
		HelpLabel:           m.HelpLabel,
		NoCancel:            m.NoCancel,
		NoOK:                m.NoOK,
		DefaultNo:           m.DefaultNo,
		DefaultButton:       m.DefaultButton,
		DefaultItem:         m.DefaultItem,
		VisitItems:          m.VisitItems,
		ColumnSeparator:     m.ColumnSeparator,
		ItemHelp:            m.ItemHelp,
		HelpTags:            m.HelpTags,
		HelpTexts:           m.HelpTexts,
		NoItems:             m.NoItems && !m.NoTags,
		NoTags:              m.NoTags,
		Timeout:             m.Timeout,
		NoMouse:             m.NoMouse,
		Scrollbar:           m.Scrollbar,
	})
}

// RunChecklist shows the checklist and returns the selected tags with the
// dialog exit status (0 OK, 3 Extra, 2 Help, 1 Cancel, 255 Esc/timeout).
// On Help the returned slice contains only the focused item's tag or, with
// --item-help, its help text.
func RunChecklist(m Checklist_config) ([]string, int) {
	values, _, code := RunChecklistState(m)
	return values, code
}

// RunChecklistState is RunChecklist plus the selected tags at exit, used to
// format the --help-status result. A terminal below 9x20 exits with the
// localized error and status 1.
func RunChecklistState(m Checklist_config) ([]string, []string, int) {
	result, err := tui.RunProgram(model(m), tui.ProgramConfig{Input: m.Input})
	res, ok := result.(listdlg.Model)
	if !ok || res.StartupTooSmall() {
		yoshinonerror.Error(i18n.T(i18n.MsgWindowSmall))
	}
	if err != nil {
		yoshinonerror.Error(err.Error())
	}
	code := res.ExitCode()
	if code == 255 || code == 1 {
		return nil, nil, code
	}
	selected := res.Selected()
	if code == 2 {
		return []string{res.HelpResult()}, selected, code
	}
	return selected, nil, code
}

func Checklist(m Checklist_config) []string {
	values, code := RunChecklist(m)
	if code != 0 {
		os.Exit(code)
	}
	return values
}

// SPDX-License-Identifier: MIT

// Package form implements the dialog --form multi-field input box on top of
// the shared pure form-dialog model and the Bubble Tea renderer.
package form

import (
	"os"

	yoshinonerror "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/formdlg"
	"yoshinon/internal/tui"
)

// Item describes one label/field pair of a form. Coordinates are 1-based as
// in dialog; zero or non-positive values are treated as 0 (the first row or
// column of the form area). FieldLen <= 0 makes the field read-only.
type Item = formdlg.Item

// FormItem is an alias for Item, provided for symmetry with other configs.
type FormItem = Item

type Form_config struct {
	Message             string
	Height              int
	Width               int
	FormHeight          int
	Items               []Item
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
	ItemHelp            bool
	HelpTags            bool
	NoCancel            bool
	DefaultNo           bool
	DefaultButton       string
	VisitItems          bool
	Timeout             int
	Input               *os.File
	NoMouse             bool
	Scrollbar           bool
}

func model(m Form_config) formdlg.Model {
	return formdlg.NewModel(formdlg.Config{
		Width:               m.Width,
		Height:              m.Height,
		FormHeight:          m.FormHeight,
		Items:               m.Items,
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
		ExtraLabel:          m.ExtraLabel,
		HelpLabel:           m.HelpLabel,
		ExtraButton:         m.ExtraButton,
		HelpButton:          m.HelpButton,
		ItemHelp:            m.ItemHelp,
		HelpTags:            m.HelpTags,
		NoCancel:            m.NoCancel,
		DefaultNo:           m.DefaultNo,
		DefaultButton:       m.DefaultButton,
		VisitItems:          m.VisitItems,
		Timeout:             m.Timeout,
		NoMouse:             m.NoMouse,
		Scrollbar:           m.Scrollbar,
	})
}

// RunForm shows the form and returns its editable values with the dialog exit
// status (0 OK, 3 Extra, 1 Cancel, 255 Esc/timeout). A terminal below 9x20
// exits with the localized error and status 1.
func RunForm(m Form_config) ([]string, int) {
	values, _, _, code := RunFormState(m)
	return values, code
}

// RunFormState is RunForm plus the focused item's Help result and the current
// editable values, used to format --help-status and ItemHelp exits. A terminal
// below 9x20 exits with the localized error and status 1.
func RunFormState(m Form_config) ([]string, string, []string, int) {
	result, err := tui.RunProgram(model(m), tui.ProgramConfig{Input: m.Input})
	res, ok := result.(formdlg.Model)
	if !ok || res.StartupTooSmall() {
		yoshinonerror.Error(i18n.T(i18n.MsgWindowSmall))
	}
	if err != nil {
		yoshinonerror.Error(err.Error())
	}
	code := res.ExitCode()
	if code == 2 {
		return nil, res.HelpResult(), res.HelpState(), code
	}
	if code == 0 || code == 3 {
		return res.Values(), "", nil, code
	}
	return nil, "", nil, code
}

func Form(m Form_config) []string {
	values, code := RunForm(m)
	if code != 0 {
		os.Exit(code)
	}
	return values
}

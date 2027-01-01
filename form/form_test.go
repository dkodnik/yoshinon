// SPDX-License-Identifier: MIT
package form

import (
	"testing"

	"yoshinon/internal/testutil"
)

func TestRunFormStateAndWrappers(t *testing.T) {
	items := []Item{
		{Label: "Name:", LabelY: 1, LabelX: 1, Value: "Alice", ItemY: 1, ItemX: 10, FieldLen: 10, InputLen: 10, Help: "Hint Name"},
		{Label: "Info:", LabelY: 2, LabelX: 1, Value: "fixed", ItemY: 2, ItemX: 10, FieldLen: 0, InputLen: 0, Help: "Hint Info"},
		{Label: "Age:", LabelY: 3, LabelX: 1, Value: "30", ItemY: 3, ItemX: 10, FieldLen: 5, InputLen: 5, Help: "Hint Age"},
	}
	runState := func(cfg Form_config, input string) ([]string, string, []string, int) {
		t.Helper()
		var values []string
		var help string
		var state []string
		var code int
		testutil.RunWithPTY(t, 30, 100, input, func() {
			values, help, state, code = RunFormState(cfg)
		})
		return values, help, state, code
	}
	cfg := Form_config{
		Message: "Fill", Title: "Form", Height: 12, Width: 50, Items: items,
		Bgcolor: "\033[1;48;2;1;2;3m", Boxcolor: "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor: "\033[1;48;2;10;11;12m", Helpbgcolor: "\033[1;48;2;13;14;15m",
		Helpcolor:           "\033[1;48;2;16;17;18m\033[1;38;2;19;20;21m",
		Scrollbarthumbcolor: "\033[1;48;2;22;23;24m\033[1;38;2;25;26;27m",
		Scrollbartrackcolor: "\033[1;48;2;28;29;30m\033[1;38;2;31;32;33m",
		Border:              "thick", OKLabel: "Yep", CancelLabel: "Nope",
		ExtraButton: true, ExtraLabel: "More", HelpButton: true, HelpLabel: "Docs",
		ItemHelp: true, Scrollbar: true, FormHeight: 2,
	}
	values, help, state, code := runState(cfg, "\r")
	if code != 0 || help != "" || state != nil || len(values) != 2 || values[0] != "Alice" || values[1] != "30" {
		t.Errorf("RunFormState ok = (%v, %q, %v, %d)", values, help, state, code)
	}
	// RunForm wrapper success.
	var wrapped []string
	var wrappedCode int
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		wrapped, wrappedCode = RunForm(Form_config{Message: "Fill", Height: 12, Width: 50, Items: items})
	})
	if wrappedCode != 0 || len(wrapped) != 2 || wrapped[0] != "Alice" {
		t.Errorf("RunForm = (%v, %d)", wrapped, wrappedCode)
	}
	// Form wrapper success path.
	var formValues []string
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		formValues = Form(Form_config{Message: "Fill", Height: 12, Width: 50, Items: items})
	})
	if len(formValues) != 2 || formValues[0] != "Alice" || formValues[1] != "30" {
		t.Errorf("Form = %v", formValues)
	}
	// Default no cancels.
	cfg.DefaultNo = true
	values, help, state, code = runState(cfg, "\r")
	if code != 1 || values != nil || help != "" || state != nil {
		t.Errorf("RunFormState defaultno = (%v, %q, %v, %d)", values, help, state, code)
	}
	cfg.DefaultNo = false
	// Default cancel button.
	cfg.DefaultButton = "cancel"
	values, _, _, code = runState(cfg, "\r")
	if code != 1 || values != nil {
		t.Errorf("RunFormState default cancel = (%v, %d)", values, code)
	}
	// Default extra button.
	cfg.DefaultButton = "extra"
	values, help, state, code = runState(cfg, "\r")
	if code != 3 || len(values) != 2 || help != "" || state != nil {
		t.Errorf("RunFormState default extra = (%v, %q, %v, %d)", values, help, state, code)
	}
	// Default help button with item help text.
	cfg.DefaultButton = "help"
	values, help, state, code = runState(cfg, "\r")
	if code != 2 || values != nil || help != "Hint Name" || len(state) != 2 {
		t.Errorf("RunFormState help item = (%v, %q, %v, %d)", values, help, state, code)
	}
	// Help tags takes precedence over item help.
	cfg.HelpTags = true
	values, help, state, code = runState(cfg, "\r")
	if code != 2 || help != "Name:" || len(state) != 2 || values != nil {
		t.Errorf("RunFormState help tags = (%v, %q, %v, %d)", values, help, state, code)
	}
	// Help without item help falls back to label.
	cfg.HelpTags = false
	cfg.ItemHelp = false
	values, help, state, code = runState(cfg, "\r")
	if code != 2 || help != "Name:" || len(state) != 2 || values != nil {
		t.Errorf("RunFormState help label = (%v, %q, %v, %d)", values, help, state, code)
	}
	// Visit items overrides default button focus and accepts on Enter.
	cfg.VisitItems = true
	values, help, state, code = runState(cfg, "\r")
	if code != 0 || help != "" || state != nil || len(values) != 2 {
		t.Errorf("RunFormState visit-items = (%v, %q, %v, %d)", values, help, state, code)
	}
	cfg.VisitItems = false
	cfg.DefaultButton = ""
	// Escape returns 255.
	values, help, state, code = runState(cfg, "\x1b")
	if code != 255 || values != nil || help != "" || state != nil {
		t.Errorf("RunFormState esc = (%v, %q, %v, %d)", values, help, state, code)
	}
	// NoCancel + default no does not focus cancel and accepts values.
	cfg.NoCancel = true
	cfg.DefaultNo = true
	values, _, _, code = runState(cfg, "\r")
	if code != 0 || len(values) != 2 {
		t.Errorf("RunFormState no-cancel defaultno = (%v, %d)", values, code)
	}
	// All read-only items produce an empty non-nil value slice.
	roCfg := Form_config{Message: "RO", Height: 12, Width: 50, Items: []Item{{Label: "Only", Value: "fixed"}}}
	values, help, state, code = runState(roCfg, "\r")
	if code != 0 || values == nil || len(values) != 0 || help != "" || state != nil {
		t.Errorf("RunFormState read-only = (%#v, %q, %v, %d)", values, help, state, code)
	}
}

func TestRunFormEditing(t *testing.T) {
	items := []Item{
		{Label: "Name:", LabelY: 1, LabelX: 1, Value: "", ItemY: 1, ItemX: 10, FieldLen: 12, InputLen: 12},
		{Label: "Info:", LabelY: 2, LabelX: 1, Value: "fixed", ItemY: 2, ItemX: 10, FieldLen: 0},
	}
	var values []string
	var code int
	testutil.RunWithPTYMarker(t, 30, 100, "Name:", "bob\t\r", func() {
		values, code = RunForm(Form_config{Message: "Edit", Height: 12, Width: 50, Items: items})
	})
	if code != 0 || len(values) != 1 || values[0] != "bob" {
		t.Errorf("edited form = (%v, %d), want ([bob], 0)", values, code)
	}
	// Extra button exit preserves edited values.
	var help string
	var state []string
	testutil.RunWithPTYMarker(t, 30, 100, "Name:", "eve\t\t\r", func() {
		values, help, state, code = RunFormState(Form_config{
			Message: "Edit", Height: 12, Width: 50, Items: items,
			ExtraButton: true, ExtraLabel: "More",
		})
	})
	if code != 3 || len(values) != 1 || values[0] != "eve" || help != "" || state != nil {
		t.Errorf("extra form = (%v, %q, %v, %d)", values, help, state, code)
	}
}

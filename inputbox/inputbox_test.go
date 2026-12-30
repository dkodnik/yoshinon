// SPDX-License-Identifier: MIT
package inputbox

import (
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"yoshinon/internal/inputdlg"
	"yoshinon/internal/testutil"
)

func TestModelConfigAndView(t *testing.T) {
	m := model(Inputbox_config{
		Init: "preset", Width: 40, Height: 8, Listheight: 1,
		Message: "Enter a value", Title: "Input",
		Bgcolor: "\033[1;48;2;1;2;3m", Boxcolor: "\033[1;48;2;4;5;6m",
		Cursorcolor: "\033[1;48;2;10;11;12m", Border: "double",
		OKLabel: "Save", CancelLabel: "Back", ExtraButton: true, ExtraLabel: "More",
		MaxInput: 5, Timeout: 5, NoMouse: true,
	})
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if cmd != nil {
		t.Fatalf("WindowSizeMsg cmd = %v", cmd)
	}
	m = updated.(inputdlg.Model)
	v := m.View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeNone || v.Cursor == nil {
		t.Errorf("view metadata = alt:%v mouse:%v cursor:%v", v.AltScreen, v.MouseMode, v.Cursor)
	}
	for _, want := range []string{"Enter a value", "Input", "<Save>", "<Back>"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("content missing %q:\n%s", want, v.Content)
		}
	}
	// "preset" is longer than MaxInput=5 and must be truncated.
	if got := m.Value(); got != "prese" {
		t.Errorf("initial value = %q, want prese", got)
	}
	for _, want := range []string{"1;2;3", "4;5;6", "╔"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("content missing %q", want)
		}
	}
	if v.Cursor.Color != (color.RGBA{R: 10, G: 11, B: 12, A: 255}) {
		t.Errorf("cursor color = %#v", v.Cursor.Color)
	}
	if m.StartupTooSmall() || m.Cancelled() || m.ExitCode() != 0 {
		t.Errorf("unexpected initial state")
	}
}

func TestInputboxFunction(t *testing.T) {
	var got string
	out := testutil.RunWithPTYMarker(t, 24, 80, "Type", "typed value\r", func() {
		got = Inputbox(Inputbox_config{Height: 8, Width: 40, Message: "Type", Title: "Input"})
	})
	if got != "typed value" {
		t.Errorf("Inputbox = %q, want typed value", got)
	}
	if !strings.Contains(out, "Input") || !strings.Contains(out, "Type") {
		t.Errorf("Inputbox output missing title/message:\n%s", out)
	}
}

func TestInputboxInitialValue(t *testing.T) {
	var got string
	testutil.RunWithPTYMarker(t, 24, 80, "Type", "\r", func() {
		got = Inputbox(Inputbox_config{Height: 8, Width: 40, Message: "Type", Title: "Input", Init: "initial"})
	})
	if got != "initial" {
		t.Errorf("Inputbox initial value = %q, want initial", got)
	}
}

func TestInputboxFunctionColors(t *testing.T) {
	var got string
	out := testutil.RunWithPTYMarker(t, 24, 80, "Colored", "\r", func() {
		got = Inputbox(Inputbox_config{
			Height: 8, Width: 40, Message: "Colored", Title: "Colors",
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m", Border: "normal",
		})
	})
	if got != "" {
		t.Errorf("Inputbox = %q, want empty", got)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "#1a1b1c", "┌"} {
		if !strings.Contains(out, want) {
			t.Errorf("Inputbox with colors does not contain %q", want)
		}
	}
}

func TestInputboxFunctionAutoFitsSmallTerminal(t *testing.T) {
	var got string
	out := testutil.RunWithPTYMarker(t, 10, 20, "Type", "abc\r", func() {
		got = Inputbox(Inputbox_config{Height: 20, Width: 80, Message: "Type", Title: "Input"})
	})
	if got != "abc" {
		t.Errorf("Inputbox = %q, want abc", got)
	}
	if !strings.Contains(out, "Input") {
		t.Errorf("Inputbox output does not contain the title")
	}
}

func TestRunInputbox(t *testing.T) {
	base := Inputbox_config{
		Init: "preset", Width: 40, Height: 10, Listheight: 1,
		Message: "Enter", Title: "Run", Bgcolor: "\033[1;48;2;1;2;3m",
		Cursorcolor: "\033[1;48;2;10;11;12m",
		Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Border:      "thick", OKLabel: "Yep", CancelLabel: "Nope", MaxInput: 20,
	}
	run := func(cfg Inputbox_config, marker, input string) (string, int) {
		var value string
		var code int
		testutil.RunWithPTYMarker(t, 30, 100, marker, input, func() {
			value, code = RunInputbox(cfg)
		})
		return value, code
	}
	if value, code := run(base, "Enter", "\r"); code != 0 || value != "preset" {
		t.Errorf("RunInputbox OK = %q %d", value, code)
	}
	if value, code := run(Inputbox_config{Width: 40, Height: 10, Listheight: 1, Message: "Enter", Title: "Run"}, "Enter", "abc\r"); code != 0 || value != "abc" {
		t.Errorf("RunInputbox typed = %q %d", value, code)
	}
	if value, code := run(base, "Enter", "\x1b"); code != 255 || value != "" {
		t.Errorf("RunInputbox esc = %q %d", value, code)
	}
	cancel := base
	cancel.DefaultButton = "cancel"
	if value, code := run(cancel, "Enter", "\r"); code != 1 || value != "" {
		t.Errorf("RunInputbox cancel = %q %d", value, code)
	}
	extra := base
	extra.ExtraButton = true
	extra.ExtraLabel = "More"
	extra.DefaultButton = "extra"
	if value, code := run(extra, "Enter", "\r"); code != 3 || value != "preset" {
		t.Errorf("RunInputbox extra = %q %d", value, code)
	}
	noMouse := base
	noMouse.NoMouse = true
	if value, code := run(noMouse, "Enter", "\r"); code != 0 || value != "preset" {
		t.Errorf("RunInputbox no-mouse = %q %d", value, code)
	}
	nook := base
	nook.NoOK = true
	nook.ExtraButton = true
	nook.ExtraLabel = "More"
	nook.DefaultButton = "extra"
	if value, code := run(nook, "Enter", "\r"); code != 3 || value != "preset" {
		t.Errorf("RunInputbox nook extra = %q %d", value, code)
	}
	if value, code := run(nook, "Enter", "\t\r"); code != 1 || value != "" {
		t.Errorf("RunInputbox nook cancel = %q %d", value, code)
	}
}

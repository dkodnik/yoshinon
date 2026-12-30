// SPDX-License-Identifier: MIT
package passwordbox

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"yoshinon/internal/inputdlg"
	"yoshinon/internal/testutil"
)

func TestModelConfigAndMasking(t *testing.T) {
	m := model(Passwordbox_config{
		Width: 40, Height: 8, Listheight: 1,
		Message: "Enter password", Title: "Password",
		Bgcolor: "\033[1;48;2;1;2;3m", Boxcolor: "\033[1;48;2;4;5;6m",
		Cursorcolor: "\033[1;48;2;10;11;12m", Border: "double",
		OKLabel: "Yep", CancelLabel: "Nope", ExtraButton: true, ExtraLabel: "More",
		MaxInput: 20, Timeout: 5,
	})
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if cmd != nil {
		t.Fatalf("WindowSizeMsg cmd = %v", cmd)
	}
	m = updated.(inputdlg.Model)
	pasted, _ := m.Update(tea.PasteMsg{Content: "你好"})
	m = pasted.(inputdlg.Model)
	v := m.View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeCellMotion || v.Cursor == nil {
		t.Errorf("view metadata = alt:%v mouse:%v cursor:%v", v.AltScreen, v.MouseMode, v.Cursor)
	}
	for _, want := range []string{"Enter password", "Password", "<Yep>", "<Nope>", "**", "╔"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("content missing %q:\n%s", want, v.Content)
		}
	}
	if strings.Contains(v.Content, "你好") {
		t.Error("passwordbox content leaked the value")
	}
}

func TestPasswordboxFunction(t *testing.T) {
	var got string
	out := testutil.RunWithPTYMarker(t, 24, 80, "Password", "top secret\r", func() {
		got = Passwordbox(Passwordbox_config{Height: 8, Width: 40, Message: "Password", Title: "Secret"})
	})
	if got != "top secret" {
		t.Errorf("Passwordbox = %q, want top secret", got)
	}
	if !strings.Contains(out, "Secret") || !strings.Contains(out, "*") {
		t.Errorf("Passwordbox output missing title/mask:\n%s", out)
	}
	if strings.Contains(out, "top secret") {
		t.Errorf("Passwordbox leaked the password into the terminal output:\n%s", out)
	}
}

func TestPasswordboxFunctionColors(t *testing.T) {
	var got string
	out := testutil.RunWithPTYMarker(t, 24, 80, "Colored", "\r", func() {
		got = Passwordbox(Passwordbox_config{
			Height: 8, Width: 40, Message: "Colored", Title: "Colors",
			Bgcolor: "\033[1;48;2;20;21;22m", Boxcolor: "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m", Border: "normal",
		})
	})
	if got != "" {
		t.Errorf("Passwordbox = %q, want empty", got)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "#1a1b1c", "┌"} {
		if !strings.Contains(out, want) {
			t.Errorf("Passwordbox with colors does not contain %q", want)
		}
	}
}

func TestPasswordboxFunctionAutoFitsSmallTerminal(t *testing.T) {
	var got string
	out := testutil.RunWithPTYMarker(t, 10, 20, "Password", "pw\r", func() {
		got = Passwordbox(Passwordbox_config{Height: 20, Width: 80, Message: "Password", Title: "Secret"})
	})
	if got != "pw" {
		t.Errorf("Passwordbox = %q, want pw", got)
	}
	if strings.Contains(out, "pw") {
		t.Errorf("Passwordbox leaked the password")
	}
	if !strings.Contains(out, "Secret") || !strings.Contains(out, "**") {
		t.Errorf("Passwordbox output is missing the title or mask")
	}
}

func TestRunPasswordbox(t *testing.T) {
	base := Passwordbox_config{
		Width: 40, Height: 10, Listheight: 1, Message: "Enter", Title: "Run",
		Bgcolor: "\033[1;48;2;1;2;3m", Cursorcolor: "\033[1;48;2;10;11;12m",
		Boxcolor: "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Border:   "thick", OKLabel: "Yep", CancelLabel: "Nope", MaxInput: 20,
	}
	run := func(cfg Passwordbox_config, marker, input string) (string, int) {
		var value string
		var code int
		testutil.RunWithPTYMarker(t, 30, 100, marker, input, func() {
			value, code = RunPasswordbox(cfg)
		})
		return value, code
	}
	if value, code := run(Passwordbox_config{Width: 40, Height: 10, Listheight: 1, Message: "Enter", Title: "Run"}, "Enter", "secret\r"); code != 0 || value != "secret" {
		t.Errorf("RunPasswordbox typed = %q %d", value, code)
	}
	if value, code := run(base, "Enter", "\x1b"); code != 255 || value != "" {
		t.Errorf("RunPasswordbox esc = %q %d", value, code)
	}
	cancel := base
	cancel.DefaultButton = "cancel"
	if value, code := run(cancel, "Enter", "\r"); code != 1 || value != "" {
		t.Errorf("RunPasswordbox cancel = %q %d", value, code)
	}
	extra := base
	extra.ExtraButton = true
	extra.ExtraLabel = "More"
	extra.DefaultButton = "extra"
	if value, code := run(extra, "Enter", "\r"); code != 3 || value != "" {
		t.Errorf("RunPasswordbox extra = %q %d", value, code)
	}
	noMouse := base
	noMouse.NoMouse = true
	if value, code := run(noMouse, "Enter", "\r"); code != 0 || value != "" {
		t.Errorf("RunPasswordbox no-mouse = %q %d", value, code)
	}
	typed := base
	typed.ExtraButton = true
	typed.ExtraLabel = "More"
	if value, code := run(typed, "Enter", "typed\t\t\r"); code != 3 || value != "typed" {
		t.Errorf("RunPasswordbox extra-value = %q %d", value, code)
	}
}

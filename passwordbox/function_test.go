// SPDX-License-Identifier: MIT
package passwordbox

import (
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestPasswordboxFunction(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 24, 80, "top secret\r", func() {
		got = Passwordbox(Passwordbox_config{Height: 8, Width: 40, Message: "Password", Title: "Secret"})
	})
	if got != "top secret" {
		t.Errorf("Passwordbox = %q, want top secret", got)
	}
	if !strings.Contains(out, "Secret") {
		t.Errorf("Passwordbox output does not contain the title:\n%s", out)
	}
	if strings.Contains(out, "top secret") {
		t.Errorf("Passwordbox leaked the password into the terminal output:\n%s", out)
	}
}

func TestPasswordboxFunctionColors(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
		got = Passwordbox(Passwordbox_config{
			Height:      8,
			Width:       40,
			Message:     "Colored",
			Title:       "Colors",
			Bgcolor:     "\033[1;48;2;20;21;22m",
			Boxcolor:    "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m",
			Border:      "normal",
		})
	})
	if got != "" {
		t.Errorf("Passwordbox = %q, want empty", got)
	}
	for _, want := range []string{"20;21;22", "23;24;25", "26;27;28", "┌"} {
		if !strings.Contains(out, want) {
			t.Errorf("Passwordbox with colors does not contain %q", want)
		}
	}
}

func TestPasswordboxViewButtons(t *testing.T) {
	setGlobals()
	for _, yesno := range []int{0, 1, 2, 3} {
		m := initialModel()
		m.yesno = yesno
		out := testutil.CaptureStderr(t, 24, 80, func() {
			m.View()
		})
		for _, want := range []string{"<OK>", "<Cancel>"} {
			if !strings.Contains(out, want) {
				t.Errorf("yesno %d: View output does not contain %q", yesno, want)
			}
		}
	}
}

func TestPasswordboxFunctionAutoFitsSmallTerminal(t *testing.T) {
	setGlobals()
	var got string
	out := testutil.RunWithPTY(t, 10, 20, "pw\r", func() {
		got = Passwordbox(Passwordbox_config{Height: 20, Width: 80, Message: "Password", Title: "Secret"})
	})
	if got != "pw" {
		t.Errorf("Passwordbox = %q, want pw", got)
	}
	if height != 6 || width != 16 {
		t.Errorf("fitted size = %dx%d, want 6x16", height, width)
	}
	if strings.Contains(out, "pw") {
		t.Errorf("Passwordbox leaked the password")
	}
	if !strings.Contains(out, "Secret") || !strings.Contains(out, "**") {
		t.Errorf("Passwordbox output is missing the title or mask")
	}
}

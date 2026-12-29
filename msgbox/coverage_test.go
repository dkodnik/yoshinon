// SPDX-License-Identifier: MIT
package msgbox

import (
	"testing"

	"yoshinon/internal/testutil"
)

func TestCoverageRemaining(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)

	if got := buttonCount(); got != 1 {
		t.Errorf("buttonCount() without extra button = %d, want 1", got)
	}
	if p := testutil.WithoutTerminal(func() { (model{}).View() }); p == nil {
		t.Error("View did not panic without a terminal")
	}
	if p := testutil.WithoutTerminal(func() {
		RunMsgbox(Msgbox_config{Height: 10, Width: 40, Message: "hi"})
	}); p == nil {
		t.Error("RunMsgbox did not panic without a terminal")
	}
	if p := testutil.WithoutTerminal(func() {
		Infobox(Msgbox_config{Height: 10, Width: 40, Message: "hi"})
	}); p == nil {
		t.Error("Infobox did not panic without a terminal")
	}

	var code int
	testutil.RunWithPTY(t, 30, 100, "\x1b", func() {
		code = RunMsgbox(Msgbox_config{Height: 10, Width: 40, Message: "hi", Title: "Msg"})
	})
	if code != 255 {
		t.Errorf("RunMsgbox esc = %d, want 255", code)
	}
}

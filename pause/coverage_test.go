// SPDX-License-Identifier: MIT
package pause

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
)

func TestCoverageRemaining(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)

	var cmd tea.Cmd
	out := testutil.CaptureStderr(t, 24, 80, func() {
		cmd = (model{remaining: 3}).Init()
	})
	if cmd == nil || out == "" {
		t.Errorf("Init cmd=%v output=%q", cmd, out)
	}

	updated, tickCmd := (model{remaining: 3}).Update(tickMsg{})
	if got := updated.(model); got.remaining != 2 {
		t.Errorf("remaining after tick = %d, want 2", got.remaining)
	}
	if tickCmd == nil {
		t.Error("tick with remaining > 1 returned nil command")
	}

	if p := testutil.WithoutTerminal(func() { (model{}).View() }); p == nil {
		t.Error("View did not panic without a terminal")
	}
	if p := testutil.WithoutTerminal(func() {
		RunPause(Pause_config{Height: 8, Width: 40, Message: "wait", Seconds: 2})
	}); p == nil {
		t.Error("RunPause did not panic without a terminal")
	}
}

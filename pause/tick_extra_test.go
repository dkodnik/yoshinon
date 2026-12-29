// SPDX-License-Identifier: MIT
package pause

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
)

func TestTickCallbacks(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)

	var initCmd, nextCmd tea.Cmd
	testutil.CaptureStderr(t, 24, 80, func() {
		initCmd = (model{remaining: 3}).Init()
	})
	_, nextCmd = (model{remaining: 3}).Update(tickMsg{})
	if initCmd == nil || nextCmd == nil {
		t.Fatalf("tick commands = (%v, %v)", initCmd, nextCmd)
	}
	done := make(chan struct{}, 2)
	for _, cmd := range []tea.Cmd{initCmd, nextCmd} {
		go func(c tea.Cmd) {
			_ = c()
			done <- struct{}{}
		}(cmd)
	}
	for i := 0; i < 2; i++ {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("tick callback did not fire")
		}
	}
}

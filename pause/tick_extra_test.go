// SPDX-License-Identifier: MIT
package pause

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestTickCallbacks(t *testing.T) {
	var initCmd, nextCmd tea.Cmd
	initCmd = NewModel(baseConfig()).Init()
	_, nextCmd = sized(t, baseConfig(), 80, 24).Update(tickMsg{})
	if initCmd == nil || nextCmd == nil {
		t.Fatalf("tick commands = (%v, %v)", initCmd, nextCmd)
	}
	done := make(chan tea.Msg, 2)
	for _, cmd := range []tea.Cmd{initCmd, nextCmd} {
		go func(c tea.Cmd) {
			done <- c()
		}(cmd)
	}
	for i := 0; i < 2; i++ {
		select {
		case msg := <-done:
			if _, ok := msg.(tickMsg); !ok {
				t.Errorf("tick callback returned %T, want tickMsg", msg)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("tick callback did not fire")
		}
	}
}

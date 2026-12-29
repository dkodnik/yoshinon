// SPDX-License-Identifier: MIT
package inputbox

import (
	"testing"

	"yoshinon/internal/testutil"
)

func TestCoverageRemaining(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)

	if p := testutil.WithoutTerminal(func() { (model{}).View() }); p == nil {
		t.Error("View did not panic without a terminal")
	}
	if p := testutil.WithoutTerminal(func() {
		RunInputbox(Inputbox_config{Height: 10, Width: 40, Listheight: 1, Message: "in"})
	}); p == nil {
		t.Error("RunInputbox did not panic without a terminal")
	}
}

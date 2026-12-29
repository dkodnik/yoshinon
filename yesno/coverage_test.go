// SPDX-License-Identifier: MIT
package yesno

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
		Yesno(Yesno_config{Height: 10, Width: 40, Message: "ok?"})
	}); p == nil {
		t.Error("Yesno did not panic without a terminal")
	}
}

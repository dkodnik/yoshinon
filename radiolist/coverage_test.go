// SPDX-License-Identifier: MIT
package radiolist

import (
	"testing"

	"yoshinon/internal/testutil"
)

func TestCoverageRemaining(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)

	if got := helpResult(model{cursor: 99}); got != "" {
		t.Errorf("helpResult out of range = %q, want empty", got)
	}
	if got := helpResult(model{cursor: -1}); got != "" {
		t.Errorf("helpResult negative cursor = %q, want empty", got)
	}
	if p := testutil.WithoutTerminal(func() { (model{}).View() }); p == nil {
		t.Error("View did not panic without a terminal")
	}
	if p := testutil.WithoutTerminal(func() {
		RunRadiolist(Radiolist_config{Height: 12, Width: 40, Title: "Radiolist", Message: "Pick"})
	}); p == nil {
		t.Error("RunRadiolist did not panic without a terminal")
	}
}

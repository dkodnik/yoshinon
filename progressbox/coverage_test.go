// SPDX-License-Identifier: MIT
package progressbox

import (
	"testing"

	"yoshinon/internal/testutil"
)

func TestCoverageRemaining(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)

	if p := testutil.WithoutTerminal(func() {
		Progressbox(Progressbox_config{Height: 8, Width: 40, Message: "Loading", Title: "Progress"})
	}); p == nil {
		t.Error("Progressbox did not panic without a terminal")
	}
}

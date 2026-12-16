// SPDX-License-Identifier: MIT
package progressbox

import (
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func setGlobals() {
	height = 8
	width = 40
	message = "Loading"
	title = "Progress"
	border = "rounded"
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
}

func TestInnerRows(t *testing.T) {
	setGlobals()
	if got := innerRows(); got != 5 {
		t.Errorf("innerRows = %d, want 5", got)
	}
	height = 1
	if got := innerRows(); got != 1 {
		t.Errorf("small innerRows = %d, want 1", got)
	}
}

func TestRender(t *testing.T) {
	setGlobals()
	out := testutil.CaptureStderr(t, 24, 80, func() {
		render([]string{"alpha", "beta"}, 24, 80)
	})
	for _, want := range []string{"alpha", "beta", "Loading", "Progress"} {
		if !strings.Contains(out, want) {
			t.Errorf("render output does not contain %q", want)
		}
	}
}

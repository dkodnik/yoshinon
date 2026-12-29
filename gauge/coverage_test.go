// SPDX-License-Identifier: MIT
package gauge

import (
	"testing"

	"yoshinon/internal/testutil"
)

func TestCoverageRemaining(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)

	if p := testutil.WithoutTerminal(func() { draw_gauge(50) }); p == nil {
		t.Error("draw_gauge did not panic without a terminal")
	}
	if p := testutil.WithoutTerminal(func() {
		Gauge(Gauge_config{Height: 8, Width: 40, Message: "Loading", Title: "Gauge"})
	}); p == nil {
		t.Error("Gauge did not panic without a terminal")
	}
}

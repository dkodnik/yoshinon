// SPDX-License-Identifier: MIT
package calendar

import (
	"strings"
	"testing"

	"yoshinon/internal/testutil"
)

func TestRunCalendarResultsAndExits(t *testing.T) {
	run := func(cfg Calendar_config, input string) (string, int) {
		t.Helper()
		var out string
		var code int
		testutil.RunWithPTY(t, 30, 100, input, func() {
			out, code = RunCalendar(cfg)
		})
		return out, code
	}
	base := Calendar_config{Message: "Pick date", Height: 12, Width: 50, Day: 15, Month: 6, Year: 2026}
	if got, code := run(base, "\r"); code != 0 || got != "15/06/2026" {
		t.Errorf("default result = (%q, %d)", got, code)
	}
	base.DateFormat = "%Y-%m-%d"
	if got, code := run(base, "\r"); code != 0 || got != "2026-06-15" {
		t.Errorf("formatted result = (%q, %d)", got, code)
	}
	base = Calendar_config{Message: "Pick date", Height: 12, Width: 50, Day: 31, Month: 2, Year: 2026}
	if got, code := run(base, "\r"); code != 0 || got != "28/02/2026" {
		t.Errorf("clamped result = (%q, %d)", got, code)
	}
	base = Calendar_config{Message: "Pick date", Height: 12, Width: 50}
	if got, code := run(base, "\r"); code != 0 || !strings.Contains(got, "/") {
		t.Errorf("default-now result = (%q, %d)", got, code)
	}
	base = Calendar_config{Message: "Pick date", Height: 12, Width: 50, DefaultNo: true}
	if got, code := run(base, "\r"); code != 1 || got != "" {
		t.Errorf("defaultno = (%q, %d)", got, code)
	}
	base = Calendar_config{Message: "Pick date", Height: 12, Width: 50, DefaultButton: "cancel"}
	if got, code := run(base, "\r"); code != 1 || got != "" {
		t.Errorf("default cancel = (%q, %d)", got, code)
	}
	base = Calendar_config{Message: "Pick date", Height: 12, Width: 50}
	if got, code := run(base, "\x1b"); code != 255 || got != "" {
		t.Errorf("esc = (%q, %d)", got, code)
	}
	var wrapped string
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		wrapped = Calendar(Calendar_config{Message: "Date", Height: 12, Width: 50, Day: 1, Month: 1, Year: 2026})
	})
	if wrapped != "01/01/2026" {
		t.Errorf("wrapper = %q", wrapped)
	}
}

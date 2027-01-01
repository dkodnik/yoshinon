// SPDX-License-Identifier: MIT
package timebox

import (
	"testing"

	"yoshinon/internal/testutil"
)

func TestRunTimeboxResultsAndExits(t *testing.T) {
	run := func(cfg Timebox_config, input string) (string, int) {
		t.Helper()
		var out string
		var code int
		testutil.RunWithPTY(t, 30, 100, input, func() {
			out, code = RunTimebox(cfg)
		})
		return out, code
	}
	base := Timebox_config{Message: "Pick time", Height: 12, Width: 50, Hour: 12, Minute: 34, Second: 56}
	if got, code := run(base, "\r"); code != 0 || got != "12:34:56" {
		t.Errorf("default result = (%q, %d)", got, code)
	}
	base.TimeFormat = "%H-%M"
	if got, code := run(base, "\r"); code != 0 || got != "12-34" {
		t.Errorf("formatted result = (%q, %d)", got, code)
	}
	base = Timebox_config{Message: "Pick time", Height: 12, Width: 50, Hour: 25, Minute: 70, Second: 70}
	if got, code := run(base, "\r"); code != 0 || got != "01:10:10" {
		t.Errorf("wrapped result = (%q, %d)", got, code)
	}
	base = Timebox_config{Message: "Pick time", Height: 12, Width: 50, Hour: -1, Minute: -1, Second: -1}
	if got, code := run(base, "\r"); code != 0 || len(got) != 8 {
		t.Errorf("default-now result = (%q, %d)", got, code)
	}
	base = Timebox_config{Message: "Pick time", Height: 12, Width: 50, DefaultNo: true}
	if got, code := run(base, "\r"); code != 1 || got != "" {
		t.Errorf("defaultno = (%q, %d)", got, code)
	}
	base = Timebox_config{Message: "Pick time", Height: 12, Width: 50, DefaultButton: "cancel"}
	if got, code := run(base, "\r"); code != 1 || got != "" {
		t.Errorf("default cancel = (%q, %d)", got, code)
	}
	base = Timebox_config{Message: "Pick time", Height: 12, Width: 50}
	if got, code := run(base, "\x1b"); code != 255 || got != "" {
		t.Errorf("esc = (%q, %d)", got, code)
	}
	var wrapped string
	testutil.RunWithPTY(t, 30, 100, "\r", func() {
		wrapped = Timebox(Timebox_config{Message: "Time", Height: 12, Width: 50, Hour: 1, Minute: 2, Second: 3})
	})
	if wrapped != "01:02:03" {
		t.Errorf("wrapper = %q", wrapped)
	}
}

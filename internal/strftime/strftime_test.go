// SPDX-License-Identifier: MIT
package strftime

import (
	"testing"
	"time"

	i18n "yoshinon/i18n"
)

func TestFormat(t *testing.T) {
	date := time.Date(2026, time.March, 5, 14, 7, 9, 0, time.UTC)
	tests := map[string]string{
		"%d/%m/%Y": "05/03/2026",
		"%Y-%m-%d": "2026-03-05",
		"%H:%M:%S": "14:07:09",
		"%I:%M %p": "02:07 PM",
		"%F %T":    "2026-03-05 14:07:09",
		"%R":       "14:07",
		"%j %w %u": "064 4 4",
		"%y %%":    "26 %",
		"%Q":       "%Q",
		"":         "2026-03-05 14:07:09",
		"%e":       " 5",
		"%B %A":    "March Thu",
	}
	for format, want := range tests {
		if got := Format(date, format); got != want {
			t.Errorf("Format(%q) = %q, want %q", format, got, want)
		}
	}
}

func TestFormatLocalizedNames(t *testing.T) {
	if err := i18n.Init(i18n.Options{Lang: "ru"}); err != nil {
		t.Fatal(err)
	}
	defer i18n.Init(i18n.Options{Disable: true})
	date := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	if got := Format(date, "%B %A"); got != "Январь Чт" {
		t.Errorf("localized Format = %q", got)
	}
}

func TestFormatMidnightAndSunday(t *testing.T) {
	date := time.Date(2026, time.March, 1, 0, 5, 6, 0, time.UTC) // Sunday
	if got := Format(date, "%I %p %u %w"); got != "12 AM 7 0" {
		t.Errorf("midnight Format = %q, want %q", got, "12 AM 7 0")
	}
	noon := time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)
	if got := Format(noon, "%I %p"); got != "12 PM" {
		t.Errorf("noon Format = %q, want %q", got, "12 PM")
	}
	if got := Format(date, "%H %p"); got != "00 AM" {
		t.Errorf("midnight 24h Format = %q, want %q", got, "00 AM")
	}
}

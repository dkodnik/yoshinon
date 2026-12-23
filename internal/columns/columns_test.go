// SPDX-License-Identifier: MIT
package columns

import "testing"

func TestAlign(t *testing.T) {
	tests := []struct {
		name string
		rows []string
		sep  string
		want []string
	}{
		{
			name: "variable rows and columns",
			rows: []string{"Name|Alpha", "Longer|B", "NoSeparator"},
			sep:  "|",
			want: []string{"Name        Alpha", "Longer      B    ", "NoSeparator      "},
		},
		{
			name: "three columns and missing tail",
			rows: []string{"a|x|1", "bb|yy|22", "c|z"},
			sep:  "|",
			want: []string{"a  x  1 ", "bb yy 22", "c  z    "},
		},
		{
			name: "multi-character separator",
			rows: []string{"one::two", "three::four"},
			sep:  "::",
			want: []string{"one   two ", "three four"},
		},
		{
			name: "empty separator leaves rows unchanged",
			rows: []string{"Name|Alpha", "Longer|B"},
			sep:  "",
			want: []string{"Name|Alpha", "Longer|B"},
		},
		{
			name: "no rows",
			rows: nil,
			sep:  "|",
			want: nil,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Align(test.rows, test.sep)
			if len(got) != len(test.want) {
				t.Fatalf("Align returned %d rows, want %d", len(got), len(test.want))
			}
			for i := range got {
				if got[i] != test.want[i] {
					t.Errorf("row %d = %q, want %q", i, got[i], test.want[i])
				}
			}
		})
	}
}

func TestAlignWideCharacters(t *testing.T) {
	got := Align([]string{"日本|x", "ab|y"}, "|")
	want := []string{"日本 x", "ab   y"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d = %q, want %q", i, got[i], want[i])
		}
	}
}

// SPDX-License-Identifier: MIT
package gauge

import (
	"bufio"
	"io"
	"strings"
	"testing"
)

func readAll(t *testing.T, input string) ([]int, error) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(input))
	var got []int
	for {
		per, err := read_percent(reader)
		if err == io.EOF {
			return got, nil
		}
		if err != nil {
			return got, err
		}
		got = append(got, per)
	}
}

func TestReadPercent(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []int
	}{
		{"complete", "10\n50\n100\n", []int{10, 50, 100}},
		{"no trailing newline", "10\n50\n100", []int{10, 50, 100}},
		{"blank lines", "\n10\n\n50\n", []int{10, 50}},
		{"crlf", "10\r\n50\r\n", []int{10, 50}},
		{"single value", "42\n", []int{42}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readAll(t, tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("got %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestReadPercentInvalid(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("abc\n"))
	if _, err := read_percent(reader); err == nil {
		t.Fatal("expected an error for non-numeric input")
	}
}

// SPDX-License-Identifier: MIT
package gauge

import (
	"bufio"
	"io"
	"os"
	"strings"
	"testing"

	"yoshinon/internal/testutil"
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

func setGlobals() {
	height = 8
	width = 40
	message = "Loading"
	title = "Progress"
	border = "rounded"
	bgcolor = "\033[1;48;2;1;2;3m"
	boxcolor = "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m"
	cursorcolor = "\033[1;48;2;10;11;12m"
}

func TestDrawGauge(t *testing.T) {
	setGlobals()
	tests := []struct {
		name  string
		per   int
		value string
		full  int
	}{
		{"zero", 0, "0%", 0},
		{"fifty", 50, "50%", 18},
		{"hundred", 100, "100%", 37},
		{"negative", -10, "0%", 0},
		{"over hundred", 150, "100%", 37},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out := testutil.CaptureStderr(t, 24, 80, func() {
				draw_gauge(test.per)
			})
			if !strings.Contains(out, test.value) {
				t.Errorf("output does not contain %q", test.value)
			}
			if got := strings.Count(out, "█"); got != test.full {
				t.Errorf("full blocks = %d, want %d", got, test.full)
			}
			if test.full < 37 && !strings.Contains(out, "░") {
				t.Errorf("empty blocks are missing")
			}
		})
	}
}

func TestDrawGaugeUsesCursorPair(t *testing.T) {
	setGlobals()
	cursorcolor = "\033[1;48;2;10;11;12m\033[1;38;2;13;14;15m"
	bgcolor = "\033[1;48;2;1;2;3m"
	out := testutil.CaptureStderr(t, 24, 80, func() {
		draw_gauge(50)
	})
	if !strings.Contains(out, cursorcolor+"█") {
		t.Errorf("gauge bar is not drawn with the cursor pair: %q", out)
	}
	if strings.Contains(out, cursorcolor+bgcolor) {
		t.Errorf("gauge bar overrides the cursor background with the app background: %q", out)
	}
}

func withStdin(t *testing.T, input string) {
	t.Helper()
	old := os.Stdin
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdin = reader
	if _, err := writer.WriteString(input); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	t.Cleanup(func() {
		os.Stdin = old
		reader.Close()
	})
}

func TestShowGauge(t *testing.T) {
	setGlobals()
	withStdin(t, "0\n50\n100\n")
	out := testutil.CaptureStderr(t, 24, 80, show_gauge)
	for _, want := range []string{"Loading", "Progress", "0%", "50%", "100%", "\033[?25h"} {
		if !strings.Contains(out, want) {
			t.Errorf("show_gauge output does not contain %q", want)
		}
	}
}

func TestShowGaugeStopsAtHundred(t *testing.T) {
	setGlobals()
	withStdin(t, "100\n10\n")
	out := testutil.CaptureStderr(t, 24, 80, show_gauge)
	if strings.Contains(out, "10%") {
		t.Errorf("show_gauge kept reading after 100%%")
	}
}

func TestGauge(t *testing.T) {
	setGlobals()
	withStdin(t, "100\n")
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Gauge(Gauge_config{
			Height:      8,
			Width:       40,
			Message:     "Downloading",
			Title:       "Gauge",
			Border:      "double",
			Bgcolor:     "\033[1;48;2;20;21;22m",
			Boxcolor:    "\033[1;48;2;23;24;25m",
			Cursorcolor: "\033[1;48;2;26;27;28m",
		})
	})
	for _, want := range []string{"Downloading", "Gauge", "100%", "╔", "20;21;22", "23;24;25"} {
		if !strings.Contains(out, want) {
			t.Errorf("Gauge output does not contain %q", want)
		}
	}
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, os.ErrInvalid }

func TestReadPercentReaderError(t *testing.T) {
	reader := bufio.NewReader(errorReader{})
	if _, err := read_percent(reader); err == nil {
		t.Fatal("expected a read error")
	}
}

func TestShowGaugeEndsAtEOF(t *testing.T) {
	setGlobals()
	withStdin(t, "10\n20\n")
	out := testutil.CaptureStderr(t, 24, 80, show_gauge)
	for _, want := range []string{"10%", "20%", "\033[?25h"} {
		if !strings.Contains(out, want) {
			t.Errorf("show_gauge output does not contain %q", want)
		}
	}
}

func TestGaugeDefaultStyle(t *testing.T) {
	setGlobals()
	withStdin(t, "100\n")
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Gauge(Gauge_config{Height: 8, Width: 40, Message: "Default", Title: "Gauge"})
	})
	for _, want := range []string{"Default", "100%", "╭"} {
		if !strings.Contains(out, want) {
			t.Errorf("Gauge output does not contain %q", want)
		}
	}
}

func TestGaugeAutoFitsSmallTerminal(t *testing.T) {
	setGlobals()
	withStdin(t, "50\n100\n")
	out := testutil.CaptureStderr(t, 10, 20, func() {
		Gauge(Gauge_config{Height: 20, Width: 80, Message: "Tiny", Title: "Fit"})
	})
	if height != 6 || width != 16 {
		t.Errorf("fitted size = %dx%d, want 6x16", height, width)
	}
	for _, want := range []string{"Tiny", "Fit", "50%", "100%"} {
		if !strings.Contains(out, want) {
			t.Errorf("Gauge output does not contain %q", want)
		}
	}
}

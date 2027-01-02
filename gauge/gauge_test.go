// SPDX-License-Identifier: MIT
package gauge

import (
	"os"
	"strings"
	"testing"
	"time"

	"yoshinon/internal/testutil"
)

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

func TestGauge(t *testing.T) {
	withStdin(t, "0\n50\n100\n")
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
	for _, want := range []string{"Downloading", "Gauge", "0%", "50%", "100%", "╔", "20;21;22", "23;24;25", "26;27;28"} {
		if !strings.Contains(out, want) {
			t.Errorf("Gauge output does not contain %q:\n%q", want, out)
		}
	}
}

func TestGaugeStopsAtHundred(t *testing.T) {
	withStdin(t, "100\n10\n")
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Gauge(Gauge_config{Height: 8, Width: 40, Message: "Loading", Title: "Gauge"})
	})
	if strings.Contains(out, "10%") {
		t.Errorf("Gauge kept reading after 100%%:\n%q", out)
	}
}

func TestGaugeEndsAtEOF(t *testing.T) {
	withStdin(t, "10\n")
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Gauge(Gauge_config{Height: 8, Width: 40, Message: "Loading", Title: "Gauge"})
	})
	if !strings.Contains(out, "10%") {
		t.Errorf("Gauge output does not contain 10%%:\n%q", out)
	}
}

func TestGaugeDefaultStyle(t *testing.T) {
	withStdin(t, "100\n")
	out := testutil.CaptureStderr(t, 24, 80, func() {
		Gauge(Gauge_config{Height: 8, Width: 40, Message: "Default", Title: "Gauge"})
	})
	for _, want := range []string{"Default", "100%", "╭"} {
		if !strings.Contains(out, want) {
			t.Errorf("Gauge output does not contain %q:\n%q", want, out)
		}
	}
}

func TestGaugeAutoFitsSmallTerminal(t *testing.T) {
	withStdin(t, "50\n100\n")
	out := testutil.CaptureStderr(t, 10, 20, func() {
		Gauge(Gauge_config{Height: 20, Width: 80, Message: "Tiny", Title: "Fit"})
	})
	for _, want := range []string{"Tiny", "Fit", "50%", "100%"} {
		if !strings.Contains(out, want) {
			t.Errorf("Gauge output does not contain %q:\n%q", want, out)
		}
	}
}

func TestRunGaugeTimeout(t *testing.T) {
	old := os.Stdin
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdin = reader
	t.Cleanup(func() {
		os.Stdin = old
		writer.Close()
		reader.Close()
	})
	var code int
	testutil.CaptureStderr(t, 24, 80, func() {
		code = RunGauge(Gauge_config{Height: 8, Width: 40, Message: "Loading", Title: "Gauge", Timeout: 1})
	})
	if code != 255 {
		t.Errorf("timeout exit code = %d, want 255", code)
	}
}

func TestRunGaugeNoMouse(t *testing.T) {
	withStdin(t, "50\n100\n")
	withMouse := testutil.CaptureStderr(t, 24, 80, func() {
		RunGauge(Gauge_config{Height: 8, Width: 40, Message: "Loading", Title: "Gauge"})
	})
	if !strings.Contains(withMouse, "\033[?1002h") {
		t.Errorf("default gauge did not enable mouse tracking:\n%q", withMouse)
	}
	withStdin(t, "50\n100\n")
	noMouse := testutil.CaptureStderr(t, 24, 80, func() {
		RunGauge(Gauge_config{Height: 8, Width: 40, Message: "Loading", Title: "Gauge", NoMouse: true})
	})
	for _, seq := range []string{"\033[?1002", "\033[?1003", "\033[?1006"} {
		if strings.Contains(noMouse, seq) {
			t.Errorf("--no-mouse gauge output contains tracking sequence %q", seq)
		}
	}
}

func TestGaugeDelayedPipe(t *testing.T) {
	old := os.Stdin
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdin = reader
	t.Cleanup(func() {
		os.Stdin = old
		reader.Close()
	})
	go func() {
		_, _ = writer.WriteString("5")
		time.Sleep(30 * time.Millisecond)
		_, _ = writer.WriteString("0\n")
		time.Sleep(30 * time.Millisecond)
		_, _ = writer.WriteString("100\n")
		writer.Close()
	}()
	out := testutil.CaptureStderr(t, 24, 80, func() {
		if code := RunGauge(Gauge_config{Height: 8, Width: 40, Message: "Loading", Title: "Gauge"}); code != 0 {
			t.Errorf("RunGauge code = %d, want 0", code)
		}
	})
	for _, want := range []string{"50%", "100%"} {
		if !strings.Contains(out, want) {
			t.Errorf("delayed pipe output does not contain %q:\n%q", want, out)
		}
	}
}

func TestGaugeEmptyStream(t *testing.T) {
	withStdin(t, "")
	var code int
	out := testutil.CaptureStderr(t, 24, 80, func() {
		code = RunGauge(Gauge_config{Height: 8, Width: 40, Message: "Empty", Title: "Gauge"})
	})
	if code != 0 {
		t.Errorf("RunGauge code = %d, want 0", code)
	}
	for _, want := range []string{"Empty", "Gauge"} {
		if !strings.Contains(out, want) {
			t.Errorf("empty-stream output does not contain %q:\n%q", want, out)
		}
	}
	if strings.Contains(out, "█") || strings.Contains(out, "░") {
		t.Errorf("empty stream drew a progress bar:\n%q", out)
	}
}

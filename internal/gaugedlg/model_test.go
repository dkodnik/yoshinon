// SPDX-License-Identifier: MIT

package gaugedlg

import (
	"bufio"
	"errors"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	i18n "yoshinon/i18n"
	"yoshinon/internal/testutil"
	"yoshinon/internal/tui"
)

var sgrPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plain(s string) string { return sgrPattern.ReplaceAllString(s, "") }

func step(m Model, msg tea.Msg) (Model, tea.Cmd) {
	u, c := m.Update(msg)
	return u.(Model), c
}

func sized(t *testing.T, cfg Config, rows, cols int) Model {
	t.Helper()
	m := NewModel(cfg)
	m, _ = step(m, tea.WindowSizeMsg{Width: cols, Height: rows})
	return m
}

func TestReadPercent(t *testing.T) {
	if err := i18n.Init(i18n.Options{Lang: "en"}); err != nil {
		t.Fatal(err)
	}
	t.Run("values", func(t *testing.T) {
		tests := []struct {
			name  string
			input string
			want  []int
		}{
			{"complete", "10\n50\n100\n", []int{10, 50, 100}},
			{"no trailing newline", "10\n50\n100", []int{10, 50, 100}},
			{"blank lines", "\n10\n\n50\n", []int{10, 50}},
			{"crlf", "10\r\n50\r\n", []int{10, 50}},
			{"whitespace", "  10  \n", []int{10}},
			{"single value", "42\n", []int{42}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				reader := bufio.NewReader(strings.NewReader(tt.input))
				var got []int
				for {
					per, err := ReadPercent(reader)
					if err == io.EOF {
						break
					}
					if err != nil {
						t.Fatalf("unexpected error: %v", err)
					}
					got = append(got, per)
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
	})
	t.Run("invalid", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("abc\n"))
		if _, err := ReadPercent(reader); err == nil {
			t.Fatal("expected an error for non-numeric input")
		}
	})
	t.Run("blank then eof", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("\n\n"))
		if _, err := ReadPercent(reader); err != io.EOF {
			t.Fatalf("error = %v, want EOF", err)
		}
	})
	t.Run("reader error", func(t *testing.T) {
		reader := bufio.NewReader(errorReader{})
		if _, err := ReadPercent(reader); err == nil {
			t.Fatal("expected a read error")
		}
	})
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, os.ErrInvalid }

func TestInitialViewAndMetadata(t *testing.T) {
	m := sized(t, Config{Width: 40, Height: 10, Message: "Loading", Title: "Progress"}, 24, 80)
	v := m.View()
	if !v.AltScreen {
		t.Error("View.AltScreen = false, want true")
	}
	if v.MouseMode != tea.MouseModeCellMotion {
		t.Errorf("View.MouseMode = %v, want cell motion", v.MouseMode)
	}
	content := plain(v.Content)
	for _, want := range []string{"Loading", "Progress", "█", "░"} {
		if want == "█" || want == "░" {
			if strings.Contains(content, want) {
				t.Errorf("initial view unexpectedly contains bar %q", want)
			}
			continue
		}
		if !strings.Contains(content, want) {
			t.Errorf("initial view does not contain %q:\n%s", want, content)
		}
	}
	noMouse := sized(t, Config{Width: 40, Height: 10, Message: "Loading", NoMouse: true}, 24, 80)
	if got := noMouse.View().MouseMode; got != tea.MouseModeNone {
		t.Errorf("no-mouse View.MouseMode = %v, want none", got)
	}
	// Unsized views render nothing until the first WindowSizeMsg.
	if got := NewModel(Config{Width: 40, Height: 10}).View(); got.Content != "" {
		t.Errorf("unsized view content = %q, want empty", got.Content)
	}
}

func TestBarValuesAndStyles(t *testing.T) {
	base := func() Config {
		return Config{
			Width:       40,
			Height:      8,
			Message:     "Loading",
			Title:       "Progress",
			Bgcolor:     "\033[1;48;2;1;2;3m",
			Boxcolor:    "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
			Cursorcolor: "\033[1;48;2;10;11;12m\033[1;38;2;13;14;15m",
			Border:      "rounded",
		}
	}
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
			m := sized(t, base(), 24, 80)
			m, _ = step(m, percentMsg{value: test.per})
			out := m.View().Content
			if !strings.Contains(plain(out), test.value) {
				t.Errorf("output does not contain %q:\n%q", test.value, plain(out))
			}
			if got := strings.Count(out, "█"); got != test.full {
				t.Errorf("full blocks = %d, want %d", got, test.full)
			}
			if test.full == 0 && !strings.Contains(out, "░") {
				t.Error("empty blocks are missing")
			}
		})
	}
	m := sized(t, base(), 24, 80)
	m, _ = step(m, percentMsg{value: 50})
	out := m.View().Content
	cursor := base().Cursorcolor
	box := base().Boxcolor
	if !strings.Contains(out, cursor+"█") {
		t.Errorf("gauge bar is not drawn with the cursor style:\n%q", out)
	}
	if !strings.Contains(out, box+"50%") {
		t.Errorf("gauge label is not drawn with the box style:\n%q", out)
	}
	if strings.Contains(out, cursor+box) {
		t.Errorf("gauge bar overrides cursor style with box style:\n%q", out)
	}
}

func TestBarGeometryAndAutoFit(t *testing.T) {
	m := sized(t, Config{Width: 40, Height: 8, Message: "Loading", Title: "Progress"}, 24, 80)
	m, _ = step(m, percentMsg{value: 50})
	rows := strings.Split(plain(m.View().Content), "\n")
	if len(rows) != 24 {
		t.Fatalf("rendered rows = %d, want 24", len(rows))
	}
	// Legacy coordinates: row = screenH/2 + fittedH/2 (1-based), col =
	// screenW/2 - fittedW/2 + 2 (1-based).
	row := rows[15]
	if idx := strings.Index(row, "█"); idx < 0 || utf8.RuneCountInString(row[:idx]) != 21 {
		t.Errorf("bar starts at rune column %d, want 21:\n%s", utf8.RuneCountInString(row[:max(idx, 0)]), row)
	}
	if !strings.Contains(row, "50%") {
		t.Errorf("bar row does not contain 50%%:\n%s", row)
	}

	tiny := sized(t, Config{Width: 80, Height: 20, Message: "Tiny", Title: "Fit"}, 10, 20)
	tiny, _ = step(tiny, percentMsg{value: 50})
	rows = strings.Split(plain(tiny.View().Content), "\n")
	if len(rows) != 10 {
		t.Fatalf("tiny rendered rows = %d, want 10", len(rows))
	}
	if idx := strings.Index(rows[7], "█"); idx < 0 || utf8.RuneCountInString(rows[7][:idx]) != 3 {
		t.Errorf("fitted bar starts at rune column %d, want 3:\n%s", utf8.RuneCountInString(rows[7][:max(idx, 0)]), rows[7])
	}
	if !strings.Contains(strings.Join(rows, "\n"), "50%") {
		t.Error("fitted view does not contain 50%")
	}
}

func TestNoColorReverseVideo(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := sized(t, Config{Width: 40, Height: 8, Message: "Loading", Title: "Progress"}, 24, 80)
	m, _ = step(m, percentMsg{value: 50})
	out := m.View().Content
	if !strings.Contains(out, "\033[7m█") {
		t.Errorf("gauge bar is not reverse video with NO_COLOR:\n%q", out)
	}
	if strings.Contains(out, "38;2;") || strings.Contains(out, "48;2;") {
		t.Errorf("NO_COLOR view contains true-colour SGR:\n%q", out)
	}
}

func TestDuplicateSuppressionAndClamping(t *testing.T) {
	m := sized(t, Config{Width: 40, Height: 8, Message: "Loading"}, 24, 80)
	m, _ = step(m, percentMsg{value: -1})
	if m.hasPercent {
		t.Error("initial -1 percent drew a bar")
	}
	m, _ = step(m, percentMsg{value: 50})
	if !m.hasPercent || m.percent != 50 || m.lastPercent != 50 {
		t.Errorf("after 50: has=%v percent=%d last=%d", m.hasPercent, m.percent, m.lastPercent)
	}
	m, _ = step(m, percentMsg{value: 50})
	if m.lastPercent != 50 || m.percent != 50 {
		t.Errorf("duplicate changed state: percent=%d last=%d", m.percent, m.lastPercent)
	}
	m, _ = step(m, percentMsg{value: 150})
	if m.percent != 150 || m.lastPercent != 150 {
		t.Errorf("over range state = %d/%d", m.percent, m.lastPercent)
	}
	if m.ExitCode() != 0 {
		t.Errorf("over 100 exit code = %d, want 0", m.ExitCode())
	}
}

func TestStartupTooSmallAndResize(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	m := NewModel(Config{Width: 40, Height: 10, Reader: reader})
	m, cmd := step(m, tea.WindowSizeMsg{Width: 19, Height: 9})
	if !m.StartupTooSmall() {
		t.Error("StartupTooSmall = false")
	}
	if cmd == nil {
		t.Error("startup-too-small returned no quit command")
	}
	if !strings.Contains(strings.ToLower(plain(m.View().Content)), "window") {
		t.Errorf("startup-too-small view missing message: %q", plain(m.View().Content))
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close after startup-too-small: %v", err)
	}

	m = sized(t, Config{Width: 40, Height: 10, Message: "Resize"}, 24, 80)
	m, _ = step(m, percentMsg{value: 40})
	resized, cmd := step(m, tea.WindowSizeMsg{Width: 50, Height: 12})
	if cmd != nil {
		t.Errorf("resize returned command %v", cmd)
	}
	if resized.screen.Width != 50 || resized.screen.Height != 12 || resized.percent != 40 {
		t.Errorf("resize state = %+v", resized)
	}
	if !strings.Contains(plain(resized.View().Content), "40%") {
		t.Errorf("resized view lost progress:\n%s", plain(resized.View().Content))
	}
	// A later resize into a too-small terminal keeps the program alive and
	// renders the localized notice.
	small, _ := step(resized, tea.WindowSizeMsg{Width: 10, Height: 5})
	if small.StartupTooSmall() {
		t.Error("runtime resize marked startup too small")
	}
	if !strings.Contains(strings.ToLower(plain(small.View().Content)), "window") {
		t.Errorf("runtime small view missing notice: %q", plain(small.View().Content))
	}
}

func TestTimeoutResetAndCancellation(t *testing.T) {
	if got := NewModel(Config{}).Init(); got != nil {
		t.Error("disabled timeout Init returned a command")
	}
	base := NewModel(Config{Width: 40, Height: 10, Timeout: 5})
	if base.Init() == nil {
		t.Fatal("enabled timeout Init returned nil")
	}
	m := sized(t, Config{Width: 40, Height: 10, Timeout: 5}, 24, 80)
	if updated, cmd := step(m, tui.TimeoutMsg{Seq: 1}); cmd != nil || updated.Cancelled() {
		t.Errorf("stale timeout accepted: cmd=%v cancelled=%v", cmd, updated.Cancelled())
	}
	m, cmd := step(m, percentMsg{value: 25})
	if cmd == nil || m.timeoutSeq != 1 {
		t.Errorf("data did not reset timer: cmd=%v seq=%d", cmd, m.timeoutSeq)
	}
	if updated, cmd := step(m, tui.TimeoutMsg{Seq: 0}); cmd != nil || updated.Cancelled() {
		t.Errorf("stale timeout after data accepted: cmd=%v cancelled=%v", cmd, updated.Cancelled())
	}
	m, cmd = step(m, tui.TimeoutMsg{Seq: 1})
	if cmd == nil || !m.Cancelled() || m.ExitCode() != 255 {
		t.Errorf("current timeout: cmd=%v cancelled=%v code=%d", cmd, m.Cancelled(), m.ExitCode())
	}
}

func TestLateMessagesAfterStopIgnored(t *testing.T) {
	// A timeout or cancellation key arriving after EOF must not change the
	// successful completion status.
	m := sized(t, Config{Width: 40, Height: 10, Timeout: 3}, 24, 80)
	m, quit := step(m, percentMsg{err: io.EOF})
	if quit == nil || m.ExitCode() != 0 {
		t.Fatalf("EOF: quit=%v code=%d", quit, m.ExitCode())
	}
	for _, msg := range []tea.Msg{
		tui.TimeoutMsg{Seq: 0},
		testutil.Key(tea.KeyEsc),
		testutil.CtrlKey('c'),
		percentMsg{value: 100},
	} {
		updated, cmd := step(m, msg)
		if cmd != nil {
			t.Errorf("late %T returned cmd %v", msg, cmd)
		}
		if updated.Cancelled() || updated.ExitCode() != 0 || updated.hasPercent {
			t.Errorf("late %T changed stopped model: cancelled=%v code=%d hasPercent=%v",
				msg, updated.Cancelled(), updated.ExitCode(), updated.hasPercent)
		}
	}
	// Likewise after invalid input the status must stay 1.
	invalid := sized(t, Config{Width: 40, Height: 10, Timeout: 3, Reader: errorReader{}}, 24, 80)
	invalid, quit = step(invalid, invalid.readCmd()())
	if quit == nil || !invalid.InvalidInput() || invalid.ExitCode() != 1 {
		t.Fatalf("invalid: quit=%v invalid=%v code=%d", quit, invalid.InvalidInput(), invalid.ExitCode())
	}
	updated, _ := step(invalid, tui.TimeoutMsg{Seq: 0})
	if updated.Cancelled() || updated.ExitCode() != 1 {
		t.Errorf("late timeout overrode invalid input: cancelled=%v code=%d", updated.Cancelled(), updated.ExitCode())
	}
	if err := invalid.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestKeysAndMouseIgnored(t *testing.T) {
	m := sized(t, Config{Width: 40, Height: 10, Timeout: 3}, 24, 80)
	m, cmd := step(m, testutil.KeyText("x"))
	if cmd == nil || m.timeoutSeq != 1 || m.Cancelled() {
		t.Errorf("key x: cmd=%v seq=%d cancelled=%v", cmd, m.timeoutSeq, m.Cancelled())
	}
	m, _ = step(m, tea.MouseClickMsg{Button: tea.MouseLeft, X: 2, Y: 2})
	if m.percent != 0 || m.Cancelled() {
		t.Errorf("mouse changed gauge: %+v", m)
	}
	for _, key := range []tea.Msg{testutil.Key(tea.KeyEsc), testutil.CtrlKey('c')} {
		fresh := sized(t, Config{Width: 40, Height: 10}, 24, 80)
		fresh, cmd = step(fresh, key)
		if cmd == nil || !fresh.Cancelled() || fresh.ExitCode() != 255 {
			t.Errorf("key %v: cmd=%v cancelled=%v code=%d", key, cmd, fresh.Cancelled(), fresh.ExitCode())
		}
	}
}

func runCmdAsync(cmd tea.Cmd) <-chan tea.Msg {
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	return ch
}

func recvMsg(t *testing.T, ch <-chan tea.Msg) tea.Msg {
	t.Helper()
	select {
	case msg := <-ch:
		return msg
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for stream message")
		return nil
	}
}

func TestChunkedAndDelayedPipe(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	m := NewModel(Config{Width: 40, Height: 10, Message: "Loading", Reader: reader})
	m, cmd := step(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if cmd == nil {
		t.Fatal("first WindowSizeMsg did not start reader")
	}
	ch := runCmdAsync(cmd)
	if _, err := writer.WriteString("5"); err != nil {
		t.Fatal(err)
	}
	select {
	case msg := <-ch:
		t.Fatalf("partial line produced message %#v", msg)
	case <-time.After(30 * time.Millisecond):
	}
	if _, err := writer.WriteString("0\r\n"); err != nil {
		t.Fatal(err)
	}
	msg := recvMsg(t, ch)
	pm, ok := msg.(percentMsg)
	if !ok || pm.err != nil || pm.value != 50 {
		t.Fatalf("chunked message = %#v, want percent 50", msg)
	}
	m, cmd = step(m, pm)
	if cmd == nil {
		t.Fatal("valid percent did not schedule next read")
	}
	ch = runCmdAsync(cmd)
	if _, err := writer.WriteString("100"); err != nil {
		t.Fatal(err)
	}
	// Without a newline the value is still delivered at EOF.
	writer.Close()
	msg = recvMsg(t, ch)
	pm, ok = msg.(percentMsg)
	if !ok || pm.err != nil || pm.value != 100 {
		t.Fatalf("final message = %#v, want percent 100", msg)
	}
	m, quit := step(m, pm)
	if quit == nil || m.ExitCode() != 0 {
		t.Errorf("100%% stop: quit=%v code=%d", quit, m.ExitCode())
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestEmptyStream(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	writer.Close()
	m := NewModel(Config{Width: 40, Height: 10, Message: "Empty", Reader: reader})
	m, cmd := step(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	ch := runCmdAsync(cmd)
	msg := recvMsg(t, ch)
	pm, ok := msg.(percentMsg)
	if !ok || !errors.Is(pm.err, io.EOF) {
		t.Fatalf("empty stream message = %#v, want EOF", msg)
	}
	m, quit := step(m, pm)
	if quit == nil || m.InvalidInput() || m.Cancelled() || m.ExitCode() != 0 {
		t.Errorf("empty stream state = invalid:%v cancelled:%v code:%d quit:%v", m.InvalidInput(), m.Cancelled(), m.ExitCode(), quit)
	}
	if strings.Contains(plain(m.View().Content), "█") {
		t.Errorf("empty stream drew a bar:\n%s", plain(m.View().Content))
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestInvalidInputAndNilReader(t *testing.T) {
	m := sized(t, Config{Width: 40, Height: 10, Reader: strings.NewReader("abc\n")}, 24, 80)
	cmd := m.readCmd()
	msg := cmd()
	pm, ok := msg.(percentMsg)
	if !ok || pm.err == nil {
		t.Fatalf("invalid message = %#v", msg)
	}
	m, quit := step(m, pm)
	if quit == nil || !m.InvalidInput() || m.ExitCode() != 1 {
		t.Errorf("invalid input state = invalid:%v code:%d quit:%v", m.InvalidInput(), m.ExitCode(), quit)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// A missing reader behaves like an empty stream.
	nilModel := sized(t, Config{Width: 40, Height: 10}, 24, 80)
	msg = nilModel.readCmd()()
	pm, ok = msg.(percentMsg)
	if !ok || !errors.Is(pm.err, io.EOF) {
		t.Fatalf("nil reader message = %#v, want EOF", msg)
	}
}

func TestBlockedReadCancellationPaths(t *testing.T) {
	pathTests := []struct {
		name string
		stop func(t *testing.T, m Model) Model
		want int
	}{
		{
			name: "timeout",
			stop: func(t *testing.T, m Model) Model {
				m, cmd := step(m, tui.TimeoutMsg{Seq: 0})
				if cmd == nil || !m.Cancelled() {
					t.Fatalf("timeout cmd=%v cancelled=%v", cmd, m.Cancelled())
				}
				return m
			},
			want: 255,
		},
		{
			name: "esc",
			stop: func(t *testing.T, m Model) Model {
				m, cmd := step(m, testutil.Key(tea.KeyEsc))
				if cmd == nil || !m.Cancelled() {
					t.Fatalf("esc cmd=%v cancelled=%v", cmd, m.Cancelled())
				}
				return m
			},
			want: 255,
		},
		{
			name: "quit after hundred",
			stop: func(t *testing.T, m Model) Model {
				m, cmd := step(m, percentMsg{value: 100})
				if cmd == nil || m.Cancelled() {
					t.Fatalf("hundred cmd=%v cancelled=%v", cmd, m.Cancelled())
				}
				return m
			},
			want: 0,
		},
	}
	for _, tc := range pathTests {
		t.Run(tc.name, func(t *testing.T) {
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer writer.Close()
			m := NewModel(Config{Width: 40, Height: 10, Timeout: 1, Reader: reader})
			m, cmd := step(m, tea.WindowSizeMsg{Width: 80, Height: 24})
			readCh := runCmdAsync(cmd)
			// Give the read command time to block in the epoll reader.
			time.Sleep(20 * time.Millisecond)
			m = tc.stop(t, m)
			msg := recvMsg(t, readCh)
			pm, ok := msg.(percentMsg)
			if !ok || pm.err == nil {
				t.Fatalf("canceled read message = %#v, want error", msg)
			}
			// A stopped model ignores late messages.
			m, late := step(m, pm)
			if late != nil {
				t.Errorf("late canceled message returned cmd %v", late)
			}
			if m.ExitCode() != tc.want {
				t.Errorf("exit code = %d, want %d", m.ExitCode(), tc.want)
			}
			done := make(chan error, 1)
			go func() { done <- m.Close() }()
			select {
			case err := <-done:
				if err != nil {
					t.Errorf("Close: %v", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("Close hung after cancellation")
			}
		})
	}
}

func TestCloseCancelsBlockedRead(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	m := NewModel(Config{Width: 40, Height: 10, Reader: reader})
	m, cmd := step(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	ch := runCmdAsync(cmd)
	time.Sleep(20 * time.Millisecond)
	done := make(chan error, 1)
	go func() { done <- m.Close() }()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Close: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Close hung canceling blocked read")
	}
	msg := recvMsg(t, ch)
	if pm, ok := msg.(percentMsg); !ok || pm.err == nil {
		t.Errorf("blocked read after Close = %#v, want error", msg)
	}
	// Closing twice is idempotent.
	if err := m.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
	// Reads scheduled after Close fail immediately.
	if per, err := m.stream.readPercent(); err == nil {
		t.Errorf("read after close = %d, nil error", per)
	}
}

func TestRegularFileFallbackReader(t *testing.T) {
	// Regular files cannot be added to epoll on Linux; the reader must fall
	// back to a buffered reader without hanging or failing.
	path := t.TempDir() + "/input"
	if err := os.WriteFile(path, []byte("10\n50\n100\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m := NewModel(Config{Width: 40, Height: 10, Reader: f})
	if m.stream.cancellable {
		t.Error("regular file reader unexpectedly marked cancellable")
	}
	m, cmd := step(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	for _, want := range []int{10, 50, 100} {
		msg := cmd()
		pm, ok := msg.(percentMsg)
		if !ok || pm.err != nil || pm.value != want {
			t.Fatalf("file message = %#v, want %d", msg, want)
		}
		m, cmd = step(m, pm)
		if want < 100 && cmd == nil {
			t.Fatalf("no next read command after %d", want)
		}
	}
	if m.ExitCode() != 0 {
		t.Errorf("file gauge exit code = %d, want 0", m.ExitCode())
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if m.stream.cancellable {
		t.Error("fallback stream marked cancellable")
	}
}

func TestReadErrorCancelsInvalid(t *testing.T) {
	// A non-EOF reader error is reported as invalid input.
	m := sized(t, Config{Width: 40, Height: 10, Reader: errorReader{}}, 24, 80)
	msg := m.readCmd()()
	pm, ok := msg.(percentMsg)
	if !ok || pm.err == nil {
		t.Fatalf("read error message = %#v", msg)
	}
	m, quit := step(m, pm)
	if quit == nil || !m.InvalidInput() || m.ExitCode() != 1 {
		t.Errorf("read error state = %+v quit=%v", m, quit)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

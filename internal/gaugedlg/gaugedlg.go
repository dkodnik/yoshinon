// SPDX-License-Identifier: MIT

// Package gaugedlg implements the pure Bubble Tea model used by the --gauge
// streaming progress dialog.
package gaugedlg

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/muesli/cancelreader"

	i18n "yoshinon/i18n"
	"yoshinon/internal/tui"
	"yoshinon/theme"
)

// Config carries the explicit gauge configuration. Reader is the data stream
// consumed by cancellable read commands.
type Config struct {
	Width       int
	Height      int
	Message     string
	Title       string
	Bgcolor     string
	Cursorcolor string
	Boxcolor    string
	Border      string
	Timeout     int
	NoMouse     bool
	Reader      io.Reader
}

// Model is the pure Bubble Tea model for the streaming gauge dialog.
type Model struct {
	cfg             Config
	palette         tui.Palette
	stream          *streamReader
	screen          tui.Size
	sizeKnown       bool
	startupTooSmall bool
	readStarted     bool
	percent         int
	hasPercent      bool
	lastPercent     int
	stopped         bool
	cancelled       bool
	invalidInput    bool
	timeoutSeq      int
}

type percentMsg struct {
	value int
	err   error
}

// frameDelay lets Bubble Tea's renderer paint a changed percentage before the
// next line is consumed. The renderer coalesces updates at 60 fps; without
// this pause a fast producer would skip intermediate values entirely.
const frameDelay = 20 * time.Millisecond

// NewModel builds a gauge model from explicit configuration.
func NewModel(cfg Config) Model {
	copied := cfg
	palette := tui.DefaultPalette().WithOverrides(theme.Theme{
		Bgcolor:     cfg.Bgcolor,
		Boxcolor:    cfg.Boxcolor,
		Cursorcolor: cfg.Cursorcolor,
		Border:      cfg.Border,
	})
	var stream *streamReader
	if cfg.Reader != nil {
		stream = newStreamReader(cfg.Reader)
	}
	return Model{
		cfg:         copied,
		palette:     palette,
		stream:      stream,
		lastPercent: -1,
	}
}

// Init starts the optional inactivity timer. Stream reads start once the
// initial terminal size is known so the first frame is rendered before data
// arrives.
func (m Model) Init() tea.Cmd {
	return tui.TimeoutCmd(m.cfg.Timeout, 0)
}

// StartupTooSmall reports that the initial terminal was below the minimum.
func (m Model) StartupTooSmall() bool { return m.startupTooSmall }

// Cancelled reports whether Esc, Ctrl+C or the timeout closed the dialog.
func (m Model) Cancelled() bool { return m.cancelled }

// InvalidInput reports that the data stream contained a non-numeric value or
// returned a read error other than end of stream.
func (m Model) InvalidInput() bool { return m.invalidInput }

// ExitCode returns 0 for EOF, 100% or cancellation and 255 for timeout or
// Esc/Ctrl+C.
func (m Model) ExitCode() int {
	if m.cancelled {
		return 255
	}
	if m.invalidInput {
		return 1
	}
	return 0
}

// Close cancels and releases the streaming reader. It waits for an in-flight
// cancellable read to finish before releasing its descriptors and must only be
// called after the Bubble Tea program has stopped processing messages.
func (m Model) Close() error {
	if m.stream == nil {
		return nil
	}
	return m.stream.close()
}

func (m *Model) stop() {
	m.stopped = true
	if m.stream != nil {
		m.stream.cancel()
	}
}

func (m Model) readCmd() tea.Cmd {
	stream := m.stream
	return func() tea.Msg {
		if stream == nil {
			return percentMsg{err: io.EOF}
		}
		per, err := stream.readPercent()
		return percentMsg{value: per, err: err}
	}
}

func (m Model) delayedReadCmd() tea.Cmd {
	next := m.readCmd()
	return func() tea.Msg {
		time.Sleep(frameDelay)
		return next()
	}
}

func batch(cmds ...tea.Cmd) tea.Cmd {
	var active []tea.Cmd
	for _, cmd := range cmds {
		if cmd != nil {
			active = append(active, cmd)
		}
	}
	switch len(active) {
	case 0:
		return nil
	case 1:
		return active[0]
	default:
		return tea.Batch(active...)
	}
}

// Update handles stream messages, resize, timeout and cancellation keys.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Once the gauge has stopped (EOF, 100%, invalid input, timeout or
	// cancellation), late commands or timers must not change its outcome.
	if m.stopped {
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		first := !m.sizeKnown
		m.screen = tui.Size{Width: msg.Width, Height: msg.Height}
		m.sizeKnown = true
		if first && m.screen.ScreenTooSmall() {
			m.startupTooSmall = true
			m.stop()
			return m, tea.Quit
		}
		if first && !m.readStarted {
			m.readStarted = true
			return m, m.readCmd()
		}
		return m, nil
	case tui.TimeoutMsg:
		if msg.Seq != m.timeoutSeq {
			return m, nil
		}
		m.cancelled = true
		m.stop()
		return m, tea.Quit
	case tea.KeyPressMsg:
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		switch msg.String() {
		case "esc", "ctrl+c":
			m.cancelled = true
			m.stop()
			return m, tea.Quit
		default:
			return m, timer
		}
	case percentMsg:
		if m.stopped {
			return m, nil
		}
		if msg.err != nil {
			if errors.Is(msg.err, io.EOF) || errors.Is(msg.err, cancelreader.ErrCanceled) {
				m.stop()
				return m, tea.Quit
			}
			m.invalidInput = true
			m.stop()
			return m, tea.Quit
		}
		changed := false
		if msg.value != m.lastPercent {
			m.lastPercent = msg.value
			m.percent = msg.value
			m.hasPercent = true
			changed = true
		}
		if msg.value >= 100 {
			m.stop()
			return m, tea.Quit
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		next := m.readCmd()
		if changed && m.stream != nil && m.stream.buffered() {
			next = m.delayedReadCmd()
		}
		return m, batch(next, timer)
	}
	return m, nil
}

func (m Model) frame() (tui.Frame, bool) {
	return tui.NewFrame(m.screen, m.cfg.Height, m.cfg.Width, m.palette.Border)
}

func (m Model) drawBar(c *tui.Canvas, frame tui.Frame) {
	width := frame.Layout.Inner.Width
	height := frame.Layout.Inner.Height
	per := tui.Clamp(m.percent, 0, 100)
	filled := per * (width - 3) / 100
	var bar strings.Builder
	for j := 0; j < filled; j++ {
		bar.WriteString("█")
	}
	for j := filled; j < width-4; j++ {
		bar.WriteString("░")
	}
	x := m.screen.Width/2 - width/2 + 1
	y := m.screen.Height/2 + height/2 - 1
	x = c.Write(x, y, bar.String(), m.palette.Cursor)
	c.Write(x, y, strconv.Itoa(per)+"%", m.palette.Box)
}

// View renders the complete gauge and Bubble Tea view metadata.
func (m Model) View() tea.View {
	v := tea.NewView(m.content())
	v.AltScreen = true
	if m.cfg.NoMouse {
		v.MouseMode = tea.MouseModeNone
	} else {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

func (m Model) content() string {
	if m.screen.ScreenTooSmall() {
		return tui.TooSmallContent(m.screen, m.palette, i18n.T(i18n.MsgWindowSmall))
	}
	frame, ok := m.frame()
	if !ok {
		return ""
	}
	p := m.palette
	c := frame.NewCanvas(p)
	frame.Paint(c, p, m.cfg.Title)
	frame.PaintMessage(c, p, m.cfg.Message)
	if m.hasPercent {
		m.drawBar(c, frame)
	}
	return c.String()
}

// ReadPercent reads one percentage value from reader. Blank lines are skipped
// and io.EOF is returned when the input stream is exhausted.
func ReadPercent(reader *bufio.Reader) (int, error) {
	for {
		var b strings.Builder
		for {
			r, _, err := reader.ReadRune()
			if err != nil {
				if err == io.EOF {
					if b.Len() == 0 {
						return 0, io.EOF
					}
					break
				}
				return 0, err
			}
			if r == '\n' {
				break
			}
			if r == '\r' {
				continue
			}
			b.WriteRune(r)
		}
		text := strings.TrimSpace(b.String())
		if text == "" {
			continue
		}
		per, err := strconv.Atoi(text)
		if err != nil {
			return 0, err
		}
		return per, nil
	}
}

type streamReader struct {
	cr          cancelreader.CancelReader
	br          *bufio.Reader
	cancellable bool

	cancelOnce sync.Once
	closeOnce  sync.Once
	closeErr   error

	mu     sync.Mutex
	cond   *sync.Cond
	reads  int
	closed bool
}

func newStreamReader(reader io.Reader) *streamReader {
	s := &streamReader{}
	_, isFile := reader.(cancelreader.File)
	cr, err := cancelreader.NewReader(reader)
	if err != nil {
		cr = &fallbackCancelReader{reader: reader}
		s.cancellable = false
	} else {
		s.cancellable = isFile
	}
	s.cr = cr
	s.br = bufio.NewReader(cr)
	s.cond = sync.NewCond(&s.mu)
	return s
}

func (s *streamReader) cancel() {
	s.cancelOnce.Do(func() {
		s.cr.Cancel()
	})
}

func (s *streamReader) buffered() bool {
	return s.br.Buffered() > 0
}

func (s *streamReader) readPercent() (int, error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return 0, cancelreader.ErrCanceled
	}
	s.reads++
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.reads--
		s.cond.Broadcast()
		s.mu.Unlock()
	}()
	return ReadPercent(s.br)
}

func (s *streamReader) close() error {
	s.cancel()
	s.mu.Lock()
	s.closed = true
	if s.cancellable {
		for s.reads > 0 {
			s.cond.Wait()
		}
	}
	s.mu.Unlock()
	s.closeOnce.Do(func() {
		s.closeErr = s.cr.Close()
	})
	return s.closeErr
}

type fallbackCancelReader struct {
	reader io.Reader
	mu     sync.Mutex
	done   bool
}

func (r *fallbackCancelReader) Read(p []byte) (int, error) {
	r.mu.Lock()
	done := r.done
	r.mu.Unlock()
	if done {
		return 0, cancelreader.ErrCanceled
	}
	n, err := r.reader.Read(p)
	r.mu.Lock()
	done = r.done
	r.mu.Unlock()
	if done {
		return 0, cancelreader.ErrCanceled
	}
	return n, err
}

func (r *fallbackCancelReader) Cancel() bool {
	r.mu.Lock()
	r.done = true
	r.mu.Unlock()
	return false
}

func (r *fallbackCancelReader) Close() error { return nil }

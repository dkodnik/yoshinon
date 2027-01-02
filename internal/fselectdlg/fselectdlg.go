// SPDX-License-Identifier: MIT

// Package fselectdlg implements the pure Bubble Tea model shared by the
// fselect and dselect file selectors.
package fselectdlg

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	"yoshinon/internal/tui"
	"yoshinon/theme"
)

// Config carries the explicit widget configuration. Models never consult
// package-level option globals.
type Config struct {
	Path                string
	Width               int
	Height              int
	Title               string
	Dselect             bool
	Bgcolor             string
	Cursorcolor         string
	Boxcolor            string
	Scrollbarthumbcolor string
	Scrollbartrackcolor string
	Border              string
	OKLabel             string
	CancelLabel         string
	ExtraButton         bool
	ExtraLabel          string
	NoCancel            bool
	DefaultNo           bool
	DefaultButton       string
	Timeout             int
	NoMouse             bool
	Scrollbar           bool
}

// Entry is one deterministic directory entry: name and directory flag.
type Entry struct {
	Name string
	Dir  bool
}

// Model is the pure Bubble Tea model for a file/directory selector.
type Model struct {
	cfg             Config
	palette         tui.Palette
	input           textinput.Model
	listDir         string
	entries         []Entry
	screen          tui.Size
	sizeKnown       bool
	startupTooSmall bool
	focus           int // 0 path, 1 list, 2 OK, 3 Extra, 4 Cancel
	selected        int
	offset          int
	chosen          bool
	extra           bool
	cancel          bool
	cancelCode      int
	timeoutSeq      int
	clicks          tui.ClickTracker
}

// CurrentDirFor resolves the directory whose entries should be listed for an
// editable path value, matching the legacy selector rules.
func CurrentDirFor(path string) string {
	if path == "" {
		return "."
	}
	if strings.HasSuffix(path, string(os.PathSeparator)) || strings.HasSuffix(path, "/") {
		return filepath.Clean(path)
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return filepath.Clean(path)
	}
	dir := filepath.Dir(path)
	if dir == "" {
		return "."
	}
	return dir
}

// ReadEntries reads dir and returns deterministic entries: directories first,
// then files, each group sorted by name. Symlinked directories are followed.
// onlyDirs filters out regular files for dselect. Unreadable directories
// produce a nil slice, preserving the legacy empty-list behavior.
func ReadEntries(dir string, onlyDirs bool) []Entry {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	dirs := make([]Entry, 0)
	files := make([]Entry, 0)
	for _, item := range items {
		isDir := item.IsDir()
		if item.Type()&os.ModeSymlink != 0 {
			if info, err := os.Stat(filepath.Join(dir, item.Name())); err == nil {
				isDir = info.IsDir()
			}
		}
		if isDir {
			dirs = append(dirs, Entry{Name: item.Name(), Dir: true})
		} else if !onlyDirs {
			files = append(files, Entry{Name: item.Name(), Dir: false})
		}
	}
	sort.SliceStable(dirs, func(i, j int) bool { return dirs[i].Name < dirs[j].Name })
	sort.SliceStable(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	return append(dirs, files...)
}

// NewModel builds a selector model from explicit configuration.
func NewModel(cfg Config) Model {
	copied := cfg
	palette := tui.DefaultPalette().WithOverrides(theme.Theme{
		Bgcolor:             cfg.Bgcolor,
		Boxcolor:            cfg.Boxcolor,
		Cursorcolor:         cfg.Cursorcolor,
		Scrollbarthumbcolor: cfg.Scrollbarthumbcolor,
		Scrollbartrackcolor: cfg.Scrollbartrackcolor,
		Border:              cfg.Border,
	})
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = ""
	ti.SetVirtualCursor(false)
	ti.SetValue(cfg.Path)
	ti.CharLimit = 0
	ti.SetWidth(max(cfg.Width-4, 8))
	dir := CurrentDirFor(cfg.Path)
	m := Model{
		cfg:     copied,
		palette: palette,
		input:   ti,
		listDir: dir,
		entries: ReadEntries(dir, cfg.Dselect),
		focus:   0,
	}
	if cfg.DefaultButton != "" {
		m.focus = m.defaultFocusState()
	} else if cfg.DefaultNo && !cfg.NoCancel {
		m.focus = m.cancelFocusState()
	}
	m.syncInputFocus()
	return m
}

func (m Model) fittedSize() (int, int) {
	if m.sizeKnown {
		if height, width, ok := tui.FitSize(m.screen.Height, m.screen.Width, m.cfg.Height, m.cfg.Width); ok {
			return height, width
		}
	}
	height, width := m.cfg.Height, m.cfg.Width
	if height < 1 {
		height = 1
	}
	if width < 1 {
		width = 1
	}
	return height, width
}

// listRows is the legacy navigation/clamping row count (height-5).
func (m Model) listRows() int {
	height, _ := m.fittedSize()
	rows := height - 5
	if rows < 1 {
		rows = 1
	}
	return rows
}

// visibleRows is the number of list rows actually rendered (height-6,
// clamped to at least one), matching the legacy frame geometry.
func (m Model) visibleRows() int {
	height, _ := m.fittedSize()
	rows := height - 6
	if rows < 1 {
		rows = 1
	}
	return rows
}

func (m Model) buttonLabels() []string {
	labels := []string{i18n.Label(m.cfg.OKLabel, i18n.MsgOK)}
	if m.cfg.ExtraButton {
		labels = append(labels, i18n.Label(m.cfg.ExtraLabel, i18n.MsgExtra))
	}
	if !m.cfg.NoCancel {
		labels = append(labels, i18n.Label(m.cfg.CancelLabel, i18n.MsgCancel))
	}
	return labels
}

func (m Model) cancelFocusState() int {
	if m.cfg.ExtraButton {
		return 4
	}
	return 3
}

func (m Model) focusCount() int {
	if m.cfg.NoCancel {
		if m.cfg.ExtraButton {
			return 4
		}
		return 3
	}
	if m.cfg.ExtraButton {
		return 5
	}
	return 4
}

func (m Model) isExtraFocus() bool {
	return m.cfg.ExtraButton && m.focus == 3
}

func (m Model) isCancelFocus() bool {
	return !m.cfg.NoCancel && m.focus == m.cancelFocusState()
}

func (m Model) defaultFocusState() int {
	buttons := []buttoncode.Button{{Code: buttoncode.OK, Index: 2}}
	if m.cfg.ExtraButton {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Extra, Index: 3})
	}
	if !m.cfg.NoCancel {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: m.cancelFocusState()})
	}
	return buttoncode.Resolve(m.cfg.DefaultButton, buttons, 2)
}

func (m *Model) syncInputFocus() {
	if m.focus == 0 {
		m.input.Focus()
	} else {
		m.input.Blur()
	}
}

func (m *Model) setFocus(f int) {
	if f >= m.focusCount() {
		f = 0
	}
	if f < 0 {
		f = m.focusCount() - 1
	}
	m.focus = f
	m.syncInputFocus()
}

func (m *Model) clampOffset() {
	rows := m.listRows()
	if m.selected < m.offset {
		m.offset = m.selected
	}
	if m.selected >= m.offset+rows {
		m.offset = m.selected - rows + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m *Model) refreshForPath() {
	dir := CurrentDirFor(m.input.Value())
	m.listDir = dir
	m.entries = ReadEntries(dir, m.cfg.Dselect)
	if m.selected >= len(m.entries) {
		m.selected = len(m.entries) - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
	m.clampOffset()
}

func (m *Model) acceptSelection() {
	if m.selected < 0 || m.selected >= len(m.entries) {
		return
	}
	e := m.entries[m.selected]
	joined := filepath.Join(m.listDir, e.Name)
	if e.Dir {
		joined += "/"
	}
	m.input.SetValue(joined)
	m.input.SetCursor(len([]rune(joined)))
	m.refreshForPath()
}

func (m Model) activate() (tea.Model, tea.Cmd) {
	if m.focus == 1 {
		m.acceptSelection()
	}
	if m.isCancelFocus() {
		m.cancel = true
		m.cancelCode = 1
	} else if m.isExtraFocus() {
		m.chosen = true
		m.extra = true
	} else {
		m.chosen = true
	}
	return m, tea.Quit
}

// Init starts the inactivity timer.
func (m Model) Init() tea.Cmd {
	return tui.TimeoutCmd(m.cfg.Timeout, 0)
}

// StartupTooSmall reports that the initial terminal was below the minimum.
func (m Model) StartupTooSmall() bool { return m.startupTooSmall }

// Cancelled reports whether Esc, Ctrl+C or the timeout closed the dialog.
func (m Model) Cancelled() bool { return m.cancel }

// ExitCode returns 0 for OK, 3 for Extra, 1 for Cancel and 255 for
// Esc/Ctrl+C/timeout or an unconfirmed exit.
func (m Model) ExitCode() int {
	if m.cancel || !m.chosen {
		if m.cancelCode == 0 {
			return 255
		}
		return m.cancelCode
	}
	if m.extra {
		return 3
	}
	return 0
}

// Value returns the chosen path for OK/Extra exits and an empty string for
// cancelled or unconfirmed exits.
func (m Model) Value() string {
	if m.cancel || !m.chosen {
		return ""
	}
	return m.input.Value()
}

// Update handles keyboard, paste, mouse, timer and resize messages. Release
// events are deliberately ignored; repeated key presses are normal presses.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		first := !m.sizeKnown
		m.screen = tui.Size{Width: msg.Width, Height: msg.Height}
		m.sizeKnown = true
		if first && m.screen.ScreenTooSmall() {
			m.startupTooSmall = true
			return m, tea.Quit
		}
		if _, width, ok := tui.FitSize(msg.Height, msg.Width, m.cfg.Height, m.cfg.Width); ok {
			m.input.SetWidth(max(width-4, 8))
			m.clampOffset()
		}
		return m, nil
	case tui.TimeoutMsg:
		if msg.Seq == m.timeoutSeq {
			m.cancel = true
			m.cancelCode = 255
			return m, tea.Quit
		}
		return m, nil
	case tea.KeyPressMsg:
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		key := msg.String()
		switch key {
		case "esc", "ctrl+c":
			m.cancel = true
			m.cancelCode = 255
			return m, tea.Quit
		case "enter":
			return m.activate()
		case "tab":
			m.setFocus(m.focus + 1)
			return m, timer
		case "shift+tab":
			m.setFocus(m.focus - 1)
			return m, timer
		case "left", "right":
			if m.cfg.ExtraButton && m.focus >= 2 {
				if key == "left" {
					m.setFocus(m.focus - 1)
				} else {
					m.setFocus(m.focus + 1)
				}
				return m, timer
			}
		case "up":
			if m.focus == 1 && len(m.entries) > 0 {
				if m.selected > 0 {
					m.selected--
				}
				m.clampOffset()
			} else if m.focus >= 2 {
				m.setFocus(m.focus - 1)
			}
			return m, timer
		case "k":
			if m.focus == 1 && len(m.entries) > 0 {
				if m.selected > 0 {
					m.selected--
				}
				m.clampOffset()
				return m, timer
			}
			if m.focus >= 2 {
				m.setFocus(m.focus - 1)
				return m, timer
			}
		case "down":
			if m.focus == 1 && len(m.entries) > 0 {
				if m.selected < len(m.entries)-1 {
					m.selected++
				}
				m.clampOffset()
			} else if m.focus == 0 {
				m.setFocus(1)
			} else if m.focus >= 2 && m.focus+1 < m.focusCount() {
				m.setFocus(m.focus + 1)
			}
			return m, timer
		case "j":
			if m.focus == 1 && len(m.entries) > 0 {
				if m.selected < len(m.entries)-1 {
					m.selected++
				}
				m.clampOffset()
				return m, timer
			}
			if m.focus >= 2 && m.focus+1 < m.focusCount() {
				m.setFocus(m.focus + 1)
				return m, timer
			}
		case "space", " ":
			if m.focus == 1 {
				m.acceptSelection()
				return m, timer
			}
		case "pgup":
			if m.focus == 1 && len(m.entries) > 0 {
				m.selected -= m.listRows()
				if m.selected < 0 {
					m.selected = 0
				}
				m.clampOffset()
				return m, timer
			}
		case "pgdown":
			if m.focus == 1 && len(m.entries) > 0 {
				m.selected += m.listRows()
				if m.selected >= len(m.entries) {
					m.selected = len(m.entries) - 1
				}
				m.clampOffset()
				return m, timer
			}
		}
		// Printable typing in the list switches focus to the path entry.
		if m.focus == 1 && msg.Text != "" && msg.Text != " " {
			m.setFocus(0)
		}
		if m.focus == 0 {
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			m.refreshForPath()
			return m, tea.Batch(cmd, timer)
		}
		return m, timer
	case tea.PasteMsg:
		if m.focus != 0 {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		m.refreshForPath()
		return m, tea.Batch(cmd, timer)
	case tea.MouseClickMsg:
		if m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() || !tui.IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		double := m.clicks.Click(msg)
		if idx := m.hitButton(msg.X, msg.Y); idx >= 0 {
			m.setFocus(idx + 2)
			if double {
				return m.activate()
			}
			return m, timer
		}
		if rect, ok := m.pathRect(); ok && rect.Contains(msg.X, msg.Y) {
			m.setFocus(0)
			return m, timer
		}
		if rect, ok := m.listRect(); ok {
			if idx := tui.HitListRow(rect, m.offset, len(m.entries), msg.X, msg.Y); idx >= 0 {
				m.setFocus(1)
				m.selected = idx
				m.clampOffset()
			}
		}
		return m, timer
	case tea.MouseWheelMsg:
		if m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		_, dy := tui.WheelDirection(msg)
		if dy != 0 && len(m.entries) > 0 {
			m.selected += dy
			if m.selected < 0 {
				m.selected = 0
			}
			if m.selected >= len(m.entries) {
				m.selected = len(m.entries) - 1
			}
			m.clampOffset()
		}
		return m, timer
	}
	return m, nil
}

func (m Model) frame() (tui.Frame, bool) {
	return tui.NewFrame(m.screen, m.cfg.Height, m.cfg.Width, m.palette.Border)
}

func (m Model) pathRect() (tui.Rect, bool) {
	frame, ok := m.frame()
	if !ok {
		return tui.Rect{}, false
	}
	return tui.Rect{
		X:      frame.Layout.Inner.X,
		Y:      frame.Layout.MessageY,
		Width:  max(1, frame.Layout.Inner.Width-2),
		Height: 1,
	}, true
}

func (m Model) listRect() (tui.Rect, bool) {
	frame, ok := m.frame()
	if !ok {
		return tui.Rect{}, false
	}
	return tui.Rect{
		X:      frame.Layout.Inner.X,
		Y:      frame.Layout.MessageY + 2,
		Width:  max(1, frame.Layout.Inner.Width-2),
		Height: m.visibleRows(),
	}, true
}

func (m Model) hitButton(x, y int) int {
	frame, ok := m.frame()
	if !ok {
		return -1
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.buttonLabels())
	return row.Hit(x, y)
}

// View renders the complete selector and Bubble Tea view metadata.
func (m Model) View() tea.View {
	v := tea.NewView(m.content())
	v.AltScreen = true
	if m.cfg.NoMouse {
		v.MouseMode = tea.MouseModeNone
	} else {
		v.MouseMode = tea.MouseModeCellMotion
	}
	v.KeyboardEnhancements.ReportEventTypes = true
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
	m.drawPath(c, frame)
	m.drawList(c, frame)
	m.drawScrollbar(c, frame)
	m.drawButtons(c, frame)
	return c.String()
}

func (m Model) drawPath(c *tui.Canvas, frame tui.Frame) {
	rect, ok := m.pathRect()
	if !ok || rect.Width <= 0 {
		return
	}
	style := m.palette.Background
	if m.focus == 0 {
		style = m.palette.Cursor
	}
	c.FillRect(rect, style)
	value := tui.Clip(m.input.Value(), max(rect.Width-2, 1))
	c.Write(rect.X, rect.Y, " "+value, style)
}

func (m Model) drawList(c *tui.Canvas, frame tui.Frame) {
	rect, ok := m.listRect()
	if !ok || rect.Width <= 0 || rect.Height <= 0 {
		return
	}
	for i := 0; i < rect.Height; i++ {
		row := rect.Y + i
		rowRect := tui.Rect{X: rect.X, Y: row, Width: rect.Width, Height: 1}
		text := ""
		style := m.palette.Background
		idx := m.offset + i
		if idx >= 0 && idx < len(m.entries) {
			e := m.entries[idx]
			text = e.Name
			if e.Dir {
				text += "/"
			}
			text = tui.Clip(text, rect.Width)
			if m.focus == 1 && idx == m.selected {
				style = m.palette.Cursor
			}
		}
		c.FillRect(rowRect, style)
		if text != "" {
			c.Write(rect.X, row, text, style)
		}
	}
}

func (m Model) drawScrollbar(c *tui.Canvas, frame tui.Frame) {
	if !m.cfg.Scrollbar {
		return
	}
	rect, ok := m.listRect()
	if !ok || rect.Height <= 0 {
		return
	}
	track := tui.Rect{
		X:      frame.Layout.Box.X + frame.Layout.Inner.Width,
		Y:      rect.Y,
		Width:  1,
		Height: rect.Height,
	}
	bar := tui.LayoutScrollbar(track, len(m.entries), rect.Height, m.offset)
	bar.Draw(c, m.palette.ScrollThumb, m.palette.ScrollTrack)
}

func (m Model) drawButtons(c *tui.Canvas, frame tui.Frame) {
	labels := m.buttonLabels()
	active := -1
	if m.focus >= 2 && m.focus < m.focusCount() {
		active = m.focus - 2
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, labels)
	row.DrawActive(c, m.palette, active)
}

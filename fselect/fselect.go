// SPDX-License-Identifier: MIT

// Package fselect implements the dialog --fselect and --dselect selectors.
package fselect

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"golang.org/x/sys/unix"
	. "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	. "yoshinon/ui"
)

type Fselect_config struct {
	Path          string
	Height        int
	Width         int
	Title         string
	Dselect       bool
	Bgcolor       string
	Cursorcolor   string
	Boxcolor      string
	Border        string
	OKLabel       string
	CancelLabel   string
	ExtraButton   bool
	ExtraLabel    string
	NoCancel      bool
	DefaultNo     bool
	DefaultButton string
	Timeout       int
	Input         *os.File
	NoMouse       bool
}

type entry struct {
	name string
	dir  bool
}

var (
	width          int
	height         int
	title          string
	border         string
	ok_label       string
	cancel_label   string
	extra_label    string
	no_cancel      bool
	extra_button   bool
	default_no     bool
	default_button string
	timeout_secs   int
	no_mouse       bool
	dselect_mode   bool
	bgcolor        = "\033[1;48;2;100;149;237m"
	cursorcolor    = "\033[1;48;2;152;245;225m"
	boxcolor       = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
)

type model struct {
	input      textinput.Model
	listDir    string
	entries    []entry
	focus      int // 0 text, 1 list, 2 OK, 3 Extra, 4 Cancel
	selected   int
	offset     int
	chosen     bool
	extra      bool
	cancel     bool
	cancelCode int
	timeoutSeq int
	clicks     ClickTracker
}

func currentDirFor(path string) string {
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

func readEntries(dir string, onlyDirs bool) []entry {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	dirs := make([]entry, 0)
	files := make([]entry, 0)
	for _, item := range items {
		isDir := item.IsDir()
		if item.Type()&os.ModeSymlink != 0 {
			if info, err := os.Stat(filepath.Join(dir, item.Name())); err == nil {
				isDir = info.IsDir()
			}
		}
		if isDir {
			dirs = append(dirs, entry{name: item.Name(), dir: true})
		} else if !onlyDirs {
			files = append(files, entry{name: item.Name(), dir: false})
		}
	}
	sort.SliceStable(dirs, func(i, j int) bool { return dirs[i].name < dirs[j].name })
	sort.SliceStable(files, func(i, j int) bool { return files[i].name < files[j].name })
	return append(dirs, files...)
}

func listRows() int {
	rows := height - 5
	if rows < 1 {
		rows = 1
	}
	return rows
}

func defaultFocusState() int {
	buttons := []buttoncode.Button{{Code: buttoncode.OK, Index: 2}}
	if extra_button {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Extra, Index: 3})
	}
	if !no_cancel {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: cancelFocusState()})
	}
	return buttoncode.Resolve(default_button, buttons, 2)
}

func initialModel(path string) model {
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = ""
	ti.SetValue(path)
	ti.CharLimit = 0
	ti.SetWidth(max(width-4, 8))
	ti.Focus()
	dir := currentDirFor(path)
	entries := readEntries(dir, dselect_mode)
	focus := 0
	if default_button != "" {
		focus = defaultFocusState()
		ti.Blur()
	} else if default_no && !no_cancel {
		focus = cancelFocusState()
		ti.Blur()
	}
	return model{
		input:   ti,
		listDir: dir,
		entries: entries,
		focus:   focus,
	}
}

func (m model) Init() tea.Cmd {
	Draw_borders(bgcolor, boxcolor, border, height, width)
	EnableMouse(no_mouse)
	return tea.Batch(textinput.Blink, TimeoutCmd(timeout_secs, 0))
}

func cancelFocusState() int {
	if extra_button {
		return 4
	}
	return 3
}

func (m model) focusCount() int {
	if no_cancel {
		if extra_button {
			return 4
		}
		return 3
	}
	if extra_button {
		return 5
	}
	return 4
}

func (m model) isExtraFocus() bool {
	return extra_button && m.focus == 3
}

func (m model) isCancelFocus() bool {
	return !no_cancel && m.focus == cancelFocusState()
}

func (m *model) setFocus(f int) {
	if f >= m.focusCount() {
		f = 0
	}
	if f < 0 {
		f = m.focusCount() - 1
	}
	if m.focus == 0 {
		m.input.Blur()
	}
	m.focus = f
	if f == 0 {
		m.input.Focus()
	}
}

func (m *model) refreshForPath() {
	dir := currentDirFor(m.input.Value())
	m.listDir = dir
	m.entries = readEntries(dir, dselect_mode)
	if m.selected >= len(m.entries) {
		m.selected = len(m.entries) - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
	m.clampOffset()
}

func (m *model) clampOffset() {
	rows := listRows()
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

func (m *model) acceptSelection() {
	if m.selected < 0 || m.selected >= len(m.entries) {
		return
	}
	e := m.entries[m.selected]
	joined := filepath.Join(m.listDir, e.name)
	if e.dir {
		joined += "/"
	}
	m.input.SetValue(joined)
	m.input.SetCursor(len([]rune(joined)))
	m.refreshForPath()
}

func (m model) activate() (tea.Model, tea.Cmd) {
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

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case TimeoutMsg:
		if msg.Seq == m.timeoutSeq {
			m.cancel = true
			m.cancelCode = 255
			return m, tea.Quit
		}
		return m, nil
	case tea.KeyMsg:
		m.timeoutSeq++
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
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
			if extra_button && m.focus >= 2 {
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
			// In the path entry, "k" is ordinary typed text.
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
			// In the path entry, "j" is ordinary typed text.
		case "space":
			if m.focus == 1 {
				m.acceptSelection()
				return m, timer
			}
		case "pgup":
			if m.focus == 1 && len(m.entries) > 0 {
				m.selected -= listRows()
				if m.selected < 0 {
					m.selected = 0
				}
				m.clampOffset()
				return m, timer
			}
		case "pgdown":
			if m.focus == 1 && len(m.entries) > 0 {
				m.selected += listRows()
				if m.selected >= len(m.entries) {
					m.selected = len(m.entries) - 1
				}
				m.clampOffset()
				return m, timer
			}
		}
		// Printable typing in the list switches focus to the path entry.
		if kp, ok := msg.(tea.KeyPressMsg); ok && m.focus == 1 && kp.Text != "" && kp.Text != " " {
			m.setFocus(0)
		}
		if m.focus == 0 {
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			m.refreshForPath()
			return m, tea.Batch(cmd, timer)
		}
		return m, timer
	case tea.MouseClickMsg:
		if no_mouse || !IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		double := m.clicks.Click(msg)
		wsrow, wscol := TermSize()
		buttonRow := (wsrow-height)/2 + height
		buttonCol := (wscol-width)/2 + 3
		labels := []string{i18n.Label(ok_label, i18n.MsgOK)}
		if extra_button {
			labels = append(labels, i18n.Label(extra_label, i18n.MsgExtra))
		}
		if !no_cancel {
			labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
		}
		if idx := HitButton(width, labels, buttonRow, buttonCol, msg.X, msg.Y); idx >= 0 {
			m.setFocus(idx + 2)
			if double {
				return m.activate()
			}
			return m, timer
		}
		topRow := max((wsrow-height)/2+1, 1)
		innerCol := (wscol-width)/2 + 2
		if innerCol < 1 {
			innerCol = 1
		}
		innerWidth := width - 2
		if innerWidth < 1 {
			innerWidth = 1
		}
		pathRow := topRow + 2
		if HitRect(pathRow, innerCol, 1, innerWidth, msg.X, msg.Y) {
			m.setFocus(0)
			return m, timer
		}
		listStart := topRow + 4
		rows := listRows()
		maxRows := (wsrow-height)/2 + height - 1 - listStart
		if rows > maxRows {
			rows = maxRows
		}
		if rows < 1 {
			rows = 1
		}
		if idx := HitListRow(listStart, innerCol, rows, innerWidth, m.offset, len(m.entries), msg.X, msg.Y); idx >= 0 {
			m.setFocus(1)
			m.selected = idx
			m.clampOffset()
			return m, timer
		}
		return m, timer
	case tea.MouseWheelMsg:
		if no_mouse {
			return m, nil
		}
		m.timeoutSeq++
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		_, dy := WheelDirection(msg)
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

func (m model) View() tea.View {
	fmt.Fprint(os.Stderr, "\033[1H"+bgcolor)
	ws, err := unix.IoctlGetWinsize(syscall.Stderr, unix.TIOCGWINSZ)
	if err != nil {
		panic(err)
	}
	wsrow := int(ws.Row)
	wscol := int(ws.Col)
	Show_message("", title, boxcolor, width, height)
	topRow := max((wsrow-height)/2+1, 1)
	innerCol := (wscol-width)/2 + 2
	if innerCol < 1 {
		innerCol = 1
	}
	innerWidth := width - 2
	if innerWidth < 1 {
		innerWidth = 1
	}
	// Path entry.
	pathRow := topRow + 2
	value := Clip(m.input.Value(), max(innerWidth-2, 1))
	padding := innerWidth - 1 - Width(value)
	if padding < 0 {
		padding = 0
	}
	pathColor := bgcolor
	if m.focus == 0 {
		pathColor = cursorcolor
	}
	fmt.Fprintf(os.Stderr, "\033[%d;%dH%s %s%s\033[0m%s", pathRow, innerCol, pathColor, value, strings.Repeat(" ", padding), boxcolor)
	// Entries list.
	listStart := topRow + 4
	rows := listRows()
	maxRows := (wsrow-height)/2 + height - 1 - listStart
	if rows > maxRows {
		rows = maxRows
	}
	if rows < 1 {
		rows = 1
	}
	for i := 0; i < rows; i++ {
		row := listStart + i
		text := ""
		idx := m.offset + i
		if idx < len(m.entries) {
			e := m.entries[idx]
			text = e.name
			if e.dir {
				text += "/"
			}
			text = Clip(text, innerWidth)
		}
		pad := innerWidth - Width(text)
		if pad < 0 {
			pad = 0
		}
		color := bgcolor
		if m.focus == 1 && idx == m.selected {
			color = cursorcolor
		}
		fmt.Fprintf(os.Stderr, "\033[%d;%dH%s%s%s\033[0m%s", row, innerCol, color, text, strings.Repeat(" ", pad), boxcolor)
	}
	buttonRow := (wsrow-height)/2 + height
	col := (wscol-width)/2 + 3
	labels := []string{i18n.Label(ok_label, i18n.MsgOK)}
	if extra_button {
		labels = append(labels, i18n.Label(extra_label, i18n.MsgExtra))
	}
	if !no_cancel {
		labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
	}
	active := -1
	if m.focus >= 2 && m.focus < m.focusCount() {
		active = m.focus - 2
	}
	fmt.Fprint(os.Stderr, fmt.Sprintf("\033[%d;%dH", rowButton(wsrow, height), col)+RenderButtons(width, labels, active, boxcolor, cursorcolor))
	_ = buttonRow
	return tea.NewView(boxcolor)
}

func rowButton(wsrow, height int) int {
	return (wsrow-height)/2 + height
}

// RunFselect shows the file/directory selector and returns the chosen path with
// the dialog exit status (0 OK, 3 Extra, 1 Cancel, 255 Esc/timeout).
func RunFselect(m Fselect_config) (string, int) {
	height = m.Height
	width = m.Width
	title = m.Title
	dselect_mode = m.Dselect
	if m.Bgcolor != "" {
		bgcolor = m.Bgcolor
	}
	if m.Boxcolor != "" {
		boxcolor = m.Boxcolor
	}
	if m.Cursorcolor != "" {
		cursorcolor = m.Cursorcolor
	}
	if m.Border == "" {
		m.Border = "rounded"
	}
	border = m.Border
	ok_label = m.OKLabel
	cancel_label = m.CancelLabel
	extra_button = m.ExtraButton
	extra_label = m.ExtraLabel
	no_cancel = m.NoCancel
	default_no = m.DefaultNo
	default_button = m.DefaultButton
	timeout_secs = m.Timeout
	no_mouse = m.NoMouse
	ws, err := unix.IoctlGetWinsize(syscall.Stderr, unix.TIOCGWINSZ)
	if err != nil {
		panic(err)
	}
	wsrow := int(ws.Row)
	wscol := int(ws.Col)
	var ok bool
	height, width, ok = FitSize(wsrow, wscol, height, width)
	if !ok {
		Error(i18n.T(i18n.MsgWindowSmall))
		os.Exit(1)
	}
	p := NewProgram(initialModel(m.Path), m.Input)
	r, _ := p.Run()
	DisableMouse(no_mouse)
	fmt.Fprint(os.Stderr, "\033[?25h\033c")
	res := r.(model)
	if res.cancel || !res.chosen {
		if res.cancelCode == 0 {
			res.cancelCode = 255
		}
		return "", res.cancelCode
	}
	code := 0
	if res.extra {
		code = 3
	}
	return res.input.Value(), code
}

func Fselect(m Fselect_config) string {
	value, code := RunFselect(m)
	if code != 0 {
		os.Exit(code)
	}
	return value
}

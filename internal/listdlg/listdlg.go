// SPDX-License-Identifier: MIT

// Package listdlg implements the pure Bubble Tea model shared by the menu,
// checklist and radiolist widgets.
package listdlg

import (
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	"yoshinon/internal/columns"
	"yoshinon/internal/tui"
	"yoshinon/theme"
	"yoshinon/ui"
)

// Kind selects menu, checklist or radiolist behaviour.
type Kind int

const (
	// Menu returns the focused row's tag.
	Menu Kind = iota
	// Checklist allows any combination of rows to be selected.
	Checklist
	// Radiolist allows exactly one row to be selected.
	Radiolist
)

// Config carries the explicit widget configuration. Models never consult
// package-level option globals.
type Config struct {
	Kind                Kind
	Tags                []string
	Items               []string
	Status              []int
	Width               int
	Height              int
	Listheight          int
	Message             string
	Title               string
	Bgcolor             string
	Cursorcolor         string
	Boxcolor            string
	Helpbgcolor         string
	Helpcolor           string
	Scrollbarthumbcolor string
	Scrollbartrackcolor string
	Border              string
	OKLabel             string
	CancelLabel         string
	ExtraLabel          string
	HelpLabel           string
	ExtraButton         bool
	HelpButton          bool
	NoCancel            bool
	NoOK                bool
	DefaultNo           bool
	DefaultButton       string
	DefaultItem         string
	VisitItems          bool
	ColumnSeparator     string
	ItemHelp            bool
	HelpTags            bool
	HelpTexts           []string
	NoItems             bool
	NoTags              bool
	Timeout             int
	NoMouse             bool
	Scrollbar           bool
}

// Model is the pure Bubble Tea model for a list dialog.
type Model struct {
	cfg             Config
	palette         tui.Palette
	status          []int
	screen          tui.Size
	sizeKnown       bool
	startupTooSmall bool
	viewport        viewport.Model
	listWidth       int
	listHeight      int
	cursor          int
	position        int
	focus           int // 1 = list, 2.. = first visible button in draw order
	chosen          string
	cancelled       bool
	timeoutSeq      int
	clicks          tui.ClickTracker
}

// NewModel builds a list dialog model with explicit config, palette and
// initial focus. Slices are copied so later caller mutations do not leak into
// the model.
func NewModel(cfg Config) Model {
	copied := cfg
	copied.Tags = append([]string(nil), cfg.Tags...)
	copied.Items = append([]string(nil), cfg.Items...)
	copied.Items = columns.Align(copied.Items, cfg.ColumnSeparator)
	copied.HelpTexts = append([]string(nil), cfg.HelpTexts...)
	status := make([]int, len(copied.Items))
	for i := range status {
		if i < len(cfg.Status) {
			status[i] = cfg.Status[i]
		}
	}
	copied.Status = status

	palette := tui.DefaultPalette().WithOverrides(theme.Theme{
		Bgcolor:             cfg.Bgcolor,
		Boxcolor:            cfg.Boxcolor,
		Cursorcolor:         cfg.Cursorcolor,
		Helpbgcolor:         cfg.Helpbgcolor,
		Helpcolor:           cfg.Helpcolor,
		Scrollbarthumbcolor: cfg.Scrollbarthumbcolor,
		Scrollbartrackcolor: cfg.Scrollbartrackcolor,
		Border:              cfg.Border,
	})

	m := Model{cfg: copied, palette: palette, status: status, focus: 1}
	vp := viewport.New()
	vp.SoftWrap = false
	vp.MouseWheelEnabled = false
	m.viewport = vp

	if cfg.DefaultItem != "" {
		for i, tag := range copied.Tags {
			if tag == cfg.DefaultItem {
				m.cursor = i
				break
			}
		}
	}
	m.refitDimensions(cfg.Height, cfg.Width)
	// --visit-items starts on the item list, overriding --defaultno and
	// --default-button initial focus as in dialog.
	if cfg.DefaultButton != "" && !cfg.VisitItems {
		m.focus = m.defaultFocusState()
	}
	return m
}

func (m Model) okShown() bool {
	return !(m.cfg.NoOK && (m.cfg.ExtraButton || !m.cfg.NoCancel || m.cfg.HelpButton))
}

// buttonLabels returns the visible button labels in focus-state order.
func (m Model) buttonLabels() []string {
	labels := []string{}
	if m.okShown() {
		labels = append(labels, i18n.Label(m.cfg.OKLabel, i18n.MsgOK))
	}
	if m.cfg.ExtraButton {
		labels = append(labels, i18n.Label(m.cfg.ExtraLabel, i18n.MsgExtra))
	}
	if !m.cfg.NoCancel {
		labels = append(labels, i18n.Label(m.cfg.CancelLabel, i18n.MsgCancel))
	}
	if m.cfg.HelpButton {
		labels = append(labels, i18n.Label(m.cfg.HelpLabel, i18n.MsgHelp))
	}
	return labels
}

func (m Model) lastFocusState() int {
	// State 1 is the content area and state 2 is the first visible button.
	// OK, Extra, Cancel and Help follow in the same order as they are drawn.
	last := 1
	if m.okShown() {
		last++
	}
	if m.cfg.ExtraButton {
		last++
	}
	if !m.cfg.NoCancel {
		last++
	}
	if m.cfg.HelpButton {
		last++
	}
	return last
}

func (m Model) extraFocusState() int {
	state := 2
	if m.okShown() {
		state++
	}
	return state
}

func (m Model) cancelFocusState() int {
	state := 2
	if m.okShown() {
		state++
	}
	if m.cfg.ExtraButton {
		state++
	}
	return state
}

func (m Model) helpFocusState() int {
	return m.lastFocusState()
}

func (m Model) cycleFocus(state, delta int) int {
	last := m.lastFocusState()
	if state < 1 || state > last {
		return 1
	}
	state += delta
	if state > last {
		state = 1
	}
	if state < 1 {
		state = last
	}
	return state
}

func (m Model) isExtraFocus(state int) bool {
	return m.cfg.ExtraButton && state == m.extraFocusState()
}

func (m Model) isHelpFocus(state int) bool {
	return m.cfg.HelpButton && state == m.helpFocusState()
}

func (m Model) isCancelFocus(state int) bool {
	return !m.cfg.NoCancel && state == m.cancelFocusState()
}

func (m Model) defaultFocusState() int {
	buttons := make([]buttoncode.Button, 0, 4)
	if m.okShown() {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.OK, Index: 2})
	}
	if m.cfg.ExtraButton {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Extra, Index: m.extraFocusState()})
	}
	if !m.cfg.NoCancel {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: m.cancelFocusState()})
	}
	if m.cfg.HelpButton {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Help, Index: m.helpFocusState()})
	}
	return buttoncode.Resolve(m.cfg.DefaultButton, buttons, 1)
}

// itemHelpText returns the help text displayed for the focused row.
func (m Model) itemHelpText() string {
	if !m.cfg.ItemHelp || m.cursor < 0 || m.cursor >= len(m.cfg.HelpTexts) {
		return ""
	}
	return m.cfg.HelpTexts[m.cursor]
}

// helpResult returns what the Help exit writes: the item-help text when
// --item-help is active, otherwise the focused item's tag. With --help-tags
// the tag is always used, even when --item-help is set.
func (m Model) helpResult() string {
	if m.cfg.ItemHelp && !m.cfg.HelpTags {
		return m.itemHelpText()
	}
	if m.cursor >= 0 && m.cursor < len(m.cfg.Tags) {
		return m.cfg.Tags[m.cursor]
	}
	return ""
}

// listPage is the PageUp/PageDown step for the current list viewport.
func listPage(height int) int {
	if height < 1 {
		return 1
	}
	return height
}

func (m Model) effectiveNoItems() bool {
	return m.cfg.NoItems && !m.cfg.NoTags
}

func (m Model) tagAt(i int) string {
	if i >= 0 && i < len(m.cfg.Tags) {
		return m.cfg.Tags[i]
	}
	return ""
}

func (m Model) itemAt(i int) string {
	if i >= 0 && i < len(m.cfg.Items) {
		return m.cfg.Items[i]
	}
	return ""
}

func (m Model) statusAt(i int) int {
	if i >= 0 && i < len(m.status) {
		return m.status[i]
	}
	return 0
}

// rowBody returns the visible text of list row i. --no-tags hides the tag and
// shows only the description; --no-items shows only the tag. When both flags
// are set --no-items is ignored and the description wins, as in dialog.
func (m Model) rowBody(i int) string {
	if m.cfg.NoTags {
		return m.itemAt(i)
	}
	if m.effectiveNoItems() {
		return m.tagAt(i)
	}
	return m.tagAt(i) + " " + m.itemAt(i)
}

func (m Model) markerWidth() int {
	if m.cfg.Kind == Menu {
		return 0
	}
	return 3
}

func (m Model) rowPrefix(i int) string {
	if m.cfg.Kind == Menu {
		return ""
	}
	if m.cfg.Kind == Radiolist {
		if m.statusAt(i) == 1 {
			return "(*)"
		}
		return "( )"
	}
	if m.statusAt(i) == 1 {
		return "[x]"
	}
	return "[ ]"
}

// refitDimensions recomputes list width, height and viewport state for a
// fitted dialog box size. It does not depend on terminal I/O.
func (m *Model) refitDimensions(height, width int) {
	if height < 1 {
		height = 1
	}
	if width < 1 {
		width = 1
	}
	lh := m.cfg.Listheight
	if lh > len(m.cfg.Items) {
		lh = len(m.cfg.Items)
	}
	lh = tui.FitListHeight(height, lh)
	m.listHeight = lh

	lw := 0
	for i := 0; i < len(m.cfg.Items); i++ {
		w := tui.Width(m.itemAt(i)) + tui.Width(m.tagAt(i)) + 2
		if m.cfg.NoTags {
			w = tui.Width(m.itemAt(i)) + 2
		} else if m.effectiveNoItems() {
			w = tui.Width(m.tagAt(i)) + 2
		}
		if w > lw {
			lw = w
		}
	}
	maxListWidth := width - 2
	if m.cfg.Kind != Menu {
		maxListWidth = width - 5
	}
	if maxListWidth < 1 {
		maxListWidth = 1
	}
	if lw > maxListWidth {
		lw = maxListWidth
	}
	m.listWidth = lw

	if len(m.cfg.Items) > 0 {
		m.cursor, m.position = ui.MoveListCursor(m.cursor, m.position, 0, len(m.cfg.Items), lh)
	} else {
		m.cursor, m.position = 0, 0
	}

	m.viewport.SoftWrap = false
	m.viewport.MouseWheelEnabled = false
	m.viewport.SetHeight(lh)
	fullWidth := lw + m.markerWidth()
	if fullWidth < 1 {
		fullWidth = 1
	}
	m.viewport.SetWidth(fullWidth)
	lines := make([]string, len(m.cfg.Items))
	m.viewport.SetContentLines(lines)
	m.syncViewport()
}

func (m *Model) syncViewport() {
	m.viewport.SetYOffset(ui.ListVisibleStart(m.cursor, m.position))
}

func (m Model) windowStart() int {
	return m.viewport.YOffset()
}

// Init starts the inactivity timer.
func (m Model) Init() tea.Cmd {
	return tui.TimeoutCmd(m.cfg.Timeout, 0)
}

// StartupTooSmall reports that the initial terminal was below the minimum.
func (m Model) StartupTooSmall() bool { return m.startupTooSmall }

// Cancelled reports whether Esc, Ctrl+C or the timeout closed the dialog.
func (m Model) Cancelled() bool { return m.cancelled }

// ExitCode returns 0 for OK, 3 for Extra, 2 for Help, 1 for Cancel and 255 for
// Esc/Ctrl+C/timeout.
func (m Model) ExitCode() int {
	if m.cancelled {
		return 255
	}
	if m.isCancelFocus(m.focus) {
		return 1
	}
	if m.isHelpFocus(m.focus) {
		return 2
	}
	if m.isExtraFocus(m.focus) {
		return 3
	}
	return 0
}

// Value returns the selected menu tag or radiolist tag for OK/Extra exits and
// an empty string for all other exits or for checklist dialogs.
func (m Model) Value() string {
	code := m.ExitCode()
	if code != 0 && code != 3 {
		return ""
	}
	switch m.cfg.Kind {
	case Menu:
		return m.chosen
	case Radiolist:
		for i, tag := range m.cfg.Tags {
			if m.statusAt(i) == 1 {
				return tag
			}
		}
	}
	return ""
}

// Selected returns the tags of all checked checklist/radiolist rows in list
// order. Checklist/radiolist results are always a non-nil slice.
func (m Model) Selected() []string {
	if m.cfg.Kind == Menu {
		return nil
	}
	selected := make([]string, 0, len(m.cfg.Tags))
	for i, tag := range m.cfg.Tags {
		if m.statusAt(i) == 1 {
			selected = append(selected, tag)
		}
	}
	return selected
}

// HelpResult returns the focused tag or item-help text written by a Help
// exit.
func (m Model) HelpResult() string { return m.helpResult() }

func (m Model) activate() (tea.Model, tea.Cmd) {
	if m.cfg.DefaultNo && !m.cfg.VisitItems && !m.cfg.NoCancel && m.focus == 1 {
		m.focus = m.cancelFocusState()
		return m, tea.Quit
	}
	if m.cfg.Kind == Menu && !m.isCancelFocus(m.focus) && len(m.cfg.Tags) > 0 {
		if m.isHelpFocus(m.focus) {
			m.chosen = m.helpResult()
		} else if m.cursor >= 0 && m.cursor < len(m.cfg.Tags) {
			m.chosen = m.cfg.Tags[m.cursor]
		}
	}
	return m, tea.Quit
}

func (m Model) moveCursor(delta int) Model {
	m.cursor, m.position = ui.MoveListCursor(m.cursor, m.position, delta, len(m.cfg.Items), m.listHeight)
	m.syncViewport()
	return m
}

func (m Model) toggleStatus() Model {
	if m.cursor < 0 || m.cursor >= len(m.status) {
		return m
	}
	if m.cfg.Kind == Checklist {
		if m.status[m.cursor] == 1 {
			m.status[m.cursor] = 0
		} else {
			m.status[m.cursor] = 1
		}
	} else if m.cfg.Kind == Radiolist {
		for i := range m.status {
			m.status[i] = 0
		}
		m.status[m.cursor] = 1
	}
	return m
}

// Update handles keyboard, mouse, timer and resize messages. Release events
// are deliberately ignored; repeated key presses are normal presses.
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
		if height, width, ok := tui.FitSize(msg.Height, msg.Width, m.cfg.Height, m.cfg.Width); ok {
			m.refitDimensions(height, width)
		}
		return m, nil
	case tui.TimeoutMsg:
		if msg.Seq == m.timeoutSeq {
			m.cancelled = true
			return m, tea.Quit
		}
		return m, nil
	case tea.KeyPressMsg:
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		switch msg.String() {
		case "enter":
			return m.activate()
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "tab":
			m.focus = m.cycleFocus(m.focus, 1)
		case "shift+tab":
			m.focus = m.cycleFocus(m.focus, -1)
		case "right":
			if (m.cfg.ExtraButton || m.cfg.HelpButton) && m.focus >= 2 {
				m.focus = m.cycleFocus(m.focus, 1)
			}
		case "left":
			if (m.cfg.ExtraButton || m.cfg.HelpButton) && m.focus >= 2 {
				m.focus = m.cycleFocus(m.focus, -1)
			}
		case "down", "j":
			if m.focus == 1 {
				m = m.moveCursor(1)
			} else {
				m.focus = m.cycleFocus(m.focus, 1)
			}
		case "up", "k":
			if m.focus == 1 {
				m = m.moveCursor(-1)
			} else {
				m.focus = m.cycleFocus(m.focus, -1)
			}
		case "home":
			if m.focus == 1 {
				m = m.moveCursor(-len(m.cfg.Items))
			}
		case "end":
			if m.focus == 1 {
				m = m.moveCursor(len(m.cfg.Items))
			}
		case "pgup":
			if m.focus == 1 {
				m = m.moveCursor(-listPage(m.listHeight))
			}
		case "pgdown":
			if m.focus == 1 {
				m = m.moveCursor(listPage(m.listHeight))
			}
		case " ", "space":
			m = m.toggleStatus()
		default:
			if key, ok := ui.HotkeyRune(msg.String()); ok {
				if m.focus == 1 {
					if idx, found := ui.FindListHotkey(m.cursor, len(m.cfg.Items), key, m.rowBody); found {
						m = m.moveCursor(idx - m.cursor)
					}
				} else if m.focus >= 2 {
					if idx := ui.FindButtonHotkey(key, m.buttonLabels()); idx >= 0 {
						m.focus = idx + 2
						return m.activate()
					}
				}
			}
		}
		return m, timer
	case tea.MouseClickMsg:
		if m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() || !tui.IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		double := m.clicks.Click(msg)
		if idx := m.hitButton(msg.X, msg.Y); idx >= 0 {
			m.focus = idx + 2
			if double {
				return m.activate()
			}
			return m, timer
		}
		if rect, ok := m.listRect(); ok {
			if idx := tui.HitListRow(rect, m.windowStart(), len(m.cfg.Items), msg.X, msg.Y); idx >= 0 {
				m.focus = 1
				m.cursor = idx
				m.position = idx - m.windowStart()
				m.syncViewport()
			}
		}
		return m, timer
	case tea.MouseWheelMsg:
		if m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		if _, dy := tui.WheelDirection(msg); dy != 0 {
			m.cursor, m.position = ui.ScrollList(m.cursor, m.position, dy, len(m.cfg.Items), m.listHeight)
			m.syncViewport()
		}
		return m, timer
	}
	return m, nil
}

func (m Model) frame() (tui.Frame, bool) {
	return tui.NewFrame(m.screen, m.cfg.Height, m.cfg.Width, m.palette.Border)
}

func (m Model) listRect() (tui.Rect, bool) {
	frame, ok := m.frame()
	if !ok {
		return tui.Rect{}, false
	}
	return frame.Layout.ListRect(m.listHeight, m.listWidth+m.markerWidth()), true
}

func (m Model) hitButton(x, y int) int {
	frame, ok := m.frame()
	if !ok {
		return -1
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.buttonLabels())
	return row.Hit(x, y)
}

// View renders the complete dialog and Bubble Tea view metadata.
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
	frame.PaintMessage(c, p, m.cfg.Message)
	m.drawList(c, frame)
	m.drawScrollbar(c, frame)
	m.drawButtons(c, frame)
	if m.cfg.ItemHelp {
		tui.DrawHelp(c, frame.Layout.Help, m.itemHelpText(), p.HelpBackground, p.HelpText)
	}
	return c.String()
}

func (m Model) drawList(c *tui.Canvas, frame tui.Frame) {
	rect := frame.Layout.ListRect(m.listHeight, m.listWidth+m.markerWidth())
	if rect.Height <= 0 || rect.Width <= 0 {
		return
	}
	start := m.windowStart()
	for row := 0; row < rect.Height; row++ {
		idx := start + row
		if idx < 0 || idx >= len(m.cfg.Items) {
			continue
		}
		body := tui.Clip(m.rowBody(idx), m.listWidth-1)
		padding := m.listWidth - tui.Width(body)
		if padding < 0 {
			padding = 0
		}
		line := m.rowPrefix(idx) + body + strings.Repeat(" ", padding)
		style := m.palette.Box
		if m.cfg.Kind == Menu {
			style = m.palette.Background
		}
		if idx == m.cursor && m.focus == 1 {
			style = m.palette.Cursor
		}
		c.Write(rect.X, rect.Y+row, line, style)
	}
}

func (m Model) drawScrollbar(c *tui.Canvas, frame tui.Frame) {
	if !m.cfg.Scrollbar || m.listHeight <= 0 {
		return
	}
	rect := frame.Layout.ListRect(m.listHeight, m.listWidth+m.markerWidth())
	track := tui.Rect{
		X:      frame.Layout.Box.X + frame.Layout.Inner.Width,
		Y:      rect.Y,
		Width:  1,
		Height: m.listHeight,
	}
	bar := tui.LayoutScrollbar(track, len(m.cfg.Items), m.listHeight, m.windowStart())
	bar.Draw(c, m.palette.ScrollThumb, m.palette.ScrollTrack)
}

func (m Model) drawButtons(c *tui.Canvas, frame tui.Frame) {
	labels := m.buttonLabels()
	active := -1
	if m.focus >= 2 && m.focus <= m.lastFocusState() {
		active = m.focus - 2
	} else if m.focus == 1 && !m.cfg.NoCancel && m.cfg.DefaultNo && !m.cfg.VisitItems {
		active = m.cancelFocusState() - 2
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, labels)
	row.DrawActive(c, m.palette, active)
}

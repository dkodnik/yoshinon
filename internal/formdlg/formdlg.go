// SPDX-License-Identifier: MIT

// Package formdlg implements the pure Bubble Tea model shared by the form
// dialog widget.
package formdlg

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	"yoshinon/internal/tui"
	"yoshinon/theme"
)

// Item describes one label/field pair of a form. Coordinates are 1-based as in
// dialog; zero or non-positive values are treated as the first row or column
// of the form area. FieldLen <= 0 makes the field read-only.
type Item struct {
	Label    string
	LabelY   int
	LabelX   int
	Value    string
	ItemY    int
	ItemX    int
	FieldLen int
	InputLen int
	Help     string
}

// Config carries the explicit widget configuration. Models never consult
// package-level option globals.
type Config struct {
	Width               int
	Height              int
	FormHeight          int
	Items               []Item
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
	ItemHelp            bool
	HelpTags            bool
	NoCancel            bool
	DefaultNo           bool
	DefaultButton       string
	VisitItems          bool
	Timeout             int
	NoMouse             bool
	Scrollbar           bool
}

// Model is the pure Bubble Tea model for a form dialog.
type Model struct {
	cfg             Config
	items           []Item
	inputs          []textinput.Model
	palette         tui.Palette
	screen          tui.Size
	sizeKnown       bool
	startupTooSmall bool
	focus           int
	choice          int
	chosen          bool
	extra           bool
	help            bool
	cancel          bool
	cancelCode      int
	timeoutSeq      int
	clicks          tui.ClickTracker
}

func ordinate(v int) int {
	if v > 0 {
		return v - 1
	}
	return 0
}

func displayWidth(item Item) int {
	if item.FieldLen > 0 {
		return item.FieldLen
	}
	if item.FieldLen < 0 {
		return -item.FieldLen
	}
	w := tui.Width(item.Value)
	if w < 1 {
		w = 1
	}
	return w
}

func editable(item Item) bool {
	return item.FieldLen > 0
}

// NewModel builds a form dialog model from explicit configuration.
func NewModel(cfg Config) Model {
	copied := cfg
	copied.Items = append([]Item(nil), cfg.Items...)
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
	m := Model{cfg: copied, items: copied.Items, palette: palette}
	m.inputs = make([]textinput.Model, len(m.items))
	for i, item := range m.items {
		ti := textinput.New()
		ti.Prompt = ""
		ti.Placeholder = ""
		ti.SetVirtualCursor(false)
		ti.SetValue(item.Value)
		limit := 0
		if item.InputLen > 0 {
			limit = item.InputLen
		} else if item.FieldLen > 0 {
			limit = item.FieldLen
		}
		ti.CharLimit = limit
		ti.SetWidth(max(1, displayWidth(item)))
		m.inputs[i] = ti
	}
	for m.focus < len(m.items) && !editable(m.items[m.focus]) {
		m.focus++
	}
	if m.focus < len(m.items) {
		m.inputs[m.focus].Focus()
		m.choice = m.focus
	}
	if !cfg.VisitItems {
		if cfg.DefaultButton != "" {
			m.focusField(m.defaultButtonFocus())
		} else if cfg.DefaultNo && !cfg.NoCancel {
			m.focusField(m.cancelIndex())
		}
	}
	return m
}

func (m *Model) focusField(idx int) {
	if idx < 0 || idx >= len(m.items)+m.buttonCount() {
		return
	}
	if m.focus >= 0 && m.focus < len(m.items) {
		m.inputs[m.focus].Blur()
	}
	m.focus = idx
	if idx < len(m.items) {
		m.inputs[idx].Focus()
		m.choice = idx
	}
}

func (m Model) buttonCount() int {
	n := 1
	if m.cfg.ExtraButton {
		n++
	}
	if !m.cfg.NoCancel {
		n++
	}
	if m.cfg.HelpButton {
		n++
	}
	return n
}

func (m Model) extraIndex() int {
	return len(m.items) + 1
}

func (m Model) cancelIndex() int {
	if m.cfg.NoCancel {
		return -1
	}
	idx := len(m.items) + 1
	if m.cfg.ExtraButton {
		idx++
	}
	return idx
}

func (m Model) helpIndex() int {
	if !m.cfg.HelpButton {
		return -1
	}
	idx := len(m.items) + 1
	if m.cfg.ExtraButton {
		idx++
	}
	if !m.cfg.NoCancel {
		idx++
	}
	return idx
}

func (m Model) isExtraFocus() bool {
	return m.cfg.ExtraButton && m.focus == m.extraIndex()
}

func (m Model) isCancelFocus() bool {
	return !m.cfg.NoCancel && m.focus == m.cancelIndex()
}

func (m Model) isHelpFocus() bool {
	return m.cfg.HelpButton && m.focus == m.helpIndex()
}

func (m Model) defaultButtonFocus() int {
	buttons := []buttoncode.Button{{Code: buttoncode.OK, Index: len(m.items)}}
	if m.cfg.ExtraButton {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Extra, Index: m.extraIndex()})
	}
	if !m.cfg.NoCancel {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: m.cancelIndex()})
	}
	if m.cfg.HelpButton {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Help, Index: m.helpIndex()})
	}
	return buttoncode.Resolve(m.cfg.DefaultButton, buttons, len(m.items))
}

// buttonLabels returns the visible button labels in focus and draw order.
func (m Model) buttonLabels() []string {
	labels := []string{i18n.Label(m.cfg.OKLabel, i18n.MsgOK)}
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

// itemHelpText returns the help text displayed for the focused form item.
func (m Model) itemHelpText() string {
	if !m.cfg.ItemHelp || m.choice < 0 || m.choice >= len(m.items) {
		return ""
	}
	return m.items[m.choice].Help
}

// HelpResult returns what the Help exit writes: the item-help text when
// --item-help is active, otherwise the focused item's label. With --help-tags
// the label is always used, even when --item-help is set.
func (m Model) HelpResult() string {
	if m.choice < 0 || m.choice >= len(m.items) {
		return ""
	}
	if m.cfg.ItemHelp && !m.cfg.HelpTags {
		return m.itemHelpText()
	}
	return m.items[m.choice].Label
}

// Init starts the inactivity timer.
func (m Model) Init() tea.Cmd {
	return tui.TimeoutCmd(m.cfg.Timeout, 0)
}

// StartupTooSmall reports that the initial terminal was below the minimum.
func (m Model) StartupTooSmall() bool { return m.startupTooSmall }

// Cancelled reports whether Esc, Ctrl+C, the timeout or Cancel closed the
// dialog.
func (m Model) Cancelled() bool { return m.cancel }

// ExitCode returns 0 for OK, 3 for Extra, 2 for Help, 1 for Cancel and 255
// for Esc/Ctrl+C/timeout or an unconfirmed exit.
func (m Model) ExitCode() int {
	if m.cancel {
		if m.cancelCode == 0 {
			return 255
		}
		return m.cancelCode
	}
	if !m.chosen {
		return 255
	}
	if m.help {
		return 2
	}
	if m.extra {
		return 3
	}
	return 0
}

// EditableValues returns the current values of all editable fields in
// declaration order. The result is always a non-nil slice.
func (m Model) EditableValues() []string {
	values := make([]string, 0, len(m.items))
	for i, item := range m.items {
		if editable(item) {
			values = append(values, m.inputs[i].Value())
		}
	}
	return values
}

// Values returns the edited values for OK and Extra exits and nil for every
// other exit.
func (m Model) Values() []string {
	code := m.ExitCode()
	if code != 0 && code != 3 {
		return nil
	}
	return m.EditableValues()
}

// HelpState returns the current editable values for a Help exit and nil for
// every other exit.
func (m Model) HelpState() []string {
	if m.ExitCode() != 2 {
		return nil
	}
	return m.EditableValues()
}

func (m *Model) moveFocus(delta int) {
	total := len(m.items) + m.buttonCount()
	if total == 0 {
		return
	}
	next := m.focus
	for i := 0; i < total; i++ {
		next = (next + delta + total) % total
		if next < len(m.items) && !editable(m.items[next]) {
			continue
		}
		break
	}
	m.focusField(next)
}

func (m Model) activate() (tea.Model, tea.Cmd) {
	if m.focus < len(m.items) {
		m.chosen = true
		return m, tea.Quit
	}
	if m.isCancelFocus() {
		m.cancel = true
		m.cancelCode = 1
	} else if m.isExtraFocus() {
		m.chosen = true
		m.extra = true
	} else if m.isHelpFocus() {
		m.chosen = true
		m.help = true
	} else if m.focus == len(m.items) || m.cfg.NoCancel {
		m.chosen = true
	}
	return m, tea.Quit
}

// formVisibleRows returns the number of form rows used for the scrollbar
// viewport. FormHeight selects the area, clamped to the rows available inside
// the box between the message and the buttons.
func (m Model) formVisibleRows() int {
	height := m.cfg.Height
	if m.sizeKnown {
		if fittedHeight, _, ok := tui.FitSize(m.screen.Height, m.screen.Width, m.cfg.Height, m.cfg.Width); ok {
			height = fittedHeight
		}
	}
	maxRows := height - 4
	if maxRows < 1 {
		maxRows = 1
	}
	rows := m.cfg.FormHeight
	if rows <= 0 || rows > maxRows {
		rows = maxRows
	}
	return rows
}

func (m Model) formContentRows() int {
	total := 0
	for _, item := range m.items {
		if row := ordinate(item.LabelY) + 1; row > total {
			total = row
		}
		if row := ordinate(item.ItemY) + 1; row > total {
			total = row
		}
	}
	return total
}

// formScrollOffset follows the focused field so the scrollbar thumb reflects
// the part of the form currently being edited.
func (m Model) formScrollOffset() int {
	total := m.formContentRows()
	visible := m.formVisibleRows()
	if total <= visible {
		return 0
	}
	focusRow := 0
	if m.focus >= 0 && m.focus < len(m.items) {
		focusRow = ordinate(m.items[m.focus].ItemY)
	} else if m.focus >= len(m.items) && len(m.items) > 0 {
		focusRow = total - 1
	}
	offset := focusRow - visible + 1
	if offset < 0 {
		offset = 0
	}
	if maxOffset := total - visible; offset > maxOffset {
		offset = maxOffset
	}
	return offset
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
			m.moveFocus(1)
			return m, timer
		case "shift+tab":
			m.moveFocus(-1)
			return m, timer
		case "left", "right":
			if (m.cfg.ExtraButton || m.cfg.HelpButton) && m.focus >= len(m.items) {
				delta := 1
				if key == "left" {
					delta = -1
				}
				m.moveFocus(delta)
				return m, timer
			}
		case "up", "ctrl+p":
			if m.focus < len(m.items) || m.focus == len(m.items) {
				idx := m.focus - 1
				for idx >= 0 && !editable(m.items[idx]) {
					idx--
				}
				if idx >= 0 {
					m.focusField(idx)
				} else if m.focus < len(m.items) {
					m.focusField(len(m.items))
				}
			} else if m.focus > len(m.items) && m.focus < len(m.items)+m.buttonCount() {
				m.focusField(m.focus - 1)
			}
			return m, timer
		case "down", "ctrl+n":
			if m.focus < len(m.items) {
				idx := m.focus + 1
				for idx < len(m.items) && !editable(m.items[idx]) {
					idx++
				}
				if idx < len(m.items) {
					m.focusField(idx)
				} else {
					m.focusField(len(m.items))
				}
			} else if m.focus >= len(m.items) && m.focus+1 < len(m.items)+m.buttonCount() {
				m.focusField(m.focus + 1)
			} else {
				idx := 0
				for idx < len(m.items) && !editable(m.items[idx]) {
					idx++
				}
				m.focusField(idx)
			}
			return m, timer
		}
		if m.focus >= 0 && m.focus < len(m.items) && editable(m.items[m.focus]) {
			inputs := append([]textinput.Model(nil), m.inputs...)
			var cmd tea.Cmd
			inputs[m.focus], cmd = inputs[m.focus].Update(msg)
			m.inputs = inputs
			return m, tea.Batch(cmd, timer)
		}
		return m, timer
	case tea.PasteMsg:
		if m.focus < 0 || m.focus >= len(m.items) || !editable(m.items[m.focus]) {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		inputs := append([]textinput.Model(nil), m.inputs...)
		var cmd tea.Cmd
		inputs[m.focus], cmd = inputs[m.focus].Update(msg)
		m.inputs = inputs
		return m, tea.Batch(cmd, timer)
	case tea.MouseClickMsg:
		if m.cfg.NoMouse || !m.sizeKnown || m.screen.ScreenTooSmall() || !tui.IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := tui.TimeoutCmd(m.cfg.Timeout, m.timeoutSeq)
		double := m.clicks.Click(msg)
		if idx := m.hitButton(msg.X, msg.Y); idx >= 0 {
			m.focusField(len(m.items) + idx)
			if double {
				return m.activate()
			}
			return m, timer
		}
		if rects, ok := m.fieldRects(); ok {
			for i, rect := range rects {
				if rect.Contains(msg.X, msg.Y) {
					m.focusField(i)
					break
				}
			}
		}
		return m, timer
	}
	return m, nil
}

func (m Model) frame() (tui.Frame, bool) {
	return tui.NewFrame(m.screen, m.cfg.Height, m.cfg.Width, m.palette.Border)
}

func (m Model) hitButton(x, y int) int {
	frame, ok := m.frame()
	if !ok {
		return -1
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, m.buttonLabels())
	return row.Hit(x, y)
}

// fieldRect returns the 0-based hit/render rectangle for item i, clipped to
// the form content area.
func (m Model) fieldRect(frame tui.Frame, i int) (tui.Rect, bool) {
	if i < 0 || i >= len(m.items) {
		return tui.Rect{}, false
	}
	item := m.items[i]
	baseX := frame.Layout.Inner.X
	baseY := frame.Layout.MessageY + 1
	innerWidth := max(1, frame.Layout.Inner.Width-2)
	row := baseY + ordinate(item.ItemY)
	if row < frame.Layout.Inner.Y || row >= frame.Layout.ButtonY {
		return tui.Rect{}, false
	}
	col := baseX + ordinate(item.ItemX)
	if col < baseX {
		col = baseX
	}
	if col >= baseX+innerWidth {
		return tui.Rect{}, false
	}
	fieldWidth := displayWidth(item)
	if maxWidth := baseX + innerWidth - col; fieldWidth > maxWidth {
		fieldWidth = maxWidth
	}
	if fieldWidth < 1 {
		return tui.Rect{}, false
	}
	return tui.Rect{X: col, Y: row, Width: fieldWidth, Height: 1}, true
}

func (m Model) fieldRects() ([]tui.Rect, bool) {
	frame, ok := m.frame()
	if !ok {
		return nil, false
	}
	rects := make([]tui.Rect, len(m.items))
	for i := range m.items {
		if !editable(m.items[i]) {
			continue
		}
		if rect, ok := m.fieldRect(frame, i); ok {
			rects[i] = rect
		}
	}
	return rects, true
}

// fieldDisplay computes the visible field text and the caret's cell offset
// for the focused editable field. Unfocused or read-only fields show the
// beginning of their value so the layout matches the legacy form renderer.
func (m Model) fieldDisplay(i, width int, active bool) (string, int) {
	if width <= 0 || i < 0 || i >= len(m.inputs) {
		return "", 0
	}
	if !active {
		return tui.Clip(m.inputs[i].Value(), width), 0
	}
	runes := []rune(m.inputs[i].Value())
	pos := m.inputs[i].Position()
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}
	widths := make([]int, len(runes))
	for j, r := range runes {
		widths[j] = tui.Width(string(r))
	}
	maxOffset := width - 1
	if maxOffset < 0 {
		maxOffset = 0
	}
	start := pos
	prefix := 0
	for j := pos - 1; j >= 0; j-- {
		if prefix+widths[j] > maxOffset {
			break
		}
		prefix += widths[j]
		start = j
	}
	var b strings.Builder
	used := 0
	for j := start; j < len(runes); j++ {
		w := widths[j]
		if used+w > width {
			break
		}
		b.WriteRune(runes[j])
		used += w
	}
	cursorOffset := 0
	for j := start; j < pos; j++ {
		cursorOffset += widths[j]
	}
	if cursorOffset > maxOffset {
		cursorOffset = maxOffset
	}
	return b.String(), cursorOffset
}

func (m Model) fieldCursor(frame tui.Frame) (tui.Rect, int, bool) {
	if m.focus < 0 || m.focus >= len(m.items) || !editable(m.items[m.focus]) {
		return tui.Rect{}, 0, false
	}
	rect, ok := m.fieldRect(frame, m.focus)
	if !ok {
		return tui.Rect{}, 0, false
	}
	_, offset := m.fieldDisplay(m.focus, rect.Width, true)
	return rect, offset, true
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
	if m.sizeKnown && !m.screen.ScreenTooSmall() {
		if frame, ok := m.frame(); ok {
			if rect, offset, ok := m.fieldCursor(frame); ok {
				v.Cursor = tui.NewCursor(rect.X+offset, rect.Y, m.palette.Cursor)
			}
		}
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

	baseX := frame.Layout.Inner.X
	baseY := frame.Layout.MessageY + 1
	innerWidth := max(1, frame.Layout.Inner.Width-2)
	for i, item := range m.items {
		labelRow := baseY + ordinate(item.LabelY)
		labelCol := baseX + ordinate(item.LabelX)
		if labelRow >= frame.Layout.Inner.Y && labelRow < frame.Layout.ButtonY &&
			labelCol < baseX+innerWidth && item.Label != "" {
			available := baseX + innerWidth - labelCol
			c.Write(labelCol, labelRow, tui.Clip(item.Label, available), p.Box)
		}
		rect, ok := m.fieldRect(frame, i)
		if !ok {
			continue
		}
		active := i == m.focus && editable(item)
		text, _ := m.fieldDisplay(i, rect.Width, active)
		textWidth := tui.Width(text)
		padding := rect.Width - textWidth
		if padding < 0 {
			padding = 0
		}
		style := p.Background
		if active {
			style = p.Cursor
		}
		c.Write(rect.X, rect.Y, text+strings.Repeat(" ", padding), style)
	}
	if m.cfg.Scrollbar {
		visible := m.formVisibleRows()
		if visible > 0 {
			track := tui.Rect{
				X:      frame.Layout.Box.X + frame.Layout.Inner.Width,
				Y:      baseY,
				Width:  1,
				Height: visible,
			}
			bar := tui.LayoutScrollbar(track, m.formContentRows(), visible, m.formScrollOffset())
			bar.Draw(c, p.ScrollThumb, p.ScrollTrack)
		}
	}
	labels := m.buttonLabels()
	active := -1
	if m.focus >= len(m.items) && m.focus < len(m.items)+m.buttonCount() {
		active = m.focus - len(m.items)
	}
	row := tui.LayoutButtonRow(frame.Layout.ButtonX, frame.Layout.ButtonY, frame.Layout.ButtonWidth, labels)
	row.DrawActive(c, p, active)
	if m.cfg.ItemHelp {
		tui.DrawHelp(c, frame.Layout.Help, m.itemHelpText(), p.HelpBackground, p.HelpText)
	}
	return c.String()
}

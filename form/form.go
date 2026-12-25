// SPDX-License-Identifier: MIT

// Package form implements the dialog --form multi-field input box.
package form

import (
	"fmt"
	"os"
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

// Item describes one label/field pair of a form.  Coordinates are 1-based as
// in dialog; zero or non-positive values are treated as 0 (the first row or
// column of the form area).  FieldLen <= 0 makes the field read-only.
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

// FormItem is an alias for Item, provided for symmetry with other configs.
type FormItem = Item

type Form_config struct {
	Message             string
	Height              int
	Width               int
	FormHeight          int
	Items               []Item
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
	ExtraButton         bool
	ExtraLabel          string
	HelpButton          bool
	HelpLabel           string
	ItemHelp            bool
	HelpTags            bool
	NoCancel            bool
	DefaultNo           bool
	DefaultButton       string
	VisitItems          bool
	Timeout             int
	Input               *os.File
	NoMouse             bool
	Scrollbar           bool
}

var (
	width               int
	height              int
	message             string
	title               string
	border              string
	ok_label            string
	cancel_label        string
	extra_label         string
	help_label          string
	no_cancel           bool
	extra_button        bool
	help_button         bool
	item_help           bool
	help_tags           bool
	default_no          bool
	default_button      string
	visit_items         bool
	timeout_secs        int
	no_mouse            bool
	scrollbar           bool
	formheight          int
	bgcolor             = "\033[1;48;2;100;149;237m"
	cursorcolor         = "\033[1;48;2;152;245;225m"
	boxcolor            = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
	helpbgcolor         = "\033[1;48;2;100;149;237m"
	helpcolor           = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
	scrollbarthumbcolor = "\033[1;48;2;152;245;225m\033[1;38;2;0;0;0m"
	scrollbartrackcolor = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
)

type model struct {
	items      []Item
	inputs     []textinput.Model
	focus      int
	choice     int
	chosen     bool
	extra      bool
	help       bool
	cancel     bool
	cancelCode int
	timeoutSeq int
	clicks     ClickTracker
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
	w := Width(item.Value)
	if w < 1 {
		w = 1
	}
	return w
}

func editable(item Item) bool {
	return item.FieldLen > 0
}

// formVisibleRows returns the number of form rows used for the scrollbar
// viewport.  --form's formheight selects the area, clamped to the rows
// available inside the box between the message and the buttons.
func formVisibleRows() int {
	maxRows := height - 4
	if maxRows < 1 {
		maxRows = 1
	}
	rows := formheight
	if rows <= 0 || rows > maxRows {
		rows = maxRows
	}
	return rows
}

func formContentRows(m model) int {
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
func formScrollOffset(m model) int {
	total := formContentRows(m)
	visible := formVisibleRows()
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

func initialModel(items []Item) model {
	m := model{items: items, inputs: make([]textinput.Model, len(items))}
	for i, item := range items {
		ti := textinput.New()
		ti.Prompt = ""
		ti.Placeholder = ""
		ti.SetValue(item.Value)
		limit := 0
		if item.InputLen > 0 {
			limit = item.InputLen
		} else if item.FieldLen > 0 {
			limit = item.FieldLen
		}
		ti.CharLimit = limit
		w := displayWidth(item)
		if w < 1 {
			w = 1
		}
		ti.SetWidth(w)
		m.inputs[i] = ti
	}
	// Start on the first editable field.
	m.focus = 0
	for m.focus < len(items) && !editable(items[m.focus]) {
		m.focus++
	}
	if m.focus < len(items) {
		m.inputs[m.focus].Focus()
		m.choice = m.focus
	}
	return m
}

func (m model) Init() tea.Cmd {
	Draw_borders(bgcolor, boxcolor, border, height, width)
	EnableMouse(no_mouse)
	return tea.Batch(textinput.Blink, TimeoutCmd(timeout_secs, 0))
}

func (m *model) focusField(idx int) {
	if idx < 0 || idx >= len(m.items)+m.buttonCount() {
		return
	}
	if m.focus < len(m.items) {
		m.inputs[m.focus].Blur()
	}
	m.focus = idx
	if idx < len(m.items) {
		m.inputs[idx].Focus()
		m.choice = idx
	}
}

func (m model) buttonCount() int {
	n := 1
	if extra_button {
		n++
	}
	if !no_cancel {
		n++
	}
	if help_button {
		n++
	}
	return n
}

func (m model) extraIndex() int {
	return len(m.items) + 1
}

func (m model) cancelIndex() int {
	if no_cancel {
		return -1
	}
	idx := len(m.items) + 1
	if extra_button {
		idx++
	}
	return idx
}

func (m model) helpIndex() int {
	if !help_button {
		return -1
	}
	idx := len(m.items) + 1
	if extra_button {
		idx++
	}
	if !no_cancel {
		idx++
	}
	return idx
}

func (m model) isExtraFocus() bool {
	return extra_button && m.focus == m.extraIndex()
}

func (m model) isCancelFocus() bool {
	return !no_cancel && m.focus == m.cancelIndex()
}

func (m model) isHelpFocus() bool {
	return help_button && m.focus == m.helpIndex()
}

func (m model) defaultButtonFocus() int {
	buttons := []buttoncode.Button{{Code: buttoncode.OK, Index: len(m.items)}}
	if extra_button {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Extra, Index: m.extraIndex()})
	}
	if !no_cancel {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: m.cancelIndex()})
	}
	if help_button {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Help, Index: m.helpIndex()})
	}
	return buttoncode.Resolve(default_button, buttons, len(m.items))
}

// itemHelpText returns the help text displayed for the focused form item.
func itemHelpText(m model) string {
	if !item_help || m.choice < 0 || m.choice >= len(m.items) {
		return ""
	}
	return m.items[m.choice].Help
}

// helpResult returns what the Help exit writes: the item-help text when
// --item-help is active, otherwise the focused item's label.  With
// --help-tags the label is always used, even when --item-help is set.
func helpResult(m model) string {
	if m.choice < 0 || m.choice >= len(m.items) {
		return ""
	}
	if item_help && !help_tags {
		return itemHelpText(m)
	}
	return m.items[m.choice].Label
}

func (m *model) moveFocus(delta int) {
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

func (m model) activate() (tea.Model, tea.Cmd) {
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
	} else if m.focus == len(m.items) || no_cancel {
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
			m.moveFocus(1)
			return m, timer
		case "shift+tab":
			m.moveFocus(-1)
			return m, timer
		case "left", "right":
			if (extra_button || help_button) && m.focus >= len(m.items) {
				delta := 1
				if key == "left" {
					delta = -1
				}
				m.moveFocus(delta)
				return m, timer
			}
		case "up", "ctrl+p":
			if m.focus < len(m.items) || m.focus == len(m.items) {
				// Move to the previous editable field, wrapping to buttons.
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
		if m.focus < len(m.items) && editable(m.items[m.focus]) {
			inputs := make([]textinput.Model, len(m.inputs))
			copy(inputs, m.inputs)
			var cmd tea.Cmd
			inputs[m.focus], cmd = inputs[m.focus].Update(msg)
			m.inputs = inputs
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
		if help_button {
			labels = append(labels, i18n.Label(help_label, i18n.MsgHelp))
		}
		if idx := HitButton(width, labels, buttonRow, buttonCol, msg.X, msg.Y); idx >= 0 {
			m.focusField(len(m.items) + idx)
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
		baseRow := topRow + 3
		for i, item := range m.items {
			if !editable(item) {
				continue
			}
			itemRow := baseRow + ordinate(item.ItemY)
			itemCol := innerCol + ordinate(item.ItemX)
			if HitRect(itemRow, itemCol, 1, displayWidth(item), msg.X, msg.Y) {
				m.focusField(i)
				break
			}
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
	Show_message(message, title, boxcolor, width, height)
	topRow := max((wsrow-height)/2+1, 1)
	innerCol := (wscol-width)/2 + 2
	if innerCol < 1 {
		innerCol = 1
	}
	innerWidth := width - 2
	if innerWidth < 1 {
		innerWidth = 1
	}
	buttonRow := (wsrow-height)/2 + height
	baseRow := topRow + 3
	renderField := func(row, col, fieldWidth int, text string, active bool) {
		if row < topRow+1 || row >= buttonRow {
			return
		}
		if col < innerCol {
			col = innerCol
		}
		if col >= innerCol+innerWidth {
			return
		}
		maxWidth := innerCol + innerWidth - col
		if fieldWidth > maxWidth {
			fieldWidth = maxWidth
		}
		if fieldWidth < 1 {
			return
		}
		text = Clip(text, fieldWidth)
		padding := fieldWidth - Width(text)
		if padding < 0 {
			padding = 0
		}
		color := bgcolor
		if active {
			color = cursorcolor
		}
		fmt.Fprintf(os.Stderr, "\033[%d;%dH%s%s%s\033[0m%s", row, col, color, text, strings.Repeat(" ", padding), boxcolor)
	}
	for i, item := range m.items {
		labelRow := baseRow + ordinate(item.LabelY)
		labelCol := innerCol + ordinate(item.LabelX)
		if labelRow >= topRow+1 && labelRow < buttonRow && labelCol < innerCol+innerWidth && item.Label != "" {
			available := innerCol + innerWidth - labelCol
			label := Clip(item.Label, available)
			fmt.Fprintf(os.Stderr, "\033[%d;%dH%s%s", labelRow, labelCol, boxcolor, label)
		}
		itemRow := baseRow + ordinate(item.ItemY)
		itemCol := innerCol + ordinate(item.ItemX)
		value := item.Value
		if i < len(m.inputs) {
			value = m.inputs[i].Value()
		}
		active := i == m.focus
		renderField(itemRow, itemCol, displayWidth(item), value, active)
	}
	if scrollbar {
		rightCol := (wscol-width)/2 + width + 1
		DrawScrollbar(rightCol, baseRow, formVisibleRows(), formContentRows(m),
			formVisibleRows(), formScrollOffset(m), scrollbarthumbcolor, scrollbartrackcolor)
	}
	row := buttonRow
	col := (wscol-width)/2 + 3
	labels := []string{i18n.Label(ok_label, i18n.MsgOK)}
	if extra_button {
		labels = append(labels, i18n.Label(extra_label, i18n.MsgExtra))
	}
	if !no_cancel {
		labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
	}
	if help_button {
		labels = append(labels, i18n.Label(help_label, i18n.MsgHelp))
	}
	active := -1
	if m.focus >= len(m.items) && m.focus < len(m.items)+m.buttonCount() {
		active = m.focus - len(m.items)
	}
	fmt.Fprint(os.Stderr, fmt.Sprintf("\033[%d;%dH", row, col)+RenderButtons(width, labels, active, boxcolor, cursorcolor))
	if item_help {
		ShowItemHelp(itemHelpText(m), helpbgcolor, helpcolor)
	}
	return tea.NewView(boxcolor)
}

// Form displays the form and returns the edited values of all editable
// fields (FieldLen > 0) in declaration order.  On Esc/Cancel it exits using
// the usual dialog status codes.
// RunForm shows the form and returns its editable values with the dialog exit
// status (0 OK, 3 Extra, 1 Cancel, 255 Esc/timeout).
func RunForm(m Form_config) ([]string, int) {
	values, _, _, code := RunFormState(m)
	return values, code
}

// RunFormState is RunForm plus the focused item's Help result and the current
// editable values, used to format --help-status and ItemHelp exits.
func RunFormState(m Form_config) ([]string, string, []string, int) {
	height = m.Height
	width = m.Width
	message = m.Message
	title = m.Title
	if m.Bgcolor != "" {
		bgcolor = m.Bgcolor
	}
	if m.Boxcolor != "" {
		boxcolor = m.Boxcolor
	}
	if m.Cursorcolor != "" {
		cursorcolor = m.Cursorcolor
	}
	if m.Helpbgcolor != "" {
		helpbgcolor = m.Helpbgcolor
	}
	if m.Helpcolor != "" {
		helpcolor = m.Helpcolor
	}
	if m.Scrollbarthumbcolor != "" {
		scrollbarthumbcolor = m.Scrollbarthumbcolor
	}
	if m.Scrollbartrackcolor != "" {
		scrollbartrackcolor = m.Scrollbartrackcolor
	}
	if m.Border == "" {
		m.Border = "rounded"
	}
	border = m.Border
	ok_label = m.OKLabel
	cancel_label = m.CancelLabel
	extra_button = m.ExtraButton
	extra_label = m.ExtraLabel
	help_button = m.HelpButton
	help_label = m.HelpLabel
	item_help = m.ItemHelp
	help_tags = m.HelpTags
	no_cancel = m.NoCancel
	default_no = m.DefaultNo
	default_button = m.DefaultButton
	visit_items = m.VisitItems
	timeout_secs = m.Timeout
	no_mouse = m.NoMouse
	scrollbar = m.Scrollbar
	formheight = m.FormHeight
	items := make([]Item, len(m.Items))
	copy(items, m.Items)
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
	initial := initialModel(items)
	// --visit-items starts on the item list, overriding --defaultno and
	// --default-button initial focus as in dialog.
	if !visit_items {
		if default_button != "" {
			initial.focusField(initial.defaultButtonFocus())
		} else if default_no && !no_cancel {
			initial.focusField(initial.cancelIndex())
		}
	}
	p := NewProgram(initial, m.Input)
	r, _ := p.Run()
	DisableMouse(no_mouse)
	fmt.Fprint(os.Stderr, "\033[?25h\033c")
	res := r.(model)
	if res.cancel || !res.chosen {
		if res.cancelCode == 0 {
			res.cancelCode = 255
		}
		return nil, "", nil, res.cancelCode
	}
	values := make([]string, 0, len(items))
	for i, item := range items {
		if editable(item) {
			values = append(values, res.inputs[i].Value())
		}
	}
	if res.help {
		return nil, helpResult(res), values, 2
	}
	code := 0
	if res.extra {
		code = 3
	}
	return values, "", nil, code
}

func Form(m Form_config) []string {
	values, code := RunForm(m)
	if code != 0 {
		os.Exit(code)
	}
	return values
}

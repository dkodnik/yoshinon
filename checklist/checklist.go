// SPDX-License-Identifier: MIT
/*
 *
 * This file is part of yoshinon, with ABSOLUTELY NO WARRANTY.
 *
 * MIT License
 *
 * Copyright (c) 2023 Moe-hacker
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 *
 *
 *
 */

package checklist

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	. "yoshinon/error"
	i18n "yoshinon/i18n"
	"yoshinon/internal/buttoncode"
	"yoshinon/internal/columns"
	. "yoshinon/ui"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/sys/unix"
)

var (
	tags                []string
	items               []string
	status              []int
	width               int
	height              int
	listheight          int
	listwidth           int
	message             string
	title               string
	border              string
	ok_label            string
	cancel_label        string
	extra_label         string
	help_label          string
	help_texts          []string
	no_cancel           bool
	no_ok               bool
	extra_button        bool
	help_button         bool
	item_help           bool
	help_tags           bool
	no_items            bool
	no_tags             bool
	default_no          bool
	default_button      string
	default_item        string
	visit_items         bool
	timeout_secs        int
	no_mouse            bool
	scrollbar           bool
	bgcolor             = "\033[1;48;2;100;149;237m"
	cursorcolor         = "\033[1;48;2;152;245;225m"
	boxcolor            = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
	helpbgcolor         = "\033[1;48;2;100;149;237m"
	helpcolor           = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
	scrollbarthumbcolor = "\033[1;48;2;152;245;225m\033[1;38;2;0;0;0m"
	scrollbartrackcolor = "\033[1;48;2;254;228;208m\033[1;38;2;0;0;0m"
)

type Checklist_config struct {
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
	ExtraButton         bool
	ExtraLabel          string
	HelpButton          bool
	HelpLabel           string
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
	Input               *os.File
	NoMouse             bool
	Scrollbar           bool
}
type model struct {
	// Current chosen choice.
	cursor int
	// Curson position on the screen.
	position int
	// For yesno buttons.
	yesno int
	// Set when Esc/Ctrl+C is pressed.
	cancelled  bool
	timeoutSeq int
	clicks     ClickTracker
}

// okShown reports whether the OK button is rendered.  Like dialog, --nook is
// ignored when no other button would remain.
func okShown() bool {
	return !(no_ok && (extra_button || !no_cancel || help_button))
}

// buttonLabels returns the visible button labels in focus-state order.
func buttonLabels() []string {
	labels := []string{}
	if okShown() {
		labels = append(labels, i18n.Label(ok_label, i18n.MsgOK))
	}
	if extra_button {
		labels = append(labels, i18n.Label(extra_label, i18n.MsgExtra))
	}
	if !no_cancel {
		labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
	}
	if help_button {
		labels = append(labels, i18n.Label(help_label, i18n.MsgHelp))
	}
	return labels
}

func lastFocusState() int {
	// State 1 is the content area and state 2 is the first visible button.
	// OK, Extra, Cancel and Help follow in the same order as they are drawn.
	last := 1
	if okShown() {
		last++
	}
	if extra_button {
		last++
	}
	if !no_cancel {
		last++
	}
	if help_button {
		last++
	}
	return last
}

func extraFocusState() int {
	state := 2
	if okShown() {
		state++
	}
	return state
}

func cancelFocusState() int {
	state := 2
	if okShown() {
		state++
	}
	if extra_button {
		state++
	}
	return state
}

func helpFocusState() int {
	return lastFocusState()
}

func cycleFocus(state, delta int) int {
	last := lastFocusState()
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

func isExtraFocus(state int) bool {
	return extra_button && state == extraFocusState()
}

func isHelpFocus(state int) bool {
	return help_button && state == helpFocusState()
}

func isCancelFocus(state int) bool {
	return !no_cancel && state == cancelFocusState()
}

func defaultFocusState() int {
	buttons := make([]buttoncode.Button, 0, 4)
	if okShown() {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.OK, Index: 2})
	}
	if extra_button {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Extra, Index: extraFocusState()})
	}
	if !no_cancel {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Cancel, Index: cancelFocusState()})
	}
	if help_button {
		buttons = append(buttons, buttoncode.Button{Code: buttoncode.Help, Index: helpFocusState()})
	}
	return buttoncode.Resolve(default_button, buttons, 1)
}

// itemHelpText returns the help text displayed for the focused row.
func itemHelpText(m model) string {
	if !item_help || m.cursor < 0 || m.cursor >= len(help_texts) {
		return ""
	}
	return help_texts[m.cursor]
}

// helpResult returns what the Help exit writes: the item-help text when
// --item-help is active, otherwise the focused item's tag.  With --help-tags
// the tag is always used, even when --item-help is set.
func helpResult(m model) string {
	if item_help && !help_tags {
		return itemHelpText(m)
	}
	if m.cursor >= 0 && m.cursor < len(tags) {
		return tags[m.cursor]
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

// rowBody returns the visible text of list row i.  --no-tags hides the tag
// and shows only the description; --no-items shows only the tag.  When both
// flags are set --no-items is ignored and the description wins, as in dialog.
func rowBody(i int) string {
	if no_tags {
		return items[i]
	}
	if no_items {
		return tags[i]
	}
	return tags[i] + " " + items[i]
}

func (m model) Init() tea.Cmd {
	// See ui.go
	Draw_borders(bgcolor, boxcolor, border, height, width)
	EnableMouse(no_mouse)
	// Correct the value of listheight.
	if listheight > len(items) {
		listheight = len(items)
	}
	listheight = FitListHeight(height, listheight)
	// Set value of listwidth.
	for i := 0; i < len(items); i++ {
		w := Width(items[i]) + Width(tags[i]) + 2
		if no_tags {
			w = Width(items[i]) + 2
		} else if no_items {
			w = Width(tags[i]) + 2
		}
		if w > listwidth {
			listwidth = w
		}
	}
	// Reserve three columns for the [x]/(*) marker and keep a small margin
	// inside the box.
	maxListWidth := width - 5
	if maxListWidth < 1 {
		maxListWidth = 1
	}
	if listwidth > maxListWidth {
		listwidth = maxListWidth
	}
	return TimeoutCmd(timeout_secs, 0)
}

func (m model) activate() (tea.Model, tea.Cmd) {
	if default_no && !visit_items && !no_cancel && m.yesno == 1 {
		m.yesno = cancelFocusState()
	}
	return m, tea.Quit
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case TimeoutMsg:
		if msg.Seq == m.timeoutSeq {
			m.cancelled = true
			return m, tea.Quit
		}
		return m, nil
	case tea.KeyMsg:
		m.timeoutSeq++
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		switch msg.String() {
		case "enter":
			return m.activate()
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "tab":
			m.yesno = cycleFocus(m.yesno, 1)
		case "shift+tab":
			m.yesno = cycleFocus(m.yesno, -1)
		case "right":
			if (extra_button || help_button) && m.yesno >= 2 {
				m.yesno = cycleFocus(m.yesno, 1)
			}
		case "left":
			if (extra_button || help_button) && m.yesno >= 2 {
				m.yesno = cycleFocus(m.yesno, -1)
			}
		case "down", "j":
			if m.yesno == 1 {
				m.cursor, m.position = MoveListCursor(m.cursor, m.position, 1, len(items), listheight)
			} else {
				m.yesno = cycleFocus(m.yesno, 1)
			}
		case "up", "k":
			if m.yesno == 1 {
				m.cursor, m.position = MoveListCursor(m.cursor, m.position, -1, len(items), listheight)
			} else {
				m.yesno = cycleFocus(m.yesno, -1)
			}
		case "home":
			if m.yesno == 1 {
				m.cursor, m.position = MoveListCursor(m.cursor, m.position, -len(items), len(items), listheight)
			}
		case "end":
			if m.yesno == 1 {
				m.cursor, m.position = MoveListCursor(m.cursor, m.position, len(items), len(items), listheight)
			}
		case "pgup":
			if m.yesno == 1 {
				m.cursor, m.position = MoveListCursor(m.cursor, m.position, -listPage(listheight), len(items), listheight)
			}
		case "pgdown":
			if m.yesno == 1 {
				m.cursor, m.position = MoveListCursor(m.cursor, m.position, listPage(listheight), len(items), listheight)
			}
		default:
			if key, ok := HotkeyRune(msg.String()); ok {
				if m.yesno == 1 {
					if idx, found := FindListHotkey(m.cursor, len(items), key, rowBody); found {
						m.cursor, m.position = MoveListCursor(m.cursor, m.position, idx-m.cursor, len(items), listheight)
					}
				} else if m.yesno >= 2 {
					if idx := FindButtonHotkey(key, buttonLabels()); idx >= 0 {
						m.yesno = idx + 2
						return m.activate()
					}
				}
			}
		case " ", "space":
			if status[m.cursor] == 1 {
				status[m.cursor] = 0
			} else {
				status[m.cursor] = 1
			}
		}
		return m, timer
	case tea.MouseClickMsg:
		if no_mouse || !IsLeftClick(msg) {
			return m, nil
		}
		m.timeoutSeq++
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		labels := []string{}
		if okShown() {
			labels = append(labels, i18n.Label(ok_label, i18n.MsgOK))
		}
		if extra_button {
			labels = append(labels, i18n.Label(extra_label, i18n.MsgExtra))
		}
		if !no_cancel {
			labels = append(labels, i18n.Label(cancel_label, i18n.MsgCancel))
		}
		if help_button {
			labels = append(labels, i18n.Label(help_label, i18n.MsgHelp))
		}
		double := m.clicks.Click(msg)
		wsrow, wscol := TermSize()
		row := (wsrow-height)/2 + height
		col := (wscol-width)/2 + 3
		if idx := HitButton(width, labels, row, col, msg.X, msg.Y); idx >= 0 {
			m.yesno = idx + 2
			if double {
				return m.activate()
			}
			return m, timer
		}
		listRow := ((wsrow / 2) - (listheight / 2)) + 2
		listCol := ((wscol - (listwidth + 3)) / 2) + 2
		windowStart := ListVisibleStart(m.cursor, m.position)
		if idx := HitListRow(listRow, listCol, listheight, listwidth+3, windowStart, len(items), msg.X, msg.Y); idx >= 0 {
			m.yesno = 1
			m.cursor = idx
			m.position = idx - windowStart
		}
		return m, timer
	case tea.MouseWheelMsg:
		if no_mouse {
			return m, nil
		}
		m.timeoutSeq++
		timer := TimeoutCmd(timeout_secs, m.timeoutSeq)
		_, dy := WheelDirection(msg)
		if dy != 0 {
			m.cursor, m.position = ScrollList(m.cursor, m.position, dy, len(items), listheight)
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
	control := ""
	row := (wsrow-height)/2 + 3
	col := ((wscol / 2) - Width(message)/2) + 2
	control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
	// See ui.go
	Show_message(message, title, boxcolor, width, height)
	row = ((wsrow / 2) - (listheight / 2)) + 2
	col = ((wscol - (listwidth + 3)) / 2) + 2
	for i := m.cursor - m.position; i < m.cursor+(listheight-m.position); i++ {
		control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
		prefix := "[ ]"
		if status[i] == 1 {
			prefix = "[x]"
		}
		body := Clip(rowBody(i), listwidth-1)
		padding := listwidth - Width(body)
		if padding < 0 {
			padding = 0
		}
		line := prefix + body + strings.Repeat(" ", padding)
		if m.cursor == i && m.yesno == 1 {
			fmt.Fprint(os.Stderr, control+cursorcolor+line+"\033[0m"+boxcolor)
		} else {
			fmt.Fprint(os.Stderr, control+boxcolor+line)
		}
		fmt.Fprint(os.Stderr, "\033[0m"+bgcolor)
		row++
	}
	if scrollbar {
		listRow := ((wsrow / 2) - (listheight / 2)) + 2
		rightCol := (wscol-width)/2 + width + 1
		DrawScrollbar(rightCol, listRow, listheight, len(items), listheight,
			ListVisibleStart(m.cursor, m.position), scrollbarthumbcolor, scrollbartrackcolor)
	}
	row = (wsrow-height)/2 + height
	col = (wscol-width)/2 + 3
	control = "\033[" + fmt.Sprint(row) + "H" + "\033[" + fmt.Sprint(col) + "G"
	labels := buttonLabels()
	active := -1
	if m.yesno >= 2 && m.yesno <= lastFocusState() {
		active = m.yesno - 2
	} else if m.yesno == 1 && !no_cancel && default_no && !visit_items {
		active = cancelFocusState() - 2
	}
	fmt.Fprint(os.Stderr, control+RenderButtons(width, labels, active, boxcolor, cursorcolor))
	if item_help {
		ShowItemHelp(itemHelpText(m), helpbgcolor, helpcolor)
	}
	return tea.NewView(boxcolor)
}

// RunChecklist shows the checklist and returns the selected tags with the
// dialog exit status (0 OK, 3 Extra, 2 Help, 1 Cancel, 255 Esc/timeout).
// On Help the returned slice contains only the focused item's tag or, with
// --item-help, its help text.
func RunChecklist(m Checklist_config) ([]string, int) {
	values, _, code := RunChecklistState(m)
	return values, code
}

// RunChecklistState is RunChecklist plus the selected tags at exit, used to
// format the --help-status result.
func RunChecklistState(m Checklist_config) ([]string, []string, int) {
	height = m.Height
	width = m.Width
	listheight = m.Listheight
	tags = make([]string, len(m.Tags))
	for i := 0; i < len(m.Tags); i++ {
		tags[i] = m.Tags[i]
	}
	items = make([]string, len(m.Items))
	for i := 0; i < len(m.Items); i++ {
		items[i] = m.Items[i]
	}
	items = columns.Align(items, m.ColumnSeparator)
	status = make([]int, len(m.Status))
	for i := 0; i < len(m.Items); i++ {
		status[i] = m.Status[i]
	}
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
	help_texts = make([]string, len(m.HelpTexts))
	copy(help_texts, m.HelpTexts)
	item_help = m.ItemHelp
	help_tags = m.HelpTags
	no_items = m.NoItems && !m.NoTags
	no_tags = m.NoTags
	no_cancel = m.NoCancel
	no_ok = m.NoOK
	default_no = m.DefaultNo
	default_button = m.DefaultButton
	default_item = m.DefaultItem
	visit_items = m.VisitItems
	timeout_secs = m.Timeout
	no_mouse = m.NoMouse
	scrollbar = m.Scrollbar
	listwidth = 0
	// Check window size.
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
	cursor := 0
	if default_item != "" {
		for i, tag := range tags {
			if tag == default_item {
				cursor = i
				break
			}
		}
	}
	lh := listheight
	if lh > len(items) {
		lh = len(items)
	}
	lh = FitListHeight(height, lh)
	position := 0
	if lh > 0 {
		position = cursor
		if position >= lh {
			position = lh - 1
		}
	}
	// --visit-items starts on the item list, overriding --defaultno and
	// --default-button initial focus as in dialog.
	start := 1
	if default_button != "" && !visit_items {
		start = defaultFocusState()
	}
	p := NewProgram(model{cursor: cursor, position: position, yesno: start}, m.Input)
	r, _ := p.Run()
	DisableMouse(no_mouse)
	fmt.Fprint(os.Stderr, "\033[?25h\033c")
	res := r.(model)
	if res.cancelled {
		return nil, nil, 255
	}
	if isCancelFocus(res.yesno) {
		return nil, nil, 1
	}
	ret := make([]string, 0, len(tags))
	for i := 0; i < len(tags); i++ {
		if status[i] == 1 {
			ret = append(ret, tags[i])
		}
	}
	if isHelpFocus(res.yesno) {
		return []string{helpResult(res)}, ret, 2
	}
	code := 0
	if isExtraFocus(res.yesno) {
		code = 3
	}
	return ret, nil, code
}

func Checklist(m Checklist_config) []string {
	values, code := RunChecklist(m)
	if code != 0 {
		os.Exit(code)
	}
	return values
}

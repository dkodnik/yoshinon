// SPDX-License-Identifier: MIT

package runner

import (
	"os"
	"strconv"
	"strings"

	"yoshinon/calendar"
	"yoshinon/checklist"
	yoshinonerror "yoshinon/error"
	"yoshinon/form"
	"yoshinon/fselect"
	"yoshinon/gauge"
	i18n "yoshinon/i18n"
	"yoshinon/inputbox"
	"yoshinon/internal/dialogopt"
	"yoshinon/internal/result"
	"yoshinon/internal/tabtext"
	"yoshinon/menu"
	"yoshinon/msgbox"
	"yoshinon/passwordbox"
	"yoshinon/pause"
	"yoshinon/progressbox"
	"yoshinon/radiolist"
	"yoshinon/textbox"
	"yoshinon/timebox"
	"yoshinon/yesno"

	"golang.org/x/sys/unix"
)

// ToInt parses a decimal argument and exits with a localized error when the
// value is not a number.
func ToInt(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		yoshinonerror.Error(i18n.Tf(i18n.MsgInvalidNum, s))
	}
	return i
}

// NeedArgs exits with a friendly error if fewer than n arguments are left.
func NeedArgs(args []string, i int, n int) {
	if len(args)-i < n {
		yoshinonerror.Error(i18n.T(i18n.MsgMissingArgs))
	}
}

// correctTabs applies dialog's --tab-correct conversion to display text.
// Textbox content is expanded with --tab-len separately; other widgets map a
// tab to a single space.
func correctTabs(enabled bool, s string) string {
	if !enabled {
		return s
	}
	return tabtext.Correct(s)
}

// boxInput resolves --input-fd into a duplicated file for Bubble Tea input.
// A nil file means the flag was absent and the widget uses stdin as before.
func boxInput(common dialogopt.Options) (*os.File, func()) {
	if !common.InputFDSet {
		return nil, func() {}
	}
	fd := common.InputFD
	flags, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
	if err != nil || flags&unix.O_ACCMODE == unix.O_WRONLY {
		yoshinonerror.Error(i18n.T(i18n.MsgCannotOpenInputFD))
	}
	dup, err := unix.Dup(fd)
	if err != nil {
		yoshinonerror.Error(i18n.T(i18n.MsgCannotOpenInputFD))
	}
	file := os.NewFile(uintptr(dup), "input-fd")
	if file == nil {
		_ = unix.Close(dup)
		yoshinonerror.Error(i18n.T(i18n.MsgCannotOpenInputFD))
	}
	return file, func() { _ = file.Close() }
}

func runGauge(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	_, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 3)
	m := gauge.Gauge_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	gauge.Gauge(m)
	return Outcome{}
}

func runPasswordbox(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 3)
	m := passwordbox.Passwordbox_config{
		Input:   input,
		NoMouse: common.NoMouse,
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		ExtraButton: common.ExtraButton, ExtraLabel: common.ExtraLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultButton: common.DefaultButton,
		MaxInput:      common.MaxInput, Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	value, code := passwordbox.RunPasswordbox(m)
	if code != 0 && code != 3 {
		return Outcome{ExitCode: code}
	}
	return Outcome{Result: result.New(common).String(value), ExitCode: code}
}

func runInputbox(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 3)
	m := inputbox.Inputbox_config{
		Input:   input,
		NoMouse: common.NoMouse,
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		ExtraButton: common.ExtraButton, ExtraLabel: common.ExtraLabel,
		NoCancel: common.NoCancel, NoOK: common.NoOK,
		DefaultNo: common.DefaultNo, DefaultButton: common.DefaultButton,
		MaxInput: common.MaxInput, Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	if len(rest) > 3 {
		m.Init = rest[3]
	}
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	value, code := inputbox.RunInputbox(m)
	if code != 0 && code != 3 {
		return Outcome{ExitCode: code}
	}
	return Outcome{Result: result.New(common).String(value), ExitCode: code}
}

func runMenu(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 4)
	m := menu.Menu_config{
		Input:     input,
		NoMouse:   common.NoMouse,
		Scrollbar: common.Scrollbar,
		Bgcolor:   common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		Helpbgcolor: common.Helpbgcolor, Helpcolor: common.Helpcolor,
		Scrollbarthumbcolor: common.Scrollbarthumbcolor, Scrollbartrackcolor: common.Scrollbartrackcolor,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		ExtraButton: common.ExtraButton, ExtraLabel: common.ExtraLabel,
		HelpButton: common.HelpButton, HelpLabel: common.HelpLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultButton: common.DefaultButton,
		DefaultItem:   common.DefaultItem, ItemHelp: common.ItemHelp,
		VisitItems: common.VisitItems, ColumnSeparator: common.ColumnSeparator,
		HelpTags: common.HelpTags, NoOK: common.NoOK,
		NoItems: common.NoItems && !common.NoTags, NoTags: common.NoTags,
		Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	m.Listheight = ToInt(rest[3])
	list := rest[4:]
	step := 1
	if !m.NoItems {
		step++
	}
	if common.ItemHelp {
		step++
	}
	if len(list)%step != 0 {
		yoshinonerror.Error(i18n.T(i18n.MsgMenuBroken))
	}
	count := len(list) / step
	m.Items = make([]string, count)
	m.Tags = make([]string, count)
	if common.ItemHelp {
		m.HelpTexts = make([]string, count)
	}
	for j := 0; j < len(list); j += step {
		k := j / step
		p := j
		m.Tags[k] = list[p]
		p++
		if !m.NoItems {
			m.Items[k] = list[p]
			p++
		}
		if common.ItemHelp {
			m.HelpTexts[k] = list[p]
		}
	}
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	for j := range m.Items {
		m.Items[j] = correctTabs(common.TabCorrect, i18n.TextCtx(m.Items[j], "item"))
	}
	for j := range m.HelpTexts {
		m.HelpTexts[j] = correctTabs(common.TabCorrect, m.HelpTexts[j])
	}
	value, code := menu.RunMenu(m)
	if code == 2 {
		return Outcome{Result: result.New(common).Help(value), ExitCode: code}
	}
	if code != 0 && code != 3 {
		return Outcome{ExitCode: code}
	}
	return Outcome{Result: result.New(common).String(value), ExitCode: code}
}

func runRadiolist(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 4)
	m := radiolist.Radiolist_config{
		Input:     input,
		NoMouse:   common.NoMouse,
		Scrollbar: common.Scrollbar,
		Bgcolor:   common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		Helpbgcolor: common.Helpbgcolor, Helpcolor: common.Helpcolor,
		Scrollbarthumbcolor: common.Scrollbarthumbcolor, Scrollbartrackcolor: common.Scrollbartrackcolor,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		ExtraButton: common.ExtraButton, ExtraLabel: common.ExtraLabel,
		HelpButton: common.HelpButton, HelpLabel: common.HelpLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultButton: common.DefaultButton,
		DefaultItem:   common.DefaultItem, ItemHelp: common.ItemHelp,
		VisitItems: common.VisitItems, ColumnSeparator: common.ColumnSeparator,
		HelpTags: common.HelpTags, NoOK: common.NoOK,
		NoItems: common.NoItems && !common.NoTags, NoTags: common.NoTags,
		Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	m.Listheight = ToInt(rest[3])
	list := rest[4:]
	step := 2
	if !m.NoItems {
		step++
	}
	if common.ItemHelp {
		step++
	}
	if len(list)%step != 0 {
		yoshinonerror.Error(i18n.T(i18n.MsgListBroken))
	}
	count := len(list) / step
	m.Items = make([]string, count)
	m.Tags = make([]string, count)
	m.Status = make([]int, count)
	if common.ItemHelp {
		m.HelpTexts = make([]string, count)
	}
	for j := 0; j < len(list); j += step {
		k := j / step
		p := j
		m.Tags[k] = list[p]
		p++
		if !m.NoItems {
			m.Items[k] = list[p]
			p++
		}
		if strings.EqualFold(list[p], "ON") {
			m.Status[k] = 1
		}
		p++
		if common.ItemHelp {
			m.HelpTexts[k] = list[p]
		}
	}
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	for j := range m.Items {
		m.Items[j] = correctTabs(common.TabCorrect, i18n.TextCtx(m.Items[j], "item"))
	}
	for j := range m.HelpTexts {
		m.HelpTexts[j] = correctTabs(common.TabCorrect, m.HelpTexts[j])
	}
	value, state, code := radiolist.RunRadiolistState(m)
	if code == 2 {
		format := result.New(common)
		if common.HelpStatus {
			return Outcome{Result: format.RadiolistHelpStatus(value, state), ExitCode: code}
		}
		return Outcome{Result: format.Help(value), ExitCode: code}
	}
	if code != 0 && code != 3 {
		return Outcome{ExitCode: code}
	}
	return Outcome{Result: result.New(common).String(value), ExitCode: code}
}

func runChecklist(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 4)
	m := checklist.Checklist_config{
		Input:     input,
		NoMouse:   common.NoMouse,
		Scrollbar: common.Scrollbar,
		Bgcolor:   common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		Helpbgcolor: common.Helpbgcolor, Helpcolor: common.Helpcolor,
		Scrollbarthumbcolor: common.Scrollbarthumbcolor, Scrollbartrackcolor: common.Scrollbartrackcolor,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		ExtraButton: common.ExtraButton, ExtraLabel: common.ExtraLabel,
		HelpButton: common.HelpButton, HelpLabel: common.HelpLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultButton: common.DefaultButton,
		DefaultItem:   common.DefaultItem, ItemHelp: common.ItemHelp,
		VisitItems: common.VisitItems, ColumnSeparator: common.ColumnSeparator,
		HelpTags: common.HelpTags, NoOK: common.NoOK,
		NoItems: common.NoItems && !common.NoTags, NoTags: common.NoTags,
		Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	m.Listheight = ToInt(rest[3])
	list := rest[4:]
	step := 2
	if !m.NoItems {
		step++
	}
	if common.ItemHelp {
		step++
	}
	if len(list)%step != 0 {
		yoshinonerror.Error(i18n.T(i18n.MsgListBroken))
	}
	count := len(list) / step
	m.Items = make([]string, count)
	m.Tags = make([]string, count)
	m.Status = make([]int, count)
	if common.ItemHelp {
		m.HelpTexts = make([]string, count)
	}
	for j := 0; j < len(list); j += step {
		k := j / step
		p := j
		m.Tags[k] = list[p]
		p++
		if !m.NoItems {
			m.Items[k] = list[p]
			p++
		}
		if strings.EqualFold(list[p], "ON") {
			m.Status[k] = 1
		}
		p++
		if common.ItemHelp {
			m.HelpTexts[k] = list[p]
		}
	}
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	for j := range m.Items {
		m.Items[j] = correctTabs(common.TabCorrect, i18n.TextCtx(m.Items[j], "item"))
	}
	for j := range m.HelpTexts {
		m.HelpTexts[j] = correctTabs(common.TabCorrect, m.HelpTexts[j])
	}
	values, state, code := checklist.RunChecklistState(m)
	if code == 2 {
		tag := ""
		if len(values) > 0 {
			tag = values[0]
		}
		format := result.New(common)
		if common.HelpStatus {
			return Outcome{Result: format.ChecklistHelpStatus(tag, state), ExitCode: code}
		}
		return Outcome{Result: format.Help(tag), ExitCode: code}
	}
	if code != 0 && code != 3 {
		return Outcome{ExitCode: code}
	}
	return Outcome{Result: result.New(common).Checklist(values), ExitCode: code}
}

func runMsgbox(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 3)
	m := msgbox.Msgbox_config{
		Input:   input,
		NoMouse: common.NoMouse,
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, ExtraButton: common.ExtraButton,
		ExtraLabel: common.ExtraLabel, DefaultNo: common.DefaultNo,
		DefaultButton: common.DefaultButton, Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	return Outcome{ExitCode: msgbox.RunMsgbox(m)}
}

func runInfobox(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	_, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 3)
	m := msgbox.Msgbox_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	msgbox.Infobox(m)
	return Outcome{}
}

func runTextbox(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 3)
	m := textbox.Textbox_config{
		Input:     input,
		NoMouse:   common.NoMouse,
		Scrollbar: common.Scrollbar,
		Bgcolor:   common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		Scrollbarthumbcolor: common.Scrollbarthumbcolor, Scrollbartrackcolor: common.Scrollbartrackcolor,
		OKLabel: common.OKLabel, Timeout: common.Timeout,
		TabCorrect: common.TabCorrect, TabLen: common.TabLen,
	}
	m.File = rest[0]
	if len(rest) > 1 {
		m.Height = ToInt(rest[1])
	}
	if len(rest) > 2 {
		m.Width = ToInt(rest[2])
	}
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	return Outcome{ExitCode: textbox.RunTextbox(m)}
}

func runForm(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 4)
	m := form.Form_config{
		Input:     input,
		NoMouse:   common.NoMouse,
		Scrollbar: common.Scrollbar,
		Bgcolor:   common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		Helpbgcolor: common.Helpbgcolor, Helpcolor: common.Helpcolor,
		Scrollbarthumbcolor: common.Scrollbarthumbcolor, Scrollbartrackcolor: common.Scrollbartrackcolor,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		ExtraButton: common.ExtraButton, ExtraLabel: common.ExtraLabel,
		HelpButton: common.HelpButton, HelpLabel: common.HelpLabel,
		ItemHelp: common.ItemHelp, HelpTags: common.HelpTags,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultButton: common.DefaultButton,
		VisitItems:    common.VisitItems,
		Timeout:       common.Timeout,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	m.FormHeight = ToInt(rest[3])
	fields := rest[4:]
	step := 8
	if common.ItemHelp {
		step = 9
	}
	if len(fields)%step != 0 {
		yoshinonerror.Error(i18n.T(i18n.MsgFormBroken))
	}
	m.Items = make([]form.FormItem, len(fields)/step)
	for j := 0; j < len(fields); j += step {
		item := form.FormItem{
			Label:    fields[j],
			LabelY:   ToInt(fields[j+1]),
			LabelX:   ToInt(fields[j+2]),
			Value:    fields[j+3],
			ItemY:    ToInt(fields[j+4]),
			ItemX:    ToInt(fields[j+5]),
			FieldLen: ToInt(fields[j+6]),
			InputLen: ToInt(fields[j+7]),
		}
		if common.ItemHelp {
			item.Help = fields[j+8]
		}
		m.Items[j/step] = item
	}
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	for j := range m.Items {
		m.Items[j].Label = correctTabs(common.TabCorrect, i18n.TextCtx(m.Items[j].Label, "item"))
		m.Items[j].Help = correctTabs(common.TabCorrect, m.Items[j].Help)
	}
	values, helpText, state, code := form.RunFormState(m)
	if code == 2 {
		format := result.New(common)
		if common.HelpStatus {
			return Outcome{Result: format.FormHelpStatus(helpText, state), ExitCode: code}
		}
		return Outcome{Result: format.Help(helpText), ExitCode: code}
	}
	if code != 0 && code != 3 {
		return Outcome{ExitCode: code}
	}
	return Outcome{Result: result.New(common).Values(values), ExitCode: code}
}

func runFselect(inv Invocation) Outcome {
	return runFileSelect(inv, false)
}

func runDselect(inv Invocation) Outcome {
	return runFileSelect(inv, true)
}

func runFileSelect(inv Invocation, dselect bool) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 3)
	m := fselect.Fselect_config{
		Input:   input,
		NoMouse: common.NoMouse,
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		ExtraButton: common.ExtraButton, ExtraLabel: common.ExtraLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultButton: common.DefaultButton,
		Timeout:       common.Timeout, Dselect: dselect,
	}
	m.Path = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	value, code := fselect.RunFselect(m)
	if code != 0 && code != 3 {
		return Outcome{ExitCode: code}
	}
	return Outcome{Result: result.New(common).String(value), ExitCode: code}
}

func runCalendar(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 3)
	m := calendar.Calendar_config{
		Input:   input,
		NoMouse: common.NoMouse,
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultButton: common.DefaultButton,
		Timeout:       common.Timeout, DateFormat: common.DateFormat,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	if len(rest) > 3 {
		m.Day = ToInt(rest[3])
	}
	if len(rest) > 4 {
		m.Month = ToInt(rest[4])
	}
	if len(rest) > 5 {
		m.Year = ToInt(rest[5])
	}
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	value, code := calendar.RunCalendar(m)
	if code != 0 {
		return Outcome{ExitCode: code}
	}
	return Outcome{Result: value}
}

func runTimebox(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 3)
	m := timebox.Timebox_config{
		Input:   input,
		NoMouse: common.NoMouse,
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultButton: common.DefaultButton,
		Timeout:       common.Timeout, TimeFormat: common.TimeFormat,
		Hour: -1, Minute: -1, Second: -1,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	if len(rest) > 3 {
		m.Hour = ToInt(rest[3])
	}
	if len(rest) > 4 {
		m.Minute = ToInt(rest[4])
	}
	if len(rest) > 5 {
		m.Second = ToInt(rest[5])
	}
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	value, code := timebox.RunTimebox(m)
	if code != 0 {
		return Outcome{ExitCode: code}
	}
	return Outcome{Result: value}
}

func runPause(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 4)
	m := pause.Pause_config{
		Input:   input,
		NoMouse: common.NoMouse,
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultButton: common.DefaultButton,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	m.Seconds = ToInt(rest[3])
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	return Outcome{ExitCode: pause.RunPause(m)}
}

func runProgressbox(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	_, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 2)
	m := progressbox.Progressbox_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		TabCorrect: common.TabCorrect,
	}
	if len(rest) >= 3 {
		m.Message = rest[0]
		m.Height = ToInt(rest[1])
		m.Width = ToInt(rest[2])
	} else {
		m.Height = ToInt(rest[0])
		m.Width = ToInt(rest[1])
	}
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	progressbox.Progressbox(m)
	return Outcome{}
}

func runYesno(inv Invocation) Outcome {
	common := inv.Options
	rest := inv.Args
	input, closeInput := boxInput(common)
	defer closeInput()
	NeedArgs(rest, 0, 3)
	m := yesno.Yesno_config{
		Input:   input,
		NoMouse: common.NoMouse,
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		YesLabel: common.YesLabel, NoLabel: common.NoLabel,
		ExtraButton: common.ExtraButton, ExtraLabel: common.ExtraLabel,
		DefaultNo: common.DefaultNo, DefaultButton: common.DefaultButton,
		Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = ToInt(rest[1])
	m.Width = ToInt(rest[2])
	m.Message = correctTabs(common.TabCorrect, i18n.TextCtx(m.Message, "message"))
	m.Title = correctTabs(common.TabCorrect, i18n.TextCtx(common.Title, "title"))
	return Outcome{ExitCode: yesno.Yesno(m)}
}

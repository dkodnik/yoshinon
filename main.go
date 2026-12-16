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
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	. "yoshinon/calendar"
	. "yoshinon/checklist"
	. "yoshinon/error"
	. "yoshinon/form"
	. "yoshinon/fselect"
	. "yoshinon/gauge"
	. "yoshinon/help"
	i18n "yoshinon/i18n"
	. "yoshinon/inputbox"
	"yoshinon/internal/dialogopt"
	"yoshinon/internal/result"
	. "yoshinon/menu"
	. "yoshinon/msgbox"
	. "yoshinon/passwordbox"
	. "yoshinon/pause"
	. "yoshinon/progressbox"
	. "yoshinon/radiolist"
	. "yoshinon/textbox"
	themes "yoshinon/theme"
	. "yoshinon/timebox"
	. "yoshinon/version"
	. "yoshinon/yesno"
)

var Version_code = "1.1"
var Commit_id = ""
var current_theme themes.Theme
var output_fd = 1

func to_int(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		Error(i18n.Tf(i18n.MsgInvalidNum, s))
	}
	return i
}

// need_args exits with a friendly error if fewer than n arguments are left.
func need_args(args []string, i int, n int) {
	if len(args)-i < n {
		Error(i18n.T(i18n.MsgMissingArgs))
	}
}

// opt_value consumes and returns the value of an option.
func opt_value(args []string, i *int, name string) string {
	*i = *i + 1
	if *i >= len(args) {
		Error(i18n.Tf(i18n.MsgMissingVal, name))
	}
	return args[*i]
}

// load_theme resolves the theme selected with --theme or YOSHINON_THEME and
// removes theme-related global options from the argument list.  Themes are
// applied as defaults; box-specific flags still take precedence because the
// run_* functions assign them after initialization.
func load_theme(args []string) []string {
	name := os.Getenv("YOSHINON_THEME")
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--theme":
			i++
			if i >= len(args) {
				Error(i18n.Tf(i18n.MsgMissingVal, "--theme"))
			}
			name = args[i]
		case "--list-themes":
			themes.PrintList()
			os.Exit(0)
		default:
			rest = append(rest, args[i])
		}
	}
	if name == "" {
		name = "default"
	}
	t, err := themes.Load(name)
	if err != nil {
		Error(err.Error())
	}
	current_theme = t
	return rest
}

// parse_common_options extracts the options shared by every box, applying
// theme defaults and leaving box-specific positional arguments in rest.
func parse_common_options(args []string) (dialogopt.Options, []string) {
	opts, rest, err := dialogopt.Parse(args[1:], dialogopt.Options{
		Bgcolor:     current_theme.Bgcolor,
		Boxcolor:    current_theme.Boxcolor,
		Cursorcolor: current_theme.Cursorcolor,
		Border:      current_theme.Border,
	})
	if err != nil {
		var missing *dialogopt.MissingValueError
		if errors.As(err, &missing) {
			Error(i18n.Tf(i18n.MsgMissingVal, missing.Option))
		}
		var invalid *dialogopt.InvalidValueError
		if errors.As(err, &invalid) {
			Error(i18n.Tf(i18n.MsgInvalidNum, invalid.Value))
		}
		Error(err.Error())
	}
	output_fd = opts.OutputFD
	return opts, rest
}

func run_gauge(args []string) {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 3)
	m := Gauge_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	Gauge(m)
}
func run_passwordbox(args []string) string {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 3)
	m := Passwordbox_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		MaxInput: common.MaxInput, Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	return result.New(common).String(Passwordbox(m))
}
func run_inputbox(args []string) string {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 3)
	m := Inputbox_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		MaxInput: common.MaxInput, Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	if len(rest) > 3 {
		m.Init = rest[3]
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	return result.New(common).String(Inputbox(m))
}
func run_menu(args []string) string {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 4)
	m := Menu_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultItem: common.DefaultItem, Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	m.Listheight = to_int(rest[3])
	list := rest[4:]
	if len(list)%2 != 0 {
		Error(i18n.T(i18n.MsgMenuBroken))
	}
	m.Items = make([]string, len(list)/2)
	m.Tags = make([]string, len(list)/2)
	for j := 0; j < len(list); j += 2 {
		m.Tags[j/2] = list[j]
		m.Items[j/2] = list[j+1]
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	for j := range m.Items {
		m.Items[j] = i18n.TextCtx(m.Items[j], "item")
	}
	return result.New(common).String(Menu(m))
}
func run_radiolist(args []string) string {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 4)
	m := Radiolist_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultItem: common.DefaultItem, Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	m.Listheight = to_int(rest[3])
	list := rest[4:]
	if len(list)%3 != 0 {
		Error(i18n.T(i18n.MsgListBroken))
	}
	m.Items = make([]string, len(list)/3)
	m.Tags = make([]string, len(list)/3)
	m.Status = make([]int, len(list)/3)
	for j := 0; j < len(list); j += 3 {
		k := j / 3
		m.Tags[k] = list[j]
		m.Items[k] = list[j+1]
		if strings.EqualFold(list[j+2], "ON") {
			m.Status[k] = 1
		}
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	for j := range m.Items {
		m.Items[j] = i18n.TextCtx(m.Items[j], "item")
	}
	return result.New(common).String(Radiolist(m))
}
func run_checklist(args []string) string {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 4)
	m := Checklist_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		DefaultItem: common.DefaultItem, Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	m.Listheight = to_int(rest[3])
	list := rest[4:]
	if len(list)%3 != 0 {
		Error(i18n.T(i18n.MsgListBroken))
	}
	m.Items = make([]string, len(list)/3)
	m.Tags = make([]string, len(list)/3)
	m.Status = make([]int, len(list)/3)
	for j := 0; j < len(list); j += 3 {
		k := j / 3
		m.Tags[k] = list[j]
		m.Items[k] = list[j+1]
		if strings.EqualFold(list[j+2], "ON") {
			m.Status[k] = 1
		}
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	for j := range m.Items {
		m.Items[j] = i18n.TextCtx(m.Items[j], "item")
	}
	return result.New(common).Checklist(Checklist(m))
}
func run_msgbox(args []string) {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 3)
	m := Msgbox_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	Msgbox(m)
}
func run_infobox(args []string) {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 3)
	m := Msgbox_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	Infobox(m)
}
func run_textbox(args []string) {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 3)
	m := Textbox_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, Timeout: common.Timeout,
	}
	m.File = rest[0]
	if len(rest) > 1 {
		m.Height = to_int(rest[1])
	}
	if len(rest) > 2 {
		m.Width = to_int(rest[2])
	}
	m.Title = i18n.TextCtx(common.Title, "title")
	Textbox(m)
}
func run_form(args []string) string {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 4)
	m := Form_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	m.FormHeight = to_int(rest[3])
	fields := rest[4:]
	if len(fields)%8 != 0 {
		Error(i18n.T(i18n.MsgFormBroken))
	}
	m.Items = make([]FormItem, len(fields)/8)
	for j := 0; j < len(fields); j += 8 {
		item := FormItem{
			Label:    fields[j],
			LabelY:   to_int(fields[j+1]),
			LabelX:   to_int(fields[j+2]),
			Value:    fields[j+3],
			ItemY:    to_int(fields[j+4]),
			ItemX:    to_int(fields[j+5]),
			FieldLen: to_int(fields[j+6]),
			InputLen: to_int(fields[j+7]),
		}
		m.Items[j/8] = item
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	for j := range m.Items {
		m.Items[j].Label = i18n.TextCtx(m.Items[j].Label, "item")
	}
	values := Form(m)
	return result.New(common).Values(values)
}
func run_fselect(args []string, dselect bool) string {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 3)
	m := Fselect_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		Timeout: common.Timeout, Dselect: dselect,
	}
	m.Path = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	m.Title = i18n.TextCtx(common.Title, "title")
	return result.New(common).String(Fselect(m))
}
func run_calendar(args []string) string {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 3)
	m := Calendar_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		Timeout: common.Timeout, DateFormat: common.DateFormat,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	if len(rest) > 3 {
		m.Day = to_int(rest[3])
	}
	if len(rest) > 4 {
		m.Month = to_int(rest[4])
	}
	if len(rest) > 5 {
		m.Year = to_int(rest[5])
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	return Calendar(m)
}
func run_timebox(args []string) string {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 3)
	m := Timebox_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
		Timeout: common.Timeout, TimeFormat: common.TimeFormat,
		Hour: -1, Minute: -1, Second: -1,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	if len(rest) > 3 {
		m.Hour = to_int(rest[3])
	}
	if len(rest) > 4 {
		m.Minute = to_int(rest[4])
	}
	if len(rest) > 5 {
		m.Second = to_int(rest[5])
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	return Timebox(m)
}
func run_pause(args []string) {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 4)
	m := Pause_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		OKLabel: common.OKLabel, CancelLabel: common.CancelLabel,
		NoCancel: common.NoCancel, DefaultNo: common.DefaultNo,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	m.Seconds = to_int(rest[3])
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	Pause(m)
}
func run_progressbox(args []string) {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 2)
	m := Progressbox_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
	}
	if len(rest) >= 3 {
		m.Message = rest[0]
		m.Height = to_int(rest[1])
		m.Width = to_int(rest[2])
	} else {
		m.Height = to_int(rest[0])
		m.Width = to_int(rest[1])
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	Progressbox(m)
}

func run_yesno(args []string) int {
	common, rest := parse_common_options(args)
	need_args(rest, 0, 3)
	m := Yesno_config{
		Bgcolor: common.Bgcolor, Boxcolor: common.Boxcolor,
		Cursorcolor: common.Cursorcolor, Border: common.Border,
		YesLabel: common.YesLabel, NoLabel: common.NoLabel,
		DefaultNo: common.DefaultNo, Timeout: common.Timeout,
	}
	m.Message = rest[0]
	m.Height = to_int(rest[1])
	m.Width = to_int(rest[2])
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(common.Title, "title")
	return Yesno(m)
}
func write_result(s string) {
	if err := result.Write(output_fd, s); err != nil {
		Error(err.Error())
	}
}

func main() {
	parsed, err := i18n.ParseArgs(os.Args[1:])
	if err != nil {
		Error(err.Error())
	}
	if parsed.ListLangs {
		i18n.PrintLanguages()
		return
	}
	if err := i18n.Init(parsed.Options); err != nil {
		Error(err.Error())
	}
	args := load_theme(parsed.Rest)
	if len(args) < 1 {
		Help()
		Error(i18n.T(i18n.MsgMissingArg))
		os.Exit(1)
	}
	switch args[0] {
	case "--menu":
		ret := run_menu(args)
		write_result(ret)
	case "--inputbox":
		ret := run_inputbox(args)
		write_result(ret)
	case "--passwordbox":
		ret := run_passwordbox(args)
		write_result(ret)
	case "--checklist":
		ret := run_checklist(args)
		write_result(ret)
	case "--radiolist":
		ret := run_radiolist(args)
		write_result(ret)
	case "--msgbox":
		run_msgbox(args)
	case "--infobox":
		run_infobox(args)
	case "--gauge":
		run_gauge(args)
	case "--textbox", "--scrolltext":
		run_textbox(args)
	case "--form":
		ret := run_form(args)
		write_result(ret)
	case "--fselect":
		ret := run_fselect(args, false)
		write_result(ret)
	case "--dselect":
		ret := run_fselect(args, true)
		write_result(ret)
	case "--calendar":
		ret := run_calendar(args)
		write_result(ret)
	case "--timebox":
		ret := run_timebox(args)
		write_result(ret)
	case "--pause":
		run_pause(args)
	case "--progressbox":
		run_progressbox(args)
	case "--yesno":
		os.Exit(run_yesno(args))
	case "--version", "-v":
		Version(Version_code, Commit_id)
	case "--help", "-h":
		Help()
	case "-V":
		fmt.Print(Version_code)
	default:
		Help()
		Error(i18n.Tf(i18n.MsgUnknownArg, args[0]))
	}
}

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
	"fmt"
	"os"
	"strconv"
	"strings"
	. "yoshinon/checklist"
	. "yoshinon/error"
	. "yoshinon/gauge"
	. "yoshinon/help"
	i18n "yoshinon/i18n"
	. "yoshinon/inputbox"
	. "yoshinon/menu"
	. "yoshinon/msgbox"
	. "yoshinon/passwordbox"
	. "yoshinon/radiolist"
	themes "yoshinon/theme"
	. "yoshinon/version"
	. "yoshinon/yesno"
)

var Version_code = "1.1"
var Commit_id = ""
var current_theme themes.Theme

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

func run_gauge(args []string) {
	m := Gauge_config{Bgcolor: current_theme.Bgcolor, Boxcolor: current_theme.Boxcolor, Cursorcolor: current_theme.Cursorcolor, Border: current_theme.Border}
	for i := 1; i < len(args); i++ {
		if args[i] == "--bgcolor" {
			m.Bgcolor = "\033[1;48;2;" + opt_value(args, &i, "--bgcolor") + "m"
		} else if args[i] == "--boxcolor" {
			m.Boxcolor = "\033[1;48;2;" + opt_value(args, &i, "--boxcolor") + "m" + "\033[1;38;2;0;0;0m"
		} else if args[i] == "--cursorcolor" {
			m.Cursorcolor = "\033[1;48;2;" + opt_value(args, &i, "--cursorcolor") + "m"
		} else if args[i] == "--border" {
			m.Border = opt_value(args, &i, "--border")
		} else if args[i] == "--title" {
			m.Title = opt_value(args, &i, "--title")
		} else {
			need_args(args, i, 3)
			m.Message = args[i]
			i++
			m.Height = to_int(args[i])
			i++
			m.Width = to_int(args[i])
			break
		}
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(m.Title, "title")
	Gauge(m)
}
func run_passwordbox(args []string) string {
	m := Passwordbox_config{Bgcolor: current_theme.Bgcolor, Boxcolor: current_theme.Boxcolor, Cursorcolor: current_theme.Cursorcolor, Border: current_theme.Border}
	for i := 1; i < len(args); i++ {
		if args[i] == "--bgcolor" {
			m.Bgcolor = "\033[1;48;2;" + opt_value(args, &i, "--bgcolor") + "m"
		} else if args[i] == "--boxcolor" {
			m.Boxcolor = "\033[1;48;2;" + opt_value(args, &i, "--boxcolor") + "m" + "\033[1;38;2;0;0;0m"
		} else if args[i] == "--cursorcolor" {
			m.Cursorcolor = "\033[1;48;2;" + opt_value(args, &i, "--cursorcolor") + "m"
		} else if args[i] == "--border" {
			m.Border = opt_value(args, &i, "--border")
		} else if args[i] == "--title" {
			m.Title = opt_value(args, &i, "--title")
		} else {
			need_args(args, i, 3)
			m.Message = args[i]
			i++
			m.Height = to_int(args[i])
			i++
			m.Width = to_int(args[i])
			break
		}
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(m.Title, "title")
	return Passwordbox(m)
}
func run_inputbox(args []string) string {
	m := Inputbox_config{Bgcolor: current_theme.Bgcolor, Boxcolor: current_theme.Boxcolor, Cursorcolor: current_theme.Cursorcolor, Border: current_theme.Border}
	for i := 1; i < len(args); i++ {
		if args[i] == "--bgcolor" {
			m.Bgcolor = "\033[1;48;2;" + opt_value(args, &i, "--bgcolor") + "m"
		} else if args[i] == "--boxcolor" {
			m.Boxcolor = "\033[1;48;2;" + opt_value(args, &i, "--boxcolor") + "m" + "\033[1;38;2;0;0;0m"
		} else if args[i] == "--cursorcolor" {
			m.Cursorcolor = "\033[1;48;2;" + opt_value(args, &i, "--cursorcolor") + "m"
		} else if args[i] == "--border" {
			m.Border = opt_value(args, &i, "--border")
		} else if args[i] == "--title" {
			m.Title = opt_value(args, &i, "--title")
		} else {
			need_args(args, i, 3)
			m.Message = args[i]
			i++
			m.Height = to_int(args[i])
			i++
			m.Width = to_int(args[i])
			i++
			if len(args) > i {
				m.Init = args[i]
			} else {
				m.Init = ""
			}
			break
		}
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(m.Title, "title")
	return Inputbox(m)
}
func run_menu(args []string) string {
	m := Menu_config{Bgcolor: current_theme.Bgcolor, Boxcolor: current_theme.Boxcolor, Cursorcolor: current_theme.Cursorcolor, Border: current_theme.Border}
	for i := 1; i < len(args); i++ {
		if args[i] == "--bgcolor" {
			m.Bgcolor = "\033[1;48;2;" + opt_value(args, &i, "--bgcolor") + "m"
		} else if args[i] == "--boxcolor" {
			m.Boxcolor = "\033[1;48;2;" + opt_value(args, &i, "--boxcolor") + "m" + "\033[1;38;2;0;0;0m"
		} else if args[i] == "--cursorcolor" {
			m.Cursorcolor = "\033[1;48;2;" + opt_value(args, &i, "--cursorcolor") + "m"
		} else if args[i] == "--border" {
			m.Border = opt_value(args, &i, "--border")
		} else if args[i] == "--title" {
			m.Title = opt_value(args, &i, "--title")
		} else {
			need_args(args, i, 4)
			m.Message = args[i]
			i++
			m.Height = to_int(args[i])
			i++
			m.Width = to_int(args[i])
			i++
			m.Listheight = to_int(args[i])
			i++
			if (len(args)-i)%2 != 0 {
				Error(i18n.T(i18n.MsgMenuBroken))
			}
			m.Items = make([]string, (len(args)-i)/2)
			m.Tags = make([]string, (len(args)-i)/2)
			k := 0
			for j := i; j < len(args)-1; j++ {
				m.Tags[k] = args[j]
				m.Items[k] = args[j+1]
				j++
				k++
			}
			break
		}
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(m.Title, "title")
	for j := range m.Items {
		m.Items[j] = i18n.TextCtx(m.Items[j], "item")
	}
	return Menu(m)
}
func run_radiolist(args []string) string {
	m := Radiolist_config{Bgcolor: current_theme.Bgcolor, Boxcolor: current_theme.Boxcolor, Cursorcolor: current_theme.Cursorcolor, Border: current_theme.Border}
	for i := 1; i < len(args); i++ {
		if args[i] == "--bgcolor" {
			m.Bgcolor = "\033[1;48;2;" + opt_value(args, &i, "--bgcolor") + "m"
		} else if args[i] == "--boxcolor" {
			m.Boxcolor = "\033[1;48;2;" + opt_value(args, &i, "--boxcolor") + "m" + "\033[1;38;2;0;0;0m"
		} else if args[i] == "--cursorcolor" {
			m.Cursorcolor = "\033[1;48;2;" + opt_value(args, &i, "--cursorcolor") + "m"
		} else if args[i] == "--border" {
			m.Border = opt_value(args, &i, "--border")
		} else if args[i] == "--title" {
			m.Title = opt_value(args, &i, "--title")
		} else {
			need_args(args, i, 4)
			m.Message = args[i]
			i++
			m.Height = to_int(args[i])
			i++
			m.Width = to_int(args[i])
			i++
			m.Listheight = to_int(args[i])
			i++
			if (len(args)-i)%3 != 0 {
				Error(i18n.T(i18n.MsgListBroken))
			}
			m.Items = make([]string, (len(args)-i)/3)
			m.Tags = make([]string, (len(args)-i)/3)
			m.Status = make([]int, (len(args)-i)/3)
			k := 0
			for j := i; j < len(args); j++ {
				m.Tags[k] = args[j]
				m.Items[k] = args[j+1]
				if strings.EqualFold(args[j+2], "ON") {
					m.Status[k] = 1
				} else {
					m.Status[k] = 0
				}
				j += 2
				k++
			}
			break
		}
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(m.Title, "title")
	for j := range m.Items {
		m.Items[j] = i18n.TextCtx(m.Items[j], "item")
	}
	return Radiolist(m)
}
func run_checklist(args []string) string {
	m := Checklist_config{Bgcolor: current_theme.Bgcolor, Boxcolor: current_theme.Boxcolor, Cursorcolor: current_theme.Cursorcolor, Border: current_theme.Border}
	for i := 1; i < len(args); i++ {
		if args[i] == "--bgcolor" {
			m.Bgcolor = "\033[1;48;2;" + opt_value(args, &i, "--bgcolor") + "m"
		} else if args[i] == "--boxcolor" {
			m.Boxcolor = "\033[1;48;2;" + opt_value(args, &i, "--boxcolor") + "m" + "\033[1;38;2;0;0;0m"
		} else if args[i] == "--cursorcolor" {
			m.Cursorcolor = "\033[1;48;2;" + opt_value(args, &i, "--cursorcolor") + "m"
		} else if args[i] == "--border" {
			m.Border = opt_value(args, &i, "--border")
		} else if args[i] == "--title" {
			m.Title = opt_value(args, &i, "--title")
		} else {
			need_args(args, i, 4)
			m.Message = args[i]
			i++
			m.Height = to_int(args[i])
			i++
			m.Width = to_int(args[i])
			i++
			m.Listheight = to_int(args[i])
			i++
			if (len(args)-i)%3 != 0 {
				Error(i18n.T(i18n.MsgListBroken))
			}
			m.Items = make([]string, (len(args)-i)/3)
			m.Tags = make([]string, (len(args)-i)/3)
			m.Status = make([]int, (len(args)-i)/3)
			k := 0
			for j := i; j < len(args); j++ {
				m.Tags[k] = args[j]
				m.Items[k] = args[j+1]
				if strings.EqualFold(args[j+2], "ON") {
					m.Status[k] = 1
				} else {
					m.Status[k] = 0
				}
				j += 2
				k++
			}
			break
		}
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(m.Title, "title")
	for j := range m.Items {
		m.Items[j] = i18n.TextCtx(m.Items[j], "item")
	}
	return Checklist(m)
}
func run_msgbox(args []string) {
	m := Msgbox_config{Bgcolor: current_theme.Bgcolor, Boxcolor: current_theme.Boxcolor, Cursorcolor: current_theme.Cursorcolor, Border: current_theme.Border}
	for i := 1; i < len(args); i++ {
		if args[i] == "--bgcolor" {
			m.Bgcolor = "\033[1;48;2;" + opt_value(args, &i, "--bgcolor") + "m"
		} else if args[i] == "--boxcolor" {
			m.Boxcolor = "\033[1;48;2;" + opt_value(args, &i, "--boxcolor") + "m" + "\033[1;38;2;0;0;0m"
		} else if args[i] == "--cursorcolor" {
			m.Cursorcolor = "\033[1;48;2;" + opt_value(args, &i, "--cursorcolor") + "m"
		} else if args[i] == "--border" {
			m.Border = opt_value(args, &i, "--border")
		} else if args[i] == "--title" {
			m.Title = opt_value(args, &i, "--title")
		} else {
			need_args(args, i, 3)
			m.Message = args[i]
			i++
			m.Height = to_int(args[i])
			i++
			m.Width = to_int(args[i])
			i++
			break
		}
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(m.Title, "title")
	Msgbox(m)
}
func run_infobox(args []string) {
	m := Msgbox_config{Bgcolor: current_theme.Bgcolor, Boxcolor: current_theme.Boxcolor, Cursorcolor: current_theme.Cursorcolor, Border: current_theme.Border}
	for i := 1; i < len(args); i++ {
		if args[i] == "--bgcolor" {
			m.Bgcolor = "\033[1;48;2;" + opt_value(args, &i, "--bgcolor") + "m"
		} else if args[i] == "--boxcolor" {
			m.Boxcolor = "\033[1;48;2;" + opt_value(args, &i, "--boxcolor") + "m" + "\033[1;38;2;0;0;0m"
		} else if args[i] == "--cursorcolor" {
			m.Cursorcolor = "\033[1;48;2;" + opt_value(args, &i, "--cursorcolor") + "m"
		} else if args[i] == "--border" {
			m.Border = opt_value(args, &i, "--border")
		} else if args[i] == "--title" {
			m.Title = opt_value(args, &i, "--title")
		} else {
			need_args(args, i, 3)
			m.Message = args[i]
			i++
			m.Height = to_int(args[i])
			i++
			m.Width = to_int(args[i])
			i++
			break
		}
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(m.Title, "title")
	Infobox(m)
}
func run_yesno(args []string) int {
	m := Yesno_config{Bgcolor: current_theme.Bgcolor, Boxcolor: current_theme.Boxcolor, Cursorcolor: current_theme.Cursorcolor, Border: current_theme.Border}
	for i := 1; i < len(args); i++ {
		if args[i] == "--bgcolor" {
			m.Bgcolor = "\033[1;48;2;" + opt_value(args, &i, "--bgcolor") + "m"
		} else if args[i] == "--boxcolor" {
			m.Boxcolor = "\033[1;48;2;" + opt_value(args, &i, "--boxcolor") + "m" + "\033[1;38;2;0;0;0m"
		} else if args[i] == "--cursorcolor" {
			m.Cursorcolor = "\033[1;48;2;" + opt_value(args, &i, "--cursorcolor") + "m"
		} else if args[i] == "--border" {
			m.Border = opt_value(args, &i, "--border")
		} else if args[i] == "--title" {
			m.Title = opt_value(args, &i, "--title")
		} else {
			need_args(args, i, 3)
			m.Message = args[i]
			i++
			m.Height = to_int(args[i])
			i++
			m.Width = to_int(args[i])
			i++
			break
		}
	}
	m.Message = i18n.TextCtx(m.Message, "message")
	m.Title = i18n.TextCtx(m.Title, "title")
	return Yesno(m)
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
		fmt.Fprint(os.Stdout, ret)
	case "--inputbox":
		ret := run_inputbox(args)
		fmt.Fprint(os.Stdout, ret)
	case "--passwordbox":
		ret := run_passwordbox(args)
		fmt.Fprint(os.Stdout, ret)
	case "--checklist":
		ret := run_checklist(args)
		fmt.Fprint(os.Stdout, ret)
	case "--radiolist":
		ret := run_radiolist(args)
		fmt.Fprint(os.Stdout, ret)
	case "--msgbox":
		run_msgbox(args)
	case "--infobox":
		run_infobox(args)
	case "--gauge":
		run_gauge(args)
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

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

	yoshinonerror "yoshinon/error"
	"yoshinon/help"
	i18n "yoshinon/i18n"
	"yoshinon/internal/dialogopt"
	"yoshinon/internal/runner"
	themes "yoshinon/theme"
	"yoshinon/version"
)

var Version_code = "1.2.0"
var Commit_id = ""
var current_theme themes.Theme

func Error(msg string) {
	yoshinonerror.Error(msg)
}

// to_int parses a decimal argument and exits on invalid input.
func to_int(s string) int {
	return runner.ToInt(s)
}

// need_args exits with a friendly error if fewer than n arguments are left.
func need_args(args []string, i int, n int) {
	runner.NeedArgs(args, i, n)
}

// opt_value consumes and returns the value of an option.
func opt_value(args []string, i *int, name string) string {
	*i = *i + 1
	if *i >= len(args) {
		Error(i18n.Tf(i18n.MsgMissingVal, name))
	}
	return args[*i]
}

// themeDefaults returns the common-option defaults taken from the active
// theme.  Box-specific flags still take precedence because they are parsed
// after these defaults.
func themeDefaults() dialogopt.Options {
	return dialogopt.Options{
		Bgcolor:             current_theme.Bgcolor,
		Boxcolor:            current_theme.Boxcolor,
		Cursorcolor:         current_theme.Cursorcolor,
		Helpbgcolor:         current_theme.Helpbgcolor,
		Helpcolor:           current_theme.Helpcolor,
		Scrollbarthumbcolor: current_theme.Scrollbarthumbcolor,
		Scrollbartrackcolor: current_theme.Scrollbartrackcolor,
		Border:              current_theme.Border,
	}
}

// reportError maps parser and dispatcher errors to localized messages and
// terminates the process with status 1.
func reportError(err error) {
	var missing *dialogopt.MissingValueError
	if errors.As(err, &missing) {
		Error(i18n.Tf(i18n.MsgMissingVal, missing.Option))
	}
	var unknownButton *dialogopt.UnknownButtonError
	if errors.As(err, &unknownButton) {
		Error(i18n.Tf(i18n.MsgUnknownButton, unknownButton.Value))
	}
	var invalid *dialogopt.InvalidValueError
	if errors.As(err, &invalid) {
		Error(i18n.Tf(i18n.MsgInvalidNum, invalid.Value))
	}
	var notBox *runner.NotBoxError
	if errors.As(err, &notBox) {
		help.Help()
		Error(i18n.Tf(i18n.MsgUnknownArg, notBox.Name))
	}
	Error(err.Error())
}

// load_theme resolves the theme selected with --theme or YOSHINON_THEME and
// removes theme-related global options from the argument list.  Themes are
// applied as defaults; box-specific flags still take precedence because the
// runner parses them after these defaults.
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

// runBox executes a single box through the runner.  These wrappers keep the
// per-box entry points available for in-process callers and tests; main()
// itself builds and runs a plan.
func runBox(box runner.Box, args []string) runner.Outcome {
	out, err := runner.RunArgs(box, args, themeDefaults())
	if err != nil {
		reportError(err)
	}
	return out
}

func run_gauge(args []string) {
	runBox(runner.BoxGauge, args)
}
func run_passwordbox(args []string) string {
	return runBox(runner.BoxPasswordbox, args).Result
}
func run_inputbox(args []string) string {
	return runBox(runner.BoxInputbox, args).Result
}
func run_menu(args []string) string {
	return runBox(runner.BoxMenu, args).Result
}
func run_radiolist(args []string) string {
	return runBox(runner.BoxRadiolist, args).Result
}
func run_checklist(args []string) string {
	return runBox(runner.BoxChecklist, args).Result
}
func run_msgbox(args []string) {
	runBox(runner.BoxMsgbox, args)
}
func run_infobox(args []string) {
	runBox(runner.BoxInfobox, args)
}
func run_textbox(args []string) {
	runBox(runner.BoxTextbox, args)
}
func run_form(args []string) string {
	return runBox(runner.BoxForm, args).Result
}
func run_fselect(args []string, dselect bool) string {
	box := runner.BoxFselect
	if dselect {
		box = runner.BoxDselect
	}
	return runBox(box, args).Result
}
func run_calendar(args []string) string {
	return runBox(runner.BoxCalendar, args).Result
}
func run_timebox(args []string) string {
	return runBox(runner.BoxTimebox, args).Result
}
func run_pause(args []string) {
	runBox(runner.BoxPause, args)
}
func run_progressbox(args []string) {
	runBox(runner.BoxProgressbox, args)
}
func run_yesno(args []string) int {
	return runBox(runner.BoxYesno, args).ExitCode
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
		help.Help()
		Error(i18n.T(i18n.MsgMissingArg))
		os.Exit(1)
	}
	switch args[0] {
	case "--version", "-v":
		version.Version(Version_code, version.Commit(Commit_id))
		return
	case "--help", "-h":
		help.Help()
		return
	case "-V":
		fmt.Print(Version_code)
		return
	}
	plan, err := runner.BuildPlan(args, themeDefaults())
	if err != nil {
		reportError(err)
	}
	code, err := runner.NewExecutor().Run(plan)
	if err != nil {
		Error(err.Error())
	}
	if code != 0 {
		os.Exit(code)
	}
}

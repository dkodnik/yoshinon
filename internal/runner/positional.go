// SPDX-License-Identifier: MIT

package runner

import (
	"errors"
	"strconv"
	"strings"

	yoshinonerror "yoshinon/error"
	"yoshinon/form"
	"yoshinon/i18n"
)

// Positional argument parsing is split from box execution so invalid shapes
// and numbers can be handled explicitly and fuzzed without touching the
// terminal.  The errors map back to the localized messages the runner printed
// before the parser was extracted.
var (
	errMissingArgs = errors.New("missing arguments")
	errMenuBroken  = errors.New("incomplete menu item")
	errListBroken  = errors.New("incomplete list item")
	errFormBroken  = errors.New("incomplete form item")
)

type invalidNumberError struct {
	value string
}

func (e *invalidNumberError) Error() string {
	return "invalid number: " + e.value
}

func parseNumber(value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, &invalidNumberError{value: value}
	}
	return n, nil
}

// exitArgError reports a positional parse error with the same localized text
// and exit status 1 as the original inline parsing code.
func exitArgError(err error) {
	if err == nil {
		return
	}
	var invalid *invalidNumberError
	switch {
	case errors.Is(err, errMissingArgs):
		yoshinonerror.Error(i18n.T(i18n.MsgMissingArgs))
	case errors.Is(err, errMenuBroken):
		yoshinonerror.Error(i18n.T(i18n.MsgMenuBroken))
	case errors.Is(err, errListBroken):
		yoshinonerror.Error(i18n.T(i18n.MsgListBroken))
	case errors.Is(err, errFormBroken):
		yoshinonerror.Error(i18n.T(i18n.MsgFormBroken))
	case errors.As(err, &invalid):
		yoshinonerror.Error(i18n.Tf(i18n.MsgInvalidNum, invalid.value))
	default:
		yoshinonerror.Error(err.Error())
	}
}

// listArgs is the parsed positional part shared by menu, radiolist and
// checklist.  status is used only by checklist/radiolist.
type listArgs struct {
	Message    string
	Height     int
	Width      int
	ListHeight int
	Tags       []string
	Items      []string
	Status     []int
	HelpTexts  []string
}

// parseListArgs parses "message height width listheight" followed by list
// rows.  baseStep is the minimum row width: one for menu rows (tag [help]) and
// two for checklist/radiolist rows (tag status [help]).  The item field is
// omitted when noItems is set; help is appended when itemHelp is set.
func parseListArgs(rest []string, baseStep int, noItems, itemHelp bool, broken error) (listArgs, error) {
	var out listArgs
	if len(rest) < 4 {
		return out, errMissingArgs
	}
	out.Message = rest[0]
	var err error
	if out.Height, err = parseNumber(rest[1]); err != nil {
		return listArgs{}, err
	}
	if out.Width, err = parseNumber(rest[2]); err != nil {
		return listArgs{}, err
	}
	if out.ListHeight, err = parseNumber(rest[3]); err != nil {
		return listArgs{}, err
	}
	list := rest[4:]
	step := baseStep
	if !noItems {
		step++
	}
	if itemHelp {
		step++
	}
	if len(list)%step != 0 {
		return listArgs{}, broken
	}
	count := len(list) / step
	out.Tags = make([]string, count)
	out.Items = make([]string, count)
	if baseStep >= 2 {
		out.Status = make([]int, count)
	}
	if itemHelp {
		out.HelpTexts = make([]string, count)
	}
	for j := 0; j < len(list); j += step {
		k := j / step
		p := j
		out.Tags[k] = list[p]
		p++
		if !noItems {
			out.Items[k] = list[p]
			p++
		}
		if baseStep >= 2 {
			if strings.EqualFold(list[p], "ON") {
				out.Status[k] = 1
			}
			p++
		}
		if itemHelp {
			out.HelpTexts[k] = list[p]
		}
	}
	return out, nil
}

// formArgs is the parsed positional part of --form.
type formArgs struct {
	Message    string
	Height     int
	Width      int
	FormHeight int
	Items      []form.FormItem
}

// parseFormArgs parses "message height width formheight" followed by
// 8-token fields (9 with --item-help).
func parseFormArgs(rest []string, itemHelp bool) (formArgs, error) {
	var out formArgs
	if len(rest) < 4 {
		return out, errMissingArgs
	}
	out.Message = rest[0]
	var err error
	if out.Height, err = parseNumber(rest[1]); err != nil {
		return formArgs{}, err
	}
	if out.Width, err = parseNumber(rest[2]); err != nil {
		return formArgs{}, err
	}
	if out.FormHeight, err = parseNumber(rest[3]); err != nil {
		return formArgs{}, err
	}
	fields := rest[4:]
	step := 8
	if itemHelp {
		step = 9
	}
	if len(fields)%step != 0 {
		return formArgs{}, errFormBroken
	}
	out.Items = make([]form.FormItem, len(fields)/step)
	for j := 0; j < len(fields); j += step {
		item := form.FormItem{
			Label: fields[j],
			Value: fields[j+3],
		}
		if item.LabelY, err = parseNumber(fields[j+1]); err != nil {
			return formArgs{}, err
		}
		if item.LabelX, err = parseNumber(fields[j+2]); err != nil {
			return formArgs{}, err
		}
		if item.ItemY, err = parseNumber(fields[j+4]); err != nil {
			return formArgs{}, err
		}
		if item.ItemX, err = parseNumber(fields[j+5]); err != nil {
			return formArgs{}, err
		}
		if item.FieldLen, err = parseNumber(fields[j+6]); err != nil {
			return formArgs{}, err
		}
		if item.InputLen, err = parseNumber(fields[j+7]); err != nil {
			return formArgs{}, err
		}
		if itemHelp {
			item.Help = fields[j+8]
		}
		out.Items[j/step] = item
	}
	return out, nil
}

// SPDX-License-Identifier: MIT

// Package runner owns box dispatch and plan execution.
//
// An invocation is one box with its parsed common options and positional
// arguments.  A plan is an ordered list of invocations parsed from a chained
// command line; a single-box command line produces a plan of one.
package runner

import (
	"fmt"
	"strings"

	"yoshinon/internal/dialogopt"
	"yoshinon/internal/result"
)

// Box identifies a dialog box type.
type Box int

const (
	BoxUnknown Box = iota
	BoxMsgbox
	BoxInfobox
	BoxYesno
	BoxInputbox
	BoxPasswordbox
	BoxMenu
	BoxChecklist
	BoxRadiolist
	BoxGauge
	BoxTextbox
	BoxForm
	BoxFselect
	BoxDselect
	BoxCalendar
	BoxTimebox
	BoxPause
	BoxProgressbox
)

var boxNames = map[Box]string{
	BoxMsgbox:      "--msgbox",
	BoxInfobox:     "--infobox",
	BoxYesno:       "--yesno",
	BoxInputbox:    "--inputbox",
	BoxPasswordbox: "--passwordbox",
	BoxMenu:        "--menu",
	BoxChecklist:   "--checklist",
	BoxRadiolist:   "--radiolist",
	BoxGauge:       "--gauge",
	BoxTextbox:     "--textbox",
	BoxForm:        "--form",
	BoxFselect:     "--fselect",
	BoxDselect:     "--dselect",
	BoxCalendar:    "--calendar",
	BoxTimebox:     "--timebox",
	BoxPause:       "--pause",
	BoxProgressbox: "--progressbox",
}

var boxAliases = map[string]Box{
	"--scrolltext": BoxTextbox,
}

// String returns the canonical command-line name of the box.
func (b Box) String() string {
	if name, ok := boxNames[b]; ok {
		return name
	}
	return "--unknown"
}

// ParseBox resolves a box option such as "--menu" to its Box value.
func ParseBox(name string) (Box, bool) {
	for box, boxName := range boxNames {
		if boxName == name {
			return box, true
		}
	}
	if box, ok := boxAliases[name]; ok {
		return box, true
	}
	return BoxUnknown, false
}

// NotBoxError reports an argument that is not a known box type.
type NotBoxError struct {
	Name string
}

func (e *NotBoxError) Error() string {
	if e.Name == "" {
		return "missing box type"
	}
	return fmt.Sprintf("unknown box type: %s", e.Name)
}

// Invocation is one box with its parsed options.  The result is buffered until
// the whole plan has run so that results can be written in plan order.
type Invocation struct {
	Box       Box
	Options   dialogopt.Options
	Args      []string
	AndWidget bool // preceded by --and-widget

	result   string
	exitCode int
}

// Result returns the buffered result of the invocation.
func (inv *Invocation) Result() string {
	return inv.result
}

// ExitCode returns the exit status produced by the invocation.
func (inv *Invocation) ExitCode() int {
	return inv.exitCode
}

// Plan is an ordered list of invocations.
type Plan struct {
	Invocations []Invocation
}

// Outcome is what a box produced: an optional result string and an exit code.
type Outcome struct {
	Result   string
	ExitCode int
}

// BoxFunc executes one invocation.
type BoxFunc func(Invocation) Outcome

// ParseInvocation parses a full argument list (box type first) into one
// invocation.
func ParseInvocation(args []string, defaults dialogopt.Options) (Invocation, error) {
	if len(args) == 0 {
		return Invocation{}, &NotBoxError{}
	}
	box, ok := ParseBox(args[0])
	if !ok {
		return Invocation{}, &NotBoxError{Name: args[0]}
	}
	return parseInvocation(box, args[1:], defaults)
}

func parseInvocation(box Box, args []string, defaults dialogopt.Options) (Invocation, error) {
	opts, rest, err := dialogopt.Parse(args, defaults)
	if err != nil {
		return Invocation{}, err
	}
	return Invocation{Box: box, Options: opts, Args: rest}, nil
}

// RunArgs parses the common options after the box name in args and executes a
// single invocation of box.  It is used by the legacy per-box entry points.
func RunArgs(box Box, args []string, defaults dialogopt.Options) (Outcome, error) {
	tail := []string(nil)
	if len(args) > 0 {
		tail = args[1:]
	}
	inv, err := parseInvocation(box, tail, defaults)
	if err != nil {
		return Outcome{}, err
	}
	return Execute(inv), nil
}

// BuildPlan parses a command line into an ordered chain of invocations.
//
// A box option starts a new invocation; --and-widget marks the next
// invocation.  Common options before or after a box (up to its positional
// arguments) apply only to that box; dialog resets them per widget, so the
// defaults are applied afresh to every invocation.  Like a single-box command,
// options that follow the positional arguments are data unless they are
// followed by another box or --and-widget.
func BuildPlan(args []string, defaults dialogopt.Options) (Plan, error) {
	if len(args) == 0 {
		return Plan{}, &NotBoxError{}
	}
	var plan Plan
	i := 0
	pendingAnd := false
	for i < len(args) {
		opts := defaults
		if opts.OutputFD == 0 {
			opts.OutputFD = 1
		}
		var box Box
		found := false
		for i < len(args) {
			if args[i] == "--and-widget" {
				pendingAnd = true
				i++
				continue
			}
			if b, ok := ParseBox(args[i]); ok {
				box = b
				found = true
				i++
				break
			}
			next, handled, err := dialogopt.Consume(args, i, &opts)
			if err != nil {
				return Plan{}, err
			}
			if !handled {
				return Plan{}, &NotBoxError{Name: args[i]}
			}
			i = next
		}
		if !found {
			return Plan{}, &NotBoxError{}
		}
		// Common options immediately after the box token.
		escaped := false
		for i < len(args) {
			if args[i] == "--and-widget" {
				break
			}
			if args[i] == "--" {
				escaped = true
				i++
				break
			}
			next, handled, err := dialogopt.Consume(args, i, &opts)
			if err != nil {
				return Plan{}, err
			}
			if !handled {
				break
			}
			i = next
		}
		var pos []string
		if escaped {
			// "--" ends option parsing: the rest belongs to this widget.
			pos = append(pos, args[i:]...)
			i = len(args)
		} else {
			for i < len(args) {
				if args[i] == "--and-widget" {
					break
				}
				if positionalComplete(box, len(pos)) && startsNextWidget(args, i, defaults) {
					break
				}
				pos = append(pos, args[i])
				i++
			}
		}
		plan.Invocations = append(plan.Invocations, Invocation{
			Box:       box,
			Options:   opts,
			Args:      pos,
			AndWidget: pendingAnd,
		})
		pendingAnd = false
	}
	return plan, nil
}

// minPositional returns how many positional arguments a box needs before a
// following box option can start the next widget.
func minPositional(box Box) int {
	switch box {
	case BoxProgressbox:
		return 2
	case BoxMenu, BoxChecklist, BoxRadiolist, BoxForm, BoxPause:
		return 4
	default:
		return 3
	}
}

func positionalComplete(box Box, count int) bool {
	return count >= minPositional(box)
}

// startsNextWidget reports whether args[i] begins another invocation: either a
// box option/--and-widget directly, or a run of common options that is followed
// by a box option.  A common option that is not followed by a box stays part of
// the current positional data, preserving single-box behavior.
func startsNextWidget(args []string, i int, defaults dialogopt.Options) bool {
	opts := defaults
	if opts.OutputFD == 0 {
		opts.OutputFD = 1
	}
	for i < len(args) {
		if args[i] == "--and-widget" {
			return true
		}
		if _, ok := ParseBox(args[i]); ok {
			return true
		}
		next, handled, err := dialogopt.Consume(args, i, &opts)
		if err != nil || !handled {
			return false
		}
		i = next
	}
	return false
}

// DefaultBoxes returns the production implementations of every box.
func DefaultBoxes() map[Box]BoxFunc {
	return map[Box]BoxFunc{
		BoxMsgbox:      runMsgbox,
		BoxInfobox:     runInfobox,
		BoxYesno:       runYesno,
		BoxInputbox:    runInputbox,
		BoxPasswordbox: runPasswordbox,
		BoxMenu:        runMenu,
		BoxChecklist:   runChecklist,
		BoxRadiolist:   runRadiolist,
		BoxGauge:       runGauge,
		BoxTextbox:     runTextbox,
		BoxForm:        runForm,
		BoxFselect:     runFselect,
		BoxDselect:     runDselect,
		BoxCalendar:    runCalendar,
		BoxTimebox:     runTimebox,
		BoxPause:       runPause,
		BoxProgressbox: runProgressbox,
	}
}

// Execute runs one invocation with the production box implementations.
func Execute(inv Invocation) Outcome {
	fn := DefaultBoxes()[inv.Box]
	if fn == nil {
		return Outcome{ExitCode: 1}
	}
	return fn(inv)
}

// Executor runs a plan and writes the buffered results in plan order.
type Executor struct {
	Boxes map[Box]BoxFunc
	Write func(fd int, s string) error
}

// NewExecutor returns an executor with the production boxes and writer.
func NewExecutor() *Executor {
	return &Executor{Boxes: DefaultBoxes(), Write: result.Write}
}

// Run executes the invocations in order, stopping according to the chaining
// rules: Esc/Ctrl+C (255) always stops, a non-zero status stops unless the next
// invocation was forced with --and-widget, and zero continues.  The exit
// status is the status of the last invocation that ran.
//
// Non-empty results of the invocations that ran are then written in plan order.
// Results that share an output descriptor are joined with --separate-widget
// (a tab by default), matching dialog's chained-widget output.  A widget with
// --separate-output provides its own separators, so no outer separator is
// inserted before it; widgets that produced no result contribute nothing.  A
// single result is written unchanged.
func (e *Executor) Run(plan Plan) (int, error) {
	if len(plan.Invocations) == 0 {
		return 0, nil
	}
	ran := 0
	lastCode := 0
	for i := range plan.Invocations {
		inv := &plan.Invocations[i]
		inv.result = ""
		inv.exitCode = 0
		if i > 0 {
			prev := plan.Invocations[i-1].exitCode
			if prev == 255 {
				break
			}
			if prev != 0 && !inv.AndWidget {
				break
			}
		}
		fn := e.Boxes[inv.Box]
		if fn == nil {
			return 0, fmt.Errorf("no runner for %s", inv.Box)
		}
		out := fn(*inv)
		inv.result = out.Result
		inv.exitCode = out.ExitCode
		lastCode = out.ExitCode
		ran++
	}
	separator := "\t"
	for i := 0; i < ran; i++ {
		opts := plan.Invocations[i].Options
		if opts.SeparateWidgetSet || opts.SeparateWidget != "" {
			separator = opts.SeparateWidget
		}
	}
	type outputGroup struct {
		fd  int
		buf strings.Builder
	}
	var groups []*outputGroup
	byFD := map[int]*outputGroup{}
	for i := 0; i < ran; i++ {
		inv := &plan.Invocations[i]
		if inv.result == "" {
			continue
		}
		group := byFD[inv.Options.OutputFD]
		if group == nil {
			group = &outputGroup{fd: inv.Options.OutputFD}
			byFD[inv.Options.OutputFD] = group
			groups = append(groups, group)
		}
		if group.buf.Len() > 0 && !inv.Options.SeparateOutput {
			group.buf.WriteString(separator)
		}
		group.buf.WriteString(inv.result)
	}
	if e.Write == nil {
		return lastCode, nil
	}
	for _, group := range groups {
		if err := e.Write(group.fd, group.buf.String()); err != nil {
			return 0, err
		}
	}
	return lastCode, nil
}

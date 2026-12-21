// SPDX-License-Identifier: MIT

// Package runner owns box dispatch and plan execution.
//
// An invocation is one box with its parsed common options and positional
// arguments.  A plan is an ordered list of invocations; today every command
// line produces a plan with a single invocation, which is the foundation for
// dialog-style widget chaining.
package runner

import (
	"fmt"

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
	Box     Box
	Options dialogopt.Options
	Args    []string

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

// BuildPlan turns a command line into a plan.  Stage 3.1 always produces a
// plan with one invocation; later stages add chained invocations here.
func BuildPlan(args []string, defaults dialogopt.Options) (Plan, error) {
	inv, err := ParseInvocation(args, defaults)
	if err != nil {
		return Plan{}, err
	}
	return Plan{Invocations: []Invocation{inv}}, nil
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

// Run executes every invocation in order, then writes the non-empty results in
// the same order.  The exit status is the status of the last invocation.
func (e *Executor) Run(plan Plan) (int, error) {
	if len(plan.Invocations) == 0 {
		return 0, nil
	}
	for i := range plan.Invocations {
		inv := &plan.Invocations[i]
		fn := e.Boxes[inv.Box]
		if fn == nil {
			return 0, fmt.Errorf("no runner for %s", inv.Box)
		}
		out := fn(*inv)
		inv.result = out.Result
		inv.exitCode = out.ExitCode
	}
	for i := range plan.Invocations {
		inv := &plan.Invocations[i]
		if inv.result == "" {
			continue
		}
		if e.Write == nil {
			continue
		}
		if err := e.Write(inv.Options.OutputFD, inv.result); err != nil {
			return 0, err
		}
	}
	return plan.Invocations[len(plan.Invocations)-1].exitCode, nil
}

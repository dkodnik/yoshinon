// SPDX-License-Identifier: MIT
package runner

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"yoshinon/internal/dialogopt"
)

func TestParseBoxNamesAndAlias(t *testing.T) {
	cases := []struct {
		name string
		want Box
	}{
		{"--msgbox", BoxMsgbox},
		{"--infobox", BoxInfobox},
		{"--yesno", BoxYesno},
		{"--inputbox", BoxInputbox},
		{"--passwordbox", BoxPasswordbox},
		{"--menu", BoxMenu},
		{"--checklist", BoxChecklist},
		{"--radiolist", BoxRadiolist},
		{"--gauge", BoxGauge},
		{"--textbox", BoxTextbox},
		{"--scrolltext", BoxTextbox},
		{"--form", BoxForm},
		{"--fselect", BoxFselect},
		{"--dselect", BoxDselect},
		{"--calendar", BoxCalendar},
		{"--timebox", BoxTimebox},
		{"--pause", BoxPause},
		{"--progressbox", BoxProgressbox},
	}
	for _, tc := range cases {
		got, ok := ParseBox(tc.name)
		if !ok {
			t.Errorf("ParseBox(%q) not recognized", tc.name)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseBox(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
	if got := (BoxTextbox).String(); got != "--textbox" {
		t.Errorf("BoxTextbox.String() = %q, want --textbox", got)
	}
	if _, ok := ParseBox("--not-a-box"); ok {
		t.Error("ParseBox accepted an unknown option")
	}
}

func TestBuildPlanSingleInvocation(t *testing.T) {
	defaults := dialogopt.Options{Bgcolor: "theme-bg", Border: "thin"}
	plan, err := BuildPlan([]string{
		"--menu", "--title", "Pick", "--output-fd", "4", "Choose", "10", "40", "3", "a", "Alpha", "b", "Bravo", "c", "Charlie",
	}, defaults)
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	if len(plan.Invocations) != 1 {
		t.Fatalf("len(Invocations) = %d, want 1", len(plan.Invocations))
	}
	inv := plan.Invocations[0]
	if inv.Box != BoxMenu {
		t.Errorf("Box = %v, want %v", inv.Box, BoxMenu)
	}
	if inv.Options.Title != "Pick" {
		t.Errorf("Title = %q, want Pick", inv.Options.Title)
	}
	if inv.Options.OutputFD != 4 {
		t.Errorf("OutputFD = %d, want 4", inv.Options.OutputFD)
	}
	if inv.Options.Bgcolor != "theme-bg" || inv.Options.Border != "thin" {
		t.Errorf("defaults not applied: %+v", inv.Options)
	}
	wantArgs := []string{"Choose", "10", "40", "3", "a", "Alpha", "b", "Bravo", "c", "Charlie"}
	if !reflect.DeepEqual(inv.Args, wantArgs) {
		t.Errorf("Args = %q, want %q", inv.Args, wantArgs)
	}
	if got := inv.Result(); got != "" {
		t.Errorf("Result before execution = %q, want empty", got)
	}
	if got := inv.ExitCode(); got != 0 {
		t.Errorf("ExitCode before execution = %d, want 0", got)
	}
}

func TestBuildPlanStopsOptionsAtFirstPositional(t *testing.T) {
	plan, err := BuildPlan([]string{"--msgbox", "hello", "8", "40", "--title", "data"}, dialogopt.Options{})
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	inv := plan.Invocations[0]
	if inv.Options.Title != "" {
		t.Errorf("Title = %q, want empty (option after positional must be data)", inv.Options.Title)
	}
	want := []string{"hello", "8", "40", "--title", "data"}
	if !reflect.DeepEqual(inv.Args, want) {
		t.Errorf("Args = %q, want %q", inv.Args, want)
	}
}

func TestBuildPlanAlias(t *testing.T) {
	plan, err := BuildPlan([]string{"--scrolltext", "file.txt", "10", "40"}, dialogopt.Options{})
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	if plan.Invocations[0].Box != BoxTextbox {
		t.Errorf("Box = %v, want BoxTextbox", plan.Invocations[0].Box)
	}
}

func TestBuildPlanErrors(t *testing.T) {
	t.Run("missing box", func(t *testing.T) {
		_, err := BuildPlan(nil, dialogopt.Options{})
		var notBox *NotBoxError
		if !errors.As(err, &notBox) || notBox.Name != "" {
			t.Fatalf("err = %v, want NotBoxError with empty name", err)
		}
	})
	t.Run("unknown box", func(t *testing.T) {
		_, err := BuildPlan([]string{"--nope"}, dialogopt.Options{})
		var notBox *NotBoxError
		if !errors.As(err, &notBox) || notBox.Name != "--nope" {
			t.Fatalf("err = %v, want NotBoxError for --nope", err)
		}
		if !strings.Contains(notBox.Error(), "--nope") {
			t.Errorf("error text %q does not name the option", notBox.Error())
		}
	})
	t.Run("missing option value", func(t *testing.T) {
		_, err := BuildPlan([]string{"--msgbox", "--title"}, dialogopt.Options{})
		var missing *dialogopt.MissingValueError
		if !errors.As(err, &missing) || missing.Option != "--title" {
			t.Fatalf("err = %v, want MissingValueError for --title", err)
		}
	})
	t.Run("invalid option value", func(t *testing.T) {
		_, err := BuildPlan([]string{"--menu", "--timeout", "soon", "Pick", "10", "40", "3"}, dialogopt.Options{})
		var invalid *dialogopt.InvalidValueError
		if !errors.As(err, &invalid) || invalid.Value != "soon" {
			t.Fatalf("err = %v, want InvalidValueError for soon", err)
		}
	})
}

func TestRunArgsParseError(t *testing.T) {
	_, err := RunArgs(BoxMsgbox, []string{"--msgbox", "--title"}, dialogopt.Options{})
	var missing *dialogopt.MissingValueError
	if !errors.As(err, &missing) || missing.Option != "--title" {
		t.Fatalf("err = %v, want MissingValueError for --title", err)
	}
}

func TestExecutorRunsThenWritesInPlanOrder(t *testing.T) {
	var events []string
	boxes := map[Box]BoxFunc{
		BoxMsgbox: func(inv Invocation) Outcome {
			events = append(events, "run:"+inv.Box.String())
			return Outcome{Result: "first", ExitCode: 0}
		},
		BoxMenu: func(inv Invocation) Outcome {
			events = append(events, "run:"+inv.Box.String())
			return Outcome{Result: "second", ExitCode: 3}
		},
		BoxYesno: func(inv Invocation) Outcome {
			events = append(events, "run:"+inv.Box.String())
			return Outcome{Result: "", ExitCode: 1}
		},
	}
	ex := &Executor{
		Boxes: boxes,
		Write: func(fd int, s string) error {
			events = append(events, "write:"+s)
			return nil
		},
	}
	plan := Plan{Invocations: []Invocation{
		{Box: BoxMsgbox, Options: dialogopt.Options{OutputFD: 1}},
		{Box: BoxMenu, Options: dialogopt.Options{OutputFD: 7}},
		{Box: BoxYesno, Options: dialogopt.Options{OutputFD: 1}},
	}}
	code, err := ex.Run(plan)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if code != 1 {
		t.Errorf("exit code = %d, want 1 (last invocation)", code)
	}
	wantEvents := []string{
		"run:--msgbox",
		"run:--menu",
		"run:--yesno",
		"write:first",
		"write:second",
	}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Errorf("events = %q, want %q", events, wantEvents)
	}
	if got := plan.Invocations[0].Result(); got != "first" {
		t.Errorf("invocation 0 result = %q, want first", got)
	}
	if got := plan.Invocations[1].Result(); got != "second" {
		t.Errorf("invocation 1 result = %q, want second", got)
	}
	if got := plan.Invocations[1].ExitCode(); got != 3 {
		t.Errorf("invocation 1 exit = %d, want 3", got)
	}
	if got := plan.Invocations[2].Result(); got != "" {
		t.Errorf("invocation 2 result = %q, want empty", got)
	}
}

func TestExecutorWritesToEachInvocationOutputFD(t *testing.T) {
	var writes []struct {
		fd  int
		str string
	}
	boxes := map[Box]BoxFunc{
		BoxMsgbox: func(Invocation) Outcome { return Outcome{Result: "one"} },
		BoxMenu:   func(Invocation) Outcome { return Outcome{Result: "two"} },
		BoxForm:   func(Invocation) Outcome { return Outcome{Result: "three"} },
	}
	ex := &Executor{
		Boxes: boxes,
		Write: func(fd int, s string) error {
			writes = append(writes, struct {
				fd  int
				str string
			}{fd, s})
			return nil
		},
	}
	plan := Plan{Invocations: []Invocation{
		{Box: BoxForm, Options: dialogopt.Options{OutputFD: 9}},
		{Box: BoxMsgbox, Options: dialogopt.Options{OutputFD: 3}},
		{Box: BoxMenu, Options: dialogopt.Options{OutputFD: 3}},
	}}
	if _, err := ex.Run(plan); err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := []struct {
		fd  int
		str string
	}{{9, "three"}, {3, "one"}, {3, "two"}}
	if !reflect.DeepEqual(writes, want) {
		t.Errorf("writes = %+v, want %+v", writes, want)
	}
}

func TestExecutorMissingBoxAndWriteError(t *testing.T) {
	t.Run("missing box function", func(t *testing.T) {
		ex := &Executor{Boxes: map[Box]BoxFunc{}}
		plan := Plan{Invocations: []Invocation{{Box: BoxMenu}}}
		if _, err := ex.Run(plan); err == nil {
			t.Fatal("Run succeeded without a box function")
		}
	})
	t.Run("write error", func(t *testing.T) {
		ex := &Executor{
			Boxes: map[Box]BoxFunc{
				BoxMenu: func(Invocation) Outcome { return Outcome{Result: "x"} },
			},
			Write: func(int, string) error { return errors.New("write failed") },
		}
		plan := Plan{Invocations: []Invocation{{Box: BoxMenu}}}
		if _, err := ex.Run(plan); err == nil || err.Error() != "write failed" {
			t.Fatalf("err = %v, want write failed", err)
		}
	})
}

func TestExecutorEmptyPlan(t *testing.T) {
	ex := &Executor{}
	code, err := ex.Run(Plan{})
	if err != nil || code != 0 {
		t.Errorf("Run(empty) = (%d, %v), want (0, nil)", code, err)
	}
}

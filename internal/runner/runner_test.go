// SPDX-License-Identifier: MIT
package runner

import (
	"errors"
	"reflect"
	"strconv"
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

func TestBuildPlanAndWidgetChain(t *testing.T) {
	defaults := dialogopt.Options{Border: "thin", Bgcolor: "theme-bg"}
	plan, err := BuildPlan([]string{
		"--msgbox", "--title", "First", "--border", "double", "hello", "8", "40",
		"--and-widget", "--title", "Second", "--defaultno", "--yesno", "continue?", "8", "40",
	}, defaults)
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	if len(plan.Invocations) != 2 {
		t.Fatalf("len(Invocations) = %d, want 2", len(plan.Invocations))
	}
	first := plan.Invocations[0]
	if first.Box != BoxMsgbox || first.AndWidget {
		t.Errorf("first = %+v, want msgbox without --and-widget", first)
	}
	if first.Options.Title != "First" || first.Options.Border != "double" || first.Options.Bgcolor != "theme-bg" {
		t.Errorf("first options = %+v", first.Options)
	}
	if !reflect.DeepEqual(first.Args, []string{"hello", "8", "40"}) {
		t.Errorf("first args = %q", first.Args)
	}
	second := plan.Invocations[1]
	if second.Box != BoxYesno || !second.AndWidget {
		t.Errorf("second = %+v, want forced yesno", second)
	}
	// Options must not leak from the first widget, and defaults must be
	// applied afresh to the second.
	if second.Options.Title != "Second" || second.Options.Border != "thin" || second.Options.Bgcolor != "theme-bg" {
		t.Errorf("second options = %+v", second.Options)
	}
	if !second.Options.DefaultNo {
		t.Error("second widget lost --defaultno")
	}
	if !reflect.DeepEqual(second.Args, []string{"continue?", "8", "40"}) {
		t.Errorf("second args = %q", second.Args)
	}
}

func TestBuildPlanAdjacentWidgetsAndOptionsBeforeBox(t *testing.T) {
	plan, err := BuildPlan([]string{
		"--title", "First", "--msgbox", "hello", "8", "40",
		"--title", "Second", "--yesno", "continue?", "8", "40",
	}, dialogopt.Options{})
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	if len(plan.Invocations) != 2 {
		t.Fatalf("len(Invocations) = %d, want 2", len(plan.Invocations))
	}
	if plan.Invocations[0].Options.Title != "First" {
		t.Errorf("first title = %q, want First", plan.Invocations[0].Options.Title)
	}
	if plan.Invocations[1].Options.Title != "Second" {
		t.Errorf("second title = %q, want Second", plan.Invocations[1].Options.Title)
	}
	if plan.Invocations[1].AndWidget {
		t.Error("adjacent widget without --and-widget must not be forced")
	}
}

func TestBuildPlanEscapeStopsChaining(t *testing.T) {
	plan, err := BuildPlan([]string{"--msgbox", "--", "--yesno", "8", "40"}, dialogopt.Options{})
	if err != nil {
		t.Fatalf("BuildPlan: %v", err)
	}
	if len(plan.Invocations) != 1 {
		t.Fatalf("len(Invocations) = %d, want 1", len(plan.Invocations))
	}
	if !reflect.DeepEqual(plan.Invocations[0].Args, []string{"--yesno", "8", "40"}) {
		t.Errorf("Args = %q", plan.Invocations[0].Args)
	}
}

func TestBuildPlanTrailingAndWidgetError(t *testing.T) {
	_, err := BuildPlan([]string{"--msgbox", "hello", "8", "40", "--and-widget"}, dialogopt.Options{})
	var notBox *NotBoxError
	if !errors.As(err, &notBox) {
		t.Fatalf("err = %v, want NotBoxError", err)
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
		// BoxMenu exits 3; --and-widget forces the next widget to run anyway.
		{Box: BoxYesno, Options: dialogopt.Options{OutputFD: 1}, AndWidget: true},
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
	}{{9, "three"}, {3, "one\ttwo"}}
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

func runExecutorChain(t *testing.T, codes []int, andWidget []bool) (ran []int, writes []string, exitCode int) {
	t.Helper()
	boxes := map[Box]BoxFunc{}
	for i, code := range codes {
		box := Box(100 + i)
		exitCode := code
		boxes[box] = func(inv Invocation) Outcome {
			index := int(inv.Box) - 100
			ran = append(ran, index)
			result := ""
			if exitCode == 0 {
				result = "box" + strconv.Itoa(index)
			}
			return Outcome{Result: result, ExitCode: exitCode}
		}
	}
	plan := Plan{}
	for i, code := range codes {
		_ = code
		inv := Invocation{Box: Box(100 + i), Options: dialogopt.Options{OutputFD: 1}}
		if i > 0 && i < len(andWidget) {
			inv.AndWidget = andWidget[i]
		}
		plan.Invocations = append(plan.Invocations, inv)
	}
	ex := &Executor{
		Boxes: boxes,
		Write: func(fd int, s string) error {
			writes = append(writes, s)
			return nil
		},
	}
	code, err := ex.Run(plan)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return ran, writes, code
}

func TestExecutorChainingRules(t *testing.T) {
	tests := []struct {
		name      string
		codes     []int
		andWidget []bool
		wantRan   []int
		wantWrite []string
		wantCode  int
	}{
		{
			name:      "zero continues adjacent widgets",
			codes:     []int{0, 0, 0},
			andWidget: []bool{false, false, false},
			wantRan:   []int{0, 1, 2},
			wantWrite: []string{"box0\tbox1\tbox2"},
			wantCode:  0,
		},
		{
			name:      "cancel stops adjacent chain",
			codes:     []int{0, 1, 0},
			andWidget: []bool{false, false, false},
			wantRan:   []int{0, 1},
			wantWrite: []string{"box0"},
			wantCode:  1,
		},
		{
			name:      "and-widget forces next after cancel",
			codes:     []int{0, 1, 0},
			andWidget: []bool{false, false, true},
			wantRan:   []int{0, 1, 2},
			wantWrite: []string{"box0\tbox2"},
			wantCode:  0,
		},
		{
			name:      "forced widget can be the last status",
			codes:     []int{0, 1},
			andWidget: []bool{false, true},
			wantRan:   []int{0, 1},
			wantWrite: []string{"box0"},
			wantCode:  1,
		},
		{
			name:      "esc stops even with and-widget",
			codes:     []int{0, 255, 0},
			andWidget: []bool{false, true, true},
			wantRan:   []int{0, 1},
			wantWrite: []string{"box0"},
			wantCode:  255,
		},
		{
			name:      "esc first emits nothing",
			codes:     []int{255, 0},
			andWidget: []bool{false, true},
			wantRan:   []int{0},
			wantWrite: nil,
			wantCode:  255,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ran, writes, code := runExecutorChain(t, test.codes, test.andWidget)
			if !reflect.DeepEqual(ran, test.wantRan) {
				t.Errorf("ran = %v, want %v", ran, test.wantRan)
			}
			if !reflect.DeepEqual(writes, test.wantWrite) {
				t.Errorf("writes = %q, want %q", writes, test.wantWrite)
			}
			if code != test.wantCode {
				t.Errorf("exit code = %d, want %d", code, test.wantCode)
			}
		})
	}
}

func runExecutorResults(t *testing.T, invocations []Invocation, results []string) []string {
	t.Helper()
	if len(invocations) != len(results) {
		t.Fatalf("len(invocations) = %d, len(results) = %d", len(invocations), len(results))
	}
	boxes := map[Box]BoxFunc{}
	for i := range invocations {
		index := i
		box := Box(200 + i)
		invocations[i].Box = box
		boxes[box] = func(Invocation) Outcome {
			return Outcome{Result: results[index]}
		}
	}
	var writes []string
	ex := &Executor{
		Boxes: boxes,
		Write: func(fd int, s string) error {
			writes = append(writes, s)
			return nil
		},
	}
	if _, err := ex.Run(Plan{Invocations: invocations}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	return writes
}

func TestExecutorSeparateWidgetJoining(t *testing.T) {
	plain := func() Invocation {
		return Invocation{Options: dialogopt.Options{OutputFD: 1}}
	}
	withSeparator := func(separator string) Invocation {
		return Invocation{Options: dialogopt.Options{
			OutputFD:          1,
			SeparateWidget:    separator,
			SeparateWidgetSet: true,
		}}
	}
	separateOutput := func() Invocation {
		return Invocation{Options: dialogopt.Options{OutputFD: 1, SeparateOutput: true}}
	}
	tests := []struct {
		name    string
		invs    []Invocation
		results []string
		want    []string
	}{
		{
			name:    "default tab between chained results",
			invs:    []Invocation{plain(), plain()},
			results: []string{"one", "two"},
			want:    []string{"one\ttwo"},
		},
		{
			name:    "custom separator",
			invs:    []Invocation{withSeparator("|"), plain()},
			results: []string{"one", "two"},
			want:    []string{"one|two"},
		},
		{
			name:    "last separator wins",
			invs:    []Invocation{withSeparator("|"), withSeparator("#")},
			results: []string{"one", "two"},
			want:    []string{"one#two"},
		},
		{
			name:    "explicit empty separator",
			invs:    []Invocation{withSeparator(""), plain()},
			results: []string{"one", "two"},
			want:    []string{"onetwo"},
		},
		{
			name:    "single invocation is unchanged",
			invs:    []Invocation{withSeparator("|")},
			results: []string{"one"},
			want:    []string{"one"},
		},
		{
			name:    "empty results contribute nothing",
			invs:    []Invocation{plain(), plain(), plain()},
			results: []string{"one", "", "three"},
			want:    []string{"one\tthree"},
		},
		{
			name:    "separate output checklist then input",
			invs:    []Invocation{separateOutput(), plain()},
			results: []string{"a\nb\n", "hello"},
			want:    []string{"a\nb\n\thello"},
		},
		{
			name:    "input then separate output checklist",
			invs:    []Invocation{plain(), separateOutput()},
			results: []string{"hello", "a\nb\n"},
			want:    []string{"helloa\nb\n"},
		},
		{
			name:    "two separate output checklists",
			invs:    []Invocation{separateOutput(), separateOutput()},
			results: []string{"a\nb\n", "c\nd\n"},
			want:    []string{"a\nb\nc\nd\n"},
		},
		{
			name:    "output separator does not suppress widget separator",
			invs:    []Invocation{plain(), plain()},
			results: []string{"a,b", "c,d"},
			want:    []string{"a,b\tc,d"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := runExecutorResults(t, test.invs, test.results)
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("writes = %q, want %q", got, test.want)
			}
		})
	}
}

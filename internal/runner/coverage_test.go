// SPDX-License-Identifier: MIT
package runner

import (
	"testing"

	"yoshinon/internal/dialogopt"
)

func TestPositionalParseErrors(t *testing.T) {
	if got := (&invalidNumberError{value: "abc"}).Error(); got != "invalid number: abc" {
		t.Errorf("invalidNumberError.Error() = %q", got)
	}
	if _, err := parseListArgs([]string{"Pick", "10", "40", "bad"}, 1, false, false, errMenuBroken); err == nil {
		t.Error("parseListArgs accepted non-numeric list height")
	}

	base := []string{"Fill", "12", "50", "3", "Name:", "1", "1", "Alice", "1", "10", "8", "8"}
	for _, idx := range []int{1, 2, 3, 5, 6, 8, 9, 10, 11} {
		args := append([]string(nil), base...)
		args[idx] = "bad"
		if _, err := parseFormArgs(args, false); err == nil {
			t.Errorf("parseFormArgs accepted invalid number at index %d", idx)
		}
	}
}

func TestBuildPlanRemainingBranches(t *testing.T) {
	if _, err := BuildPlan([]string{"--title"}, dialogopt.Options{}); err == nil {
		t.Error("BuildPlan accepted --title without a value before a box")
	}

	plan, err := BuildPlan([]string{"--msgbox", "--and-widget", "--yesno", "q", "8", "40"}, dialogopt.Options{})
	if err != nil {
		t.Fatalf("BuildPlan immediate --and-widget: %v", err)
	}
	if len(plan.Invocations) != 2 || !plan.Invocations[1].AndWidget {
		t.Errorf("immediate --and-widget plan = %+v", plan.Invocations)
	}

	plan, err = BuildPlan([]string{
		"--msgbox", "hi", "8", "40", "--title", "T", "--and-widget",
		"--yesno", "q", "8", "40",
	}, dialogopt.Options{})
	if err != nil {
		t.Fatalf("BuildPlan options before --and-widget: %v", err)
	}
	if len(plan.Invocations) != 2 || !plan.Invocations[1].AndWidget {
		t.Errorf("options before --and-widget plan = %+v", plan.Invocations)
	}

	if got := minPositional(BoxProgressbox); got != 2 {
		t.Errorf("minPositional(BoxProgressbox) = %d, want 2", got)
	}
}

func TestRunArgsSuccessAndNilExecutorWriter(t *testing.T) {
	out, err := RunArgs(Box(9999), nil, dialogopt.Options{})
	if err != nil {
		t.Fatalf("RunArgs unknown box: %v", err)
	}
	if out.ExitCode != 1 {
		t.Errorf("RunArgs unknown box exit code = %d, want 1", out.ExitCode)
	}

	ex := &Executor{Boxes: map[Box]BoxFunc{
		BoxMsgbox: func(Invocation) Outcome { return Outcome{Result: "result", ExitCode: 0} },
	}}
	code, err := ex.Run(Plan{Invocations: []Invocation{{Box: BoxMsgbox}}})
	if err != nil || code != 0 {
		t.Errorf("Executor.Run nil writer = (%d, %v)", code, err)
	}
}

func TestRunMenuHelpTextsTabCorrection(t *testing.T) {
	got := runBoxPTY(t, Invocation{
		Box:     BoxMenu,
		Options: dialogopt.Options{TabCorrect: true, ItemHelp: true},
		Args:    []string{"Pick", "12", "50", "4", "a", "Alpha", "help\ttext"},
	}, "\r")
	if got.ExitCode != 0 || got.Result != "a" {
		t.Errorf("menu item-help tab correction = %+v", got)
	}
}

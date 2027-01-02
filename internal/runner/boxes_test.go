// SPDX-License-Identifier: MIT
package runner

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yoshinon/internal/dialogopt"
	"yoshinon/internal/result"
	"yoshinon/internal/testutil"
)

func runBoxPTY(t *testing.T, inv Invocation, input string) Outcome {
	t.Helper()
	var got Outcome
	testutil.RunWithPTY(t, 30, 100, input, func() {
		got = Execute(inv)
	})
	return got
}

func TestBoxHelpers(t *testing.T) {
	if got := ToInt("42"); got != 42 {
		t.Errorf("ToInt(42) = %d", got)
	}
	if got := ToInt("-7"); got != -7 {
		t.Errorf("ToInt(-7) = %d", got)
	}
	NeedArgs([]string{"a", "b"}, 1, 1)
	if got := correctTabs(false, "a\tb"); got != "a\tb" {
		t.Errorf("correctTabs disabled = %q", got)
	}
	if got := correctTabs(true, "a\tb"); got != "a b" {
		t.Errorf("correctTabs enabled = %q", got)
	}
	if file, closeFn := boxInput(dialogopt.Options{}); file != nil {
		t.Errorf("boxInput without InputFD = %v", file)
	} else {
		closeFn()
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if _, err := io.WriteString(writer, "hello"); err != nil {
		t.Fatal(err)
	}
	_ = writer.Close()
	file, closeFn := boxInput(dialogopt.Options{InputFDSet: true, InputFD: int(reader.Fd())})
	if file == nil {
		t.Fatal("boxInput with InputFD returned nil")
	}
	data, err := io.ReadAll(file)
	closeFn()
	if err != nil || string(data) != "hello" {
		t.Errorf("boxInput duplicate = %q, %v", data, err)
	}
}

func TestRunInputAndPasswordBoxes(t *testing.T) {
	base := dialogopt.Options{TabCorrect: true}
	if got := runBoxPTY(t, Invocation{Box: BoxInputbox, Options: base, Args: []string{"Enter\tvalue", "10", "40", "init"}}, "hi\r"); got.ExitCode != 0 || got.Result != "inithi" {
		t.Errorf("inputbox result = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{Box: BoxInputbox, Options: base, Args: []string{"Enter value", "10", "40"}}, "\x1b"); got.ExitCode != 255 {
		t.Errorf("inputbox esc = %+v", got)
	}
	extra := dialogopt.Options{ExtraButton: true, DefaultButton: "extra"}
	if got := runBoxPTY(t, Invocation{Box: BoxInputbox, Options: extra, Args: []string{"Enter", "10", "40", "v"}}, "\r"); got.ExitCode != 3 || got.Result != "v" {
		t.Errorf("inputbox extra = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{Box: BoxPasswordbox, Options: base, Args: []string{"Password\tvalue", "10", "40"}}, "pw\r"); got.ExitCode != 0 || got.Result != "pw" {
		t.Errorf("passwordbox result = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{Box: BoxPasswordbox, Args: []string{"Password", "10", "40"}}, "\x1b"); got.ExitCode != 255 {
		t.Errorf("passwordbox esc = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{Box: BoxPasswordbox, Options: extra, Args: []string{"Password", "10", "40"}}, "\r"); got.ExitCode != 3 {
		t.Errorf("passwordbox extra = %+v", got)
	}
}

func TestRunMenuWidgets(t *testing.T) {
	menuInv := Invocation{
		Box:  BoxMenu,
		Args: []string{"Pick", "12", "50", "4", "a", "Alpha", "b", "Bravo"},
	}
	if got := runBoxPTY(t, menuInv, "j\r"); got.ExitCode != 0 || got.Result != "b" {
		t.Errorf("menu result = %+v", got)
	}
	got := runBoxPTY(t, Invocation{
		Box:     BoxMenu,
		Options: dialogopt.Options{HelpButton: true, DefaultButton: "help"},
		Args:    []string{"Pick", "12", "50", "4", "a", "Alpha"},
	}, "\r")
	if got.ExitCode != 2 || got.Result != "HELP a" {
		t.Errorf("menu help = %+v", got)
	}
	got = runBoxPTY(t, Invocation{
		Box:     BoxMenu,
		Options: dialogopt.Options{ExtraButton: true, DefaultButton: "extra"},
		Args:    []string{"Pick", "12", "50", "4", "a", "Alpha"},
	}, "\r")
	if got.ExitCode != 3 || got.Result != "a" {
		t.Errorf("menu extra = %+v", got)
	}
	got = runBoxPTY(t, menuInv, "\x1b")
	if got.ExitCode != 255 {
		t.Errorf("menu esc = %+v", got)
	}

	radioInv := Invocation{
		Box:  BoxRadiolist,
		Args: []string{"Pick", "12", "50", "4", "a", "Alpha", "ON", "b", "Bravo", "OFF"},
	}
	if got := runBoxPTY(t, radioInv, "\r"); got.ExitCode != 0 || got.Result != "a" {
		t.Errorf("radiolist result = %+v", got)
	}
	for _, status := range []bool{false, true} {
		got = runBoxPTY(t, Invocation{
			Box: BoxRadiolist,
			Options: dialogopt.Options{
				HelpButton: true, DefaultButton: "help", HelpStatus: status, ItemHelp: true,
			},
			Args: []string{"Pick", "12", "50", "4", "a", "Alpha", "ON", "Hint A", "b", "Bravo", "OFF", "Hint B"},
		}, "\r")
		if got.ExitCode != 2 {
			t.Errorf("radiolist help status=%v = %+v", status, got)
		}
		if status && !strings.Contains(got.Result, "HELP") {
			t.Errorf("radiolist help status result = %q", got.Result)
		}
	}
	if got := runBoxPTY(t, radioInv, "\x1b"); got.ExitCode != 255 {
		t.Errorf("radiolist esc = %+v", got)
	}

	checkInv := Invocation{
		Box:  BoxChecklist,
		Args: []string{"Pick", "12", "50", "4", "a", "Alpha", "ON", "b", "Bravo", "OFF"},
	}
	if got := runBoxPTY(t, checkInv, "\r"); got.ExitCode != 0 || got.Result != "a" {
		t.Errorf("checklist result = %+v", got)
	}
	for _, status := range []bool{false, true} {
		got = runBoxPTY(t, Invocation{
			Box: BoxChecklist,
			Options: dialogopt.Options{
				HelpButton: true, DefaultButton: "help", HelpStatus: status, ItemHelp: true,
			},
			Args: []string{"Pick", "12", "50", "4", "a", "Alpha", "ON", "Hint A", "b", "Bravo", "OFF", "Hint B"},
		}, "\r")
		if got.ExitCode != 2 {
			t.Errorf("checklist help status=%v = %+v", status, got)
		}
	}
	// Help with no selected values covers the empty-tag branch.
	got = runBoxPTY(t, Invocation{
		Box:     BoxChecklist,
		Options: dialogopt.Options{HelpButton: true, DefaultButton: "help"},
		Args:    []string{"Pick", "12", "50", "4", "a", "Alpha", "OFF"},
	}, "\r")
	if got.ExitCode != 2 {
		t.Errorf("checklist help no selection = %+v", got)
	}
	if got := runBoxPTY(t, checkInv, "\x1b"); got.ExitCode != 255 {
		t.Errorf("checklist esc = %+v", got)
	}
}

func TestRunFormTextboxAndFileSelectors(t *testing.T) {
	formArgs := []string{"Fill", "12", "50", "3", "Name:", "1", "1", "Alice", "1", "10", "8", "8"}
	if got := runBoxPTY(t, Invocation{Box: BoxForm, Args: formArgs}, "\r"); got.ExitCode != 0 || got.Result != "Alice\n" {
		t.Errorf("form result = %+v", got)
	}
	for _, status := range []bool{false, true} {
		got := runBoxPTY(t, Invocation{
			Box: BoxForm,
			Options: dialogopt.Options{
				HelpButton: true, DefaultButton: "help", HelpStatus: status, ItemHelp: true,
			},
			Args: []string{"Fill", "12", "50", "3", "Name:", "1", "1", "Alice", "1", "10", "8", "8", "Hint Name"},
		}, "\r")
		if got.ExitCode != 2 {
			t.Errorf("form help status=%v = %+v", status, got)
		}
	}
	if got := runBoxPTY(t, Invocation{Box: BoxForm, Args: formArgs}, "\x1b"); got.ExitCode != 255 {
		t.Errorf("form esc = %+v", got)
	}

	dir := t.TempDir()
	textFile := filepath.Join(dir, "sample.txt")
	if err := os.WriteFile(textFile, []byte("a\tb\nline2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runBoxPTY(t, Invocation{
		Box:     BoxTextbox,
		Options: dialogopt.Options{TabCorrect: true, TabLen: 4, Scrollbar: true},
		Args:    []string{textFile, "12", "50"},
	}, "\r"); got.ExitCode != 0 {
		t.Errorf("textbox result = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{Box: BoxTextbox, Args: []string{textFile, "12", "50"}}, "\x1b"); got.ExitCode != 255 {
		t.Errorf("textbox esc = %+v", got)
	}

	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := runBoxPTY(t, Invocation{
		Box:  BoxFselect,
		Args: []string{dir + "/", "12", "50"},
	}, "\r"); got.ExitCode != 0 || !strings.HasPrefix(got.Result, dir) {
		t.Errorf("fselect result = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{
		Box:     BoxFselect,
		Options: dialogopt.Options{ExtraButton: true, DefaultButton: "extra"},
		Args:    []string{dir + "/", "12", "50"},
	}, "\r"); got.ExitCode != 3 {
		t.Errorf("fselect extra = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{
		Box:  BoxFselect,
		Args: []string{dir + "/", "12", "50"},
	}, "\x1b"); got.ExitCode != 255 {
		t.Errorf("fselect esc = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{
		Box:  BoxDselect,
		Args: []string{dir + "/", "12", "50"},
	}, "\r"); got.ExitCode != 0 || !strings.HasPrefix(got.Result, dir) {
		t.Errorf("dselect result = %+v", got)
	}
	scrollOpts := dialogopt.Options{
		Scrollbar:           true,
		Scrollbarthumbcolor: "\033[1;48;2;1;2;3m",
		Scrollbartrackcolor: "\033[1;48;2;4;5;6m",
	}
	if got := runBoxPTY(t, Invocation{Box: BoxFselect, Options: scrollOpts, Args: []string{dir + "/", "12", "50"}}, "\r"); got.ExitCode != 0 || !strings.HasPrefix(got.Result, dir) {
		t.Errorf("fselect scrollbar result = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{Box: BoxDselect, Options: scrollOpts, Args: []string{dir + "/", "12", "50"}}, "\r"); got.ExitCode != 0 || !strings.HasPrefix(got.Result, dir) {
		t.Errorf("dselect scrollbar result = %+v", got)
	}
}

func TestRunMsgboxYesnoInfoboxCalendarTimeboxPause(t *testing.T) {
	if got := runBoxPTY(t, Invocation{
		Box:     BoxMsgbox,
		Args:    []string{"Message\ttext", "10", "40"},
		Options: dialogopt.Options{TabCorrect: true},
	}, "\r"); got.ExitCode != 0 {
		t.Errorf("msgbox result = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{Box: BoxMsgbox, Args: []string{"Message", "10", "40"}}, "\x1b"); got.ExitCode != 255 {
		t.Errorf("msgbox esc = %+v", got)
	}

	// Infobox writes to stderr and returns immediately.
	testutil.CaptureStderr(t, 24, 80, func() {
		if got := Execute(Invocation{
			Box:     BoxInfobox,
			Options: dialogopt.Options{TabCorrect: true},
			Args:    []string{"Info\tmessage", "10", "40"},
		}); got.ExitCode != 0 || got.Result != "" {
			t.Errorf("infobox result = %+v", got)
		}
	})

	if got := runBoxPTY(t, Invocation{
		Box:     BoxYesno,
		Options: dialogopt.Options{TabCorrect: true},
		Args:    []string{"Continue?", "10", "40"},
	}, "\r"); got.ExitCode != 0 {
		t.Errorf("yesno yes = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{
		Box:  BoxYesno,
		Args: []string{"Continue?", "10", "40"},
	}, "\t\r"); got.ExitCode != 1 {
		t.Errorf("yesno no = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{Box: BoxYesno, Args: []string{"Continue?", "10", "40"}}, "\x1b"); got.ExitCode != 255 {
		t.Errorf("yesno esc = %+v", got)
	}

	if got := runBoxPTY(t, Invocation{
		Box:     BoxCalendar,
		Options: dialogopt.Options{TabCorrect: true, DateFormat: "%Y-%m-%d"},
		Args:    []string{"Date", "12", "50", "15", "6", "2026"},
	}, "\r"); got.ExitCode != 0 || got.Result != "2026-06-15" {
		t.Errorf("calendar result = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{Box: BoxCalendar, Args: []string{"Date", "12", "50"}}, "\x1b"); got.ExitCode != 255 {
		t.Errorf("calendar esc = %+v", got)
	}

	if got := runBoxPTY(t, Invocation{
		Box:     BoxTimebox,
		Options: dialogopt.Options{TabCorrect: true, TimeFormat: "%H:%M:%S"},
		Args:    []string{"Time", "12", "50", "12", "34", "56"},
	}, "\r"); got.ExitCode != 0 || got.Result != "12:34:56" {
		t.Errorf("timebox result = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{Box: BoxTimebox, Args: []string{"Time", "12", "50"}}, "\x1b"); got.ExitCode != 255 {
		t.Errorf("timebox esc = %+v", got)
	}

	if got := runBoxPTY(t, Invocation{
		Box:     BoxPause,
		Options: dialogopt.Options{TabCorrect: true},
		Args:    []string{"Wait", "10", "40", "5"},
	}, "\r"); got.ExitCode != 0 {
		t.Errorf("pause ok = %+v", got)
	}
	if got := runBoxPTY(t, Invocation{
		Box:  BoxPause,
		Args: []string{"Wait", "10", "40", "5"},
	}, "\x1b"); got.ExitCode != 255 {
		t.Errorf("pause esc = %+v", got)
	}
}

func withStdin(t *testing.T, content string, fn func()) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(writer, content); err != nil {
		t.Fatal(err)
	}
	_ = writer.Close()
	old := os.Stdin
	os.Stdin = reader
	defer func() {
		os.Stdin = old
		_ = reader.Close()
	}()
	fn()
}

func TestRunGaugeAndProgressbox(t *testing.T) {
	testutil.CaptureStderr(t, 24, 80, func() {
		withStdin(t, "50\n100\n", func() {
			if got := Execute(Invocation{
				Box:     BoxGauge,
				Options: dialogopt.Options{TabCorrect: true},
				Args:    []string{"Loading\tdata", "10", "40"},
			}); got.ExitCode != 0 {
				t.Errorf("gauge result = %+v", got)
			}
		})
	})
	t.Run("gauge timeout exits 255", func(t *testing.T) {
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		old := os.Stdin
		os.Stdin = reader
		defer func() {
			os.Stdin = old
			_ = writer.Close()
			_ = reader.Close()
		}()
		testutil.CaptureStderr(t, 24, 80, func() {
			if got := Execute(Invocation{
				Box:     BoxGauge,
				Options: dialogopt.Options{Timeout: 1},
				Args:    []string{"Waiting", "10", "40"},
			}); got.ExitCode != 255 {
				t.Errorf("gauge timeout result = %+v, want exit 255", got)
			}
		})
	})
	testutil.CaptureStderr(t, 24, 80, func() {
		withStdin(t, "one\ntwo\n", func() {
			if got := Execute(Invocation{
				Box:     BoxProgressbox,
				Options: dialogopt.Options{TabCorrect: true},
				Args:    []string{"Progress", "10", "40"},
			}); got.ExitCode != 0 {
				t.Errorf("progressbox message result = %+v", got)
			}
		})
	})
	testutil.CaptureStderr(t, 24, 80, func() {
		withStdin(t, "", func() {
			if got := Execute(Invocation{
				Box:  BoxProgressbox,
				Args: []string{"10", "40"},
			}); got.ExitCode != 0 {
				t.Errorf("progressbox result = %+v", got)
			}
		})
	})
}

func TestParseInvocationAndDefaults(t *testing.T) {
	if _, err := ParseInvocation(nil, dialogopt.Options{}); err == nil {
		t.Error("ParseInvocation accepted empty args")
	} else if _, ok := err.(*NotBoxError); !ok {
		t.Errorf("ParseInvocation empty error = %T", err)
	}
	if _, err := ParseInvocation([]string{"--nope"}, dialogopt.Options{}); err == nil {
		t.Error("ParseInvocation accepted unknown box")
	}
	inv, err := ParseInvocation([]string{"--msgbox", "--title", "T", "hi", "8", "40"}, dialogopt.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if inv.Box != BoxMsgbox || inv.Options.Title != "T" || len(inv.Args) != 3 {
		t.Errorf("ParseInvocation = %+v", inv)
	}
	if _, err := ParseInvocation([]string{"--msgbox", "--title"}, dialogopt.Options{}); err == nil {
		t.Error("ParseInvocation accepted missing option value")
	}
	boxes := DefaultBoxes()
	if len(boxes) != 17 {
		t.Errorf("DefaultBoxes len = %d, want 17", len(boxes))
	}
	for box, fn := range boxes {
		if fn == nil {
			t.Errorf("DefaultBoxes[%v] is nil", box)
		}
	}
	if got := Execute(Invocation{Box: BoxUnknown}); got.ExitCode != 1 {
		t.Errorf("Execute unknown box = %+v", got)
	}
	ex := NewExecutor()
	if ex == nil || ex.Boxes == nil || ex.Write == nil {
		t.Errorf("NewExecutor = %+v", ex)
	}
	if got := (BoxUnknown).String(); got != "--unknown" {
		t.Errorf("BoxUnknown.String() = %q", got)
	}
	if got := (&NotBoxError{}).Error(); got != "missing box type" {
		t.Errorf("NotBoxError{}.Error() = %q", got)
	}
}

func TestBoxResultFormattingOptions(t *testing.T) {
	// Exercise result.New option handling through the real run wrappers.
	opts := dialogopt.Options{Quoted: true, OutputSeparator: "|"}
	got := runBoxPTY(t, Invocation{
		Box:     BoxInputbox,
		Options: opts,
		Args:    []string{"Input", "10", "40", "hello world"},
	}, "\r")
	if got.ExitCode != 0 || got.Result != result.New(opts).String("hello world") {
		t.Errorf("quoted inputbox result = %+v", got)
	}
}

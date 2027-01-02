// SPDX-License-Identifier: MIT
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
	"yoshinon/internal/testutil"
	themes "yoshinon/theme"
)

// TestMainHelper is not a real test: it is re-executed in a child process so
// that main() (and the os.Exit calls it performs) can be exercised safely.
func TestMainHelper(t *testing.T) {
	if os.Getenv("YOSHINON_MAIN_HELPER") != "1" {
		return
	}
	var args []string
	raw := os.Getenv("YOSHINON_MAIN_ARGS")
	if path := os.Getenv("YOSHINON_MAIN_ARGS_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			os.Exit(97)
		}
		raw = string(data)
	}
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		os.Exit(97)
	}
	if action := os.Getenv("YOSHINON_MAIN_ACTION"); action != "" {
		switch action {
		case "runbox-error":
			run_msgbox([]string{"--msgbox", "--title"})
		case "report-default":
			reportError(errors.New("boom"))
		case "opt-value":
			i := 0
			opt_value([]string{"--title"}, &i, "--title")
		}
		os.Exit(98)
	}
	if os.Getenv("YOSHINON_CLOSE_STDOUT") == "1" {
		_ = os.Stdout.Close()
	}
	os.Args = append([]string{"yoshinon"}, args...)
	main()
	os.Exit(0)
}

func helperCommand(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	data, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestMainHelper$")
	cmd.Env = append(os.Environ(),
		"YOSHINON_MAIN_HELPER=1",
		"YOSHINON_MAIN_ARGS="+string(data),
		"HOME="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, "config"),
		"YOSHINON_LANG=en",
		"YOSHINON_THEME=default",
		"YOSHINON_I18N_AUTO=0",
		"LC_ALL=C",
		"LC_MESSAGES=",
		"LANGUAGE=",
		"LANG=C",
		"NO_COLOR=",
	)
	return cmd
}

// boxFirst moves the box type to the front of args, matching yoshinon's
// native syntax (box type first, options second).
func boxFirst(args ...string) []string {
	boxes := map[string]bool{
		"--msgbox": true, "--yesno": true, "--infobox": true,
		"--inputbox": true, "--passwordbox": true, "--menu": true,
		"--checklist": true, "--radiolist": true, "--gauge": true,
		"--textbox": true, "--scrolltext": true, "--form": true,
		"--fselect": true, "--dselect": true, "--calendar": true,
		"--timebox": true, "--pause": true, "--progressbox": true,
	}
	box := -1
	for i, arg := range args {
		if boxes[arg] {
			box = i
			break
		}
	}
	if box <= 0 {
		return args
	}
	out := make([]string, 0, len(args))
	out = append(out, args[box])
	out = append(out, args[:box]...)
	out = append(out, args[box+1:]...)
	return out
}

func exitCode(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		return 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode()
	}
	t.Fatalf("command failed to run: %v", err)
	return -1
}

func TestToInt(t *testing.T) {
	for _, value := range []string{"0", "42", "-7"} {
		if got := to_int(value); got != map[string]int{"0": 0, "42": 42, "-7": -7}[value] {
			t.Errorf("to_int(%q) = %d", value, got)
		}
	}
}

func TestToIntInvalidExits(t *testing.T) {
	stdout, stderr, err := testutil.RunCommand(t, helperCommand(t,
		"--msgbox", "hello", "not-a-number", "40"), "")
	_ = stdout
	if got := exitCode(t, err); got != 1 {
		t.Fatalf("exit code = %d, want 1", got)
	}
	if !strings.Contains(stderr, "not-a-number") {
		t.Errorf("error output does not mention the bad value: %q", stderr)
	}
}

func TestNeedArgsAndOptValue(t *testing.T) {
	need_args([]string{"box", "one", "two"}, 1, 1)
	args := []string{"box", "--title", "hello"}
	i := 1
	if got := opt_value(args, &i, "--title"); got != "hello" {
		t.Errorf("opt_value = %q", got)
	}
	if i != 2 {
		t.Errorf("opt_value left index at %d, want 2", i)
	}
}

func TestMissingArgumentsExit(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"msgbox", []string{"--msgbox", "hello"}},
		{"yesno", []string{"--yesno", "hello", "8"}},
		{"menu", []string{"--menu", "pick", "10", "40", "3", "a"}},
		{"checklist", []string{"--checklist", "pick", "10", "40", "3", "a", "Alpha"}},
		{"radiolist", []string{"--radiolist", "pick", "10", "40", "3", "a", "Alpha"}},
		{"textbox", []string{"--textbox", "file"}},
		{"form", []string{"--form", "fill", "10", "40"}},
		{"fselect", []string{"--fselect", "path", "10"}},
		{"calendar", []string{"--calendar", "pick", "10"}},
		{"timebox", []string{"--timebox", "pick", "10"}},
		{"pause", []string{"--pause", "wait", "10", "40"}},
		{"progressbox", []string{"--progressbox", "10"}},
		{"option value", []string{"--msgbox", "--title"}},
		{"theme value", []string{"--theme"}},
		{"date format value", []string{"--calendar", "--date-format"}},
		{"time format value", []string{"--timebox", "--time-format"}},
		{"default button value", []string{"--msgbox", "--default-button"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, stderr, err := testutil.RunCommand(t, helperCommand(t, test.args...), "")
			if got := exitCode(t, err); got != 1 {
				t.Fatalf("exit code = %d, want 1 (%s)", got, stderr)
			}
			lower := strings.ToLower(stderr)
			if !strings.Contains(lower, "missing") && !strings.Contains(lower, "incomplete") {
				t.Errorf("error output does not explain the missing argument: %q", stderr)
			}
		})
	}
}

func TestLoadTheme(t *testing.T) {
	t.Setenv("YOSHINON_THEME", "")
	rest := load_theme([]string{"--msgbox", "hello", "8", "40"})
	if strings.Join(rest, " ") != "--msgbox hello 8 40" {
		t.Errorf("load_theme changed ordinary arguments: %v", rest)
	}
	want, err := themes.Load("default")
	if err != nil {
		t.Fatal(err)
	}
	if current_theme.Bgcolor != want.Bgcolor || current_theme.Border != want.Border ||
		current_theme.Helpbgcolor != want.Helpbgcolor || current_theme.Helpcolor != want.Helpcolor ||
		current_theme.Scrollbarthumbcolor != want.Scrollbarthumbcolor ||
		current_theme.Scrollbartrackcolor != want.Scrollbartrackcolor {
		t.Errorf("default theme was not loaded: %+v", current_theme)
	}

	rest = load_theme([]string{"--theme", "hacker", "--msgbox", "hello", "8", "40"})
	if strings.Join(rest, " ") != "--msgbox hello 8 40" {
		t.Errorf("--theme was not removed: %v", rest)
	}
	want, err = themes.Load("hacker")
	if err != nil {
		t.Fatal(err)
	}
	if current_theme.Bgcolor != want.Bgcolor {
		t.Errorf("--theme did not select hacker: %+v", current_theme)
	}

	t.Setenv("YOSHINON_THEME", "light")
	load_theme([]string{"--msgbox", "hello", "8", "40"})
	want, err = themes.Load("light")
	if err != nil {
		t.Fatal(err)
	}
	if current_theme.Bgcolor != want.Bgcolor {
		t.Errorf("YOSHINON_THEME was not used: %+v", current_theme)
	}
}

func TestHelpAndVersionDispatch(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"help", []string{"--help"}, []string{"--msgbox", "Box options:", "Options:"}},
		{"short help", []string{"-h"}, []string{"--menu", "Options:"}},
		{"version", []string{"--version"}, []string{"#Meet the modern TUI", "yoshinon : 1.2.0"}},
		{"short version", []string{"-v"}, []string{"Licensed under the MIT License"}},
		{"bare version", []string{"-V"}, []string{"1.2.0"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr, err := testutil.RunCommand(t, helperCommand(t, test.args...), "")
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit code = %d, want 0 (%s)", got, stderr)
			}
			for _, want := range test.want {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout does not contain %q:\n%s", want, stdout)
				}
			}
		})
	}
}

func TestListThemesAndLanguages(t *testing.T) {
	stdout, stderr, err := testutil.RunCommand(t, helperCommand(t, "--list-themes"), "")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("--list-themes exit = %d (%s)", got, stderr)
	}
	for _, want := range []string{"default", "dark", "light", "hacker"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("--list-themes output does not contain %q:\n%s", want, stdout)
		}
	}

	stdout, stderr, err = testutil.RunCommand(t, helperCommand(t, "--list-langs"), "")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("--list-langs exit = %d (%s)", got, stderr)
	}
	for _, want := range []string{"en", "ru", "zh_CN", "ja"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("--list-langs output does not contain %q:\n%s", want, stdout)
		}
	}
}

func TestInvalidThemeAndArgument(t *testing.T) {
	_, stderr, err := testutil.RunCommand(t, helperCommand(t, "--theme", "no-such-theme", "--msgbox", "x", "8", "40"), "")
	if got := exitCode(t, err); got != 1 {
		t.Errorf("invalid theme exit = %d, want 1", got)
	}
	if !strings.Contains(stderr, "no-such-theme") {
		t.Errorf("invalid theme error does not mention the name: %q", stderr)
	}

	_, stderr, err = testutil.RunCommand(t, helperCommand(t, "--no-such-box"), "")
	if got := exitCode(t, err); got != 1 {
		t.Errorf("unknown argument exit = %d, want 1", got)
	}
	if !strings.Contains(stderr, "no-such-box") {
		t.Errorf("unknown argument error does not mention the argument: %q", stderr)
	}

	_, stderr, err = testutil.RunCommand(t, helperCommand(t), "")
	if got := exitCode(t, err); got != 1 {
		t.Errorf("empty command exit = %d, want 1", got)
	}
	if !strings.Contains(strings.ToLower(stderr), "missing") {
		t.Errorf("empty command error does not explain the problem: %q", stderr)
	}
}

func TestInvalidNumbersExit(t *testing.T) {
	tests := [][]string{
		{"--menu", "pick", "x", "40", "3"},
		{"--checklist", "pick", "10", "x", "3"},
		{"--radiolist", "pick", "10", "40", "x"},
		{"--calendar", "pick", "10", "40", "bad"},
		{"--timebox", "pick", "10", "40", "bad"},
		{"--form", "fill", "10", "40", "3", "a", "bad", "1", "v", "1", "1", "5", "5"},
	}
	for _, args := range tests {
		_, stderr, err := testutil.RunCommand(t, helperCommand(t, boxFirst(args...)...), "")
		if got := exitCode(t, err); got != 1 {
			t.Errorf("%v: exit = %d, want 1", args, got)
		}
		if !strings.Contains(strings.ToLower(stderr), "invalid") {
			t.Errorf("%v: error does not mention an invalid number: %q", args, stderr)
		}
	}
}

func TestBrokenListExit(t *testing.T) {
	tests := [][]string{
		{"--menu", "pick", "10", "40", "3", "a", "Alpha", "b"},
		{"--checklist", "pick", "10", "40", "3", "a", "Alpha"},
		{"--radiolist", "pick", "10", "40", "3", "a", "Alpha", "ON", "b"},
		{"--menu", "pick", "10", "40", "3", "a", "Alpha", "extra"},
		{"--item-help", "--menu", "pick", "10", "40", "3", "a", "Alpha"},
		{"--item-help", "--checklist", "pick", "10", "40", "3", "a", "Alpha", "ON"},
		{"--item-help", "--radiolist", "pick", "10", "40", "3", "a", "Alpha", "ON"},
		{"--item-help", "--menu", "pick", "10", "40", "3", "a", "Alpha", "Help", "b"},
		{"--form", "fill", "10", "40", "3", "a", "1", "1", "v", "1", "1", "5"},
	}
	for _, args := range tests {
		_, stderr, err := testutil.RunCommand(t, helperCommand(t, boxFirst(args...)...), "")
		if got := exitCode(t, err); got != 1 {
			t.Errorf("%v: exit = %d, want 1", args, got)
		}
		if stderr == "" {
			t.Errorf("%v: no error output", args)
		}
	}
}

func TestInteractiveBoxes(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		input string
		want  []string
		code  int
	}{
		{"msgbox", []string{"--msgbox", "Hello, world", "8", "40"}, "\r", []string{"Hello, world", "<OK>"}, 0},
		{"infobox", []string{"--infobox", "Info message", "8", "40"}, "", []string{"Info message"}, 0},
		{"yesno ok", []string{"--yesno", "Continue?", "8", "40"}, "\r", []string{"Continue?", "<Yes>", "<No>"}, 0},
		{"yesno cancel", []string{"--yesno", "Continue?", "8", "40"}, "\x1b", []string{"Continue?"}, 255},
		{"inputbox", []string{"--inputbox", "Enter value", "8", "40", "initial"}, "\r", []string{"Enter value", "initial"}, 0},
		{"passwordbox", []string{"--passwordbox", "Enter password", "8", "40"}, "\r", []string{"Enter password"}, 0},
		{"menu", []string{"--menu", "Pick one", "10", "50", "3", "a", "Alpha", "b", "Bravo"}, "\r", []string{"Pick one", "Alpha", "Bravo"}, 0},
		{"checklist", []string{"--checklist", "Pick many", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}, "\r", []string{"Pick many", "Alpha", "Bravo"}, 0},
		{"radiolist", []string{"--radiolist", "Pick one", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}, "\r", []string{"Pick one", "Alpha", "Bravo"}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out, err := testutil.RunCommandPTY(t, helperCommand(t, test.args...), 30, 100, test.input, true)
			if got := exitCode(t, err); got != test.code {
				t.Fatalf("exit = %d, want %d\n%s", got, test.code, out)
			}
			for _, want := range test.want {
				if !strings.Contains(out, want) {
					t.Errorf("output does not contain %q:\n%s", want, out)
				}
			}
		})
	}
}

func TestResultOutput(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		input string
		want  string
	}{
		{"menu", []string{"--menu", "Pick one", "10", "50", "3", "a", "Alpha", "b", "Bravo"}, "\r", "a"},
		{"checklist", []string{"--checklist", "Pick many", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}, "\r", "a"},
		{"radiolist", []string{"--radiolist", "Pick one", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}, "\r", "a"},
		{"inputbox", []string{"--inputbox", "Value", "8", "40", "preset"}, "\r", "preset"},
		{"passwordbox", []string{"--passwordbox", "Secret", "8", "40"}, "preset\r", "preset"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out, err := testutil.RunCommandPTY(t, helperCommand(t, test.args...), 30, 100, test.input, true)
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0\n%s", got, out)
			}
			if !strings.Contains(out, test.want) {
				t.Errorf("output does not contain %q:\n%s", test.want, out)
			}
		})
	}
}

type ptyOutputSignal struct {
	buf   bytes.Buffer
	once  sync.Once
	ready chan struct{}
}

func (w *ptyOutputSignal) Write(p []byte) (int, error) {
	w.once.Do(func() { close(w.ready) })
	return w.buf.Write(p)
}

func (w *ptyOutputSignal) String() string {
	return w.buf.String()
}

// runCommandPTYCaptured runs cmd with stdin/stderr on a PTY and stdout
// captured separately.  It returns the terminal output and stdout.
func runCommandPTYCaptured(t *testing.T, cmd *exec.Cmd, rows, cols uint16, input string) (ttyOut, stdout string, err error) {
	t.Helper()
	master, slave := testutil.OpenPTY(t, rows, cols)
	cmd.Stdin = slave
	cmd.Stderr = slave
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		_ = slave.Close()
		_ = master.Close()
		t.Fatalf("start command: %v", err)
	}
	_ = slave.Close()
	tty := &ptyOutputSignal{ready: make(chan struct{})}
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(tty, master)
		close(done)
	}()
	if input != "" {
		select {
		case <-tty.ready:
			time.Sleep(20 * time.Millisecond)
		case <-time.After(20 * time.Second):
		}
		_, _ = master.WriteString(input)
	}
	err = cmd.Wait()
	<-done
	_ = master.Close()
	return tty.String(), out.String(), err
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *lockedBuffer) Contains(s string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.Contains(b.buf.String(), s)
}

type ptyStep struct {
	waitFor string
	input   string
	delay   time.Duration
}

// runCommandPTYSteps runs cmd on a PTY and sends one input string per step,
// waiting for each widget's marker text before typing into it.  This keeps
// chained widgets from losing input to the previous widget's input reader.
func runCommandPTYSteps(t *testing.T, cmd *exec.Cmd, rows, cols uint16, steps []ptyStep) (ttyOut, stdout string, err error) {
	t.Helper()
	master, slave := testutil.OpenPTY(t, rows, cols)
	cmd.Stdin = slave
	cmd.Stderr = slave
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		_ = slave.Close()
		_ = master.Close()
		t.Fatalf("start command: %v", err)
	}
	_ = slave.Close()
	tty := &lockedBuffer{}
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(tty, master)
		close(done)
	}()
	for _, step := range steps {
		deadline := time.Now().Add(5 * time.Second)
		for step.waitFor != "" && !tty.Contains(step.waitFor) {
			if time.Now().After(deadline) {
				_ = master.Close()
				_ = cmd.Process.Kill()
				<-done
				t.Fatalf("timed out waiting for %q in PTY output:\n%s", step.waitFor, tty.String())
			}
			time.Sleep(10 * time.Millisecond)
		}
		if step.delay > 0 {
			time.Sleep(step.delay)
		} else {
			time.Sleep(20 * time.Millisecond)
		}
		if _, writeErr := master.WriteString(step.input); writeErr != nil {
			t.Fatalf("write PTY input: %v", writeErr)
		}
	}
	err = cmd.Wait()
	<-done
	_ = master.Close()
	return tty.String(), out.String(), err
}

func TestResultFormattingAndOutputFD(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		input string
		want  string
	}{
		{
			name:  "checklist quotes as needed without trailing separator",
			args:  []string{"--checklist", "Pick", "10", "60", "4", "a", "Alpha", "ON", "hello world", "Bravo", "ON", "x$y", "Charlie", "ON"},
			input: "\r",
			want:  `a "hello world" "x\$y"`,
		},
		{
			name:  "checklist separate raw lines",
			args:  []string{"--separate-output", "--checklist", "Pick", "10", "60", "4", "a", "Alpha", "ON", "hello world", "Bravo", "ON"},
			input: "\r",
			want:  "a\nhello world\n",
		},
		{
			name:  "checklist separate quoted lines",
			args:  []string{"--separate-output", "--quoted", "--checklist", "Pick", "10", "60", "4", "a", "Alpha", "ON", "hello world", "Bravo", "ON"},
			input: "\r",
			want:  "a\n\"hello world\"\n",
		},
		{
			name:  "checklist separate custom separator",
			args:  []string{"--separate-output", "--separator", "|", "--checklist", "Pick", "10", "60", "4", "a", "Alpha", "ON", "hello world", "Bravo", "ON"},
			input: "\r",
			want:  "a|hello world|",
		},
		{
			name:  "checklist joined custom separator",
			args:  []string{"--output-separator", ",", "--checklist", "Pick", "10", "60", "4", "a", "Alpha", "ON", "hello world", "Bravo", "ON"},
			input: "\r",
			want:  `a,"hello world"`,
		},
		{
			name:  "radiolist raw by default",
			args:  []string{"--radiolist", "Pick", "10", "50", "3", "tag one", "Alpha", "ON"},
			input: "\r",
			want:  "tag one",
		},
		{
			name:  "radiolist quoted",
			args:  []string{"--quoted", "--radiolist", "Pick", "10", "50", "3", "tag one", "Alpha", "ON"},
			input: "\r",
			want:  `"tag one"`,
		},
		{
			name:  "menu quoted single",
			args:  []string{"--quoted", "--single-quoted", "--menu", "Pick", "10", "50", "3", "tag one", "Alpha"},
			input: "\r",
			want:  `'tag one'`,
		},
		{
			name:  "inputbox max input truncates",
			args:  []string{"--max-input", "3", "--inputbox", "Type", "8", "40"},
			input: "abcdef\r",
			want:  "abc",
		},
		{
			name:  "inputbox quoted",
			args:  []string{"--quoted", "--inputbox", "Type", "8", "40"},
			input: "hello world\r",
			want:  `"hello world"`,
		},
		{
			name:  "passwordbox max input truncates",
			args:  []string{"--max-input", "2", "--passwordbox", "Secret", "8", "40"},
			input: "secret\r",
			want:  "se",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(test.args...)...), 30, 100, test.input)
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0", got)
			}
			if stdout != test.want {
				t.Errorf("stdout = %q, want %q", stdout, test.want)
			}
		})
	}
}

func TestOutputFDWritesExactResult(t *testing.T) {
	dir := t.TempDir()
	resultPath := filepath.Join(dir, "result")
	resultFile, err := os.Create(resultPath)
	if err != nil {
		t.Fatal(err)
	}
	cmd := helperCommand(t, boxFirst(
		"--separate-output", "--quoted", "--output-fd", "3",
		"--checklist", "Pick", "10", "60", "4", "a", "Alpha", "ON", "hello world", "Bravo", "ON")...)
	cmd.ExtraFiles = []*os.File{resultFile}
	_, stdout, err := runCommandPTYCaptured(t, cmd, 30, 100, "\r")
	resultFile.Close()
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("exit = %d, want 0", got)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty when --output-fd is used", stdout)
	}
	data, err := os.ReadFile(resultPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "a\n\"hello world\"\n" {
		t.Errorf("fd 3 = %q, want a\\n\"hello world\"\\n", data)
	}
}

func TestWrapperNativeOptionsEndToEnd(t *testing.T) {
	// Exercise the wrapper with the real binary for a native option.
	yoshinon, err := filepath.Abs("yoshinon")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(yoshinon); err != nil {
		t.Skip("yoshinon binary is not built")
	}
	wrapper, err := filepath.Abs("contrib/whiptail/yoshinon-wrapper.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", wrapper,
		"--defaultno", "--yesno", "Continue?", "8", "40")
	cmd.Env = append(os.Environ(), "YOSHINON="+yoshinon, "YOSHINON_LANG=en", "YOSHINON_THEME=default")
	_, err = testutil.RunCommandPTY(t, cmd, 24, 80, "\r", true)
	if got := exitCode(t, err); got != 1 {
		t.Fatalf("wrapper --defaultno yesno exit = %d, want 1", got)
	}
}

func TestWrapperStage2EndToEnd(t *testing.T) {
	yoshinon, err := filepath.Abs("yoshinon")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(yoshinon); err != nil {
		t.Skip("yoshinon binary is not built")
	}
	wrapper, err := filepath.Abs("contrib/whiptail/yoshinon-wrapper.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", wrapper,
		"--stdout", "--date-format", "%Y-%m-%d",
		"--calendar", "Pick", "12", "50", "15", "6", "2026")
	cmd.Env = append(os.Environ(), "YOSHINON="+yoshinon, "YOSHINON_LANG=en", "YOSHINON_THEME=default")
	_, stdout, err := runCommandPTYCaptured(t, cmd, 24, 80, "\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("wrapper calendar exit = %d, want 0", got)
	}
	if stdout != "2026-06-15" {
		t.Errorf("wrapper calendar result = %q, want 2026-06-15", stdout)
	}
}

func TestDefaultNoAndNoCancelExitCodes(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		input string
		code  int
		text  string
	}{
		{
			name:  "yesno defaultno enter selects no",
			args:  []string{"--defaultno", "--yesno", "Q", "8", "40"},
			input: "\r",
			code:  1,
		},
		{
			name:  "yesno defaultno tab selects yes",
			args:  []string{"--defaultno", "--yesno", "Q", "8", "40"},
			input: "\t\r",
			code:  0,
		},
		{
			name:  "inputbox defaultno enter cancels",
			args:  []string{"--defaultno", "--inputbox", "Q", "8", "40", "init"},
			input: "\r",
			code:  1,
		},
		{
			name:  "inputbox defaultno ignores typing and enter cancels",
			args:  []string{"--defaultno", "--quoted", "--inputbox", "Q", "8", "40"},
			input: "x\r",
			code:  1,
			text:  "",
		},
		{
			name:  "inputbox defaultno tab to content then type and enter",
			args:  []string{"--defaultno", "--inputbox", "Q", "8", "40"},
			input: "x\tx\r",
			code:  0,
			text:  "x",
		},
		{
			name:  "menu defaultno enter cancels",
			args:  []string{"--defaultno", "--menu", "Q", "10", "40", "3", "a", "Alpha"},
			input: "\r",
			code:  1,
		},
		{
			name:  "menu defaultno tab to ok selects",
			args:  []string{"--defaultno", "--quoted", "--menu", "Q", "10", "40", "3", "a", "Alpha"},
			input: "\t\r",
			code:  0,
			text:  "a",
		},
		{
			name:  "menu no-cancel enter selects",
			args:  []string{"--no-cancel", "--quoted", "--menu", "Q", "10", "40", "3", "a", "Alpha"},
			input: "\r",
			code:  0,
			text:  "a",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(test.args...)...), 30, 100, test.input)
			if got := exitCode(t, err); got != test.code {
				t.Fatalf("exit = %d, want %d\n%s", got, test.code, ttyOut)
			}
			if stdout != test.text {
				t.Errorf("stdout = %q, want %q", stdout, test.text)
			}
		})
	}
}

func TestDefaultItemSelectsInitialCursor(t *testing.T) {
	// 5 items with listheight 2; --default-item b should start at b and
	// selecting it with Enter returns b.
	_, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(
		"--default-item", "c",
		"--menu", "Pick", "10", "50", "2",
		"a", "Alpha", "b", "Bravo", "c", "Charlie", "d", "Delta")...), 30, 100, "\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("exit = %d, want 0", got)
	}
	if stdout != "c" {
		t.Errorf("stdout = %q, want c", stdout)
	}
}

func TestCustomLabelsRendered(t *testing.T) {
	tests := []struct {
		args  []string
		input string
		want  []string
	}{
		{[]string{"--ok-label", "Save", "--msgbox", "Hi", "8", "40"}, "\r", []string{"<Save>"}},
		{[]string{"--yes-label", "Sure", "--no-label", "Nope", "--yesno", "Q", "8", "40"}, "\r", []string{"<Sure>", "<Nope>"}},
		{[]string{"--ok-button", "Send", "--cancel-button", "Back", "--inputbox", "Q", "8", "40"}, "\r", []string{"<Send>", "<Back>"}},
		{[]string{"--no-cancel", "--ok-label", "Only", "--checklist", "Q", "10", "40", "3", "a", "Alpha", "ON"}, "\r", []string{"<Only>"}},
	}
	for _, test := range tests {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			out, err := testutil.RunCommandPTY(t, helperCommand(t, boxFirst(test.args...)...), 24, 80, test.input, true)
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0\n%s", got, out)
			}
			for _, want := range test.want {
				if !strings.Contains(out, want) {
					t.Errorf("output does not contain %q:\n%s", want, out)
				}
			}
		})
	}
}

func TestExtraButtonExitCodesAndLabels(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		input  string
		code   int
		want   []string
		absent []string
	}{
		{
			name:  "yesno extra tab enter",
			args:  []string{"--extra-button", "--yesno", "Q", "8", "40"},
			input: "\t\r",
			code:  3,
			want:  []string{"<Yes>", "<Extra>", "<No>"},
		},
		{
			name:  "yesno extra custom label",
			args:  []string{"--extra-button", "--extra-label", "More", "--yesno", "Q", "8", "40"},
			input: "\t\r",
			code:  3,
			want:  []string{"<More>"},
		},
		{
			name:  "yesno extra tab tab selects no",
			args:  []string{"--extra-button", "--yesno", "Q", "8", "40"},
			input: "\t\t\r",
			code:  1,
		},
		{
			name:  "yesno extra defaultno enter selects no",
			args:  []string{"--extra-button", "--defaultno", "--yesno", "Q", "8", "40"},
			input: "\r",
			code:  1,
		},
		{
			name:  "yesno extra defaultno tab wraps to yes",
			args:  []string{"--extra-button", "--defaultno", "--yesno", "Q", "8", "40"},
			input: "\t\r",
			code:  0,
		},
		{
			name:  "yesno extra right arrow",
			args:  []string{"--extra-button", "--yesno", "Q", "8", "40"},
			input: "\x1b[C\r",
			code:  3,
		},
		{
			name:  "msgbox extra tab enter",
			args:  []string{"--extra-button", "--msgbox", "Hi", "8", "40"},
			input: "\t\r",
			code:  3,
			want:  []string{"<OK>", "<Extra>"},
		},
		{
			name:  "msgbox extra custom label",
			args:  []string{"--extra-button", "--extra-label", "More", "--msgbox", "Hi", "8", "40"},
			input: "\t\r",
			code:  3,
			want:  []string{"<OK>", "<More>"},
		},
		{
			name:  "yesno extra shift+tab wraps to no",
			args:  []string{"--extra-button", "--yesno", "Q", "8", "40"},
			input: "\x1b[Z\r",
			code:  1,
		},
		{
			name:  "yesno extra escape",
			args:  []string{"--extra-button", "--yesno", "Q", "8", "40"},
			input: "\x1b",
			code:  255,
		},
		{
			name:  "msgbox extra enter selects ok",
			args:  []string{"--extra-button", "--msgbox", "Hi", "8", "40"},
			input: "\r",
			code:  0,
		},
		{
			name:  "msgbox extra escape",
			args:  []string{"--extra-button", "--msgbox", "Hi", "8", "40"},
			input: "\x1b",
			code:  255,
		},
		{
			name:  "msgbox extra right arrow",
			args:  []string{"--extra-button", "--msgbox", "Hi", "8", "40"},
			input: "\x1b[C\r",
			code:  3,
		},
		{
			name:   "extra label alone is ignored",
			args:   []string{"--extra-label", "More", "--yesno", "Q", "8", "40"},
			input:  "\r",
			code:   0,
			absent: []string{"<More>"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(test.args...)...), 24, 80, test.input)
			if got := exitCode(t, err); got != test.code {
				t.Fatalf("exit = %d, want %d\n%s", got, test.code, ttyOut)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			for _, want := range test.want {
				if !strings.Contains(ttyOut, want) {
					t.Errorf("output does not contain %q:\n%s", want, ttyOut)
				}
			}
			for _, absent := range test.absent {
				if strings.Contains(ttyOut, absent) {
					t.Errorf("output unexpectedly contains %q:\n%s", absent, ttyOut)
				}
			}
		})
	}
}

func TestStage35ExtraButtonWidgets(t *testing.T) {
	dir := t.TempDir()
	selected := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(selected, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	dirPath := dir + string(os.PathSeparator)
	cases := []struct {
		name          string
		args          []string
		extraInput    string
		result        string
		defaultResult string
	}{
		{
			name:          "menu",
			args:          []string{"--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"},
			extraInput:    "\t\t\r",
			result:        "a",
			defaultResult: "a",
		},
		{
			name:          "checklist",
			args:          []string{"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"},
			extraInput:    "\t\t\r",
			result:        "a",
			defaultResult: "a",
		},
		{
			name:          "radiolist",
			args:          []string{"--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"},
			extraInput:    "\t\t\r",
			result:        "a",
			defaultResult: "a",
		},
		{
			name:          "inputbox",
			args:          []string{"--inputbox", "Value", "8", "40"},
			extraInput:    "val\t\t\r",
			result:        "val",
			defaultResult: "",
		},
		{
			name:          "passwordbox",
			args:          []string{"--passwordbox", "Secret", "8", "40"},
			extraInput:    "secret\t\t\r",
			result:        "secret",
			defaultResult: "",
		},
		{
			name:          "form",
			args:          []string{"--form", "Profile", "12", "50", "2", "Name:", "1", "1", "Alice", "1", "10", "5", "5"},
			extraInput:    "\t\t\r",
			result:        "Alice\n",
			defaultResult: "Alice\n",
		},
		{
			name:          "fselect",
			args:          []string{"--fselect", selected, "12", "50"},
			extraInput:    "\t\t\t\r",
			result:        selected,
			defaultResult: selected,
		},
		{
			name:          "dselect",
			args:          []string{"--dselect", dirPath, "12", "50"},
			extraInput:    "\t\t\t\r",
			result:        dirPath,
			defaultResult: dirPath,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name+"/custom-extra", func(t *testing.T) {
			args := append([]string{"--extra-button", "--extra-label", "More"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, tc.extraInput)
			if got := exitCode(t, err); got != 3 {
				t.Fatalf("exit = %d, want 3\n%s", got, ttyOut)
			}
			if stdout != tc.result {
				t.Errorf("stdout = %q, want %q", stdout, tc.result)
			}
			for _, want := range []string{"<OK>", "<More>", "<Cancel>"} {
				if !strings.Contains(ttyOut, want) {
					t.Errorf("output does not contain %q:\n%s", want, ttyOut)
				}
			}
		})
		t.Run(tc.name+"/no-cancel", func(t *testing.T) {
			args := append([]string{"--extra-button", "--no-cancel"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, tc.extraInput)
			if got := exitCode(t, err); got != 3 {
				t.Fatalf("exit = %d, want 3\n%s", got, ttyOut)
			}
			if stdout != tc.result {
				t.Errorf("stdout = %q, want %q", stdout, tc.result)
			}
			for _, want := range []string{"<OK>", "<Extra>"} {
				if !strings.Contains(ttyOut, want) {
					t.Errorf("output does not contain %q:\n%s", want, ttyOut)
				}
			}
			if strings.Contains(ttyOut, "<Cancel>") {
				t.Errorf("no-cancel output contains Cancel:\n%s", ttyOut)
			}
		})
		t.Run(tc.name+"/defaultno-cancels", func(t *testing.T) {
			args := append([]string{"--extra-button", "--defaultno"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\r")
			if got := exitCode(t, err); got != 1 {
				t.Fatalf("exit = %d, want 1\n%s", got, ttyOut)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			if !strings.Contains(ttyOut, "<Extra>") {
				t.Errorf("output does not contain Extra label:\n%s", ttyOut)
			}
		})
		t.Run(tc.name+"/defaultno-no-cancel", func(t *testing.T) {
			args := append([]string{"--extra-button", "--defaultno", "--no-cancel"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\r")
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
			}
			if stdout != tc.defaultResult {
				t.Errorf("stdout = %q, want %q", stdout, tc.defaultResult)
			}
		})
		t.Run(tc.name+"/escape", func(t *testing.T) {
			args := append([]string{"--extra-button"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\x1b")
			if got := exitCode(t, err); got != 255 {
				t.Fatalf("exit = %d, want 255\n%s", got, ttyOut)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
		})
	}
}

func TestStage36HelpButtonListWidgets(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{
			name: "menu",
			args: []string{"--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"},
		},
		{
			name: "checklist",
			args: []string{"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"},
		},
		{
			name: "radiolist",
			args: []string{"--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name+"/default-label", func(t *testing.T) {
			args := append([]string{"--help-button"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\t\t\t\r")
			if got := exitCode(t, err); got != 2 {
				t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
			}
			if stdout != "HELP b" {
				t.Errorf("stdout = %q, want %q", stdout, "HELP b")
			}
			for _, want := range []string{"<OK>", "<Cancel>", "<Help>"} {
				if !strings.Contains(ttyOut, want) {
					t.Errorf("output does not contain %q:\n%s", want, ttyOut)
				}
			}
		})
		t.Run(tc.name+"/custom-label", func(t *testing.T) {
			args := append([]string{"--help-button", "--help-label", "Details"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\t\t\t\r")
			if got := exitCode(t, err); got != 2 {
				t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
			}
			if stdout != "HELP b" {
				t.Errorf("stdout = %q, want %q", stdout, "HELP b")
			}
			if !strings.Contains(ttyOut, "<Details>") {
				t.Errorf("output does not contain custom Help label:\n%s", ttyOut)
			}
			if strings.Contains(ttyOut, "<Help>") {
				t.Errorf("default Help label still rendered:\n%s", ttyOut)
			}
		})
		t.Run(tc.name+"/extra", func(t *testing.T) {
			args := append([]string{"--extra-button", "--help-button"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\t\t\t\t\r")
			if got := exitCode(t, err); got != 2 {
				t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
			}
			if stdout != "HELP b" {
				t.Errorf("stdout = %q, want %q", stdout, "HELP b")
			}
			for _, want := range []string{"<OK>", "<Extra>", "<Cancel>", "<Help>"} {
				if !strings.Contains(ttyOut, want) {
					t.Errorf("output does not contain %q:\n%s", want, ttyOut)
				}
			}
		})
		t.Run(tc.name+"/no-cancel", func(t *testing.T) {
			args := append([]string{"--help-button", "--no-cancel"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\t\t\r")
			if got := exitCode(t, err); got != 2 {
				t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
			}
			if stdout != "HELP b" {
				t.Errorf("stdout = %q, want %q", stdout, "HELP b")
			}
			for _, want := range []string{"<OK>", "<Help>"} {
				if !strings.Contains(ttyOut, want) {
					t.Errorf("output does not contain %q:\n%s", want, ttyOut)
				}
			}
			if strings.Contains(ttyOut, "<Cancel>") {
				t.Errorf("no-cancel output contains Cancel:\n%s", ttyOut)
			}
		})
		t.Run(tc.name+"/extra-no-cancel", func(t *testing.T) {
			args := append([]string{"--extra-button", "--help-button", "--no-cancel"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\t\t\t\r")
			if got := exitCode(t, err); got != 2 {
				t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
			}
			if stdout != "HELP b" {
				t.Errorf("stdout = %q, want %q", stdout, "HELP b")
			}
			for _, want := range []string{"<OK>", "<Extra>", "<Help>"} {
				if !strings.Contains(ttyOut, want) {
					t.Errorf("output does not contain %q:\n%s", want, ttyOut)
				}
			}
			if strings.Contains(ttyOut, "<Cancel>") {
				t.Errorf("extra no-cancel output contains Cancel:\n%s", ttyOut)
			}
		})
		t.Run(tc.name+"/defaultno-cancels", func(t *testing.T) {
			args := append([]string{"--help-button", "--defaultno"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\r")
			if got := exitCode(t, err); got != 1 {
				t.Fatalf("exit = %d, want 1\n%s", got, ttyOut)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			if !strings.Contains(ttyOut, "<Help>") {
				t.Errorf("output does not contain Help label:\n%s", ttyOut)
			}
		})
		t.Run(tc.name+"/extra-defaultno-cancels", func(t *testing.T) {
			args := append([]string{"--extra-button", "--help-button", "--defaultno"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\r")
			if got := exitCode(t, err); got != 1 {
				t.Fatalf("exit = %d, want 1\n%s", got, ttyOut)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
		})
		t.Run(tc.name+"/shift-tab", func(t *testing.T) {
			args := append([]string{"--help-button"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\x1b[Z\r")
			if got := exitCode(t, err); got != 2 {
				t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
			}
			if stdout != "HELP b" {
				t.Errorf("stdout = %q, want %q", stdout, "HELP b")
			}
		})
		t.Run(tc.name+"/escape", func(t *testing.T) {
			args := append([]string{"--help-button"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\x1b")
			if got := exitCode(t, err); got != 255 {
				t.Fatalf("exit = %d, want 255\n%s", got, ttyOut)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
		})
	}

	t.Run("quoted focused tag", func(t *testing.T) {
		args := []string{"--help-button", "--quoted", "--menu", "Pick", "10", "50", "3", "a b", "Alpha"}
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\t\t\t\r")
		if got := exitCode(t, err); got != 2 {
			t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
		}
		if stdout != `HELP "a b"` {
			t.Errorf("stdout = %q, want %q", stdout, `HELP "a b"`)
		}
	})

	t.Run("help label alone is ignored", func(t *testing.T) {
		args := []string{"--help-label", "Details", "--menu", "Pick", "10", "50", "3", "a", "Alpha"}
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "a" {
			t.Errorf("stdout = %q, want a", stdout)
		}
		if strings.Contains(ttyOut, "<Details>") {
			t.Errorf("help label rendered without help button:\n%s", ttyOut)
		}
	})

	t.Run("localized label", func(t *testing.T) {
		cmd := helperCommand(t, "--help-button", "--menu", "Pick", "10", "50", "3", "a", "Alpha")
		for i, env := range cmd.Env {
			if strings.HasPrefix(env, "YOSHINON_LANG=") {
				cmd.Env[i] = "YOSHINON_LANG=ru"
			}
		}
		ttyOut, stdout, err := runCommandPTYCaptured(t, cmd, 24, 80, "\t\t\t\r")
		if got := exitCode(t, err); got != 2 {
			t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
		}
		if stdout != "HELP a" {
			t.Errorf("stdout = %q, want %q", stdout, "HELP a")
		}
		if !strings.Contains(ttyOut, "<Справка>") {
			t.Errorf("Russian Help label missing:\n%s", ttyOut)
		}
	})
}

func TestStage37ItemHelpListWidgets(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		helpTab string
	}{
		{
			// Help texts deliberately have different first letters: the
			// Bubble Tea renderer only rewrites changed cells when the help
			// line updates, so shared prefixes would not appear contiguously.
			name:    "menu",
			args:    []string{"--menu", "Pick", "10", "50", "3", "a", "Alpha", "First hint", "b", "Bravo", "Second hint"},
			helpTab: "j\t\t\t\r",
		},
		{
			name:    "checklist",
			args:    []string{"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "OFF", "First hint", "b", "Bravo", "ON", "Second hint"},
			helpTab: "j\t\t\t\r",
		},
		{
			name:    "radiolist",
			args:    []string{"--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "OFF", "First hint", "b", "Bravo", "ON", "Second hint"},
			helpTab: "j\t\t\t\r",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name+"/displays-help-and-keeps-tag-result", func(t *testing.T) {
			args := append([]string{"--item-help"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\r")
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
			}
			if stdout != "b" {
				t.Errorf("stdout = %q, want b", stdout)
			}
			for _, want := range []string{"First hint", "Second hint"} {
				if !strings.Contains(ttyOut, want) {
					t.Errorf("output does not contain %q:\n%s", want, ttyOut)
				}
			}
		})

		t.Run(tc.name+"/help-button-writes-help-text", func(t *testing.T) {
			args := append([]string{"--item-help", "--help-button"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, tc.helpTab)
			if got := exitCode(t, err); got != 2 {
				t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
			}
			if stdout != "HELP Second hint" {
				t.Errorf("stdout = %q, want %q", stdout, "HELP Second hint")
			}
		})

		t.Run(tc.name+"/quoted-help-text", func(t *testing.T) {
			args := append([]string{"--item-help", "--help-button", "--quoted"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, tc.helpTab)
			if got := exitCode(t, err); got != 2 {
				t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
			}
			if stdout != `HELP "Second hint"` {
				t.Errorf("stdout = %q, want %q", stdout, `HELP "Second hint"`)
			}
		})

		t.Run(tc.name+"/escape", func(t *testing.T) {
			args := append([]string{"--item-help"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\x1b")
			if got := exitCode(t, err); got != 255 {
				t.Fatalf("exit = %d, want 255\n%s", got, ttyOut)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
		})
	}
}

func TestStage38HelpTagsAndHelpStatus(t *testing.T) {
	listCases := []struct {
		name    string
		args    []string
		helpTab string
	}{
		{
			name:    "menu",
			args:    []string{"--menu", "Pick", "10", "50", "3", "a", "Alpha", "Hint Alpha", "b", "Bravo", "Hint Bravo"},
			helpTab: "j\t\t\t\r",
		},
		{
			name:    "checklist",
			args:    []string{"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "Hint Alpha", "b", "Bravo", "ON", "Hint Bravo"},
			helpTab: "j\t\t\t\r",
		},
		{
			name:    "radiolist",
			args:    []string{"--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "Hint Alpha", "b", "Bravo", "OFF", "Hint Bravo"},
			helpTab: "j\t\t\t\r",
		},
	}
	for _, tc := range listCases {
		t.Run(tc.name+"/help-tags", func(t *testing.T) {
			args := append([]string{"--item-help", "--help-button", "--help-tags"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, tc.helpTab)
			if got := exitCode(t, err); got != 2 {
				t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
			}
			if stdout != "HELP b" {
				t.Errorf("stdout = %q, want %q", stdout, "HELP b")
			}
		})
	}

	t.Run("checklist/help-status", func(t *testing.T) {
		args := []string{"--item-help", "--help-button", "--help-status",
			"--checklist", "Pick", "10", "50", "3",
			"a", "Alpha", "ON", "Hint Alpha", "b", "Bravo", "ON", "Hint Bravo"}
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\t\t\t\r")
		if got := exitCode(t, err); got != 2 {
			t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
		}
		if stdout != "HELP Hint Bravo a b" {
			t.Errorf("stdout = %q, want %q", stdout, "HELP Hint Bravo a b")
		}
	})

	t.Run("radiolist/help-status", func(t *testing.T) {
		args := []string{"--item-help", "--help-button", "--help-status",
			"--radiolist", "Pick", "10", "50", "3",
			"a", "Alpha", "ON", "Hint Alpha", "b", "Bravo", "OFF", "Hint Bravo"}
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\t\t\t\r")
		if got := exitCode(t, err); got != 2 {
			t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
		}
		if stdout != "HELP Hint Bravo a" {
			t.Errorf("stdout = %q, want %q", stdout, "HELP Hint Bravo a")
		}
	})

	formArgs := []string{"--form", "Pick", "20", "60", "5",
		"Name:", "1", "1", "Alice", "1", "10", "20", "20",
		"Info:", "2", "1", "fixed", "2", "10", "0", "0",
		"Age:", "3", "1", "30", "3", "10", "5", "5"}
	itemHelpFormArgs := []string{"--item-help", "--form", "Pick", "20", "60", "5",
		"Name:", "1", "1", "Alice", "1", "10", "20", "20", "Hint Name",
		"Info:", "2", "1", "fixed", "2", "10", "0", "0", "Hint Info",
		"Age:", "3", "1", "30", "3", "10", "5", "5", "Hint Age"}

	t.Run("form/help-status", func(t *testing.T) {
		args := append([]string{"--help-button", "--help-status"}, formArgs...)
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\t\t\t\t\r")
		if got := exitCode(t, err); got != 2 {
			t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
		}
		if stdout != "HELP Age:\nAlice\n30\n" {
			t.Errorf("stdout = %q, want %q", stdout, "HELP Age:\nAlice\n30\n")
		}
		if !strings.Contains(ttyOut, "<Help>") {
			t.Errorf("output does not contain <Help>:\n%s", ttyOut)
		}
	})

	t.Run("form/item-help", func(t *testing.T) {
		args := append([]string{"--help-button"}, itemHelpFormArgs...)
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\t\t\t\t\r")
		if got := exitCode(t, err); got != 2 {
			t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
		}
		if stdout != "HELP Hint Age" {
			t.Errorf("stdout = %q, want %q", stdout, "HELP Hint Age")
		}
		// The differential renderer only rewrites the changed suffix when the
		// help line moves from "Hint Name" to "Hint Age", so the raw stream
		// contains the initial "Hint Name" but not the contiguous final text.
		if !strings.Contains(ttyOut, "Hint Name") {
			t.Errorf("output does not contain %q:\n%s", "Hint Name", ttyOut)
		}
	})

	t.Run("form/help-tags", func(t *testing.T) {
		args := append([]string{"--help-button", "--help-tags"}, itemHelpFormArgs...)
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\t\t\t\t\r")
		if got := exitCode(t, err); got != 2 {
			t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
		}
		if stdout != "HELP Age:" {
			t.Errorf("stdout = %q, want %q", stdout, "HELP Age:")
		}
	})

	t.Run("form/item-help-arity", func(t *testing.T) {
		args := append([]string{"--help-button"}, itemHelpFormArgs[2:]...)
		_, _, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\t\t\t\t\r")
		if got := exitCode(t, err); got != 1 {
			t.Fatalf("exit = %d, want 1", got)
		}
	})
}

func TestStage39Nook(t *testing.T) {
	listCases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "menu",
			args: []string{"--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"},
			want: "b",
		},
		{
			name: "checklist",
			args: []string{"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"},
			want: "a",
		},
		{
			name: "radiolist",
			args: []string{"--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"},
			want: "a",
		},
	}
	for _, tc := range listCases {
		t.Run(tc.name+"/hides-ok-enter-confirms", func(t *testing.T) {
			args := append([]string{"--nook"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\r")
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
			}
			if stdout != tc.want {
				t.Errorf("stdout = %q, want %q", stdout, tc.want)
			}
			if strings.Contains(ttyOut, "<OK>") {
				t.Errorf("OK button rendered with --nook:\n%s", ttyOut)
			}
			if !strings.Contains(ttyOut, "<Cancel>") {
				t.Errorf("Cancel button missing with --nook:\n%s", ttyOut)
			}
		})
		t.Run(tc.name+"/extra-button", func(t *testing.T) {
			args := append([]string{"--nook", "--extra-button"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\t\r")
			if got := exitCode(t, err); got != 3 {
				t.Fatalf("exit = %d, want 3\n%s", got, ttyOut)
			}
			if stdout != tc.want {
				t.Errorf("stdout = %q, want %q", stdout, tc.want)
			}
			for _, want := range []string{"<Extra>", "<Cancel>"} {
				if !strings.Contains(ttyOut, want) {
					t.Errorf("output does not contain %q:\n%s", want, ttyOut)
				}
			}
			if strings.Contains(ttyOut, "<OK>") {
				t.Errorf("OK button rendered with --nook:\n%s", ttyOut)
			}
		})
		t.Run(tc.name+"/help-button", func(t *testing.T) {
			args := append([]string{"--nook", "--help-button"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "j\t\t\r")
			if got := exitCode(t, err); got != 2 {
				t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
			}
			if stdout != "HELP b" {
				t.Errorf("stdout = %q, want %q", stdout, "HELP b")
			}
			for _, want := range []string{"<Cancel>", "<Help>"} {
				if !strings.Contains(ttyOut, want) {
					t.Errorf("output does not contain %q:\n%s", want, ttyOut)
				}
			}
			if strings.Contains(ttyOut, "<OK>") {
				t.Errorf("OK button rendered with --nook:\n%s", ttyOut)
			}
		})
		t.Run(tc.name+"/no-cancel-keeps-ok", func(t *testing.T) {
			args := append([]string{"--nook", "--no-cancel"}, tc.args...)
			ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\t\r")
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
			}
			if stdout != "a" {
				t.Errorf("stdout = %q, want %q", stdout, "a")
			}
			if !strings.Contains(ttyOut, "<OK>") || strings.Contains(ttyOut, "<Cancel>") {
				t.Errorf("unexpected buttons with --nook --no-cancel:\n%s", ttyOut)
			}
		})
	}

	t.Run("inputbox/hides-ok-enter-confirms", func(t *testing.T) {
		args := []string{"--nook", "--no-ok", "--inputbox", "Value", "10", "40", "seed"}
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "seed" {
			t.Errorf("stdout = %q, want seed", stdout)
		}
		if strings.Contains(ttyOut, "<OK>") || !strings.Contains(ttyOut, "<Cancel>") {
			t.Errorf("unexpected buttons with --nook:\n%s", ttyOut)
		}
	})
	t.Run("inputbox/extra-button", func(t *testing.T) {
		args := []string{"--nook", "--extra-button", "--inputbox", "Value", "10", "40", "seed"}
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\t\r")
		if got := exitCode(t, err); got != 3 {
			t.Fatalf("exit = %d, want 3\n%s", got, ttyOut)
		}
		if stdout != "seed" {
			t.Errorf("stdout = %q, want seed", stdout)
		}
		for _, want := range []string{"<Extra>", "<Cancel>"} {
			if !strings.Contains(ttyOut, want) {
				t.Errorf("output does not contain %q:\n%s", want, ttyOut)
			}
		}
		if strings.Contains(ttyOut, "<OK>") {
			t.Errorf("OK button rendered with --nook:\n%s", ttyOut)
		}
	})
	t.Run("inputbox/no-cancel-keeps-ok", func(t *testing.T) {
		args := []string{"--nook", "--no-cancel", "--inputbox", "Value", "10", "40", "seed"}
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\t\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "seed" {
			t.Errorf("stdout = %q, want seed", stdout)
		}
		if !strings.Contains(ttyOut, "<OK>") || strings.Contains(ttyOut, "<Cancel>") {
			t.Errorf("unexpected buttons with --nook --no-cancel:\n%s", ttyOut)
		}
	})
	t.Run("inputbox/cancel-unchanged", func(t *testing.T) {
		args := []string{"--nook", "--inputbox", "Value", "10", "40", "seed"}
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, "\t\r")
		if got := exitCode(t, err); got != 1 {
			t.Fatalf("exit = %d, want 1\n%s", got, ttyOut)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
	})
}

func TestStage310DefaultButton(t *testing.T) {
	dir := t.TempDir()
	selected := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(selected, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("cancel preselects cancel in every widget", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
		}{
			{"yesno", []string{"--default-button", "no", "--yesno", "Q", "8", "40"}},
			{"inputbox", []string{"--default-button", "CANCEL", "--inputbox", "Value", "8", "40", "seed"}},
			{"passwordbox", []string{"--default-button", "cancel", "--passwordbox", "Secret", "8", "40"}},
			{"menu", []string{"--default-button", "no", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"}},
			{"checklist", []string{"--default-button", "cancel", "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}},
			{"radiolist", []string{"--default-button", "no", "--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}},
			{"form", []string{"--default-button", "cancel", "--form", "Profile", "12", "50", "2", "Name:", "1", "1", "Alice", "1", "10", "5", "5"}},
			{"fselect", []string{"--default-button", "cancel", "--fselect", selected, "12", "50"}},
			{"calendar", []string{"--default-button", "no", "--calendar", "Pick date", "12", "50", "15", "6", "2026"}},
			{"timebox", []string{"--default-button", "cancel", "--timebox", "Pick time", "12", "50", "12", "34", "56"}},
			{"pause", []string{"--default-button", "cancel", "--pause", "Wait", "8", "40", "5"}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, "\r")
				if got := exitCode(t, err); got != 1 {
					t.Fatalf("exit = %d, want 1\n%s", got, ttyOut)
				}
				if stdout != "" {
					t.Errorf("stdout = %q, want empty", stdout)
				}
			})
		}
	})

	t.Run("affirmative extra and help buttons", func(t *testing.T) {
		cases := []struct {
			name   string
			args   []string
			code   int
			stdout string
		}{
			{"yesno yes", []string{"--default-button", "YES", "--yesno", "Q", "8", "40"}, 0, ""},
			{"yesno extra", []string{"--default-button", "extra", "--extra-button", "--yesno", "Q", "8", "40"}, 3, ""},
			{"yesno missing extra falls back to yes", []string{"--default-button", "extra", "--yesno", "Q", "8", "40"}, 0, ""},
			{"msgbox extra", []string{"--default-button", "extra", "--extra-button", "--msgbox", "Hi", "8", "40"}, 3, ""},
			{"msgbox cancel falls back to ok", []string{"--default-button", "cancel", "--msgbox", "Hi", "8", "40"}, 0, ""},
			{"inputbox ok", []string{"--default-button", "yes", "--inputbox", "Value", "8", "40", "seed"}, 0, "seed"},
			{"inputbox extra", []string{"--default-button", "extra", "--extra-button", "--inputbox", "Value", "8", "40", "seed"}, 3, "seed"},
			{"passwordbox extra", []string{"--default-button", "extra", "--extra-button", "--passwordbox", "Secret", "8", "40"}, 3, ""},
			{"menu ok", []string{"--default-button", "ok", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"}, 0, "a"},
			{"menu extra", []string{"--default-button", "extra", "--extra-button", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"}, 3, "a"},
			{"menu missing extra falls back to ok", []string{"--default-button", "extra", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"}, 0, "a"},
			{"menu help", []string{"--default-button", "help", "--help-button", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"}, 2, "HELP a"},
			{"menu missing help falls back to ok", []string{"--default-button", "help", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"}, 0, "a"},
			{"checklist extra", []string{"--default-button", "extra", "--extra-button", "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}, 3, "a"},
			{"checklist help", []string{"--default-button", "help", "--help-button", "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}, 2, "HELP a"},
			{"radiolist extra", []string{"--default-button", "extra", "--extra-button", "--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}, 3, "a"},
			{"radiolist help", []string{"--default-button", "help", "--help-button", "--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}, 2, "HELP a"},
			{"form extra", []string{"--default-button", "extra", "--extra-button", "--form", "Profile", "12", "50", "2", "Name:", "1", "1", "Alice", "1", "10", "5", "5"}, 3, "Alice\n"},
			{"form help", []string{"--default-button", "help", "--help-button", "--form", "Profile", "12", "50", "2", "Name:", "1", "1", "Alice", "1", "10", "5", "5"}, 2, "HELP Name:"},
			{"fselect ok", []string{"--default-button", "ok", "--fselect", selected, "12", "50"}, 0, selected},
			{"fselect extra", []string{"--default-button", "extra", "--extra-button", "--fselect", selected, "12", "50"}, 3, selected},
			{"calendar ok", []string{"--default-button", "ok", "--calendar", "Pick date", "12", "50", "15", "6", "2026"}, 0, "15/06/2026"},
			{"timebox ok", []string{"--default-button", "yes", "--timebox", "Pick time", "12", "50", "12", "34", "56"}, 0, "12:34:56"},
			{"pause ok", []string{"--default-button", "ok", "--pause", "Wait", "8", "40", "5"}, 0, ""},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, "\r")
				if got := exitCode(t, err); got != tc.code {
					t.Fatalf("exit = %d, want %d\n%s", got, tc.code, ttyOut)
				}
				if stdout != tc.stdout {
					t.Errorf("stdout = %q, want %q", stdout, tc.stdout)
				}
			})
		}
	})

	t.Run("precedence with defaultno nook and no-cancel", func(t *testing.T) {
		cases := []struct {
			name   string
			args   []string
			code   int
			stdout string
		}{
			{"defaultno then default-button ok", []string{"--defaultno", "--default-button", "ok", "--yesno", "Q", "8", "40"}, 0, ""},
			{"default-button ok then defaultno", []string{"--default-button", "ok", "--defaultno", "--yesno", "Q", "8", "40"}, 1, ""},
			{"default-button cancel then defaultno", []string{"--default-button", "cancel", "--defaultno", "--yesno", "Q", "8", "40"}, 1, ""},
			{"defaultno then default-button extra", []string{"--defaultno", "--default-button", "extra", "--extra-button", "--yesno", "Q", "8", "40"}, 3, ""},
			{"no-cancel hides selected cancel and falls back to ok", []string{"--default-button", "cancel", "--no-cancel", "--inputbox", "Value", "8", "40", "seed"}, 0, "seed"},
			{"nook hides selected ok and falls back to cancel", []string{"--nook", "--default-button", "ok", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"}, 1, ""},
			{"nook selects first visible extra", []string{"--nook", "--extra-button", "--default-button", "ok", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"}, 3, "a"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, "\r")
				if got := exitCode(t, err); got != tc.code {
					t.Fatalf("exit = %d, want %d\n%s", got, tc.code, ttyOut)
				}
				if stdout != tc.stdout {
					t.Errorf("stdout = %q, want %q", stdout, tc.stdout)
				}
			})
		}
	})

	t.Run("unknown button name is a localized error", func(t *testing.T) {
		args := boxFirst("--default-button", "bogus", "--msgbox", "Hi", "8", "40")
		stdout, stderr, err := testutil.RunCommand(t, helperCommand(t, args...), "")
		if got := exitCode(t, err); got != 1 {
			t.Fatalf("exit = %d, want 1", got)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.Contains(stderr, `Button name "bogus" unknown`) {
			t.Errorf("error output = %q, want unknown button message", stderr)
		}

		cmd := helperCommand(t, args...)
		for i, env := range cmd.Env {
			if strings.HasPrefix(env, "YOSHINON_LANG=") {
				cmd.Env[i] = "YOSHINON_LANG=ru"
			}
		}
		stdout, stderr, err = testutil.RunCommand(t, cmd, "")
		if got := exitCode(t, err); got != 1 {
			t.Fatalf("localized exit = %d, want 1", got)
		}
		if stdout != "" {
			t.Errorf("localized stdout = %q, want empty", stdout)
		}
		if !strings.Contains(stderr, "Неизвестная кнопка") || !strings.Contains(stderr, "bogus") {
			t.Errorf("localized error output = %q", stderr)
		}
	})
}

func TestExtraButtonLocalizedLabel(t *testing.T) {
	cmd := helperCommand(t, "--extra-button", "--yesno", "Q", "8", "40")
	for i, env := range cmd.Env {
		if strings.HasPrefix(env, "YOSHINON_LANG=") {
			cmd.Env[i] = "YOSHINON_LANG=ru"
		}
	}
	ttyOut, stdout, err := runCommandPTYCaptured(t, cmd, 24, 80, "\t\r")
	if got := exitCode(t, err); got != 3 {
		t.Fatalf("exit = %d, want 3\n%s", got, ttyOut)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(ttyOut, "<Дополнительно>") {
		t.Errorf("Russian extra label missing:\n%s", ttyOut)
	}
}

func TestTimeoutExits255(t *testing.T) {
	start := time.Now()
	_, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(
		"--timeout", "1", "--msgbox", "Waiting", "8", "40")...), 24, 80, "")
	if got := exitCode(t, err); got != 255 {
		t.Fatalf("exit = %d, want 255", got)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if elapsed := time.Since(start); elapsed < 700*time.Millisecond {
		t.Errorf("timeout fired too early: %v", elapsed)
	}
}

func TestExtraButtonTimeoutExits255(t *testing.T) {
	_, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(
		"--extra-button", "--timeout", "1", "--msgbox", "Waiting", "8", "40")...), 24, 80, "")
	if got := exitCode(t, err); got != 255 {
		t.Fatalf("exit = %d, want 255", got)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
}

func TestStage311NoItemsNoTags(t *testing.T) {
	t.Run("no-items renders tags only and omits item rows", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			in   string
			code int
			out  string
		}{
			{
				"menu",
				[]string{"--no-items", "--menu", "Pick", "10", "50", "3",
					"tagA", "tagB"},
				"j\r", 0, "tagB",
			},
			{
				"checklist",
				[]string{"--no-items", "--checklist", "Pick", "10", "50", "3",
					"tagA", "ON", "tagB", "OFF"},
				"j \r", 0, "tagA tagB",
			},
			{
				"radiolist",
				[]string{"--no-items", "--radiolist", "Pick", "10", "50", "3",
					"tagA", "OFF", "tagB", "OFF"},
				"j \r", 0, "tagB",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, tc.in)
				if got := exitCode(t, err); got != tc.code {
					t.Fatalf("exit = %d, want %d\n%s", got, tc.code, ttyOut)
				}
				if stdout != tc.out {
					t.Errorf("stdout = %q, want %q", stdout, tc.out)
				}
				for _, want := range []string{"tagA", "tagB"} {
					if !strings.Contains(ttyOut, want) {
						t.Errorf("output does not contain tag %q:\n%s", want, ttyOut)
					}
				}
				for _, unwanted := range []string{"DescA", "DescB"} {
					if strings.Contains(ttyOut, unwanted) {
						t.Errorf("output contains omitted item %q:\n%s", unwanted, ttyOut)
					}
				}
			})
		}
	})

	t.Run("no-tags renders descriptions and still returns tags", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			in   string
			out  string
		}{
			{
				"menu",
				[]string{"--no-tags", "--menu", "Pick", "10", "50", "3",
					"tagA", "DescAlpha", "tagB", "DescBravo"},
				"j\r", "tagB",
			},
			{
				"checklist",
				[]string{"--no-tags", "--checklist", "Pick", "10", "50", "3",
					"tagA", "DescAlpha", "ON", "tagB", "DescBravo", "OFF"},
				"j \r", "tagA tagB",
			},
			{
				"radiolist",
				[]string{"--no-tags", "--radiolist", "Pick", "10", "50", "3",
					"tagA", "DescAlpha", "ON", "tagB", "DescBravo", "OFF"},
				"j \r", "tagB",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, tc.in)
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
				}
				if stdout != tc.out {
					t.Errorf("stdout = %q, want %q", stdout, tc.out)
				}
				for _, want := range []string{"DescAlpha", "DescBravo"} {
					if !strings.Contains(ttyOut, want) {
						t.Errorf("output does not contain description %q:\n%s", want, ttyOut)
					}
				}
				for _, unwanted := range []string{"tagA", "tagB"} {
					if strings.Contains(ttyOut, unwanted) {
						t.Errorf("output contains hidden tag %q:\n%s", unwanted, ttyOut)
					}
				}
			})
		}
	})

	t.Run("both flags ignore no-items", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			in   string
			out  string
		}{
			{
				"menu",
				[]string{"--no-items", "--no-tags", "--menu", "Pick", "10", "50", "3",
					"tagA", "DescAlpha", "tagB", "DescBravo"},
				"\r", "tagA",
			},
			{
				"checklist",
				[]string{"--no-items", "--no-tags", "--checklist", "Pick", "10", "50", "3",
					"tagA", "DescAlpha", "ON", "tagB", "DescBravo", "OFF"},
				"\r", "tagA",
			},
			{
				"radiolist",
				[]string{"--no-items", "--no-tags", "--radiolist", "Pick", "10", "50", "3",
					"tagA", "DescAlpha", "ON", "tagB", "DescBravo", "OFF"},
				"\r", "tagA",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, tc.in)
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
				}
				if stdout != tc.out {
					t.Errorf("stdout = %q, want %q", stdout, tc.out)
				}
				for _, want := range []string{"DescAlpha", "DescBravo"} {
					if !strings.Contains(ttyOut, want) {
						t.Errorf("output does not contain description %q:\n%s", want, ttyOut)
					}
				}
				for _, unwanted := range []string{"tagA", "tagB"} {
					if strings.Contains(ttyOut, unwanted) {
						t.Errorf("output contains hidden tag %q:\n%s", unwanted, ttyOut)
					}
				}
			})
		}
	})

	t.Run("no-items with item-help uses tag help and tag status help rows", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
		}{
			{
				"menu",
				[]string{"--no-items", "--item-help", "--help-button", "--menu",
					"Pick", "10", "50", "3", "tagA", "MicroHint", "tagB", "ZebraQuip"},
			},
			{
				"checklist",
				[]string{"--no-items", "--item-help", "--help-button", "--checklist",
					"Pick", "10", "50", "3", "tagA", "ON", "MicroHint", "tagB", "OFF", "ZebraQuip"},
			},
			{
				"radiolist",
				[]string{"--no-items", "--item-help", "--help-button", "--radiolist",
					"Pick", "10", "50", "3", "tagA", "ON", "MicroHint", "tagB", "OFF", "ZebraQuip"},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, "j\t\t\t\r")
				if got := exitCode(t, err); got != 2 {
					t.Fatalf("exit = %d, want 2\n%s", got, ttyOut)
				}
				if stdout != "HELP ZebraQuip" {
					t.Errorf("stdout = %q, want %q", stdout, "HELP ZebraQuip")
				}
				if !strings.Contains(ttyOut, "ZebraQuip") {
					t.Errorf("output does not contain help text:\n%s", ttyOut)
				}
			})
		}
	})

	t.Run("row arity errors stay unchanged", func(t *testing.T) {
		cases := [][]string{
			{"--no-tags", "--menu", "pick", "10", "40", "3", "tagA", "DescA", "tagB"},
			{"--no-tags", "--checklist", "pick", "10", "40", "3", "tagA", "DescA", "ON", "tagB"},
			{"--no-items", "--no-tags", "--menu", "pick", "10", "40", "3", "tagA"},
			{"--no-items", "--no-tags", "--checklist", "pick", "10", "40", "3", "tagA", "ON"},
			{"--no-items", "--item-help", "--menu", "pick", "10", "40", "3", "tagA"},
			{"--no-items", "--checklist", "pick", "10", "40", "3", "tagA", "ON", "tagB"},
		}
		for _, args := range cases {
			_, stderr, err := testutil.RunCommand(t, helperCommand(t, boxFirst(args...)...), "")
			if got := exitCode(t, err); got != 1 {
				t.Errorf("%v: exit = %d, want 1", args, got)
			}
			if stderr == "" {
				t.Errorf("%v: no error output", args)
			}
		}
	})
}

func TestStage312VisitItems(t *testing.T) {
	t.Run("list focus overrides defaultno and returns the selection", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			in   string
			out  string
		}{
			{
				"menu",
				[]string{"--visit-items", "--defaultno", "--menu", "Pick", "10", "50", "3",
					"a", "Alpha", "b", "Bravo"},
				"\r", "a",
			},
			{
				"checklist",
				[]string{"--visit-items", "--defaultno", "--checklist", "Pick", "10", "50", "3",
					"a", "Alpha", "ON", "b", "Bravo", "OFF"},
				"\r", "a",
			},
			{
				"radiolist",
				[]string{"--visit-items", "--defaultno", "--radiolist", "Pick", "10", "50", "3",
					"a", "Alpha", "ON", "b", "Bravo", "OFF"},
				"\r", "a",
			},
			{
				"form",
				[]string{"--visit-items", "--defaultno", "--form", "Profile", "12", "50", "2",
					"Name:", "1", "1", "Alice", "1", "10", "5", "5"},
				"\r", "Alice\n",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, tc.in)
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
				}
				if stdout != tc.out {
					t.Errorf("stdout = %q, want %q", stdout, tc.out)
				}
			})
		}
	})

	t.Run("list focus overrides default-button initial focus", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			out  string
		}{
			{
				"menu",
				[]string{"--visit-items", "--default-button", "cancel", "--menu", "Pick", "10", "50", "3",
					"a", "Alpha", "b", "Bravo"},
				"a",
			},
			{
				"form",
				[]string{"--visit-items", "--default-button", "cancel", "--form", "Profile", "12", "50", "2",
					"Name:", "1", "1", "Alice", "1", "10", "5", "5"},
				"Alice\n",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, "\r")
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
				}
				if stdout != tc.out {
					t.Errorf("stdout = %q, want %q", stdout, tc.out)
				}
			})
		}
	})

	t.Run("tab traversal includes the item list", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			out  string
		}{
			{
				"menu",
				[]string{"--visit-items", "--menu", "Pick", "10", "50", "3",
					"a", "Alpha", "b", "Bravo"},
				"a",
			},
			{
				"checklist",
				[]string{"--visit-items", "--checklist", "Pick", "10", "50", "3",
					"a", "Alpha", "ON", "b", "Bravo", "OFF"},
				"a",
			},
			{
				"radiolist",
				[]string{"--visit-items", "--radiolist", "Pick", "10", "50", "3",
					"a", "Alpha", "ON", "b", "Bravo", "OFF"},
				"a",
			},
			{
				"form",
				[]string{"--visit-items", "--form", "Profile", "12", "50", "2",
					"Name:", "1", "1", "Alice", "1", "10", "5", "5"},
				"Alice\n",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, "\t\t\t\r")
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
				}
				if stdout != tc.out {
					t.Errorf("stdout = %q, want %q", stdout, tc.out)
				}
			})
		}
	})

	t.Run("default-item selects the initial list row", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			in   string
			out  string
		}{
			{
				"menu",
				[]string{"--visit-items", "--default-item", "b", "--menu", "Pick", "10", "50", "3",
					"a", "Alpha", "b", "Bravo"},
				"\r", "b",
			},
			{
				"checklist",
				[]string{"--visit-items", "--default-item", "b", "--checklist", "Pick", "10", "50", "3",
					"a", "Alpha", "ON", "b", "Bravo", "OFF"},
				" \r", "a b",
			},
			{
				"radiolist",
				[]string{"--visit-items", "--default-item", "b", "--radiolist", "Pick", "10", "50", "3",
					"a", "Alpha", "ON", "b", "Bravo", "OFF"},
				" \r", "b",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, tc.in)
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
				}
				if stdout != tc.out {
					t.Errorf("stdout = %q, want %q", stdout, tc.out)
				}
			})
		}
	})

	t.Run("tab still reaches cancel and buttons", func(t *testing.T) {
		args := boxFirst("--visit-items", "--defaultno", "--menu", "Pick", "10", "50", "3",
			"a", "Alpha", "b", "Bravo")
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, args...), 24, 80, "\t\t\r")
		if got := exitCode(t, err); got != 1 {
			t.Fatalf("exit = %d, want 1\n%s", got, ttyOut)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
	})
}

func TestStage313ColumnSeparator(t *testing.T) {
	t.Run("aligns menu checklist and radiolist item columns", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			out  string
		}{
			{
				"menu",
				[]string{"--column-separator", "|", "--menu", "Pick", "10", "50", "3",
					"tagA", "Name|Alpha", "tagB", "Longer|B"},
				"tagA",
			},
			{
				"checklist",
				[]string{"--column-separator", "|", "--checklist", "Pick", "10", "50", "3",
					"tagA", "Name|Alpha", "ON", "tagB", "Longer|B", "OFF"},
				"tagA",
			},
			{
				"radiolist",
				[]string{"--column-separator", "|", "--radiolist", "Pick", "10", "50", "3",
					"tagA", "Name|Alpha", "ON", "tagB", "Longer|B", "OFF"},
				"tagA",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, "\r")
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
				}
				if stdout != tc.out {
					t.Errorf("stdout = %q, want %q", stdout, tc.out)
				}
				for _, want := range []string{"Name   Alpha", "Longer B"} {
					if !strings.Contains(ttyOut, want) {
						t.Errorf("output does not contain aligned %q:\n%s", want, ttyOut)
					}
				}
				for _, unwanted := range []string{"Name|Alpha", "Longer|B"} {
					if strings.Contains(ttyOut, unwanted) {
						t.Errorf("output still contains separator %q:\n%s", unwanted, ttyOut)
					}
				}
			})
		}
	})

	t.Run("menu navigation and result keep using tags", func(t *testing.T) {
		args := boxFirst("--column-separator", "|", "--menu", "Pick", "10", "50", "3",
			"tagA", "Name|Alpha", "tagB", "Longer|B")
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, args...), 24, 80, "j\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "tagB" {
			t.Errorf("stdout = %q, want tagB", stdout)
		}
	})

	t.Run("aligns three columns and short rows", func(t *testing.T) {
		args := boxFirst("--column-separator", "::", "--menu", "Pick", "10", "60", "3",
			"tagA", "one::two::1", "tagB", "three::four::22", "tagC", "short::x")
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, args...), 24, 80, "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "tagA" {
			t.Errorf("stdout = %q, want tagA", stdout)
		}
		for _, want := range []string{"one   two  1", "three four 22", "short x"} {
			if !strings.Contains(ttyOut, want) {
				t.Errorf("output does not contain aligned %q:\n%s", want, ttyOut)
			}
		}
		if strings.Contains(ttyOut, "::") {
			t.Errorf("output still contains separator:\n%s", ttyOut)
		}
	})

	t.Run("no-tags aligns descriptions but still returns tags", func(t *testing.T) {
		args := boxFirst("--no-tags", "--column-separator", "|", "--menu", "Pick", "10", "50", "3",
			"tagA", "Name|Alpha", "tagB", "Longer|B")
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, args...), 24, 80, "j\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "tagB" {
			t.Errorf("stdout = %q, want tagB", stdout)
		}
		for _, want := range []string{"Name   Alpha", "Longer B"} {
			if !strings.Contains(ttyOut, want) {
				t.Errorf("output does not contain aligned %q:\n%s", want, ttyOut)
			}
		}
		if strings.Contains(ttyOut, "tagA") || strings.Contains(ttyOut, "tagB") {
			t.Errorf("output shows hidden tags:\n%s", ttyOut)
		}
	})

	t.Run("without the flag rows render as before", func(t *testing.T) {
		args := boxFirst("--menu", "Pick", "10", "50", "3",
			"tagA", "Name|Alpha", "tagB", "Longer|B")
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, args...), 24, 80, "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "tagA" {
			t.Errorf("stdout = %q, want tagA", stdout)
		}
		for _, want := range []string{"Name|Alpha", "Longer|B"} {
			if !strings.Contains(ttyOut, want) {
				t.Errorf("output does not contain raw row %q:\n%s", want, ttyOut)
			}
		}
	})
}

func TestStage314TabCorrect(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tabs.txt")
	if err := os.WriteFile(path, []byte("a\tb\nab\tcd\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("textbox expands tabs to tab stops", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			want []string
		}{
			{
				"default width 8",
				[]string{"--tab-correct", "--textbox", path, "10", "50"},
				[]string{"a       b", "ab      cd"},
			},
			{
				"explicit width 4",
				[]string{"--tab-correct", "--tab-len", "4", "--textbox", path, "10", "50"},
				[]string{"a   b", "ab  cd"},
			},
			{
				"zero width uses default 8",
				[]string{"--tab-correct", "--tab-len", "0", "--textbox", path, "10", "50"},
				[]string{"a       b", "ab      cd"},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(tc.args...)...), 24, 80, "\r")
				if got := exitCode(t, err); got != 0 {
					t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
				}
				if stdout != "" {
					t.Errorf("stdout = %q, want empty", stdout)
				}
				for _, want := range tc.want {
					if !strings.Contains(ttyOut, want) {
						t.Errorf("output does not contain expanded %q:\n%s", want, ttyOut)
					}
				}
				if strings.Contains(ttyOut, "\t") {
					t.Errorf("output still contains raw tab bytes:\n%q", ttyOut)
				}
			})
		}
	})

	t.Run("without tab-correct textbox does not expand tabs", func(t *testing.T) {
		// Bubble Tea's renderer drops C0 controls, so raw tabs do not reach
		// the PTY; verify the text around the tab is intact and --tab-len was
		// not applied.
		ttyOut, _, err := runCommandPTYCaptured(t, helperCommand(t,
			boxFirst("--tab-len", "4", "--textbox", path, "10", "50")...), 24, 80, "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if strings.Contains(ttyOut, "a   b") || strings.Contains(ttyOut, "ab  cd") {
			t.Errorf("textbox expanded tabs without --tab-correct:\n%q", ttyOut)
		}
		if !strings.Contains(ttyOut, "ab") {
			t.Errorf("textbox did not render text around the tab:\n%q", ttyOut)
		}
	})

	t.Run("other widgets map tabs to a single space", func(t *testing.T) {
		ttyOut, _, err := runCommandPTYCaptured(t, helperCommand(t,
			boxFirst("--tab-correct", "--tab-len", "4", "--msgbox", "a\tb", "8", "40")...), 24, 80, "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("msgbox exit = %d, want 0\n%s", got, ttyOut)
		}
		if !strings.Contains(ttyOut, "a b") {
			t.Errorf("msgbox output does not contain a single-space tab replacement:\n%s", ttyOut)
		}
		if strings.Contains(ttyOut, "a   b") {
			t.Errorf("msgbox used --tab-len instead of a single space:\n%s", ttyOut)
		}
		if strings.Contains(ttyOut, "\t") {
			t.Errorf("msgbox output still contains a raw tab")
		}

		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t,
			boxFirst("--tab-correct", "--menu", "Pick\tnow", "10", "50", "3",
				"tagA", "Name\tAlpha", "tagB", "Bravo")...), 24, 80, "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("menu exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "tagA" {
			t.Errorf("menu stdout = %q, want tagA", stdout)
		}
		for _, want := range []string{"Pick now", "Name Alpha"} {
			if !strings.Contains(ttyOut, want) {
				t.Errorf("menu output does not contain %q:\n%s", want, ttyOut)
			}
		}
		if strings.Contains(ttyOut, "\t") {
			t.Errorf("menu output still contains a raw tab")
		}
	})

	t.Run("without tab-correct other widgets keep raw tabs", func(t *testing.T) {
		// Migrated widgets render through Bubble Tea, whose renderer drops C0
		// controls but must not apply --tab-len expansion without
		// --tab-correct.
		ttyOut, _, err := runCommandPTYCaptured(t, helperCommand(t,
			boxFirst("--tab-len", "4", "--inputbox", "a\tb", "8", "40")...), 24, 80, "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if strings.Contains(ttyOut, "a   b") {
			t.Errorf("inputbox expanded tab without --tab-correct:\n%q", ttyOut)
		}
		if !strings.Contains(ttyOut, "ab") {
			t.Errorf("inputbox did not render message text around the tab:\n%q", ttyOut)
		}

		formOut, _, err := runCommandPTYCaptured(t, helperCommand(t,
			boxFirst("--tab-len", "4", "--form", "a\tb", "12", "40", "1", "Field", "1", "1", "x", "1", "10", "5", "5")...), 24, 80, "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("form exit = %d, want 0\n%s", got, formOut)
		}
		if strings.Contains(formOut, "a   b") {
			t.Errorf("form expanded tab without --tab-correct:\n%q", formOut)
		}
		if !strings.Contains(formOut, "ab") {
			t.Errorf("form did not render message text around the tab:\n%q", formOut)
		}
	})

	t.Run("progressbox converts tabs when tab-correct is set", func(t *testing.T) {
		out, err := testutil.RunCommandPTY(t, helperCommand(t,
			boxFirst("--progressbox", "Working", "8", "40")...), 24, 80,
			"a\tb\n", false)
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("progressbox without flag exit = %d, want 0\n%s", got, out)
		}
		if !strings.Contains(out, "\t") {
			t.Errorf("progressbox lost raw tab without --tab-correct:\n%q", out)
		}
		out, err = testutil.RunCommandPTY(t, helperCommand(t,
			boxFirst("--tab-correct", "--progressbox", "Working", "8", "40")...), 24, 80,
			"a\tb\n", false)
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("progressbox with flag exit = %d, want 0\n%s", got, out)
		}
		if !strings.Contains(out, "a b") || strings.Contains(out, "\t") {
			t.Errorf("progressbox did not convert tabs under --tab-correct:\n%q", out)
		}
	})

	t.Run("tab-len errors are reported", func(t *testing.T) {
		for _, args := range [][]string{
			{"--tab-len"},
			{"--tab-len", "abc", "--msgbox", "x", "8", "40"},
			{"--tab-len", "-1", "--msgbox", "x", "8", "40"},
		} {
			_, stderr, err := testutil.RunCommand(t, helperCommand(t, args...), "")
			if got := exitCode(t, err); got != 1 {
				t.Errorf("%v: exit = %d, want 1", args, got)
			}
			if stderr == "" {
				t.Errorf("%v: no error output", args)
			}
		}
	})
}

func TestStage315InputFD(t *testing.T) {
	runWithInputFD := func(t *testing.T, cmd *exec.Cmd, rows, cols uint16, stdinData, keys string) (ttyOut, stdout string, err error) {
		t.Helper()
		master, slave := testutil.OpenPTY(t, rows, cols)
		cmd.Stdin = strings.NewReader(stdinData)
		cmd.Stderr = slave
		cmd.ExtraFiles = []*os.File{slave} // fd 3 in the child
		var out bytes.Buffer
		cmd.Stdout = &out
		if err := cmd.Start(); err != nil {
			_ = slave.Close()
			_ = master.Close()
			t.Fatalf("start command: %v", err)
		}
		_ = slave.Close()
		tty := &ptyOutputSignal{ready: make(chan struct{})}
		done := make(chan struct{})
		go func() {
			_, _ = io.Copy(tty, master)
			close(done)
		}()
		if keys != "" {
			select {
			case <-tty.ready:
				time.Sleep(20 * time.Millisecond)
			case <-time.After(20 * time.Second):
			}
			_, _ = master.WriteString(keys)
		}
		err = cmd.Wait()
		<-done
		_ = master.Close()
		return tty.String(), out.String(), err
	}

	t.Run("msgbox reads keyboard from input-fd instead of stdin", func(t *testing.T) {
		cmd := helperCommand(t, boxFirst("--input-fd", "3", "--msgbox", "Hello from fd", "8", "40")...)
		ttyOut, _, err := runWithInputFD(t, cmd, 24, 80, "WRONG\n", "\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if !strings.Contains(ttyOut, "Hello from fd") {
			t.Errorf("msgbox did not render message:\n%s", ttyOut)
		}
	})

	t.Run("inputbox accepts typed text through input-fd", func(t *testing.T) {
		cmd := helperCommand(t, boxFirst("--input-fd", "3", "--inputbox", "Name", "8", "40")...)
		ttyOut, stdout, err := runWithInputFD(t, cmd, 24, 80, "WRONG\n", "typed\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "typed" {
			t.Errorf("stdout = %q, want typed (stdin data must not be used)\n%s", stdout, ttyOut)
		}
	})

	t.Run("explicit input-fd 0 uses stdin", func(t *testing.T) {
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t,
			boxFirst("--input-fd", "0", "--inputbox", "Name", "8", "40")...), 24, 80, "zero\r")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		if stdout != "zero" {
			t.Errorf("stdout = %q, want zero\n%s", stdout, ttyOut)
		}
	})

	t.Run("gauge keeps reading data from stdin with input-fd", func(t *testing.T) {
		cmd := helperCommand(t, boxFirst("--input-fd", "3", "--gauge", "Loading", "8", "40")...)
		ttyOut, _, err := runWithInputFD(t, cmd, 24, 80, "50\n100\n", "")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		for _, want := range []string{"Loading", "50%", "100%"} {
			if !strings.Contains(ttyOut, want) {
				t.Errorf("gauge output does not contain %q:\n%s", want, ttyOut)
			}
		}
	})

	t.Run("progressbox keeps reading data from stdin with input-fd", func(t *testing.T) {
		cmd := helperCommand(t, boxFirst("--input-fd", "3", "--progressbox", "Working", "8", "40")...)
		ttyOut, _, err := runWithInputFD(t, cmd, 24, 80, "alpha\nbeta\n", "")
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
		}
		for _, want := range []string{"Working", "alpha", "beta"} {
			if !strings.Contains(ttyOut, want) {
				t.Errorf("progressbox output does not contain %q:\n%s", want, ttyOut)
			}
		}
	})

	t.Run("unusable input-fd is a localized error", func(t *testing.T) {
		_, stderr, err := testutil.RunCommand(t, helperCommand(t,
			boxFirst("--lang", "ru", "--input-fd", "12345", "--msgbox", "x", "8", "40")...), "")
		if got := exitCode(t, err); got != 1 {
			t.Errorf("exit = %d, want 1", got)
		}
		if !strings.Contains(stderr, "Не удалось открыть input-fd") {
			t.Errorf("error is not the localized input-fd message: %q", stderr)
		}

		writeOnly, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer writeOnly.Close()
		cmd := helperCommand(t, boxFirst("--input-fd", "3", "--msgbox", "x", "8", "40")...)
		cmd.ExtraFiles = []*os.File{writeOnly}
		_, stderr, err = testutil.RunCommand(t, cmd, "")
		if got := exitCode(t, err); got != 1 {
			t.Errorf("write-only fd: exit = %d, want 1", got)
		}
		if !strings.Contains(stderr, "input-fd") {
			t.Errorf("write-only fd error does not mention input-fd: %q", stderr)
		}
	})

	t.Run("input-fd value errors are reported", func(t *testing.T) {
		for _, args := range [][]string{
			{"--input-fd"},
			{"--input-fd", "abc", "--msgbox", "x", "8", "40"},
			{"--input-fd", "-1", "--msgbox", "x", "8", "40"},
		} {
			_, stderr, err := testutil.RunCommand(t, helperCommand(t, boxFirst(args...)...), "")
			if got := exitCode(t, err); got != 1 {
				t.Errorf("%v: exit = %d, want 1", args, got)
			}
			if stderr == "" {
				t.Errorf("%v: no error output", args)
			}
		}
	})
}

func TestStage316Mouse(t *testing.T) {
	click := func(col, row int) string {
		return fmt.Sprintf("\033[<0;%d;%dM\033[<0;%d;%dm", col, row, col, row)
	}
	wheel := func(button int) string {
		return fmt.Sprintf("\033[<%d;40;14M", button)
	}
	run := func(t *testing.T, input string, args ...string) (ttyOut, stdout string, code int) {
		t.Helper()
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, input)
		return ttyOut, stdout, exitCode(t, err)
	}

	t.Run("tracking sequences toggle and no-mouse is silent", func(t *testing.T) {
		out, _, code := run(t, "\r", "--yesno", "Q", "8", "40")
		if code != 0 {
			t.Fatalf("default yesno exit = %d, want 0\n%s", code, out)
		}
		for _, seq := range []string{
			"\033[?1002h", "\033[?1006h",
			"\033[?1002l", "\033[?1003l", "\033[?1006l",
		} {
			if !strings.Contains(out, seq) {
				t.Errorf("default mouse output does not contain %q", seq)
			}
		}
		noMouse, _, code := run(t, "\r", "--no-mouse", "--yesno", "Q", "8", "40")
		if code != 0 {
			t.Fatalf("--no-mouse yesno exit = %d, want 0\n%s", code, noMouse)
		}
		for _, seq := range []string{"\033[?1002", "\033[?1003", "\033[?1006"} {
			if strings.Contains(noMouse, seq) {
				t.Errorf("--no-mouse output contains tracking sequence %q", seq)
			}
		}
		sanitized := strings.NewReplacer(
			"\033[?1002h", "", "\033[?1006h", "",
			"\033[?1002l", "", "\033[?1003l", "", "\033[?1006l", "",
		).Replace(out)
		if sanitized != noMouse {
			t.Errorf("non-mouse output changed besides tracking sequences:\n default: %q\n no-mouse: %q", sanitized, noMouse)
		}
	})

	t.Run("button click focuses and double-click activates", func(t *testing.T) {
		// Terminal 24x80, yesno 8x40: buttons at row 16, column 23.
		out, _, code := run(t, click(58, 16)+"\r", "--yesno", "Q", "8", "40")
		if code != 1 {
			t.Errorf("click No then Enter exit = %d, want 1\n%s", code, out)
		}
		out, _, code = run(t, click(25, 16)+click(25, 16), "--yesno", "Q", "8", "40")
		if code != 0 {
			t.Errorf("double-click Yes exit = %d, want 0\n%s", code, out)
		}
		out, _, code = run(t, click(58, 16)+"\r", "--no-mouse", "--yesno", "Q", "8", "40")
		if code != 0 {
			t.Errorf("--no-mouse ignored No click? exit = %d, want 0\n%s", code, out)
		}
		// 8x40 msgbox with Extra: OK starts at column 23, Extra at column 55.
		out, _, code = run(t, click(56, 16)+"\r", "--msgbox", "--extra-button", "Hi", "8", "40")
		if code != 3 {
			t.Errorf("msgbox Extra click + Enter exit = %d, want 3\n%s", code, out)
		}
		out, _, code = run(t, click(56, 16)+click(56, 16), "--msgbox", "--extra-button", "Hi", "8", "40")
		if code != 3 {
			t.Errorf("msgbox double-click Extra exit = %d, want 3\n%s", code, out)
		}
	})

	menuArgs := []string{
		"--menu", "Pick", "10", "50", "3",
		"a", "Alpha", "b", "Bravo", "c", "Charlie", "d", "Delta", "e", "Echo",
	}
	t.Run("menu click selects row and wheel scrolls", func(t *testing.T) {
		// 10x50 menu, 3 visible rows: list starts at row 13, column 38.
		out, stdout, code := run(t, click(38, 15)+"\r", menuArgs...)
		if code != 0 || stdout != "c" {
			t.Errorf("click row 3 + Enter = code %d stdout %q, want 0 and c\n%s", code, stdout, out)
		}
		out, stdout, code = run(t, strings.Repeat(wheel(65), 4)+"\r", menuArgs...)
		if code != 0 || stdout != "e" {
			t.Errorf("wheel down 4 + Enter = code %d stdout %q, want 0 and e\n%s", code, stdout, out)
		}
		out, stdout, code = run(t, wheel(65)+wheel(65)+wheel(64)+"\r", menuArgs...)
		if code != 0 || stdout != "b" {
			t.Errorf("wheel down 2 up 1 + Enter = code %d stdout %q, want 0 and b\n%s", code, stdout, out)
		}
		out, stdout, code = run(t, click(38, 15)+"\r", append([]string{"--no-mouse"}, menuArgs...)...)
		if code != 0 || stdout != "a" {
			t.Errorf("--no-mouse click + Enter = code %d stdout %q, want 0 and a\n%s", code, stdout, out)
		}
		out, stdout, code = run(t, strings.Repeat(wheel(65), 4)+"\r", append([]string{"--no-mouse"}, menuArgs...)...)
		if code != 0 || stdout != "a" {
			t.Errorf("--no-mouse wheel + Enter = code %d stdout %q, want 0 and a\n%s", code, stdout, out)
		}
	})

	t.Run("textbox wheel scrolls", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "lines.txt")
		var lines strings.Builder
		for i := 1; i <= 10; i++ {
			fmt.Fprintf(&lines, "L%02d\n", i)
		}
		if err := os.WriteFile(file, []byte(lines.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		// 8x40 textbox shows 5 content rows; two wheel downs reveal L07.
		out, _, code := run(t, wheel(65)+wheel(65)+"\r", "--textbox", file, "8", "40")
		if code != 0 {
			t.Fatalf("textbox wheel exit = %d, want 0\n%s", code, out)
		}
		if !strings.Contains(out, "L07") {
			t.Errorf("textbox wheel did not scroll to L07:\n%s", out)
		}
		noMouse, _, code := run(t, wheel(65)+wheel(65)+"\r", "--no-mouse", "--textbox", file, "8", "40")
		if code != 0 {
			t.Fatalf("--no-mouse textbox exit = %d, want 0\n%s", code, noMouse)
		}
		if strings.Contains(noMouse, "L07") {
			t.Errorf("--no-mouse textbox scrolled unexpectedly:\n%s", noMouse)
		}
	})

	t.Run("text input widgets accept field clicks and button clicks", func(t *testing.T) {
		// 8x40 inputbox: field row 14, column 23; Cancel button row 16, column 53.
		out, stdout, code := run(t, click(25, 14)+"hi\r", "--inputbox", "Name", "8", "40")
		if code != 0 || stdout != "hi" {
			t.Errorf("inputbox field click = code %d stdout %q, want 0 and hi\n%s", code, stdout, out)
		}
		out, _, code = run(t, click(55, 16)+"\r", "--inputbox", "Name", "8", "40")
		if code != 1 {
			t.Errorf("inputbox Cancel click + Enter exit = %d, want 1\n%s", code, out)
		}
		out, stdout, code = run(t, click(25, 14)+"pw\r", "--passwordbox", "Pass", "8", "40")
		if code != 0 || stdout != "pw" {
			t.Errorf("passwordbox field click = code %d stdout %q, want 0 and pw\n%s", code, stdout, out)
		}
	})

	t.Run("list widgets select clicked rows", func(t *testing.T) {
		checkArgs := []string{
			"--checklist", "Pick", "10", "50", "3",
			"a", "Alpha", "off", "b", "Bravo", "off", "c", "Charlie", "off",
		}
		out, stdout, code := run(t, click(38, 15)+" \r", checkArgs...)
		if code != 0 || stdout != "c" {
			t.Errorf("checklist click + space = code %d stdout %q, want 0 and c\n%s", code, stdout, out)
		}
		radioArgs := []string{
			"--radiolist", "Pick", "10", "50", "3",
			"a", "Alpha", "off", "b", "Bravo", "off", "c", "Charlie", "off",
		}
		out, stdout, code = run(t, click(38, 14)+" \r", radioArgs...)
		if code != 0 || stdout != "b" {
			t.Errorf("radiolist click + space = code %d stdout %q, want 0 and b\n%s", code, stdout, out)
		}
	})

	t.Run("form fselect calendar timebox and pause mouse", func(t *testing.T) {
		// 12x50 form: base row 10, second field row 11 col 41; field x=25
		// relative to inner column 17.
		formArgs := []string{
			"--form", "F", "12", "50", "2",
			"Name:", "1", "1", "Alice", "2", "1", "10", "0",
			"City:", "1", "25", "Paris", "2", "25", "10", "0",
		}
		out, stdout, code := run(t, click(42, 11)+"!\r", formArgs...)
		if code != 0 || stdout != "Alice\nParis!\n" {
			t.Errorf("form field click = code %d stdout %q, want 0 and Alice\\nParis!\\n\n%s", code, stdout, out)
		}

		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "aa.txt"), []byte("a"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "bb.txt"), []byte("b"), 0o644); err != nil {
			t.Fatal(err)
		}
		out, stdout, code = run(t, click(20, 13)+"\r", "--fselect", dir+"/", "10", "50")
		if code != 0 || stdout != filepath.Join(dir, "bb.txt") {
			t.Errorf("fselect list click = code %d stdout %q, want 0 and %q\n%s", code, stdout, filepath.Join(dir, "bb.txt"), out)
		}
		// Tab to the list, wheel down from aa.txt to bb.txt, then Enter accepts.
		out, stdout, code = run(t, "\t"+wheel(65)+"\r", "--fselect", dir+"/", "10", "50")
		if code != 0 || stdout != filepath.Join(dir, "bb.txt") {
			t.Errorf("fselect wheel = code %d stdout %q, want 0 and %q\n%s", code, stdout, filepath.Join(dir, "bb.txt"), out)
		}
		// --no-mouse ignores row clicks and wheel input.
		out, stdout, code = run(t, click(20, 13)+wheel(65)+"\r", "--no-mouse", "--fselect", dir+"/", "10", "50")
		if code != 0 || stdout != dir+"/" {
			t.Errorf("fselect no-mouse = code %d stdout %q, want 0 and %q\n%s", code, stdout, dir+"/", out)
		}
		if strings.Contains(out, "\033[?1002") || strings.Contains(out, "\033[?1006") {
			t.Errorf("fselect --no-mouse output contains tracking sequence:\n%s", out)
		}

		// 12x50 calendar for December 2026: day 10 is at row 13, column 43.
		out, stdout, code = run(t, click(43, 13)+"\r", "--calendar", "D", "12", "50", "24", "12", "2026")
		if code != 0 || stdout != "10/12/2026" {
			t.Errorf("calendar day click = code %d stdout %q, want 0 and 10/12/2026\n%s", code, stdout, out)
		}

		// 8x40 timebox: time row 13, hour cell columns 34..37.
		out, stdout, code = run(t, click(35, 13)+"+\r", "--timebox", "T", "8", "40", "10", "20", "30")
		if code != 0 || stdout != "11:20:30" {
			t.Errorf("timebox hour click = code %d stdout %q, want 0 and 11:20:30\n%s", code, stdout, out)
		}

		// 8x40 pause: Cancel button row 16, column 53.
		out, _, code = run(t, click(55, 16)+click(55, 16), "--pause", "P", "8", "40", "5")
		if code != 1 {
			t.Errorf("pause double-click Cancel exit = %d, want 1\n%s", code, out)
		}
	})
}

func TestStage317Scrollbar(t *testing.T) {
	run := func(t *testing.T, args []string, input string) (ttyOut, stdout string, code int) {
		t.Helper()
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, input)
		return ttyOut, stdout, exitCode(t, err)
	}
	assertBar := func(t *testing.T, label, out string, want bool) {
		t.Helper()
		has := strings.Contains(out, "█") && strings.Contains(out, "░")
		if has != want {
			t.Errorf("%s scrollbar present = %v, want %v\n%s", label, has, want, out)
		}
	}

	t.Run("textbox", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "lines.txt")
		var lines strings.Builder
		for i := 1; i <= 10; i++ {
			fmt.Fprintf(&lines, "L%02d\n", i)
		}
		if err := os.WriteFile(file, []byte(lines.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		out, _, code := run(t, []string{"--scrollbar", "--textbox", file, "8", "40"}, "\r")
		if code != 0 {
			t.Fatalf("textbox exit = %d, want 0\n%s", code, out)
		}
		assertBar(t, "textbox", out, true)
		out, _, code = run(t, []string{"--textbox", file, "8", "40"}, "\r")
		if code != 0 {
			t.Fatalf("textbox without flag exit = %d, want 0\n%s", code, out)
		}
		assertBar(t, "textbox without flag", out, false)
	})

	listArgs := func(box string) []string {
		args := []string{"--scrollbar", box, "Pick", "10", "50", "3"}
		for _, row := range [][3]string{{"a", "Alpha", "off"}, {"b", "Bravo", "off"}, {"c", "Charlie", "off"}, {"d", "Delta", "off"}, {"e", "Echo", "off"}} {
			if box == "--menu" {
				args = append(args, row[0], row[1])
			} else {
				args = append(args, row[0], row[1], row[2])
			}
		}
		return args
	}
	for _, box := range []string{"--menu", "--checklist", "--radiolist"} {
		t.Run(strings.TrimPrefix(box, "--"), func(t *testing.T) {
			out, _, code := run(t, listArgs(box), "\r")
			if code != 0 {
				t.Fatalf("%s exit = %d, want 0\n%s", box, code, out)
			}
			assertBar(t, box, out, true)
			plain := listArgs(box)
			plain = append([]string{plain[1]}, plain[2:]...)
			out, _, code = run(t, plain, "\r")
			if code != 0 {
				t.Fatalf("%s without flag exit = %d, want 0\n%s", box, code, out)
			}
			assertBar(t, box+" without flag", out, false)
		})
	}

	t.Run("scrollbar ignores mouse clicks", func(t *testing.T) {
		click := func(col, row int) string {
			return fmt.Sprintf("\033[<0;%d;%dM\033[<0;%d;%dm", col, row, col, row)
		}
		args := append([]string{"--default-item", "c"}, listArgs("--menu")...)
		// 10x50 menu on 24x80: scrollbar column is 66, list rows start at 13.
		out, stdout, code := run(t, args, click(66, 13)+"\r")
		if code != 0 || stdout != "c" {
			t.Errorf("scrollbar click changed menu selection: code %d stdout %q, want 0 and c\n%s", code, stdout, out)
		}
	})

	t.Run("form", func(t *testing.T) {
		args := []string{
			"--scrollbar", "--form", "Fill", "12", "50", "2",
			"One:", "1", "1", "one", "1", "10", "8", "0",
			"Two:", "2", "1", "two", "2", "10", "8", "0",
			"Three:", "3", "1", "three", "3", "10", "8", "0",
			"Four:", "4", "1", "four", "4", "10", "8", "0",
		}
		out, _, code := run(t, args, "\r")
		if code != 0 {
			t.Fatalf("form exit = %d, want 0\n%s", code, out)
		}
		assertBar(t, "form", out, true)
		plain := append([]string{args[1]}, args[2:]...)
		out, _, code = run(t, plain, "\r")
		if code != 0 {
			t.Fatalf("form without flag exit = %d, want 0\n%s", code, out)
		}
		assertBar(t, "form without flag", out, false)
	})

	t.Run("fselect and dselect", func(t *testing.T) {
		dir := t.TempDir()
		for i := 0; i < 6; i++ {
			if err := os.Mkdir(filepath.Join(dir, fmt.Sprintf("D%02d", i)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("F%02d.txt", i)), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		for _, box := range []string{"--fselect", "--dselect"} {
			t.Run(strings.TrimPrefix(box, "--"), func(t *testing.T) {
				out, _, code := run(t, []string{"--scrollbar", box, dir + "/", "10", "50"}, "\r")
				if code != 0 {
					t.Fatalf("%s scrollbar exit = %d, want 0\n%s", box, code, out)
				}
				assertBar(t, box, out, true)
				plain := []string{box, dir + "/", "10", "50"}
				out, _, code = run(t, plain, "\r")
				if code != 0 {
					t.Fatalf("%s without flag exit = %d, want 0\n%s", box, code, out)
				}
				assertBar(t, box+" without flag", out, false)
			})
		}
	})
}

func TestStage318NavigationAndShortcuts(t *testing.T) {
	run := func(t *testing.T, args []string, input string) (ttyOut, stdout string, code int) {
		t.Helper()
		ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(args...)...), 24, 80, input)
		return ttyOut, stdout, exitCode(t, err)
	}

	longMenu := []string{"--menu", "Pick", "12", "50", "3",
		"alpha", "Alpha", "bravo", "Bravo", "charlie", "Charlie",
		"delta", "Delta", "echo", "Echo", "foxtrot", "Foxtrot"}

	t.Run("menu Home End PageUp PageDown and default-item", func(t *testing.T) {
		cases := []struct {
			name  string
			args  []string
			input string
			want  string
		}{
			{"end", longMenu, "\x1b[F\r", "foxtrot"},
			{"home", append([]string{"--default-item", "delta"}, longMenu...), "\x1b[H\r", "alpha"},
			{"pgdown", longMenu, "\x1b[6~\r", "delta"},
			{"pgup", longMenu, "\x1b[F\x1b[5~\r", "charlie"},
			{"default-item", append([]string{"--default-item", "delta"}, longMenu...), "\r", "delta"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				out, stdout, code := run(t, tc.args, tc.input)
				if code != 0 {
					t.Fatalf("exit = %d, want 0\n%s", code, out)
				}
				if stdout != tc.want {
					t.Errorf("stdout = %q, want %q\n%s", stdout, tc.want, out)
				}
			})
		}
	})

	t.Run("first-letter tag shortcuts cycle and ignore case", func(t *testing.T) {
		args := []string{"--menu", "Pick", "12", "50", "3",
			"alpha", "Alpha", "bravo", "Bravo", "alice", "Alice", "charlie", "Charlie"}
		for _, tc := range []struct {
			name  string
			input string
			want  string
		}{
			{"next match", "a\r", "alice"},
			{"cycle matches", "aa\r", "alpha"},
			{"uppercase key", "A\r", "alice"},
			{"unknown letter", "z\r", "alpha"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				out, stdout, code := run(t, args, tc.input)
				if code != 0 {
					t.Fatalf("exit = %d, want 0\n%s", code, out)
				}
				if stdout != tc.want {
					t.Errorf("stdout = %q, want %q\n%s", stdout, tc.want, out)
				}
			})
		}
	})

	t.Run("checklist and radiolist shortcuts keep toggle semantics", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			want string
		}{
			{
				"checklist",
				[]string{"--checklist", "Pick", "12", "50", "3",
					"alpha", "Alpha", "OFF", "bravo", "Bravo", "OFF", "charlie", "Charlie", "OFF"},
				"charlie",
			},
			{
				"radiolist",
				[]string{"--radiolist", "Pick", "12", "50", "3",
					"alpha", "Alpha", "ON", "bravo", "Bravo", "OFF", "charlie", "Charlie", "OFF"},
				"charlie",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				out, stdout, code := run(t, tc.args, "c \r")
				if code != 0 {
					t.Fatalf("exit = %d, want 0\n%s", code, out)
				}
				if stdout != tc.want {
					t.Errorf("stdout = %q, want %q\n%s", stdout, tc.want, out)
				}
			})
		}
	})

	t.Run("shortcuts compose with no-items and no-tags", func(t *testing.T) {
		out, stdout, code := run(t, []string{"--no-items", "--menu", "Pick", "12", "50", "3",
			"alpha", "beta", "gamma"}, "b\r")
		if code != 0 || stdout != "beta" {
			t.Errorf("no-items hotkey: code %d stdout %q, want 0 and beta\n%s", code, stdout, out)
		}

		noTags := []string{"--no-tags", "--menu", "Pick", "12", "50", "3",
			"x", "Alice", "y", "Bob", "z", "Carol"}
		out, stdout, code = run(t, noTags, "c\r")
		if code != 0 || stdout != "z" {
			t.Errorf("no-tags displayed description hotkey: code %d stdout %q, want 0 and z\n%s", code, stdout, out)
		}
		out, stdout, code = run(t, noTags, "x\r")
		if code != 0 || stdout != "x" {
			t.Errorf("no-tags hidden tag shortcut moved cursor: code %d stdout %q, want 0 and x\n%s", code, stdout, out)
		}
		out, stdout, code = run(t, append([]string{"--default-item", "y"}, noTags...), "\r")
		if code != 0 || stdout != "y" {
			t.Errorf("no-tags default-item: code %d stdout %q, want 0 and y\n%s", code, stdout, out)
		}
	})

	t.Run("visit-items shortcut target follows focus", func(t *testing.T) {
		args := []string{"--visit-items", "--menu", "Pick", "12", "50", "3",
			"alpha", "Alpha", "bravo", "Bravo", "charlie", "Charlie"}

		out, stdout, code := run(t, args, "b\r")
		if code != 0 || stdout != "bravo" {
			t.Errorf("list-focused shortcut: code %d stdout %q, want 0 and bravo\n%s", code, stdout, out)
		}
		out, stdout, code = run(t, args, "\tc")
		if code != 1 || stdout != "" {
			t.Errorf("button-focused shortcut: code %d stdout %q, want 1 and empty\n%s", code, stdout, out)
		}
		out, stdout, code = run(t, args, "\to")
		if code != 0 || stdout != "alpha" {
			t.Errorf("OK button shortcut: code %d stdout %q, want 0 and alpha\n%s", code, stdout, out)
		}
		out, stdout, code = run(t, args, "\tb\t\t\r")
		if code != 0 || stdout != "alpha" {
			t.Errorf("tag shortcut while on buttons moved list: code %d stdout %q, want 0 and alpha\n%s", code, stdout, out)
		}
	})
}

func TestStage319ThemeHelpAndScrollbar(t *testing.T) {
	dir := t.TempDir()
	content := "helpbg=1;10;20\nhelpfg=2;20;30\n" +
		"scrollbarthumb=3;30;40\nscrollbarthumbfg=4;40;50\n" +
		"scrollbartrack=5;50;60\nscrollbartrackfg=6;60;70\n"
	if err := os.WriteFile(filepath.Join(dir, "custom"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	// Bubble Tea's renderer normalizes Canvas cell styles into a single
	// SGR sequence per style run (foreground before background).
	thumb := "\x1b[38;2;4;40;50;48;2;3;30;40m" + "█"
	track := "\x1b[38;2;6;60;70;48;2;5;50;60m" + "░"

	run := func(t *testing.T, args []string, input string) (string, string, int) {
		t.Helper()
		cmd := helperCommand(t, boxFirst(append([]string{"--theme", "custom"}, args...)...)...)
		cmd.Env = append(cmd.Env, "YOSHINON_THEME_DIR="+dir)
		out, stdout, err := runCommandPTYCaptured(t, cmd, 24, 80, input)
		return out, stdout, exitCode(t, err)
	}

	t.Run("menu help line and scrollbar", func(t *testing.T) {
		args := []string{"--scrollbar", "--item-help", "--menu", "Pick", "10", "50", "3",
			"a", "Alpha", "Hint Alpha",
			"b", "Bravo", "Hint Bravo",
			"c", "Charlie", "Hint Charlie",
			"d", "Delta", "Hint Delta",
			"e", "Echo", "Hint Echo"}
		out, stdout, code := run(t, args, "\r")
		if code != 0 || stdout != "a" {
			t.Fatalf("menu exit = %d stdout = %q, want 0 and a\n%s", code, stdout, out)
		}
		// Bubble Tea's renderer normalizes the Canvas cell styles into a
		// single SGR sequence per style run (foreground before background).
		for _, want := range []string{
			"\x1b[38;2;4;40;50;48;2;3;30;40m█",
			"\x1b[38;2;6;60;70;48;2;5;50;60m░",
			"\x1b[38;2;2;20;30;48;2;1;10;20;1m Hint Alpha",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("menu output does not contain normalized theme sequence %q:\n%s", want, out)
			}
		}
	})

	t.Run("textbox scrollbar", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "lines.txt")
		if err := os.WriteFile(file, []byte("one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out, stdout, code := run(t, []string{"--scrollbar", "--textbox", file, "8", "40"}, "\r")
		if code != 0 || stdout != "" {
			t.Fatalf("textbox exit = %d stdout = %q, want 0 and empty\n%s", code, stdout, out)
		}
		for _, want := range []string{thumb, track} {
			if !strings.Contains(out, want) {
				t.Errorf("textbox output does not contain theme sequence %q:\n%s", want, out)
			}
		}
	})

	t.Run("fselect scrollbar", func(t *testing.T) {
		dir := t.TempDir()
		for i := 0; i < 8; i++ {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("F%02d.txt", i)), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		out, stdout, code := run(t, []string{"--scrollbar", "--fselect", dir + "/", "10", "50"}, "\r")
		if code != 0 || stdout != dir+"/" {
			t.Fatalf("fselect exit = %d stdout = %q, want 0 and %q\n%s", code, stdout, dir+"/", out)
		}
		for _, want := range []string{thumb, track} {
			if !strings.Contains(out, want) {
				t.Errorf("fselect output does not contain theme sequence %q:\n%s", want, out)
			}
		}
	})
}

func TestHelpMentionsNewOptions(t *testing.T) {
	stdout, _, err := testutil.RunCommand(t, helperCommand(t, "--help"), "")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("exit = %d, want 0", got)
	}
	for _, option := range []string{
		"--defaultno", "--default-button", "--no-cancel", "--ok-label", "--cancel-label",
		"--yes-label", "--no-label", "--extra-button", "--extra-label",
		"--default-item", "--visit-items", "--column-separator", "--tab-correct", "--tab-len", "--max-input",
		"--help-tags", "--help-status", "--no-items", "--no-tags", "--nook",
		"--timeout", "--separate-output", "--output-separator",
		"--separate-widget", "--and-widget", "--quoted", "--single-quoted", "--input-fd", "--no-mouse", "--scrollbar", "--output-fd", "--stdout",
		"--date-format", "--time-format", "--textbox", "--scrolltext",
		"--form", "--fselect", "--dselect", "--calendar", "--timebox",
		"--pause", "--progressbox",
	} {
		if !strings.Contains(stdout, option) {
			t.Errorf("--help does not mention %s", option)
		}
	}
}

func TestInvalidNewOptionValues(t *testing.T) {
	for _, args := range [][]string{
		{"--timeout", "abc", "--msgbox", "x", "8", "40"},
		{"--max-input", "-1", "--inputbox", "x", "8", "40"},
		{"--output-fd", "nope", "--msgbox", "x", "8", "40"},
		{"--msgbox", "--ok-label", "x", "8", "40"},
	} {
		_, stderr, err := testutil.RunCommand(t, helperCommand(t, boxFirst(args...)...), "")
		if got := exitCode(t, err); got != 1 {
			t.Errorf("%v: exit = %d, want 1", args, got)
		}
		if stderr == "" {
			t.Errorf("%v: no error output", args)
		}
	}
}

func TestGaugeDispatch(t *testing.T) {
	out, err := testutil.RunCommandPTY(t, helperCommand(t, "--gauge", "Loading", "8", "40"), 30, 100, "0\n50\n100\n", false)
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("exit = %d, want 0\n%s", got, out)
	}
	for _, want := range []string{"Loading", "50%", "100%", "█"} {
		if !strings.Contains(out, want) {
			t.Errorf("gauge output does not contain %q:\n%s", want, out)
		}
	}
}

func TestGaugeResizeMidStream(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	master, slave := testutil.OpenPTY(t, 24, 80)
	cmd := helperCommand(t, "--gauge", "Streaming", "8", "40")
	cmd.Stdin = reader
	cmd.Stdout = slave
	cmd.Stderr = slave
	if err := cmd.Start(); err != nil {
		slave.Close()
		master.Close()
		reader.Close()
		t.Fatal(err)
	}
	_ = slave.Close()
	_ = reader.Close()
	out := &lockedBuffer{}
	readDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(out, master)
		close(readDone)
	}()
	waitFor := func(text string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for !out.Contains(text) {
			if time.Now().After(deadline) {
				_ = cmd.Process.Kill()
				t.Fatalf("timed out waiting for %q in gauge output:\n%s", text, out.String())
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	defer func() {
		_ = master.Close()
		<-readDone
	}()
	waitFor("Streaming")
	if _, err := writer.WriteString("50\n"); err != nil {
		t.Fatal(err)
	}
	waitFor("50%")
	if err := unix.IoctlSetWinsize(int(master.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: 40, Col: 100}); err != nil {
		t.Fatalf("resize PTY: %v", err)
	}
	if err := cmd.Process.Signal(syscall.SIGWINCH); err != nil {
		t.Fatalf("signal SIGWINCH: %v", err)
	}
	if _, err := writer.WriteString("75\n100\n"); err != nil {
		t.Fatal(err)
	}
	waitFor("75%")
	waitFor("100%")
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if got := exitCode(t, err); got != 0 {
			t.Fatalf("exit = %d, want 0\n%s", got, out.String())
		}
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatalf("gauge did not exit after 100%%:\n%s", out.String())
	}
	// The resized frame must still contain the later values and the border.
	if !strings.Contains(out.String(), "75%") || !strings.Contains(out.String(), "100%") {
		t.Errorf("resized gauge output lost progress:\n%s", out.String())
	}
}

func runCommandPTYBeforeInput(t *testing.T, cmd *exec.Cmd, rows, cols uint16, delay time.Duration, input string) (before, after string, err error) {
	t.Helper()
	master, slave := testutil.OpenPTY(t, rows, cols)
	cmd.Stdin = slave
	cmd.Stdout = slave
	cmd.Stderr = slave
	if err := cmd.Start(); err != nil {
		_ = slave.Close()
		_ = master.Close()
		t.Fatalf("start command: %v", err)
	}
	_ = slave.Close()

	var mu sync.Mutex
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		chunk := make([]byte, 4096)
		for {
			n, readErr := master.Read(chunk)
			if n > 0 {
				mu.Lock()
				buf.Write(chunk[:n])
				mu.Unlock()
			}
			if readErr != nil {
				return
			}
		}
	}()

	time.Sleep(delay)
	mu.Lock()
	before = buf.String()
	mu.Unlock()
	if input != "" {
		_, _ = master.WriteString(input)
	}
	err = cmd.Wait()
	<-done
	_ = master.Close()
	mu.Lock()
	after = buf.String()
	mu.Unlock()
	return before, after, err
}

func TestInitialRenderBeforeInput(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		input     string
		want      []string
		altScreen bool
	}{
		{"yesno", []string{"--yesno", "Immediate yesno?", "10", "40"}, "\r", []string{"Immediate yesno?", "<Yes>", "<No>"}, true},
		{"msgbox", []string{"--msgbox", "Immediate msgbox?", "10", "40"}, "\r", []string{"Immediate msgbox?", "<OK>"}, true},
		{"inputbox", []string{"--inputbox", "Immediate input?", "10", "40", "preset"}, "\r", []string{"Immediate input?", "preset", "<OK>"}, true},
		{"passwordbox", []string{"--passwordbox", "Immediate password?", "10", "40"}, "pw\r", []string{"Immediate password?", "<OK>"}, true},
		{"menu", []string{"--menu", "Immediate menu?", "10", "40", "3", "a", "Alpha"}, "\r", []string{"Immediate menu?", "Alpha", "<OK>"}, true},
		{"checklist", []string{"--checklist", "Immediate checklist?", "10", "40", "3", "a", "Alpha", "on"}, "\r", []string{"Immediate checklist?", "[x]", "Alpha"}, true},
		{"radiolist", []string{"--radiolist", "Immediate radiolist?", "10", "40", "3", "a", "Alpha", "on"}, "\r", []string{"Immediate radiolist?", "(*)", "Alpha"}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			before, out, err := runCommandPTYBeforeInput(t, helperCommand(t, test.args...), 24, 80, 500*time.Millisecond, test.input)
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0\n%s", got, out)
			}
			for _, want := range test.want {
				if !strings.Contains(before, want) {
					t.Errorf("dialog was not drawn before any input; %q missing from initial output:\n%q", want, before)
				}
			}
			// Stage 2.0.2/2.0.3 widgets are full-screen Bubble Tea views that
			// enter the alternate screen and render their first frame there.
			// Legacy widgets still paint directly and never switch screens.
			if test.altScreen {
				if !strings.Contains(before, "\x1b[?1049h") {
					t.Errorf("initial output did not enter the alternate screen:\n%q", before)
				}
			} else if strings.Contains(before, "\x1b[?1049h") {
				t.Errorf("legacy widget unexpectedly entered the alternate screen:\n%q", before)
			}
		})
	}
}

func TestTooSmallWindowExit(t *testing.T) {
	out, err := testutil.RunCommandPTY(t, helperCommand(t, "--msgbox", "hello", "20", "80"), 8, 20, "\r", true)
	if got := exitCode(t, err); got != 1 {
		t.Fatalf("exit = %d, want 1\n%s", got, out)
	}
	if !strings.Contains(strings.ToLower(out), "window") {
		t.Errorf("small-window error is missing: %q", out)
	}

	cmd := helperCommand(t, "--checklist", "Pick", "20", "80", "5", "a", "Alpha", "on")
	cmd.Env = append(cmd.Env, "YOSHINON_LANG=ru")
	out, err = testutil.RunCommandPTY(t, cmd, 8, 20, "\r", true)
	if got := exitCode(t, err); got != 1 {
		t.Fatalf("localized checklist exit = %d, want 1\n%s", got, out)
	}
	if !strings.Contains(out, "Окно слишком маленькое") {
		t.Errorf("localized small-window error is missing: %q", out)
	}
}

func TestAutoFitSmallTerminal(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		input string
		stdin bool
		want  []string
	}{
		{"msgbox", []string{"--msgbox", "hello", "20", "80"}, "\r", true, []string{"hello"}},
		{"yesno", []string{"--yesno", "Continue?", "20", "80"}, "\r", true, []string{"Continue?"}},
		{"inputbox", []string{"--inputbox", "Type", "20", "80", "abc"}, "\r", true, []string{"Type", "abc"}},
		{"passwordbox", []string{"--passwordbox", "Secret", "20", "80"}, "pw\r", true, []string{"Secret"}},
		{"menu", []string{"--menu", "Pick", "20", "80", "10", "a", "Alpha", "b", "Bravo"}, "\r", true, []string{"Pick", "Alpha", "Bravo"}},
		{"checklist", []string{"--checklist", "Pick", "20", "80", "10", "a", "Alpha", "on", "b", "Bravo", "off"}, "\r", true, []string{"[x]", "Alpha", "Bravo"}},
		{"radiolist", []string{"--radiolist", "Pick", "20", "80", "10", "a", "Alpha", "on", "b", "Bravo", "off"}, "\r", true, []string{"(*)", "Alpha", "Bravo"}},
		{"gauge", []string{"--gauge", "Loading", "20", "80"}, "50\n100\n", false, []string{"Loading", "50%", "100%"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out, err := testutil.RunCommandPTY(t, helperCommand(t, test.args...), 10, 20, test.input, test.stdin)
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0\n%s", got, out)
			}
			for _, want := range test.want {
				if !strings.Contains(out, want) {
					t.Errorf("output does not contain %q:\n%s", want, out)
				}
			}
			if test.name == "passwordbox" && strings.Count(out, "*") < 2 {
				t.Errorf("passwordbox output does not contain two mask cells:\n%s", out)
			}
		})
	}
}

func TestGaugeInterruptExits255(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	master, slave := testutil.OpenPTY(t, 24, 80)
	cmd := helperCommand(t, "--gauge", "Streaming", "8", "40")
	cmd.Stdin = reader
	cmd.Stdout = slave
	cmd.Stderr = slave
	if err := cmd.Start(); err != nil {
		slave.Close()
		master.Close()
		reader.Close()
		t.Fatal(err)
	}
	_ = slave.Close()
	_ = reader.Close()
	out := &lockedBuffer{}
	readDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(out, master)
		close(readDone)
	}()
	defer func() {
		_ = master.Close()
		<-readDone
	}()
	deadline := time.Now().Add(5 * time.Second)
	for !out.Contains("Streaming") {
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			t.Fatalf("timed out waiting for gauge to start:\n%s", out.String())
		}
		time.Sleep(5 * time.Millisecond)
	}
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		_ = cmd.Process.Kill()
		t.Fatalf("signal interrupt: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if got := exitCode(t, err); got != 255 {
			t.Fatalf("exit = %d, want 255\n%s", got, out.String())
		}
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatalf("gauge did not exit after SIGINT:\n%s", out.String())
	}
}

func TestRunGaugeWithoutPipe(t *testing.T) {
	// stdin is an empty regular file rather than a pipe.
	file, err := os.CreateTemp(t.TempDir(), "stdin")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	cmd := helperCommand(t, "--gauge", "Loading", "8", "40")
	cmd.Stdin = file
	master, slave := testutil.OpenPTY(t, 30, 100)
	cmd.Stdout = slave
	cmd.Stderr = slave
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	slave.Close()
	var out strings.Builder
	done := make(chan struct{})
	go func() {
		buf := make([]byte, 4096)
		for {
			n, readErr := master.Read(buf)
			if n > 0 {
				out.Write(buf[:n])
			}
			if readErr != nil {
				break
			}
		}
		close(done)
	}()
	err = cmd.Wait()
	<-done
	master.Close()
	if got := exitCode(t, err); got != 1 {
		t.Fatalf("exit = %d, want 1\n%s", got, out.String())
	}
	if !strings.Contains(strings.ToLower(out.String()), "pipe") {
		t.Errorf("pipe error is missing: %q", out.String())
	}
}

func TestRunFunctionsInProcess(t *testing.T) {
	load_theme(nil)
	common := []string{"--title", "T", "--bgcolor", "1;2;3", "--boxcolor", "4;5;6", "--cursorcolor", "7;8;9", "--border", "double"}
	box := func(name string, tail ...string) []string {
		return append(append([]string{name}, common...), tail...)
	}

	t.Run("msgbox", func(t *testing.T) {
		out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
			run_msgbox(box("--msgbox", "Hello", "8", "40"))
		})
		for _, want := range []string{"Hello", "T", "1;2;3", "4;5;6", "7;8;9", "╔"} {
			if !strings.Contains(out, want) {
				t.Errorf("run_msgbox output does not contain %q", want)
			}
		}
	})

	t.Run("infobox", func(t *testing.T) {
		out := testutil.RunWithPTY(t, 24, 80, "", func() {
			run_infobox(box("--infobox", "Info", "8", "40"))
		})
		for _, want := range []string{"Info", "T", "1;2;3"} {
			if !strings.Contains(out, want) {
				t.Errorf("run_infobox output does not contain %q", want)
			}
		}
	})

	t.Run("yesno", func(t *testing.T) {
		var got int
		out := testutil.RunWithPTY(t, 24, 80, "\r", func() {
			got = run_yesno(box("--yesno", "Continue?", "8", "40"))
		})
		if got != 0 {
			t.Errorf("run_yesno = %d, want 0", got)
		}
		if !strings.Contains(out, "Continue?") {
			t.Errorf("run_yesno output does not contain the message")
		}
	})

	t.Run("inputbox", func(t *testing.T) {
		var got string
		testutil.RunWithPTY(t, 24, 80, "typed\r", func() {
			got = run_inputbox(box("--inputbox", "Type", "8", "40", "init"))
		})
		if got != "inittyped" {
			t.Errorf("run_inputbox = %q, want inittyped", got)
		}
	})

	t.Run("passwordbox", func(t *testing.T) {
		var got string
		testutil.RunWithPTY(t, 24, 80, "secret\r", func() {
			got = run_passwordbox(box("--passwordbox", "Secret", "8", "40"))
		})
		if got != "secret" {
			t.Errorf("run_passwordbox = %q, want secret", got)
		}
	})

	t.Run("menu", func(t *testing.T) {
		var got string
		testutil.RunWithPTY(t, 24, 80, "j\r", func() {
			got = run_menu(box("--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo"))
		})
		if got != "b" {
			t.Errorf("run_menu = %q, want b", got)
		}
	})

	t.Run("checklist", func(t *testing.T) {
		var got string
		testutil.RunWithPTY(t, 24, 80, "\r", func() {
			got = run_checklist(box("--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off"))
		})
		if got != "a" {
			t.Errorf("run_checklist = %q, want a", got)
		}
	})

	t.Run("radiolist", func(t *testing.T) {
		var got string
		testutil.RunWithPTY(t, 24, 80, "\r", func() {
			got = run_radiolist(box("--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off"))
		})
		if got != "a" {
			t.Errorf("run_radiolist = %q, want a", got)
		}
	})

	t.Run("gauge", func(t *testing.T) {
		old := os.Stdin
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			os.Stdin = old
			reader.Close()
		}()
		os.Stdin = reader
		if _, err := writer.WriteString("50\n100\n"); err != nil {
			t.Fatal(err)
		}
		writer.Close()
		out := testutil.CaptureStderr(t, 24, 80, func() {
			run_gauge(box("--gauge", "Loading", "8", "40"))
		})
		for _, want := range []string{"Loading", "50%", "100%", "1;2;3", "╔"} {
			if !strings.Contains(out, want) {
				t.Errorf("run_gauge output does not contain %q", want)
			}
		}
	})
}

func writeTestFile(t *testing.T, dir, name string, lines ...string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	content := strings.Join(lines, "\n")
	if len(lines) > 0 {
		content += "\n"
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStage2TextboxInteractiveAndScroll(t *testing.T) {
	dir := t.TempDir()
	path := writeTestFile(t, dir, "notes.txt",
		"first line", "second line", "third line", "fourth line",
		"fifth line", "sixth line")
	before, after, err := runCommandPTYBeforeInput(t, helperCommand(t,
		boxFirst("--title", "Notes", "--textbox", path, "6", "30")...), 24, 80, 500*time.Millisecond, "j\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("exit = %d, want 0\n%s", got, after)
	}
	for _, want := range []string{"Notes", "first line", "<OK>"} {
		if !strings.Contains(before, want) {
			t.Errorf("initial textbox output does not contain %q:\n%s", want, before)
		}
	}
	if strings.Contains(before, "fourth line") {
		t.Errorf("fourth line was unexpectedly visible before scrolling:\n%s", before)
	}
	if !strings.Contains(after, "fourth line") {
		t.Errorf("scrolling down did not reveal the fourth line:\n%s", after)
	}

	_, stdout, err := runCommandPTYCaptured(t, helperCommand(t,
		boxFirst("--textbox", path, "8", "40")...), 24, 80, "\x1b")
	if got := exitCode(t, err); got != 255 {
		t.Errorf("Esc exit = %d, want 255", got)
	}
	if stdout != "" {
		t.Errorf("textbox wrote a result on Esc: %q", stdout)
	}

	missing := filepath.Join(dir, "missing.txt")
	_, stderr, err := testutil.RunCommand(t, helperCommand(t,
		"--textbox", missing, "8", "40"), "")
	if got := exitCode(t, err); got != 1 {
		t.Errorf("missing file exit = %d, want 1", got)
	}
	if !strings.Contains(stderr, missing) || !strings.Contains(strings.ToLower(stderr), "cannot read") {
		t.Errorf("missing file error is unclear: %q", stderr)
	}
}

func TestStage2FormInteractive(t *testing.T) {
	args := []string{
		"--form", "Profile", "14", "50", "4",
		"Name:", "1", "1", "Alice", "1", "10", "10", "10",
		"Readonly:", "2", "1", "fixed", "2", "10", "0", "0",
		"Age:", "3", "1", "30", "3", "10", "5", "5",
	}
	ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t, args...), 24, 80, "\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("exit = %d, want 0\n%s", got, ttyOut)
	}
	for _, want := range []string{"Profile", "Name:", "Alice", "Readonly:", "fixed", "<OK>", "<Cancel>"} {
		if !strings.Contains(ttyOut, want) {
			t.Errorf("form output does not contain %q:\n%s", want, ttyOut)
		}
	}
	if stdout != "Alice\n30\n" {
		t.Errorf("form result = %q, want Alice\\n30\\n", stdout)
	}

	// Typing in a field and pressing Enter accepts the form; --output-separator
	// replaces the per-field newline and values still end with a separator.
	formArgs := boxFirst(
		"--output-separator", "|",
		"--form", "Fill", "12", "50", "2",
		"Name:", "1", "1", "", "1", "10", "8", "8",
		"Count:", "2", "1", "7", "2", "10", "4", "4",
	)
	_, stdout, err = runCommandPTYCaptured(t, helperCommand(t, formArgs...), 24, 80, "Bob\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("edited form exit = %d, want 0", got)
	}
	if stdout != "Bob|7|" {
		t.Errorf("form separator result = %q, want Bob|7|", stdout)
	}

	cancelArgs := boxFirst(
		"--defaultno",
		"--form", "Cancel me", "12", "50", "2",
		"Name:", "1", "1", "Alice", "1", "10", "8", "8",
	)
	_, stdout, err = runCommandPTYCaptured(t, helperCommand(t, cancelArgs...), 24, 80, "\r")
	if got := exitCode(t, err); got != 1 {
		t.Errorf("--defaultno form exit = %d, want 1", got)
	}
	if stdout != "" {
		t.Errorf("--defaultno form wrote a result: %q", stdout)
	}

	_, stdout, err = runCommandPTYCaptured(t, helperCommand(t, args...), 24, 80, "\x1b")
	if got := exitCode(t, err); got != 255 {
		t.Errorf("Esc form exit = %d, want 255", got)
	}
	if stdout != "" {
		t.Errorf("Esc form wrote a result: %q", stdout)
	}
}

func TestStage2FileSelectorsInteractive(t *testing.T) {
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "dirA", "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(base, "dirB"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "zzz.txt"), []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	selected := filepath.Join(base, "zzz.txt")
	_, stdout, err := runCommandPTYCaptured(t, helperCommand(t,
		boxFirst("--fselect", selected, "12", "50")...), 24, 80, "\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("fselect direct exit = %d, want 0", got)
	}
	if stdout != selected {
		t.Errorf("fselect direct result = %q, want %q", stdout, selected)
	}

	// Tab to the directory list, Space selects dirA, Tab moves to OK and Enter
	// accepts the resulting path.
	ttyOut, stdout, err := runCommandPTYCaptured(t, helperCommand(t,
		boxFirst("--title", "Files", "--fselect", filepath.Join(base, "zzz.txt"), "12", "50")...),
		24, 80, "\t \t\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("fselect list exit = %d, want 0\n%s", got, ttyOut)
	}
	wantDir := filepath.Join(base, "dirA") + string(os.PathSeparator)
	if stdout != wantDir {
		t.Errorf("fselect list result = %q, want %q", stdout, wantDir)
	}
	for _, want := range []string{"Files", "zzz.txt", "dirA/", "<OK>", "<Cancel>"} {
		if !strings.Contains(ttyOut, want) {
			t.Errorf("fselect output does not contain %q:\n%s", want, ttyOut)
		}
	}

	// dselect only lists directories and returns the selected directory path.
	dselectBase := base + string(os.PathSeparator)
	ttyOut, stdout, err = runCommandPTYCaptured(t, helperCommand(t,
		boxFirst("--dselect", dselectBase, "12", "50")...), 24, 80, "\t \t\r")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("dselect exit = %d, want 0\n%s", got, ttyOut)
	}
	if stdout != wantDir {
		t.Errorf("dselect result = %q, want %q", stdout, wantDir)
	}
	if strings.Contains(ttyOut, "zzz.txt") {
		t.Errorf("dselect listed a regular file:\n%s", ttyOut)
	}

	_, stdout, err = runCommandPTYCaptured(t, helperCommand(t,
		boxFirst("--fselect", selected, "12", "50")...), 24, 80, "\x1b")
	if got := exitCode(t, err); got != 255 {
		t.Errorf("fselect Esc exit = %d, want 255", got)
	}
	if stdout != "" {
		t.Errorf("fselect Esc wrote a result: %q", stdout)
	}
}

func TestStage2CalendarAndTimeboxInteractive(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		input string
		code  int
		want  string
	}{
		{
			name:  "calendar default format",
			args:  []string{"--calendar", "Pick date", "12", "50", "15", "6", "2026"},
			input: "\r", code: 0, want: "15/06/2026",
		},
		{
			name:  "calendar navigation and format",
			args:  []string{"--date-format", "%Y-%m-%d", "--calendar", "Pick date", "12", "50", "15", "6", "2026"},
			input: "l\r", code: 0, want: "2026-06-16",
		},
		{
			name:  "calendar defaultno cancels",
			args:  []string{"--defaultno", "--calendar", "Pick date", "12", "50", "15", "6", "2026"},
			input: "\r", code: 1, want: "",
		},
		{
			name:  "calendar esc cancels",
			args:  []string{"--calendar", "Pick date", "12", "50", "15", "6", "2026"},
			input: "\x1b", code: 255, want: "",
		},
		{
			name:  "timebox default format",
			args:  []string{"--timebox", "Pick time", "12", "50", "12", "34", "56"},
			input: "\r", code: 0, want: "12:34:56",
		},
		{
			name:  "timebox navigation and format",
			args:  []string{"--time-format", "%H-%M", "--timebox", "Pick time", "12", "50", "12", "34", "56"},
			input: "\tl\r", code: 0, want: "12-35",
		},
		{
			name:  "timebox defaultno cancels",
			args:  []string{"--defaultno", "--timebox", "Pick time", "12", "50", "12", "34", "56"},
			input: "\r", code: 1, want: "",
		},
		{
			name:  "timebox esc cancels",
			args:  []string{"--timebox", "Pick time", "12", "50", "12", "34", "56"},
			input: "\x1b", code: 255, want: "",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, stdout, err := runCommandPTYCaptured(t, helperCommand(t, boxFirst(test.args...)...), 24, 80, test.input)
			if got := exitCode(t, err); got != test.code {
				t.Fatalf("exit = %d, want %d", got, test.code)
			}
			if stdout != test.want {
				t.Errorf("result = %q, want %q", stdout, test.want)
			}
		})
	}
}

func TestStage2PauseInteractive(t *testing.T) {
	out, err := testutil.RunCommandPTY(t, helperCommand(t,
		boxFirst("--pause", "Wait", "8", "40", "5")...), 24, 80, "\r", true)
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("pause OK exit = %d, want 0\n%s", got, out)
	}
	for _, want := range []string{"Wait", "<OK>", "<Cancel>"} {
		if !strings.Contains(out, want) {
			t.Errorf("pause output does not contain %q:\n%s", want, out)
		}
	}

	out, err = testutil.RunCommandPTY(t, helperCommand(t,
		boxFirst("--pause", "Wait", "8", "40", "5")...), 24, 80, "\x1b", true)
	if got := exitCode(t, err); got != 255 {
		t.Errorf("pause Esc exit = %d, want 255\n%s", got, out)
	}

	out, err = testutil.RunCommandPTY(t, helperCommand(t,
		boxFirst("--defaultno", "--pause", "Wait", "8", "40", "5")...), 24, 80, "\r", true)
	if got := exitCode(t, err); got != 1 {
		t.Errorf("pause defaultno exit = %d, want 1\n%s", got, out)
	}

	// --pause ignores --timeout: it keeps counting down for its own duration
	// and exits with OK when the countdown finishes.
	start := time.Now()
	out, err = testutil.RunCommandPTY(t, helperCommand(t,
		boxFirst("--timeout", "1", "--pause", "Countdown", "8", "40", "2")...), 24, 80, "", true)
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("pause countdown exit = %d, want 0\n%s", got, out)
	}
	if elapsed := time.Since(start); elapsed < 1500*time.Millisecond {
		t.Errorf("pause countdown finished too early: %v", elapsed)
	}
	if !strings.Contains(out, "Countdown") {
		t.Errorf("pause countdown output is missing its message:\n%s", out)
	}
}

func TestStage2ProgressboxReadsStdin(t *testing.T) {
	out, err := testutil.RunCommandPTY(t, helperCommand(t,
		boxFirst("--progressbox", "Working", "8", "40")...), 24, 80,
		"alpha\nbeta\ngamma\n", false)
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("progressbox exit = %d, want 0\n%s", got, out)
	}
	for _, want := range []string{"Working", "alpha", "beta", "gamma"} {
		if !strings.Contains(out, want) {
			t.Errorf("progressbox output does not contain %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "<OK>") {
		t.Errorf("progressbox should not display an OK button:\n%s", out)
	}

	out, err = testutil.RunCommandPTY(t, helperCommand(t,
		boxFirst("--progressbox", "8", "40")...), 24, 80,
		"one\ntwo\n", false)
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("progressbox without text exit = %d, want 0\n%s", got, out)
	}
	for _, want := range []string{"one", "two"} {
		if !strings.Contains(out, want) {
			t.Errorf("progressbox output does not contain %q:\n%s", want, out)
		}
	}

	out, err = testutil.RunCommandPTY(t, helperCommand(t,
		boxFirst("--progressbox", "Empty stream", "8", "40")...), 24, 80, "", false)
	if got := exitCode(t, err); got != 0 {
		t.Errorf("empty progressbox exit = %d, want 0\n%s", got, out)
	}
	if !strings.Contains(out, "Empty stream") {
		t.Errorf("empty progressbox did not render its message:\n%s", out)
	}
}

func TestStage32ChainedMsgboxYesno(t *testing.T) {
	ttyOut, stdout, err := runCommandPTYSteps(t, helperCommand(t,
		"--msgbox", "Step one", "8", "40",
		"--yesno", "Step two", "8", "40"), 24, 80, []ptyStep{
		{waitFor: "Step one", input: "\r"},
		{waitFor: "Step two", input: "\r"},
	})
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("chain exit = %d, want 0\n%s", got, ttyOut)
	}
	for _, want := range []string{"Step one", "Step two"} {
		if !strings.Contains(ttyOut, want) {
			t.Errorf("chain output does not contain %q:\n%s", want, ttyOut)
		}
	}
	if stdout != "" {
		t.Errorf("chain stdout = %q, want empty", stdout)
	}
}

func TestStage32CancelStopsChain(t *testing.T) {
	ttyOut, stdout, err := runCommandPTYSteps(t, helperCommand(t,
		"--yesno", "Stop here", "8", "40",
		"--timeout", "1", "--msgbox", "Must not run", "8", "40"), 24, 80, []ptyStep{
		{waitFor: "Stop here", input: "\t\r"},
	})
	if got := exitCode(t, err); got != 1 {
		t.Fatalf("cancel chain exit = %d, want 1\n%s", got, ttyOut)
	}
	if strings.Contains(ttyOut, "Must not run") {
		t.Errorf("next widget ran after Cancel:\n%s", ttyOut)
	}
	if stdout != "" {
		t.Errorf("cancelled chain stdout = %q, want empty", stdout)
	}
}

func TestStage32AndWidgetForcesNextAfterCancel(t *testing.T) {
	ttyOut, stdout, err := runCommandPTYSteps(t, helperCommand(t,
		"--yesno", "Ask first", "8", "40",
		"--and-widget", "--msgbox", "Second runs", "8", "40"), 24, 80, []ptyStep{
		{waitFor: "Ask first", input: "\t\r"},
		{waitFor: "Second runs", input: "\r"},
	})
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("forced chain exit = %d, want 0 (last widget)\n%s", got, ttyOut)
	}
	if !strings.Contains(ttyOut, "Second runs") {
		t.Errorf("forced widget did not run:\n%s", ttyOut)
	}
	if stdout != "" {
		t.Errorf("forced chain stdout = %q, want empty", stdout)
	}
}

func TestStage32EscStopsEvenWithAndWidget(t *testing.T) {
	ttyOut, stdout, err := runCommandPTYSteps(t, helperCommand(t,
		"--msgbox", "First Esc", "8", "40",
		"--and-widget", "--timeout", "1", "--msgbox", "Must not run", "8", "40"), 24, 80, []ptyStep{
		{waitFor: "First Esc", input: "\x1b"},
	})
	if got := exitCode(t, err); got != 255 {
		t.Fatalf("Esc chain exit = %d, want 255\n%s", got, ttyOut)
	}
	if strings.Contains(ttyOut, "Must not run") {
		t.Errorf("next widget ran after Esc:\n%s", ttyOut)
	}
	if stdout != "" {
		t.Errorf("Esc chain stdout = %q, want empty", stdout)
	}
}

func TestStage32ChainedResultsInOrder(t *testing.T) {
	ttyOut, stdout, err := runCommandPTYSteps(t, helperCommand(t,
		"--inputbox", "First value", "8", "40",
		"--and-widget", "--inputbox", "Second value", "8", "40"), 24, 80, []ptyStep{
		{waitFor: "First value", input: "one\r"},
		{waitFor: "Second value", input: "two\r"},
	})
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("result chain exit = %d, want 0\n%s", got, ttyOut)
	}
	if stdout != "one\ttwo" {
		t.Errorf("chain stdout = %q, want one\\ttwo", stdout)
	}
}

func TestStage33CustomWidgetSeparator(t *testing.T) {
	ttyOut, stdout, err := runCommandPTYSteps(t, helperCommand(t,
		"--separate-widget", "|",
		"--inputbox", "First value", "8", "40",
		"--and-widget", "--separate-widget", "#",
		"--inputbox", "Second value", "8", "40"), 24, 80, []ptyStep{
		{waitFor: "First value", input: "one\r"},
		{waitFor: "Second value", input: "two\r"},
	})
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("separator chain exit = %d, want 0\n%s", got, ttyOut)
	}
	if stdout != "one#two" {
		t.Errorf("chain stdout = %q, want one#two (last --separate-widget wins)", stdout)
	}
}

func TestStage33EmptyWidgetSeparator(t *testing.T) {
	ttyOut, stdout, err := runCommandPTYSteps(t, helperCommand(t,
		"--separate-widget", "",
		"--inputbox", "First value", "8", "40",
		"--and-widget", "--inputbox", "Second value", "8", "40"), 24, 80, []ptyStep{
		{waitFor: "First value", input: "one\r"},
		{waitFor: "Second value", input: "two\r"},
	})
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("empty separator chain exit = %d, want 0\n%s", got, ttyOut)
	}
	if stdout != "onetwo" {
		t.Errorf("chain stdout = %q, want onetwo", stdout)
	}
}

func TestStage33SingleWidgetSeparatorUnchanged(t *testing.T) {
	ttyOut, stdout, err := runCommandPTYSteps(t, helperCommand(t,
		"--separate-widget", "|",
		"--inputbox", "Only value", "8", "40"), 24, 80, []ptyStep{
		{waitFor: "Only value", input: "one\r"},
	})
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("single widget exit = %d, want 0\n%s", got, ttyOut)
	}
	if stdout != "one" {
		t.Errorf("single widget stdout = %q, want one", stdout)
	}
}

func TestStage33SeparateOutputChecklistInChain(t *testing.T) {
	ttyOut, stdout, err := runCommandPTYSteps(t, helperCommand(t,
		"--separate-output",
		"--checklist", "Pick", "10", "40", "3", "a", "Alpha", "ON", "b", "Bravo", "ON",
		"--and-widget", "--inputbox", "Value", "8", "40"), 24, 80, []ptyStep{
		{waitFor: "Pick", input: "\r"},
		{waitFor: "Value", input: "hello\r"},
	})
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("checklist chain exit = %d, want 0\n%s", got, ttyOut)
	}
	if stdout != "a\nb\n\thello" {
		t.Errorf("checklist chain stdout = %q, want a\\nb\\n\\thello", stdout)
	}
}

func TestStage2TooSmallWindowExit(t *testing.T) {
	dir := t.TempDir()
	textFile := writeTestFile(t, dir, "small.txt", "hello")
	tests := [][]string{
		{"--textbox", textFile, "20", "80"},
		{"--form", "fill", "20", "80", "3", "Name:", "1", "1", "", "1", "10", "8", "8"},
		{"--fselect", dir, "20", "80"},
		{"--dselect", dir, "20", "80"},
		{"--calendar", "pick", "20", "80", "1", "1", "2026"},
		{"--timebox", "pick", "20", "80", "1", "2", "3"},
		{"--pause", "wait", "20", "80", "1"},
		{"--progressbox", "20", "80"},
	}
	for _, args := range tests {
		t.Run(args[0], func(t *testing.T) {
			out, err := testutil.RunCommandPTY(t, helperCommand(t, boxFirst(args...)...), 8, 20, "\r", true)
			if got := exitCode(t, err); got != 1 {
				t.Fatalf("exit = %d, want 1\n%s", got, out)
			}
			if !strings.Contains(strings.ToLower(out), "window") {
				t.Errorf("small-window error is missing: %q", out)
			}
		})
	}
}

func TestStage2AutoFitSmallTerminal(t *testing.T) {
	dir := t.TempDir()
	textFile := writeTestFile(t, dir, "fits.txt", "hello", "world")
	tests := []struct {
		name  string
		args  []string
		input string
		stdin bool
		want  []string
	}{
		{"textbox", []string{"--textbox", textFile, "20", "80"}, "\r", true, []string{"hello", "<OK>"}},
		{"form", []string{"--form", "Fill", "20", "80", "3", "Name:", "1", "1", "abc", "1", "10", "8", "8"}, "\r", true, []string{"Fill", "Name:", "abc"}},
		{"fselect", []string{"--fselect", dir, "20", "80"}, "\r", true, []string{"<OK>"}},
		{"dselect", []string{"--dselect", dir, "20", "80"}, "\r", true, []string{"<OK>"}},
		{"calendar", []string{"--calendar", "Pick", "20", "80", "1", "1", "2026"}, "\r", true, []string{"Pick"}},
		{"timebox", []string{"--timebox", "Pick", "20", "80", "1", "2", "3"}, "\r", true, []string{"Pick"}},
		{"pause", []string{"--pause", "Wait", "20", "80", "5"}, "\r", true, []string{"Wait"}},
		{"progressbox", []string{"--progressbox", "20", "80"}, "line\n", false, []string{"line"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out, err := testutil.RunCommandPTY(t, helperCommand(t, boxFirst(test.args...)...), 10, 20, test.input, test.stdin)
			if got := exitCode(t, err); got != 0 {
				t.Fatalf("exit = %d, want 0\n%s", got, out)
			}
			for _, want := range test.want {
				if !strings.Contains(out, want) {
					t.Errorf("output does not contain %q:\n%s", want, out)
				}
			}
		})
	}
}

// SPDX-License-Identifier: MIT
package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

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
	if err := json.Unmarshal([]byte(os.Getenv("YOSHINON_MAIN_ARGS")), &args); err != nil {
		os.Exit(97)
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
		{"option value", []string{"--msgbox", "--title"}},
		{"theme value", []string{"--theme"}},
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
	if current_theme.Bgcolor != want.Bgcolor || current_theme.Border != want.Border {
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
		{"version", []string{"--version"}, []string{"#Meet the modern TUI", "yoshinon : 1.1"}},
		{"short version", []string{"-v"}, []string{"Licensed under the MIT License"}},
		{"bare version", []string{"-V"}, []string{"1.1"}},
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
	bytes.Buffer
	once  sync.Once
	ready chan struct{}
}

func (w *ptyOutputSignal) Write(p []byte) (int, error) {
	w.once.Do(func() { close(w.ready) })
	return w.Buffer.Write(p)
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
		case <-time.After(2 * time.Second):
		}
		_, _ = master.WriteString(input)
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

func TestHelpMentionsNewOptions(t *testing.T) {
	stdout, _, err := testutil.RunCommand(t, helperCommand(t, "--help"), "")
	if got := exitCode(t, err); got != 0 {
		t.Fatalf("exit = %d, want 0", got)
	}
	for _, option := range []string{
		"--defaultno", "--no-cancel", "--ok-label", "--cancel-label",
		"--yes-label", "--no-label", "--default-item", "--max-input",
		"--timeout", "--separate-output", "--output-separator",
		"--separate-widget", "--quoted", "--single-quoted", "--output-fd", "--stdout",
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
		name  string
		args  []string
		input string
		want  []string
	}{
		{"yesno", []string{"--yesno", "Immediate yesno?", "10", "40"}, "\r", []string{"Immediate yesno?", "<Yes>", "<No>"}},
		{"msgbox", []string{"--msgbox", "Immediate msgbox?", "10", "40"}, "\r", []string{"Immediate msgbox?", "<OK>"}},
		{"inputbox", []string{"--inputbox", "Immediate input?", "10", "40", "preset"}, "\r", []string{"Immediate input?", "preset", "<OK>"}},
		{"passwordbox", []string{"--passwordbox", "Immediate password?", "10", "40"}, "pw\r", []string{"Immediate password?", "<OK>"}},
		{"menu", []string{"--menu", "Immediate menu?", "10", "40", "3", "a", "Alpha"}, "\r", []string{"Immediate menu?", "Alpha", "<OK>"}},
		{"checklist", []string{"--checklist", "Immediate checklist?", "10", "40", "3", "a", "Alpha", "on"}, "\r", []string{"Immediate checklist?", "[x]", "Alpha"}},
		{"radiolist", []string{"--radiolist", "Immediate radiolist?", "10", "40", "3", "a", "Alpha", "on"}, "\r", []string{"Immediate radiolist?", "(*)", "Alpha"}},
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
			// Bubble Tea's alternate screen would clear the directly drawn
			// dialog after it was painted, leaving a blank screen until a key
			// press.
			if strings.Contains(before, "\x1b[?1049h") {
				t.Errorf("initial output entered the alternate screen and cleared the dialog:\n%q", before)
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
		{"passwordbox", []string{"--passwordbox", "Secret", "20", "80"}, "pw\r", true, []string{"Secret", "**"}},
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
		})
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

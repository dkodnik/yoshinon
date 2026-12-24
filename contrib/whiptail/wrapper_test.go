// SPDX-License-Identifier: MIT
package whiptail

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func wrapperPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	return filepath.Join(filepath.Dir(file), "yoshinon-wrapper.sh")
}

func writeMock(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "mock-yoshinon")
	script := `#!/bin/sh
: > "$MOCK_LOG"
for a in "$@"; do
	printf '%s\n' "$a" >> "$MOCK_LOG"
done
if [ -n "${MOCK_STDIN:-}" ]; then
	cat > "$MOCK_STDIN"
fi
printf '%s' "${MOCK_OUTPUT:-}"
printf '%s' "${MOCK_ERR:-}" >&2
exit "${MOCK_EXIT:-0}"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

type result struct {
	stdout string
	stderr string
	code   int
	log    []string
}

func runWrapper(t *testing.T, args ...string) result {
	t.Helper()
	dir := t.TempDir()
	mock := writeMock(t, dir)
	logPath := filepath.Join(dir, "args.log")
	cmd := exec.Command("bash", append([]string{wrapperPath(t)}, args...)...)
	cmd.Env = append(os.Environ(),
		"YOSHINON="+mock,
		"MOCK_LOG="+logPath,
		"MOCK_OUTPUT=",
		"MOCK_ERR=",
		"MOCK_EXIT=0",
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("wrapper did not run: %v", err)
		}
		code = exitErr.ExitCode()
	}
	res := result{stdout: stdout.String(), stderr: stderr.String(), code: code}
	if data, err := os.ReadFile(logPath); err == nil {
		res.log = strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	}
	return res
}

func requireArgs(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("arguments = %v, want %v", got, want)
	}
}

func requireCode(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Fatalf("exit code = %d, want %d", got, want)
	}
}

func TestWrapperReordersGlobalOptions(t *testing.T) {
	res := runWrapper(t, "--title", "T", "--msgbox", "Hello", "8", "40")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log, "--msgbox", "--title", "T", "Hello", "8", "40")
}

func TestWrapperForwardsAndWidgetChain(t *testing.T) {
	res := runWrapper(t,
		"--title", "One", "--msgbox", "First", "8", "40",
		"--and-widget", "--title", "Two", "--defaultno", "--yesno", "Second", "8", "40")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--msgbox", "--title", "One", "First", "8", "40",
		"--and-widget",
		"--yesno", "--title", "Two", "--defaultno", "Second", "8", "40")
}

func TestWrapperForwardsAdjacentWidgetChain(t *testing.T) {
	res := runWrapper(t,
		"--msgbox", "First", "8", "40",
		"--title", "Lists", "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--msgbox", "First", "8", "40",
		"--checklist", "--title", "Lists", "Pick", "10", "50", "3", "a", "Alpha", "ON")
}

func TestWrapperForwardsSeparateWidgetInChain(t *testing.T) {
	res := runWrapper(t,
		"--separate-widget", "|",
		"--inputbox", "First", "8", "40",
		"--and-widget", "--separate-widget", "#",
		"--inputbox", "Second", "8", "40")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--inputbox", "--separate-widget", "|", "First", "8", "40",
		"--and-widget",
		"--inputbox", "--separate-widget", "#", "Second", "8", "40")
}

func TestWrapperForwardsExtraButton(t *testing.T) {
	res := runWrapper(t,
		"--extra-button", "--extra-label", "More",
		"--yesno", "Q", "8", "40")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--yesno", "--extra-button", "--extra-label", "More", "Q", "8", "40")
}

func TestWrapperForwardsExtraButtonOnMsgbox(t *testing.T) {
	res := runWrapper(t,
		"--msgbox", "--extra-button", "--extra-label", "More", "Hi", "8", "40")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--msgbox", "--extra-button", "--extra-label", "More", "Hi", "8", "40")
}

func TestWrapperForwardsHelpButton(t *testing.T) {
	res := runWrapper(t,
		"--help-button", "--help-label", "Info",
		"--menu", "Pick", "10", "50", "3", "a", "Alpha")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--menu", "--help-button", "--help-label", "Info", "Pick", "10", "50", "3", "a", "Alpha")
}

func TestWrapperForwardsItemHelp(t *testing.T) {
	res := runWrapper(t,
		"--item-help",
		"--menu", "Pick", "10", "50", "3", "a", "Alpha", "Help for Alpha")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--menu", "--item-help", "Pick", "10", "50", "3", "a", "Alpha", "Help for Alpha")

	res = runWrapper(t,
		"--item-help", "--checklist", "Pick", "10", "50", "3",
		"a", "Alpha", "on", "Help A", "b", "Bravo", "Off", "Help B")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--checklist", "--item-help", "Pick", "10", "50", "3",
		"a", "Alpha", "ON", "Help A", "b", "Bravo", "OFF", "Help B")
}

func TestWrapperForwardsHelpTagsAndStatus(t *testing.T) {
	res := runWrapper(t,
		"--help-tags", "--help-status",
		"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--checklist", "--help-tags", "--help-status", "Pick", "10", "50", "3", "a", "Alpha", "ON")
}

func TestWrapperForwardsNook(t *testing.T) {
	res := runWrapper(t,
		"--nook", "--no-ok",
		"--menu", "Pick", "10", "50", "3", "a", "Alpha")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--menu", "--nook", "--no-ok", "Pick", "10", "50", "3", "a", "Alpha")
}

func TestWrapperForwardsDefaultButton(t *testing.T) {
	res := runWrapper(t,
		"--defaultno", "--default-button", "ok",
		"--yesno", "Q", "8", "40")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--yesno", "--defaultno", "--default-button", "ok", "Q", "8", "40")
}

func TestWrapperForwardsNoItemsNoTags(t *testing.T) {
	res := runWrapper(t,
		"--no-items", "--no-tags",
		"--menu", "Pick", "10", "50", "3", "a", "Alpha")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--menu", "--no-items", "--no-tags", "Pick", "10", "50", "3", "a", "Alpha")

	res = runWrapper(t,
		"--no-items",
		"--checklist", "Pick", "10", "50", "3", "a", "on", "b", "off")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--checklist", "--no-items", "Pick", "10", "50", "3", "a", "ON", "b", "OFF")

	res = runWrapper(t,
		"--no-items", "--item-help",
		"--checklist", "Pick", "10", "50", "3", "a", "on", "Hint A", "b", "off", "Hint B")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--checklist", "--no-items", "--item-help", "Pick", "10", "50", "3",
		"a", "ON", "Hint A", "b", "OFF", "Hint B")

	// When both are present, --no-items is ignored so rows keep the item field.
	res = runWrapper(t,
		"--no-items", "--no-tags",
		"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "off")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--checklist", "--no-items", "--no-tags", "Pick", "10", "50", "3",
		"a", "Alpha", "ON", "b", "Bravo", "OFF")

	res = runWrapper(t,
		"--noitem", "--notags",
		"--menu", "Pick", "10", "50", "3", "a", "Alpha")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--menu", "--noitem", "--notags", "Pick", "10", "50", "3", "a", "Alpha")
}

func TestWrapperDropsUnsupportedOptions(t *testing.T) {
	res := runWrapper(t, "--backtitle", "X", "--aspect", "10", "--msgbox", "Hello", "8", "40")
	requireArgs(t, res.log, "--msgbox", "Hello", "8", "40")
}

func TestWrapperForwardsCommonCompatibilityOptions(t *testing.T) {
	res := runWrapper(t,
		"--defaultno", "--no-cancel", "--ok-button", "Save", "--cancel-button", "Back",
		"--yes-label", "Sure", "--no-label", "Nope",
		"--default-item", "b", "--visit-items", "--column-separator", "|",
		"--tab-correct", "--tab-len", "4",
		"--input-fd", "8",
		"--no-mouse", "--scrollbar",
		"--max-input", "12", "--timeout", "5",
		"--separate-output", "--output-separator", "|", "--separate-widget", ",",
		"--quoted", "--single-quoted",
		"--checklist", "Pick", "10", "50", "3", "a", "A", "ON", "b", "B", "OFF")
	requireCode(t, res.code, 0)
	requireArgs(t, res.log,
		"--checklist",
		"--defaultno", "--no-cancel",
		"--ok-button", "Save", "--cancel-button", "Back",
		"--yes-label", "Sure", "--no-label", "Nope",
		"--default-item", "b", "--visit-items", "--column-separator", "|",
		"--tab-correct", "--tab-len", "4",
		"--input-fd", "8",
		"--no-mouse", "--scrollbar",
		"--max-input", "12", "--timeout", "5",
		"--separate-output", "--output-separator", "|", "--separate-widget", ",",
		"--quoted", "--single-quoted",
		"Pick", "10", "50", "3", "a", "A", "ON", "b", "B", "OFF")
}

func TestWrapperForwardsStage2BoxesAndFormats(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "textbox",
			args: []string{"--title", "T", "--textbox", "/tmp/file", "10", "40"},
			want: []string{"--textbox", "--title", "T", "/tmp/file", "10", "40"},
		},
		{
			name: "scrolltext flag with textbox",
			args: []string{"--scrolltext", "--textbox", "/tmp/file", "10", "40"},
			want: []string{"--textbox", "--scrolltext", "/tmp/file", "10", "40"},
		},
		{
			name: "form",
			args: []string{"--form", "Fill", "12", "50", "3", "Name:", "1", "1", "", "1", "10", "8", "8"},
			want: []string{"--form", "Fill", "12", "50", "3", "Name:", "1", "1", "", "1", "10", "8", "8"},
		},
		{
			name: "fselect",
			args: []string{"--title", "Files", "--fselect", "/tmp/path", "12", "50"},
			want: []string{"--fselect", "--title", "Files", "/tmp/path", "12", "50"},
		},
		{
			name: "dselect",
			args: []string{"--dselect", "/tmp", "12", "50"},
			want: []string{"--dselect", "/tmp", "12", "50"},
		},
		{
			name: "calendar date format",
			args: []string{"--date-format", "%Y-%m-%d", "--calendar", "Pick", "12", "50", "15", "6", "2026"},
			want: []string{"--calendar", "--date-format", "%Y-%m-%d", "Pick", "12", "50", "15", "6", "2026"},
		},
		{
			name: "timebox time format",
			args: []string{"--time-format", "%H:%M", "--timebox", "Pick", "12", "50", "12", "34", "56"},
			want: []string{"--timebox", "--time-format", "%H:%M", "Pick", "12", "50", "12", "34", "56"},
		},
		{
			name: "pause",
			args: []string{"--pause", "Wait", "8", "40", "2"},
			want: []string{"--pause", "Wait", "8", "40", "2"},
		},
		{
			name: "progressbox",
			args: []string{"--title", "Progress", "--progressbox", "Working", "8", "40"},
			want: []string{"--progressbox", "--title", "Progress", "Working", "8", "40"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := runWrapper(t, test.args...)
			requireCode(t, res.code, 0)
			requireArgs(t, res.log, test.want...)
		})
	}
}

func TestWrapperKeepsThemeAndLanguageFlags(t *testing.T) {
	res := runWrapper(t, "--theme=dark", "--lang=ru", "--i18n-dir", "/tmp/locale", "--no-i18n", "--yesno", "Q", "8", "40")
	requireArgs(t, res.log, "--yesno", "--theme=dark", "--lang=ru", "--i18n-dir", "/tmp/locale", "--no-i18n", "Q", "8", "40")
}

func TestWrapperNormalizesChecklistStatuses(t *testing.T) {
	res := runWrapper(t, "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "on", "b", "Bravo", "Off")
	requireArgs(t, res.log, "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF")
}

func TestWrapperSendsResultToStderrByDefault(t *testing.T) {
	dir := t.TempDir()
	mock := writeMock(t, dir)
	logPath := filepath.Join(dir, "args.log")
	cmd := exec.Command("bash", wrapperPath(t), "--msgbox", "Hello", "8", "40")
	cmd.Env = append(os.Environ(), "YOSHINON="+mock, "MOCK_LOG="+logPath, "MOCK_OUTPUT=RESULT")
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	requireCode(t, exitCodeOf(t, cmd.Run()), 0)
	if !strings.Contains(stderr.String(), "RESULT") {
		t.Errorf("result was not written to stderr: stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	if strings.Contains(stdout.String(), "RESULT") {
		t.Errorf("result leaked to stdout: %q", stdout.String())
	}
}

func TestWrapperOutputFD(t *testing.T) {
	dir := t.TempDir()
	mock := writeMock(t, dir)
	logPath := filepath.Join(dir, "args.log")
	out, err := os.Create(filepath.Join(dir, "result"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	cmd := exec.Command("bash", wrapperPath(t), "--output-fd", "3", "--msgbox", "Hello", "8", "40")
	cmd.Env = append(os.Environ(), "YOSHINON="+mock, "MOCK_LOG="+logPath, "MOCK_OUTPUT=FD-RESULT")
	cmd.ExtraFiles = []*os.File{out}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	requireCode(t, exitCodeOf(t, cmd.Run()), 0)
	out.Close()
	data, err := os.ReadFile(filepath.Join(dir, "result"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "FD-RESULT" {
		t.Errorf("fd 3 received %q, want FD-RESULT (stderr %q)", data, stderr.String())
	}
}

func TestWrapperStdoutOption(t *testing.T) {
	dir := t.TempDir()
	mock := writeMock(t, dir)
	logPath := filepath.Join(dir, "args.log")
	cmd := exec.Command("bash", wrapperPath(t), "--stdout", "--msgbox", "Hello", "8", "40")
	cmd.Env = append(os.Environ(), "YOSHINON="+mock, "MOCK_LOG="+logPath, "MOCK_OUTPUT=STDOUT-RESULT")
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	requireCode(t, exitCodeOf(t, cmd.Run()), 0)
	if !strings.Contains(stdout.String(), "STDOUT-RESULT") {
		t.Errorf("--stdout result missing: stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestWrapperSeparateOutput(t *testing.T) {
	dir := t.TempDir()
	mock := writeMock(t, dir)
	logPath := filepath.Join(dir, "args.log")
	cmd := exec.Command("bash", wrapperPath(t), "--separate-output", "--checklist", "Pick", "10", "50", "3", "a", "A", "ON", "b", "B", "OFF")
	cmd.Env = append(os.Environ(), "YOSHINON="+mock, "MOCK_LOG="+logPath, "MOCK_OUTPUT=a\nb\n")
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	requireCode(t, exitCodeOf(t, cmd.Run()), 0)
	if stderr.String() != "a\nb\n" {
		t.Errorf("separate output was modified: stderr=%q", stderr.String())
	}
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	found := false
	for _, arg := range args {
		if arg == "--separate-output" {
			found = true
		}
	}
	if !found {
		withXargs := false
		for _, arg := range args {
			if arg == "xargs" {
				withXargs = true
			}
		}
		t.Errorf("--separate-output not forwarded (xargs=%v): %v", withXargs, args)
	}
}

func TestWrapperSeparateOutputFD(t *testing.T) {
	dir := t.TempDir()
	mock := writeMock(t, dir)
	logPath := filepath.Join(dir, "args.log")
	out, err := os.Create(filepath.Join(dir, "result"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	cmd := exec.Command("bash", wrapperPath(t), "--separate-output", "--output-fd", "3", "--checklist", "Pick", "10", "50", "3", "a", "A", "ON", "b", "B", "OFF")
	cmd.Env = append(os.Environ(), "YOSHINON="+mock, "MOCK_LOG="+logPath, "MOCK_OUTPUT=a\nb\n")
	cmd.ExtraFiles = []*os.File{out}
	requireCode(t, exitCodeOf(t, cmd.Run()), 0)
	out.Close()
	data, err := os.ReadFile(filepath.Join(dir, "result"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "a\nb\n" {
		t.Errorf("fd 3 received %q, want a\\nb\\n", data)
	}
	logged, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(logged), "--separate-output\n") || !strings.Contains(string(logged), "--output-fd\n3\n") {
		t.Errorf("options were not forwarded natively: %q", logged)
	}
}

func TestWrapperInfoboxDoesNotCallYoshinon(t *testing.T) {
	dir := t.TempDir()
	mock := writeMock(t, dir)
	logPath := filepath.Join(dir, "args.log")
	cmd := exec.Command("bash", wrapperPath(t), "--infobox", "Info text", "8", "40")
	cmd.Env = append(os.Environ(), "YOSHINON="+mock, "MOCK_LOG="+logPath)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	requireCode(t, exitCodeOf(t, cmd.Run()), 0)
	if _, err := os.Stat(logPath); err == nil {
		t.Error("infobox called the yoshinon binary")
	}
	if !strings.Contains(stderr.String(), "Info text") {
		t.Errorf("infobox text is missing: %q", stderr.String())
	}
}

func TestWrapperGaugeTerminatesWithHundred(t *testing.T) {
	dir := t.TempDir()
	mock := writeMock(t, dir)
	logPath := filepath.Join(dir, "args.log")
	stdinPath := filepath.Join(dir, "stdin.log")
	cmd := exec.Command("bash", wrapperPath(t), "--gauge", "Loading", "8", "40")
	cmd.Env = append(os.Environ(), "YOSHINON="+mock, "MOCK_LOG="+logPath, "MOCK_STDIN="+stdinPath)
	cmd.Stdin = strings.NewReader("10\n50\n")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	requireCode(t, exitCodeOf(t, cmd.Run()), 0)
	data, err := os.ReadFile(stdinPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 3 || lines[0] != "10" || lines[1] != "50" || lines[2] != "100" {
		t.Errorf("gauge input = %q, want 10,50,100", data)
	}
}

func TestWrapperExitStatus(t *testing.T) {
	dir := t.TempDir()
	mock := writeMock(t, dir)
	logPath := filepath.Join(dir, "args.log")
	cmd := exec.Command("bash", wrapperPath(t), "--yesno", "Q", "8", "40")
	cmd.Env = append(os.Environ(), "YOSHINON="+mock, "MOCK_LOG="+logPath, "MOCK_EXIT=7")
	requireCode(t, exitCodeOf(t, cmd.Run()), 7)
}

func TestWrapperMissingBinary(t *testing.T) {
	cmd := exec.Command("bash", wrapperPath(t), "--msgbox", "Hello", "8", "40")
	cmd.Env = append(os.Environ(), "YOSHINON="+filepath.Join(t.TempDir(), "missing"))
	var stderr strings.Builder
	cmd.Stderr = &stderr
	requireCode(t, exitCodeOf(t, cmd.Run()), 127)
	if !strings.Contains(stderr.String(), "not found") {
		t.Errorf("missing-binary error is unclear: %q", stderr.String())
	}
}

func TestWrapperPassesThroughWithoutBox(t *testing.T) {
	res := runWrapper(t, "--help", "--some-option")
	requireArgs(t, res.log, "--help", "--some-option")
}

func exitCodeOf(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		return 0
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("command failed to run: %v", err)
	}
	return exitErr.ExitCode()
}

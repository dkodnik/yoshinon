// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"yoshinon/internal/compat"
)

// stage02Case is one invocation run identically through a reference
// dialog/whiptail binary and through yoshinon's compatibility wrapper.
type stage02Case struct {
	name            string
	args            []string
	input           string
	steps           []compat.InputStep
	stdin           *string
	resultStdout    bool
	outputFD        int
	inputFD         int
	timeout         int // whole-run timeout in seconds; zero uses the harness default
	dialogOnly      bool
	whiptailOnly    bool
	waitFor         string
	bothTTY         bool
	controllingTTY  bool
	allowResultDiff string // documented intentional result-stream difference
	env             []string
}

func stringPtr(s string) *string { return &s }

// defaultWaitFor picks a visible message or title from the arguments so the
// harness can wait for the first real render before sending keystrokes.
// Paths and strftime formats are excluded; cases that only use those provide
// an explicit waitFor.
func defaultWaitFor(args []string) string {
	for _, arg := range args {
		if arg == "" || strings.HasPrefix(arg, "-") {
			continue
		}
		if strings.ContainsAny(arg, "%/\\") {
			continue
		}
		if _, err := strconv.Atoi(arg); err == nil {
			continue
		}
		hasLetter := false
		for _, r := range arg {
			if unicode.IsLetter(r) {
				hasLetter = true
				break
			}
		}
		if hasLetter && utf8.RuneCountInString(arg) >= 4 {
			return arg
		}
	}
	return ""
}

func stage02Corpus(t *testing.T) []stage02Case {
	t.Helper()
	dir := t.TempDir()
	textFile := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(textFile, []byte("first line\nsecond line\nthird line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(dir, "browse")
	if err := os.MkdirAll(filepath.Join(base, "dirA", "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(base, "dirB"), 0o755); err != nil {
		t.Fatal(err)
	}
	selected := filepath.Join(base, "zzz.txt")
	if err := os.WriteFile(selected, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	menu := []string{"--menu", "Pick one", "10", "50", "3", "a", "Alpha", "b", "Bravo", "c", "Charlie"}
	checklist := []string{"--checklist", "Pick many", "10", "60", "4",
		"a", "Alpha", "ON", "hello world", "Bravo", "ON", "x$y", "Charlie", "ON", "b", "Bravo", "OFF"}
	radiolist := []string{"--radiolist", "Pick one", "10", "50", "3", "tag one", "Alpha", "ON", "b", "Bravo", "OFF"}

	return []stage02Case{
		// Stage 0-1: message and yes/no boxes.
		{name: "msgbox enter", args: []string{"--msgbox", "Hello, world", "8", "40"}, input: "\r"},
		{name: "msgbox custom button labels", args: []string{"--ok-button", "Save", "--cancel-button", "Quit", "--msgbox", "Hello, world", "8", "40"}, input: "\r"},
		{name: "msgbox escape", args: []string{"--msgbox", "Hello, world", "8", "40"}, input: "\x1b"},
		{name: "yesno enter", args: []string{"--yesno", "Continue?", "8", "40"}, input: "\r"},
		{name: "yesno defaultno", args: []string{"--defaultno", "--yesno", "Continue?", "8", "40"}, input: "\r"},
		{name: "yesno custom button labels", args: []string{"--yes-button", "Send", "--no-button", "Hold", "--yesno", "Continue?", "8", "40"}, input: "\r"},
		{name: "yesno no-cancel", args: []string{"--nocancel", "--yesno", "Continue?", "8", "40"}, input: "\r"},
		{name: "infobox", args: []string{"--infobox", "Info message", "8", "40"}, input: "", bothTTY: true},
		{name: "title before box reordered", args: []string{"--title", "Reordered", "--yesno", "Continue?", "8", "40"}, input: "\r"},
		{name: "title between common options", args: []string{"--defaultno", "--title", "Reordered", "--yesno", "Continue?", "8", "40"}, input: "\r"},

		// Stage 1: input, password, menu, list results and formatting.
		{name: "inputbox preset", args: []string{"--inputbox", "Enter value", "8", "40", "preset"}, input: "\r"},
		{name: "inputbox typed and defaultno", args: []string{"--defaultno", "--inputbox", "Enter value", "8", "40", "preset"}, input: "\r", dialogOnly: true},
		{name: "inputbox no-cancel defaultno", args: []string{"--nocancel", "--defaultno", "--inputbox", "Enter value", "8", "40", "preset"}, input: "\r"},
		{name: "inputbox max input", args: []string{"--max-input", "3", "--inputbox", "Type", "8", "40"}, input: "abcdef\r", dialogOnly: true},
		{name: "inputbox quoted", args: []string{"--quoted", "--inputbox", "Type", "8", "40"}, input: "hello world\r", dialogOnly: true, allowResultDiff: "dialog leaves inputbox results unquoted; yoshinon applies --quoted"},
		{name: "passwordbox", args: []string{"--passwordbox", "Secret", "8", "40"}, input: "secret\r"},
		{name: "passwordbox max input", args: []string{"--max-input", "3", "--passwordbox", "Secret", "8", "40"}, input: "secret\r", dialogOnly: true},
		{name: "passwordbox quoted", args: []string{"--quoted", "--passwordbox", "Secret", "8", "40"}, input: "hello world\r", dialogOnly: true, allowResultDiff: "dialog leaves passwordbox results unquoted; yoshinon applies --quoted"},
		{name: "menu", args: menu, input: "\r"},
		{name: "menu default item", args: append([]string{"--default-item", "b"}, menu...), input: "\r"},
		{name: "menu quoted", args: []string{"--quoted", "--menu", "Pick", "10", "50", "3", "tag one", "Alpha", "b", "Bravo"}, input: "\r", dialogOnly: true},
		{name: "menu single quoted", args: []string{"--quoted", "--single-quoted", "--menu", "Pick", "10", "50", "3", "tag one", "Alpha", "b", "Bravo"}, input: "\r", dialogOnly: true},
		{name: "radiolist", args: radiolist, input: "\r"},
		{name: "radiolist quoted", args: append([]string{"--quoted"}, radiolist...), input: "\r", dialogOnly: true},
		{name: "checklist quoted defaults", args: checklist, input: "\r", allowResultDiff: "whiptail quotes every tag without dollar escaping; yoshinon follows dialog"},
		{name: "checklist separate output", args: append([]string{"--separate-output"}, checklist...), input: "\r"},
		{name: "checklist separate quoted", args: append([]string{"--separate-output", "--quoted"}, checklist...), input: "\r", dialogOnly: true},
		{name: "checklist output separator", args: append([]string{"--output-separator", ","}, checklist...), input: "\r", dialogOnly: true, allowResultDiff: "dialog prefixes the first item with the joined separator; yoshinon only separates items"},
		{name: "checklist separate custom separator", args: append([]string{"--separate-output", "--separator", "|"}, checklist...), input: "\r", dialogOnly: true},
		{name: "output fd", args: []string{"--output-fd", "3", "--menu", "Pick", "10", "40", "2", "a", "Alpha", "b", "Bravo"}, input: "\r", outputFD: 3, bothTTY: true, dialogOnly: true},
		{name: "stdout option", args: []string{"--stdout", "--inputbox", "Enter value", "8", "40", "preset"}, input: "\r", resultStdout: true, dialogOnly: true},
		{name: "timeout exits 255", args: []string{"--timeout", "1", "--yesno", "Wait?", "8", "40"}, timeout: 5, dialogOnly: true},

		// Stage 0-2: gauge and data-pipe widgets.
		{name: "gauge", args: []string{"--gauge", "Working", "8", "40", "0"}, stdin: stringPtr("50\n100\n"), bothTTY: true, controllingTTY: true},
		{name: "textbox", args: []string{"--textbox", textFile, "8", "40"}, input: "\r", waitFor: "first line"},
		{name: "textbox escape", args: []string{"--textbox", textFile, "8", "40"}, input: "\x1b", waitFor: "first line"},
		{name: "scrolltext flag with textbox", args: []string{"--scrolltext", "--textbox", textFile, "8", "40"}, input: "\t\r", whiptailOnly: true, waitFor: "first line"},
		{name: "progressbox", args: []string{"--progressbox", "Working", "8", "40"}, stdin: stringPtr("alpha\nbeta\ngamma\n"), bothTTY: true, dialogOnly: true},

		// Stage 2: dialog-only widgets.
		{name: "form", args: []string{"--form", "Profile", "14", "50", "4",
			"Name:", "1", "1", "Alice", "1", "10", "10", "10",
			"Readonly:", "2", "1", "fixed", "2", "10", "0", "0",
			"Age:", "3", "1", "30", "3", "10", "5", "5"}, input: "\r", dialogOnly: true},
		{name: "form output separator", args: []string{"--output-separator", "|", "--form", "Fill", "12", "50", "2",
			"Name:", "1", "1", "Bob", "1", "10", "8", "8",
			"Count:", "2", "1", "7", "2", "10", "4", "4"}, input: "\r", dialogOnly: true},
		{name: "form defaultno", args: []string{"--defaultno", "--form", "Cancel me", "12", "50", "2",
			"Name:", "1", "1", "Alice", "1", "10", "8", "8"}, input: "\r", dialogOnly: true},
		{name: "fselect direct", args: []string{"--fselect", selected, "12", "50"}, input: "\r", dialogOnly: true, waitFor: "zzz.txt"},
		{name: "fselect escape", args: []string{"--fselect", selected, "12", "50"}, input: "\x1b", dialogOnly: true, waitFor: "zzz.txt"},
		{name: "dselect direct", args: []string{"--dselect", base + string(os.PathSeparator), "12", "50"}, input: "\r", dialogOnly: true, waitFor: "dirA"},
		{name: "calendar default", args: []string{"--calendar", "Pick date", "12", "50", "15", "6", "2026"}, input: "\r", dialogOnly: true},
		{name: "calendar date format", args: []string{"--date-format", "%Y-%m-%d", "--calendar", "Pick date", "12", "50", "15", "6", "2026"}, input: "\r", dialogOnly: true},
		{name: "calendar defaultno", args: []string{"--defaultno", "--calendar", "Pick date", "12", "50", "15", "6", "2026"}, input: "\r", dialogOnly: true},
		{name: "calendar escape", args: []string{"--calendar", "Pick date", "12", "50", "15", "6", "2026"}, input: "\x1b", dialogOnly: true},
		{name: "timebox default", args: []string{"--timebox", "Pick time", "12", "50", "12", "34", "56"}, input: "\r", dialogOnly: true},
		{name: "timebox time format", args: []string{"--time-format", "%H-%M", "--timebox", "Pick time", "12", "50", "12", "34", "56"}, input: "\r", dialogOnly: true},
		{name: "pause countdown", args: []string{"--pause", "Wait", "8", "40", "1"}, dialogOnly: true},
		{name: "pause defaultno", args: []string{"--defaultno", "--pause", "Wait", "8", "40", "1"}, input: "\r", dialogOnly: true},
	}
}

func buildCompatYoshinon(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "yoshinon")
	cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-o", binary, ".")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build yoshinon for compatibility corpus: %v\n%s", err, out)
	}
	return binary
}

func compatCorpusEnv(t *testing.T, yoshinon string) []string {
	t.Helper()
	home := t.TempDir()
	return []string{
		"YOSHINON=" + yoshinon,
		"YOSHINON_LANG=en",
		"YOSHINON_THEME=default",
		"YOSHINON_I18N_AUTO=0",
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, "config"),
		"LC_ALL=C",
		"LC_MESSAGES=",
		"LANGUAGE=",
		"LANG=C",
		"TERM=xterm",
	}
}

// TestCompatCorpusStages0To2 runs the opt-in compatibility corpus for the
// feature set shipped in Stages 0-2.  It skips without YOSHINON_COMPAT=1 or
// when the reference binary is not installed.
func TestCompatCorpusStages0To2(t *testing.T) {
	if !compat.Enabled() {
		t.Skip("set YOSHINON_COMPAT=1 to run compatibility corpus")
	}
	cases := stage02Corpus(t)

	runCompatCorpus(t, []string{"dialog", "whiptail"}, cases)
}

func compatCorpusSetup(t *testing.T) (yoshinon, wrapper string) {
	t.Helper()
	yoshinon = buildCompatYoshinon(t)
	wrapper, err := filepath.Abs("contrib/whiptail/yoshinon-wrapper.sh")
	if err != nil {
		t.Fatal(err)
	}
	return yoshinon, wrapper
}

func runCompatCorpus(t *testing.T, referenceNames []string, cases []stage02Case) {
	t.Helper()
	yoshinon, wrapper := compatCorpusSetup(t)
	foundAny := false
	for _, referenceName := range referenceNames {
		reference, ok := compat.FindReference(referenceName)
		if !ok {
			t.Logf("skipping %s corpus: reference binary is not installed", referenceName)
			continue
		}
		foundAny = true
		t.Run(referenceName, func(t *testing.T) {
			for _, tc := range cases {
				tc := tc
				if referenceName == "whiptail" && tc.dialogOnly {
					continue
				}
				if referenceName == "dialog" && tc.whiptailOnly {
					continue
				}
				t.Run(tc.name, func(t *testing.T) {
					refInv := compat.Invocation{
						Args:           tc.args,
						Input:          tc.input,
						Steps:          tc.steps,
						Stdin:          tc.stdin,
						Rows:           32,
						Cols:           100,
						ResultOnStderr: !tc.resultStdout,
						BothToTTY:      tc.bothTTY,
						ControllingTTY: tc.controllingTTY,
						OutputFD:       tc.outputFD,
						InputFD:        tc.inputFD,
					}
					if tc.timeout > 0 {
						refInv.Timeout = time.Duration(tc.timeout) * time.Second
					}
					refResult, err := compat.Run(reference, refInv)
					if err != nil {
						t.Fatalf("run reference %s: %v", reference, err)
					}
					wrapperInv := refInv
					wrapperInv.Env = append(compatCorpusEnv(t, yoshinon), tc.env...)
					yoshinonResult, err := compat.Run(wrapper, wrapperInv)
					if err != nil {
						t.Fatalf("run yoshinon wrapper: %v", err)
					}
					diffs := compat.Compare(refResult, yoshinonResult)
					if tc.allowResultDiff != "" {
						filtered := diffs[:0]
						for _, diff := range diffs {
							if diff.Field == "result stream" {
								t.Logf("documented difference (%s): %s", tc.allowResultDiff, diff)
								continue
							}
							filtered = append(filtered, diff)
						}
						diffs = filtered
					}
					if len(diffs) != 0 {
						t.Fatalf("reference %s and yoshinon differ: %v\nreference timeouts=%v\nyoshinon timeouts=%v\nreference result=%q\nyoshinon result=%q",
							referenceName, diffs, refResult.TimedOut, yoshinonResult.TimedOut, refResult.Result, yoshinonResult.Result)
					}
				})
			}
		})
	}
	if !foundAny {
		t.Skip("no reference dialog/whiptail binary is installed")
	}
}

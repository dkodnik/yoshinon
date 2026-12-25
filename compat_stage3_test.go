// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"testing"

	"yoshinon/internal/compat"
)

// stage3Corpus returns compatibility cases for the Stage 3 options.  All of
// these flags are dialog extensions; whiptail does not implement them, so the
// corpus runs against dialog only.
func stage3Corpus(t *testing.T) []stage02Case {
	t.Helper()
	dir := t.TempDir()
	selected := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(selected, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	tabbed := filepath.Join(dir, "tabs.txt")
	if err := os.WriteFile(tabbed, []byte("TABONE\tX\nTABTWO\tY\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	browse := filepath.Join(dir, "browse")
	if err := os.MkdirAll(filepath.Join(browse, "dirA"), 0o755); err != nil {
		t.Fatal(err)
	}

	menu := []string{"--menu", "Pick", "10", "50", "3", "a", "Alpha", "b", "Bravo", "c", "Charlie"}
	longMenu := []string{"--menu", "Pick", "12", "50", "6",
		"alpha", "Alpha", "bravo", "Bravo", "charlie", "Charlie",
		"delta", "Delta", "echo", "Echo", "foxtrot", "Foxtrot"}
	checklist := []string{"--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}

	return []stage02Case{
		// Stage 3.2-3.3: widget chaining and result joining.
		{name: "and-widget chain inputbox msgbox", args: []string{"--inputbox", "First", "8", "40", "--and-widget", "--msgbox", "Second", "8", "40"}, steps: []compat.InputStep{{WaitFor: "First", Input: "one\r"}, {WaitFor: "Second", Input: "\r"}}, dialogOnly: true},
		{name: "adjacent widget stops after cancel", args: []string{"--yesno", "Stop here", "8", "40", "--msgbox", "Must not run", "8", "40"}, input: "\t\r", dialogOnly: true},
		{name: "and-widget forces after cancel", args: []string{"--yesno", "First", "8", "40", "--and-widget", "--inputbox", "Second", "8", "40"}, steps: []compat.InputStep{{WaitFor: "First", Input: "\t\r"}, {WaitFor: "Second", Input: "second\r"}}, dialogOnly: true},
		{name: "and-widget stops after escape", args: []string{"--inputbox", "First", "8", "40", "--and-widget", "--inputbox", "Second", "8", "40"}, input: "\x1b", dialogOnly: true},
		{name: "chained inputbox results", args: []string{"--inputbox", "First", "8", "40", "--and-widget", "--inputbox", "Second", "8", "40"}, steps: []compat.InputStep{{WaitFor: "First", Input: "one\r"}, {WaitFor: "Second", Input: "two\r"}}, dialogOnly: true},
		{name: "separate-widget default", args: []string{"--separate-widget", "|", "--inputbox", "First", "8", "40", "--and-widget", "--inputbox", "Second", "8", "40"}, steps: []compat.InputStep{{WaitFor: "First", Input: "one\r"}, {WaitFor: "Second", Input: "two\r"}}, dialogOnly: true},
		{name: "separate-widget per widget", args: []string{"--separate-widget", "|", "--inputbox", "First", "8", "40", "--and-widget", "--separate-widget", "#", "--inputbox", "Second", "8", "40"}, steps: []compat.InputStep{{WaitFor: "First", Input: "one\r"}, {WaitFor: "Second", Input: "two\r"}}, dialogOnly: true},
		{name: "separate-widget with checklist separate-output", args: []string{"--separate-widget", ",", "--separate-output", "--output-separator", "|", "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "ON", "--and-widget", "--inputbox", "Note", "8", "40"}, steps: []compat.InputStep{{WaitFor: "Pick", Input: "\r"}, {WaitFor: "Note", Input: "note\r"}}, dialogOnly: true},

		// Stage 3.4-3.5: extra button and labels.
		{name: "yesno extra button", args: []string{"--extra-button", "--yesno", "Q", "8", "40"}, input: "\t\r", dialogOnly: true},
		{name: "yesno extra label", args: []string{"--extra-button", "--extra-label", "More", "--yesno", "Q", "8", "40"}, input: "\t\r", dialogOnly: true},
		{name: "msgbox extra button", args: []string{"--extra-button", "--msgbox", "Hi", "8", "40"}, input: "\t\r", dialogOnly: true},
		{name: "inputbox extra button", args: []string{"--extra-button", "--inputbox", "Value", "8", "40"}, input: "val\t\t\r", dialogOnly: true},
		{name: "menu extra default-button", args: append([]string{"--default-button", "extra", "--extra-button"}, menu...), input: "\r", dialogOnly: true},
		{name: "checklist extra default-button", args: append([]string{"--default-button", "extra", "--extra-button"}, checklist...), input: "\r", dialogOnly: true},
		{name: "radiolist extra default-button", args: []string{"--default-button", "extra", "--extra-button", "--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}, input: "\r", dialogOnly: true},
		{name: "passwordbox extra default-button", args: []string{"--default-button", "extra", "--extra-button", "--passwordbox", "Secret", "8", "40"}, input: "\r", dialogOnly: true},
		{name: "form extra button", args: []string{"--extra-button", "--form", "Profile", "12", "50", "2", "Name:", "1", "1", "Alice", "1", "10", "5", "5"}, input: "\t\t\r", dialogOnly: true},
		{name: "fselect extra default-button", args: []string{"--default-button", "extra", "--extra-button", "--fselect", selected, "12", "50"}, input: "\r", dialogOnly: true, waitFor: "file.txt"},
		{name: "dselect extra default-button", args: []string{"--default-button", "extra", "--extra-button", "--dselect", browse + string(os.PathSeparator), "12", "50"}, input: "\r", dialogOnly: true, waitFor: "browse"},

		// Stage 3.6: help button and labels.
		{name: "menu help button", args: append([]string{"--default-button", "help", "--help-button"}, menu...), input: "\r", dialogOnly: true},
		{name: "menu help custom label", args: append([]string{"--default-button", "help", "--help-button", "--help-label", "Details"}, menu...), input: "\r", dialogOnly: true},
		{name: "checklist help button", args: append([]string{"--default-button", "help", "--help-button"}, checklist...), input: "\r", dialogOnly: true},
		{name: "menu help quoted", args: []string{"--default-button", "help", "--help-button", "--quoted", "--menu", "Pick", "10", "50", "3", "a b", "Alpha"}, input: "\r", dialogOnly: true},

		// Stage 3.7: item help.
		{name: "menu item help result", args: []string{"--item-help", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "Hint Alpha", "b", "Bravo", "Hint Bravo"}, input: "\x1bOB\r", dialogOnly: true},
		{name: "menu item help button", args: []string{"--default-button", "help", "--item-help", "--help-button", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "Hint Alpha", "b", "Bravo", "Hint Bravo"}, input: "\r", dialogOnly: true},
		{name: "checklist item help button", args: []string{"--default-button", "help", "--item-help", "--help-button", "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "Hint Alpha", "b", "Bravo", "ON", "Hint Bravo"}, input: "\r", dialogOnly: true},

		// Stage 3.8: help-tags and help-status.
		{name: "menu help-tags", args: []string{"--default-button", "help", "--item-help", "--help-button", "--help-tags", "--menu", "Pick", "10", "50", "3", "a", "Alpha", "Hint Alpha", "b", "Bravo", "Hint Bravo"}, input: "\r", dialogOnly: true},
		{name: "checklist help-status", args: []string{"--default-button", "help", "--item-help", "--help-button", "--help-status", "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "Hint Alpha", "b", "Bravo", "ON", "Hint Bravo"}, input: "\r", dialogOnly: true, allowResultDiff: "dialog quotes item-help text containing spaces in --help-status output; yoshinon writes it unquoted"},
		{name: "radiolist help-status", args: []string{"--default-button", "help", "--item-help", "--help-button", "--help-status", "--radiolist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "Hint Alpha", "b", "Bravo", "OFF", "Hint Bravo"}, input: "\r", dialogOnly: true, allowResultDiff: "dialog quotes item-help text containing spaces in --help-status output; yoshinon writes it unquoted"},
		{name: "form help-status", args: []string{"--default-button", "help", "--help-button", "--help-status", "--form", "Pick", "20", "60", "3", "Name:", "1", "1", "Alice", "1", "10", "20", "20", "Age:", "2", "1", "30", "2", "10", "5", "5"}, input: "\r", dialogOnly: true},

		// Stage 3.9-3.10: nook, no-ok and default-button.
		{name: "menu nook", args: append([]string{"--nook"}, menu...), input: "\r", dialogOnly: true},
		{name: "checklist no-ok", args: append([]string{"--no-ok"}, checklist...), input: " \r", dialogOnly: true},
		{name: "inputbox nook seed", args: []string{"--nook", "--no-ok", "--inputbox", "Value", "10", "40", "seed"}, input: "\r", dialogOnly: true},
		{name: "yesno default-button no", args: []string{"--default-button", "no", "--yesno", "Q", "8", "40"}, input: "\r", dialogOnly: true},
		{name: "inputbox default-button cancel", args: []string{"--default-button", "cancel", "--inputbox", "Value", "8", "40", "seed"}, input: "\r", dialogOnly: true},
		{name: "menu default-button cancel", args: append([]string{"--default-button", "cancel"}, menu...), input: "\r", dialogOnly: true},
		{name: "menu default-button help", args: append([]string{"--default-button", "help", "--help-button"}, menu...), input: "\r", dialogOnly: true},
		{name: "defaultno then default-button ok", args: []string{"--defaultno", "--default-button", "ok", "--yesno", "Q", "8", "40"}, input: "\r", dialogOnly: true},

		// Stage 3.11: no-items and no-tags.
		{name: "menu no-items", args: []string{"--no-items", "--menu", "Pick", "10", "50", "3", "tagA", "tagB", "tagC"}, input: "\x1bOB\r", dialogOnly: true},
		{name: "checklist no-items", args: []string{"--no-items", "--checklist", "Pick", "10", "50", "3", "tagA", "ON", "tagB", "OFF"}, input: "\x1bOB \r", dialogOnly: true},
		{name: "menu no-tags", args: []string{"--no-tags", "--menu", "Pick", "10", "50", "3", "tagA", "DescAlpha", "tagB", "DescBravo"}, input: "\x1bOB\r", dialogOnly: true},
		{name: "menu no-items and no-tags", args: []string{"--no-items", "--no-tags", "--menu", "Pick", "10", "50", "3", "tagA", "DescAlpha", "tagB", "DescBravo"}, input: "\r", dialogOnly: true},
		{name: "menu no-items item-help", args: []string{"--default-button", "help", "--no-items", "--item-help", "--help-button", "--menu", "Pick", "10", "50", "3", "tagA", "HintAlpha", "tagB", "HintBravo"}, input: "\r", dialogOnly: true},

		// Stage 3.12: visit-items.
		{name: "menu visit-items defaultno", args: append([]string{"--visit-items", "--defaultno"}, menu...), input: "\r", dialogOnly: true},
		{name: "menu visit-items default-button cancel", args: append([]string{"--visit-items", "--default-button", "cancel"}, menu...), input: "\r", dialogOnly: true},
		{name: "menu visit-items tab traversal", args: append([]string{"--visit-items"}, menu...), input: "\t\t\t\r", dialogOnly: true},
		{name: "checklist visit-items default-item", args: []string{"--visit-items", "--default-item", "b", "--checklist", "Pick", "10", "50", "3", "a", "Alpha", "ON", "b", "Bravo", "OFF"}, input: " \r", dialogOnly: true},

		// Stage 3.13: column-separator.
		{name: "menu column-separator", args: []string{"--column-separator", "|", "--menu", "Pick", "10", "50", "3", "tagA", "Name|Alpha", "tagB", "Longer|B"}, input: "\x1bOB\r", dialogOnly: true},
		{name: "checklist column-separator", args: []string{"--column-separator", "|", "--checklist", "Pick", "10", "50", "3", "tagA", "Name|Alpha", "ON", "tagB", "Longer|B", "OFF"}, input: " \r", dialogOnly: true},
		{name: "menu no-tags column-separator", args: []string{"--no-tags", "--column-separator", "|", "--menu", "Pick", "10", "50", "3", "tagA", "Name|Alpha", "tagB", "Longer|B"}, input: "\x1bOB\r", dialogOnly: true},

		// Stage 3.14: tab-correct and tab-len.
		{name: "textbox tab-correct", args: []string{"--tab-correct", "--textbox", tabbed, "10", "50"}, input: "\r", dialogOnly: true, waitFor: "TABONE"},
		{name: "textbox tab-correct tab-len", args: []string{"--tab-correct", "--tab-len", "4", "--textbox", tabbed, "10", "50"}, input: "\r", dialogOnly: true, waitFor: "TABONE"},
		{name: "menu tab-correct", args: []string{"--tab-correct", "--tab-len", "4", "--menu", "Pick\tnow", "10", "50", "3", "tagA", "Name\tAlpha", "tagB", "Bravo"}, input: "\r", dialogOnly: true},
		{name: "msgbox tab-correct", args: []string{"--tab-correct", "--tab-len", "4", "--msgbox", "a\tb", "8", "40"}, input: "\r", dialogOnly: true},

		// Stage 3.15: input-fd.
		{name: "inputbox input-fd 3", args: []string{"--input-fd", "3", "--inputbox", "Name", "8", "40"}, input: "typed\r", stdin: stringPtr("IGNORED\n"), inputFD: 3, dialogOnly: true},
		{name: "input-fd 0 uses stdin tty", args: []string{"--input-fd", "0", "--inputbox", "Name", "8", "40"}, input: "zero\r", dialogOnly: true},
		{name: "msgbox input-fd 3", args: []string{"--input-fd", "3", "--msgbox", "Hello fd", "8", "40"}, input: "\r", dialogOnly: true, inputFD: 3},

		// Stage 3.16: mouse.
		{name: "menu no-mouse", args: append([]string{"--no-mouse"}, menu...), input: "\x1bOB\r", dialogOnly: true},
		{name: "msgbox no-mouse", args: []string{"--no-mouse", "--msgbox", "Hi", "8", "40"}, input: "\r", dialogOnly: true},

		// Stage 3.17: scrollbar.
		{name: "menu scrollbar", args: append([]string{"--scrollbar"}, menu...), input: "\x1bOB\r", dialogOnly: true},
		{name: "textbox scrollbar", args: []string{"--scrollbar", "--textbox", tabbed, "8", "40"}, input: "\r", dialogOnly: true, waitFor: "TABONE"},

		// Stage 3.18: navigation and first-letter shortcuts.
		{name: "menu end key", args: menu, input: "\x1bOF\r", dialogOnly: true},
		{name: "menu home key", args: menu, input: "\x1bOB\x1bOH\r", dialogOnly: true},
		{name: "menu page down", args: longMenu, input: "\x1b[6~\r", dialogOnly: true},
		{name: "menu page up", args: longMenu, input: "\x1b[6~\x1b[5~\r", dialogOnly: true, allowResultDiff: "dialog selects a different row for PageUp after navigation; yoshinon returns to the first row"},
		{name: "menu first-letter shortcut", args: menu, input: "c\r", dialogOnly: true},
		{name: "checklist first-letter shortcut", args: checklist, input: "b \r", dialogOnly: true},

		// Stage 3.19: localized help label has the same result contract.
		{name: "menu localized help label", args: append([]string{"--default-button", "help", "--help-button"}, menu...), input: "\r", dialogOnly: true, env: []string{"YOSHINON_LANG=ru"}},
	}
}

func TestCompatCorpusStage3(t *testing.T) {
	if !compat.Enabled() {
		t.Skip("set YOSHINON_COMPAT=1 to run compatibility corpus")
	}
	runCompatCorpus(t, []string{"dialog"}, stage3Corpus(t))
}

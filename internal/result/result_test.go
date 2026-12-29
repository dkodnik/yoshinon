// SPDX-License-Identifier: MIT
package result

import (
	"os"
	"testing"

	"golang.org/x/sys/unix"
	"yoshinon/internal/dialogopt"
)

func TestQuote(t *testing.T) {
	tests := []struct {
		input  string
		single bool
		want   string
	}{
		{"", false, `""`},
		{"a", false, "a"},
		{"hello world", false, `"hello world"`},
		{"a\"b", false, `"a\"b"`},
		{"a\\b", false, `"a\\b"`},
		{"a$b", false, `"a\$b"`},
		{"hello world", true, `'hello world'`},
		{"it's", true, `'it\'s'`},
		{"a$b", true, `'a$b'`},
		{"a\"b", true, `a"b`},
	}
	for _, test := range tests {
		if got := Quote(test.input, test.single); got != test.want {
			t.Errorf("Quote(%q, single=%v) = %q, want %q", test.input, test.single, got, test.want)
		}
	}
}

func TestString(t *testing.T) {
	plain := New(dialogopt.Options{})
	if got := plain.String("hello world"); got != "hello world" {
		t.Errorf("plain String = %q", got)
	}
	quoted := New(dialogopt.Options{Quoted: true})
	if got := quoted.String("hello world"); got != `"hello world"` {
		t.Errorf("quoted String = %q", got)
	}
	single := New(dialogopt.Options{Quoted: true, SingleQuoted: true})
	if got := single.String("hello world"); got != `'hello world'` {
		t.Errorf("single-quoted String = %q", got)
	}
}

func TestHelp(t *testing.T) {
	plain := New(dialogopt.Options{})
	if got := plain.Help("a"); got != "HELP a" {
		t.Errorf("plain Help = %q", got)
	}
	quoted := New(dialogopt.Options{Quoted: true})
	if got := quoted.Help("hello world"); got != "HELP \"hello world\"" {
		t.Errorf("quoted Help = %q", got)
	}
	single := New(dialogopt.Options{Quoted: true, SingleQuoted: true})
	if got := single.Help("hello world"); got != "HELP 'hello world'" {
		t.Errorf("single-quoted Help = %q", got)
	}
}

func TestHelpStatus(t *testing.T) {
	plain := New(dialogopt.Options{OutputSeparator: ","})
	if got := plain.ChecklistHelpStatus("pick", []string{"a", "b c"}); got != `HELP pick,a,"b c"` {
		t.Errorf("ChecklistHelpStatus = %q", got)
	}
	if got := plain.RadiolistHelpStatus("pick", []string{"a"}); got != "HELP pick,a" {
		t.Errorf("RadiolistHelpStatus = %q", got)
	}
	if got := plain.FormHelpStatus("Name:", []string{"Alice", "30"}); got != "HELP Name:,Alice,30," {
		t.Errorf("FormHelpStatus = %q", got)
	}
	sep := New(dialogopt.Options{SeparateOutput: true, Quoted: true})
	if got := sep.ChecklistHelpStatus("pick", []string{"a b", "c"}); got != "HELP pick\n\"a b\"\nc\n" {
		t.Errorf("separate ChecklistHelpStatus = %q", got)
	}
	if got := sep.RadiolistHelpStatus("pick", []string{"a b"}); got != "HELP pick\n\"a b\"" {
		t.Errorf("separate RadiolistHelpStatus = %q", got)
	}
}

func TestChecklistDefaults(t *testing.T) {
	f := New(dialogopt.Options{})
	if got := f.Checklist([]string{"a", "hello world", "x$y"}); got != `a "hello world" "x\$y"` {
		t.Errorf("Checklist = %q", got)
	}
	if got := f.Checklist(nil); got != "" {
		t.Errorf("empty Checklist = %q", got)
	}
}

func TestChecklistSeparators(t *testing.T) {
	sep := New(dialogopt.Options{SeparateOutput: true})
	if got := sep.Checklist([]string{"a", "b"}); got != "a\nb\n" {
		t.Errorf("separate Checklist = %q", got)
	}
	quoted := New(dialogopt.Options{SeparateOutput: true, Quoted: true})
	if got := quoted.Checklist([]string{"a b", "c"}); got != "\"a b\"\nc\n" {
		t.Errorf("quoted separate Checklist = %q", got)
	}
	custom := New(dialogopt.Options{SeparateOutput: true, OutputSeparator: "|"})
	if got := custom.Checklist([]string{"a", "b"}); got != "a|b|" {
		t.Errorf("custom separate Checklist = %q", got)
	}
	joined := New(dialogopt.Options{OutputSeparator: ","})
	if got := joined.Checklist([]string{"a", "b"}); got != "a,b" {
		t.Errorf("custom joined Checklist = %q", got)
	}
	single := New(dialogopt.Options{SingleQuoted: true})
	if got := single.Checklist([]string{"a", "hello world"}); got != "a 'hello world'" {
		t.Errorf("single-quoted Checklist = %q", got)
	}
}

func TestValues(t *testing.T) {
	plain := New(dialogopt.Options{})
	if got := plain.Values([]string{"one", "two"}); got != "one\ntwo\n" {
		t.Errorf("Values = %q", got)
	}
	quoted := New(dialogopt.Options{Quoted: true})
	if got := quoted.Values([]string{"one two", "x"}); got != "\"one two\"\nx\n" {
		t.Errorf("quoted Values = %q", got)
	}
	sep := New(dialogopt.Options{OutputSeparator: "|"})
	if got := sep.Values([]string{"a", "b"}); got != "a|b|" {
		t.Errorf("separator Values = %q", got)
	}
	if got := plain.Values(nil); got != "" {
		t.Errorf("empty Values = %q", got)
	}
}

func TestExtraFormattingAndWriteError(t *testing.T) {
	quoted := New(dialogopt.Options{Quoted: true})
	if got := quoted.FormHelpStatus("help", []string{"a b", "c"}); got != "HELP help\n\"a b\"\nc\n" {
		t.Errorf("quoted FormHelpStatus = %q", got)
	}
	sep := New(dialogopt.Options{SeparateOutput: true})
	if got := sep.Values([]string{"a", "b"}); got != "a\nb\n" {
		t.Errorf("separate Values = %q", got)
	}
	if err := Write(-1, "x"); err == nil {
		t.Error("Write(-1) succeeded, want error")
	}
}

func TestWrite(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "result")
	if err != nil {
		t.Fatal(err)
	}
	if err := Write(int(file.Fd()), "hello"); err != nil {
		t.Fatal(err)
	}
	file.Close()
	data, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Errorf("file = %q, want hello", data)
	}
}

func TestWriteRetriesEINTRAndStopsOnZero(t *testing.T) {
	old := unixWrite
	t.Cleanup(func() { unixWrite = old })
	calls := 0
	unixWrite = func(int, []byte) (int, error) {
		calls++
		if calls == 1 {
			return 0, unix.EINTR
		}
		return 0, nil
	}
	if err := Write(-1, "payload"); err != nil {
		t.Fatalf("Write returned error after EINTR/zero writes: %v", err)
	}
	if calls != 2 {
		t.Fatalf("write calls = %d, want 2", calls)
	}
}

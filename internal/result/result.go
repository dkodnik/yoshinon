// SPDX-License-Identifier: MIT

// Package result formats and writes the value returned by a yoshinon box.
//
// The quoting and separator rules follow dialog: checklist results quote each
// item as needed, while other widgets are quoted only with --quoted.
package result

import (
	"strings"

	"golang.org/x/sys/unix"
	"yoshinon/internal/dialogopt"
)

const (
	fixSingle = "\n\\"
	fixDouble = fixSingle + "[]{}?*;`~#$^&()|<>"
)

// Format contains the result-formatting options of a single invocation.
type Format struct {
	SeparateOutput  bool
	OutputSeparator string
	Quoted          bool
	SingleQuoted    bool
}

// New builds a Format from the common options.
func New(opts dialogopt.Options) Format {
	return Format{
		SeparateOutput:  opts.SeparateOutput,
		OutputSeparator: opts.OutputSeparator,
		Quoted:          opts.Quoted,
		SingleQuoted:    opts.SingleQuoted,
	}
}

func delimiter(single bool) string {
	if single {
		return "'"
	}
	return "\""
}

func fixChars(single bool) string {
	if single {
		return fixSingle
	}
	return fixDouble
}

func mustQuote(s string, single bool) bool {
	if s == "" {
		return true
	}
	delim := delimiter(single)
	if strings.Contains(s, delim) {
		return true
	}
	if strings.ContainsAny(s, "\n\t ") {
		return true
	}
	return strings.ContainsAny(s, fixDouble)
}

// Quote quotes s for shell use as dialog does: simple strings are returned
// unchanged, while strings with whitespace, quotes or shell metacharacters are
// wrapped and escaped.
func Quote(s string, single bool) string {
	if !mustQuote(s, single) {
		return s
	}
	delim := delimiter(single)
	fix := fixChars(single)
	var b strings.Builder
	b.WriteString(delim)
	for _, r := range s {
		if string(r) == delim || strings.ContainsRune(fix, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteString(delim)
	return b.String()
}

// String formats a plain widget result (menu, inputbox, passwordbox,
// radiolist).  It is quoted only when --quoted is active.
func (f Format) String(s string) string {
	if f.Quoted {
		return Quote(s, f.SingleQuoted)
	}
	return s
}

// Help formats a list widget's Help result: the HELP token followed by the
// focused item's tag or, with --item-help, its help text.  Like dialog, only
// that value is quoted when --quoted is active; the HELP token is never
// quoted.
func (f Format) Help(text string) string {
	return "HELP " + f.String(text)
}

// ChecklistHelpStatus formats a checklist Help result followed by the tags of
// the currently checked items, following the checklist separator rules.
func (f Format) ChecklistHelpStatus(help string, tags []string) string {
	sep := " "
	if f.SeparateOutput {
		sep = "\n"
	}
	if f.OutputSeparator != "" {
		sep = f.OutputSeparator
	}
	var b strings.Builder
	b.WriteString("HELP ")
	b.WriteString(f.String(help))
	if f.SeparateOutput {
		b.WriteString(sep)
		for _, tag := range tags {
			b.WriteString(f.String(tag))
			b.WriteString(sep)
		}
		return b.String()
	}
	for _, tag := range tags {
		b.WriteString(sep)
		b.WriteString(Quote(tag, f.SingleQuoted))
	}
	return b.String()
}

// RadiolistHelpStatus formats a radiolist Help result followed by the tag of
// the currently selected item, following the radiolist separator rules.
func (f Format) RadiolistHelpStatus(help string, selected []string) string {
	sep := " "
	if f.SeparateOutput {
		sep = "\n"
	}
	if f.OutputSeparator != "" {
		sep = f.OutputSeparator
	}
	var b strings.Builder
	b.WriteString("HELP ")
	b.WriteString(f.String(help))
	for _, tag := range selected {
		b.WriteString(sep)
		if f.SeparateOutput {
			b.WriteString(f.String(tag))
		} else {
			b.WriteString(Quote(tag, f.SingleQuoted))
		}
	}
	return b.String()
}

// FormHelpStatus formats a form Help result followed by the current editable
// field values, one per separator, as dialog does for --help-status.
func (f Format) FormHelpStatus(help string, values []string) string {
	sep := "\n"
	if f.OutputSeparator != "" {
		sep = f.OutputSeparator
	}
	var b strings.Builder
	b.WriteString("HELP ")
	b.WriteString(f.String(help))
	b.WriteString(sep)
	for _, value := range values {
		if f.Quoted {
			b.WriteString(Quote(value, f.SingleQuoted))
		} else {
			b.WriteString(value)
		}
		b.WriteString(sep)
	}
	return b.String()
}

// Checklist formats the selected checklist tags.
func (f Format) Checklist(tags []string) string {
	sep := " "
	if f.SeparateOutput {
		sep = "\n"
	}
	if f.OutputSeparator != "" {
		sep = f.OutputSeparator
	}
	var b strings.Builder
	for i, tag := range tags {
		if f.SeparateOutput {
			if f.Quoted {
				b.WriteString(Quote(tag, f.SingleQuoted))
			} else {
				b.WriteString(tag)
			}
			b.WriteString(sep)
			continue
		}
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(Quote(tag, f.SingleQuoted))
	}
	return b.String()
}

// Values formats multi-field results such as form values.  Like dialog's
// form and timebox output, values are written one per separator (newline by
// default) with a trailing separator.  --quoted quotes each value.
func (f Format) Values(values []string) string {
	sep := "\n"
	if f.SeparateOutput {
		sep = "\n"
	}
	if f.OutputSeparator != "" {
		sep = f.OutputSeparator
	}
	var b strings.Builder
	for _, value := range values {
		if f.Quoted {
			b.WriteString(Quote(value, f.SingleQuoted))
		} else {
			b.WriteString(value)
		}
		b.WriteString(sep)
	}
	return b.String()
}

// unixWrite is replaced in tests to exercise interrupted and zero writes.
var unixWrite = unix.Write

// Write writes s to the given file descriptor, retrying short writes.
func Write(fd int, s string) error {
	data := []byte(s)
	for len(data) > 0 {
		n, err := unixWrite(fd, data)
		if err != nil {
			if err == unix.EINTR {
				continue
			}
			return err
		}
		if n == 0 {
			break
		}
		data = data[n:]
	}
	return nil
}

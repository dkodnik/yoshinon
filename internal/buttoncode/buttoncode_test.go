// SPDX-License-Identifier: MIT
package buttoncode

import "testing"

func TestCanonicalAndCode(t *testing.T) {
	tests := []struct {
		name      string
		canonical string
		code      int
	}{
		{"ok", "ok", OK},
		{"OK", "ok", OK},
		{"yes", "yes", OK},
		{"Yes", "yes", OK},
		{"no", "no", Cancel},
		{"cancel", "cancel", Cancel},
		{"CANCEL", "cancel", Cancel},
		{"help", "help", Help},
		{"extra", "extra", Extra},
	}
	for _, test := range tests {
		got, ok := Canonical(test.name)
		if !ok || got != test.canonical {
			t.Errorf("Canonical(%q) = (%q, %v), want (%q, true)", test.name, got, ok, test.canonical)
		}
		if code := Code(test.name); code != test.code {
			t.Errorf("Code(%q) = %d, want %d", test.name, code, test.code)
		}
	}
	for _, name := range []string{"", "unknown", "okay"} {
		if got, ok := Canonical(name); ok || got != "" {
			t.Errorf("Canonical(%q) = (%q, %v), want empty, false", name, got, ok)
		}
		if code := Code(name); code != -1 {
			t.Errorf("Code(%q) = %d, want -1", name, code)
		}
	}
}

func TestResolve(t *testing.T) {
	buttons := []Button{{Code: OK, Index: 2}, {Code: Extra, Index: 3}, {Code: Cancel, Index: 4}}
	if got := Resolve("extra", buttons, 1); got != 3 {
		t.Errorf("Resolve(extra) = %d, want 3", got)
	}
	if got := Resolve("yes", buttons, 1); got != 2 {
		t.Errorf("Resolve(yes) = %d, want 2 (OK)", got)
	}
	if got := Resolve("no", buttons, 1); got != 4 {
		t.Errorf("Resolve(no) = %d, want 4 (Cancel)", got)
	}
	if got := Resolve("help", buttons, 1); got != 2 {
		t.Errorf("Resolve(missing help) = %d, want first button 2", got)
	}
	if got := Resolve("extra", []Button{{Code: Cancel, Index: 7}}, 1); got != 7 {
		t.Errorf("Resolve(missing extra) = %d, want first button 7", got)
	}
	if got := Resolve("ok", nil, 1); got != 1 {
		t.Errorf("Resolve(no buttons) = %d, want fallback 1", got)
	}
}

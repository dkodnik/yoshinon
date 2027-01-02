// SPDX-License-Identifier: MIT
package fselect

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"yoshinon/internal/fselectdlg"
	"yoshinon/internal/testutil"
)

func makeTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"sub", "adir"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"file.txt", "alpha.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func baseConfig(dir string) Fselect_config {
	return Fselect_config{
		Path:                dir + "/",
		Width:               50,
		Height:              10,
		Title:               "SelectFile",
		Bgcolor:             "\033[1;48;2;1;2;3m",
		Boxcolor:            "\033[1;48;2;4;5;6m\033[1;38;2;7;8;9m",
		Cursorcolor:         "\033[1;48;2;10;11;12m",
		Scrollbarthumbcolor: "\033[1;48;2;22;23;24m\033[1;38;2;25;26;27m",
		Scrollbartrackcolor: "\033[1;48;2;28;29;30m\033[1;38;2;31;32;33m",
		Border:              "rounded",
	}
}

func TestModelConfigMapping(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 10; i++ {
		if err := os.Mkdir(filepath.Join(dir, fmt.Sprintf("D%02d", i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "hidden.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := baseConfig(dir)
	cfg.Dselect = true
	cfg.NoMouse = true
	cfg.Scrollbar = true
	cfg.Title = "Mapped"
	cfg.OKLabel = "Yep"
	cfg.ExtraButton = true
	cfg.ExtraLabel = "More"
	cfg.CancelLabel = "Nope"
	cfg.Border = "thick"
	m := model(cfg)
	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if cmd != nil {
		t.Fatalf("WindowSizeMsg cmd = %v", cmd)
	}
	m = updated.(fselectdlg.Model)
	v := m.View()
	if !v.AltScreen || v.MouseMode != tea.MouseModeNone || !v.KeyboardEnhancements.ReportEventTypes {
		t.Errorf("view metadata = alt:%v mouse:%v keyboard:%+v", v.AltScreen, v.MouseMode, v.KeyboardEnhancements)
	}
	content := v.Content
	for _, want := range []string{
		"Mapped", "D00/", "D03/", "<Yep>", "<More>", "<Nope>", "┏",
		"1;2;3", "4;5;6", "10;11;12", "22;23;24", "28;29;30", "█", "░",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("mapped view missing %q:\n%s", want, content)
		}
	}
	if strings.Contains(content, "hidden.txt") {
		t.Errorf("dselect view rendered regular file:\n%s", content)
	}

	cfg.NoMouse = false
	cfg.Dselect = false
	updated, _ = model(cfg).Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if got := updated.(fselectdlg.Model).View().MouseMode; got != tea.MouseModeCellMotion {
		t.Errorf("mouse mode = %v, want cell motion", got)
	}
}

func TestRunFselectInteractiveAndExits(t *testing.T) {
	dir := makeTree(t)
	run := func(t *testing.T, cfg Fselect_config, input string) (string, int, string) {
		t.Helper()
		var value string
		var code int
		out := testutil.RunWithPTYMarker(t, 24, 80, "SelectFile", input, func() {
			value, code = RunFselect(cfg)
		})
		return value, code, out
	}
	cfg := baseConfig(dir)
	cfg.Height = 12
	cfg.ExtraButton = true
	cfg.ExtraLabel = "More"
	cfg.OKLabel = "Yep"
	cfg.CancelLabel = "Nope"
	cfg.Border = "thick"

	value, code, out := run(t, cfg, "\r")
	if code != 0 || value != dir+"/" {
		t.Errorf("RunFselect ok = (%q, %d), want (%q, 0)\n%s", value, code, dir+"/", out)
	}
	for _, want := range []string{"SelectFile", "adir/", "sub/", "alpha.txt", "file.txt", "<Yep>", "<More>", "<Nope>", "┏"} {
		if !strings.Contains(out, want) {
			t.Errorf("RunFselect output missing %q:\n%s", want, out)
		}
	}

	// Tab to the list, Space accepts the first directory into the path, Tab
	// moves to OK and Enter confirms it.
	value, code, _ = run(t, cfg, "\t \t\r")
	wantDir := filepath.Join(dir, "adir") + "/"
	if code != 0 || value != wantDir {
		t.Errorf("RunFselect list select = (%q, %d), want (%q, 0)", value, code, wantDir)
	}

	// Typing edits the path field directly.
	value, code, _ = run(t, cfg, "typed.txt\r")
	wantTyped := dir + "/typed.txt"
	if code != 0 || value != wantTyped {
		t.Errorf("RunFselect path edit = (%q, %d), want (%q, 0)", value, code, wantTyped)
	}

	// Enter on the list accepts the selected entry and quits immediately.
	value, code, _ = run(t, cfg, "\t\r")
	if code != 0 || value != wantDir {
		t.Errorf("RunFselect list enter = (%q, %d), want (%q, 0)", value, code, wantDir)
	}

	// dselect lists only directories and returns the selected directory path.
	dsel := cfg
	dsel.Dselect = true
	value, code, out = run(t, dsel, "\t\r")
	if code != 0 || value != wantDir {
		t.Errorf("RunFselect dselect = (%q, %d), want (%q, 0)", value, code, wantDir)
	}
	if strings.Contains(out, "file.txt") {
		t.Errorf("dselect listed a regular file:\n%s", out)
	}

	// Default button, defaultno and no-cancel combinations.
	extraCfg := cfg
	extraCfg.DefaultButton = "extra"
	if value, code, _ := run(t, extraCfg, "\r"); code != 3 || value != dir+"/" {
		t.Errorf("RunFselect extra = (%q, %d), want extra code 3", value, code)
	}
	noCfg := baseConfig(dir)
	noCfg.Height = 12
	noCfg.DefaultNo = true
	if value, code, _ := run(t, noCfg, "\r"); code != 1 || value != "" {
		t.Errorf("RunFselect defaultno = (%q, %d), want empty 1", value, code)
	}
	cancelCfg := noCfg
	cancelCfg.DefaultNo = false
	cancelCfg.DefaultButton = "cancel"
	if value, code, _ := run(t, cancelCfg, "\r"); code != 1 || value != "" {
		t.Errorf("RunFselect default cancel = (%q, %d), want empty 1", value, code)
	}
	noCancelCfg := noCfg
	noCancelCfg.NoCancel = true
	if value, code, _ := run(t, noCancelCfg, "\r"); code != 0 || value != dir+"/" {
		t.Errorf("RunFselect no-cancel defaultno = (%q, %d), want (%q, 0)", value, code, dir+"/")
	}

	// Esc and timeout both cancel with status 255 and empty result.
	if value, code, _ := run(t, cfg, "\x1b"); code != 255 || value != "" {
		t.Errorf("RunFselect esc = (%q, %d), want empty 255", value, code)
	}
	timeoutCfg := baseConfig(dir)
	timeoutCfg.Height = 12
	timeoutCfg.Timeout = 1
	if value, code, _ := run(t, timeoutCfg, ""); code != 255 || value != "" {
		t.Errorf("RunFselect timeout = (%q, %d), want empty 255", value, code)
	}
}

func TestRunFselectMouseScrollbarAndNoColor(t *testing.T) {
	dir := makeTree(t)
	click := func(col, row int) string {
		return fmt.Sprintf("\033[<0;%d;%dM\033[<0;%d;%dm", col, row, col, row)
	}
	wheel := func(button int) string {
		return fmt.Sprintf("\033[<%d;40;14M", button)
	}
	run := func(t *testing.T, marker string, cfg Fselect_config, input string) (string, int, string) {
		t.Helper()
		var value string
		var code int
		out := testutil.RunWithPTYMarker(t, 24, 80, marker, input, func() {
			value, code = RunFselect(cfg)
		})
		return value, code, out
	}
	cfg := baseConfig(dir)
	cfg.Height = 10

	// 10x50 selector on 24x80: list rows start at row 12 (1-based), first
	// entry is adir. Clicking selects the row, then Enter accepts it.
	value, code, _ := run(t, "SelectFile", cfg, click(20, 12)+"\r")
	wantDir := filepath.Join(dir, "adir") + "/"
	if code != 0 || value != wantDir {
		t.Errorf("RunFselect row click = (%q, %d), want (%q, 0)", value, code, wantDir)
	}

	// Tab focuses the list, wheel down selects the second directory, Enter
	// accepts it.
	value, code, _ = run(t, "SelectFile", cfg, "\t"+wheel(65)+"\r")
	wantSub := filepath.Join(dir, "sub") + "/"
	if code != 0 || value != wantSub {
		t.Errorf("RunFselect wheel = (%q, %d), want (%q, 0)", value, code, wantSub)
	}

	// --no-mouse ignores click and wheel, and emits no tracking sequences.
	noMouse := cfg
	noMouse.NoMouse = true
	value, code, out := run(t, "SelectFile", noMouse, click(20, 13)+wheel(65)+"\r")
	if code != 0 || value != dir+"/" {
		t.Errorf("RunFselect no-mouse = (%q, %d), want (%q, 0)", value, code, dir+"/")
	}
	for _, seq := range []string{"\033[?1002", "\033[?1003", "\033[?1006"} {
		if strings.Contains(out, seq) {
			t.Errorf("no-mouse output contains tracking sequence %q", seq)
		}
	}

	// Scrollbar appears only when enabled and the listing overflows.
	scrollDir := t.TempDir()
	for i := 0; i < 10; i++ {
		if err := os.WriteFile(filepath.Join(scrollDir, fmt.Sprintf("F%02d.txt", i)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	scrollCfg := baseConfig(scrollDir)
	scrollCfg.Height = 10
	scrollCfg.Width = 40
	scrollCfg.Scrollbar = true
	_, code, out = run(t, "SelectFile", scrollCfg, "\r")
	if code != 0 {
		t.Fatalf("RunFselect scrollbar = %d\n%s", code, out)
	}
	if !strings.Contains(out, "█") || !strings.Contains(out, "░") {
		t.Errorf("RunFselect scrollbar missing from output:\n%s", out)
	}
	plain := scrollCfg
	plain.Scrollbar = false
	_, code, out = run(t, "SelectFile", plain, "\r")
	if code != 0 {
		t.Fatalf("RunFselect without scrollbar = %d\n%s", code, out)
	}
	if strings.Contains(out, "█") || strings.Contains(out, "░") {
		t.Errorf("RunFselect drew scrollbar without flag:\n%s", out)
	}

	// NO_COLOR suppresses true-colour SGR output through the wrapper.
	t.Setenv("NO_COLOR", "1")
	plainCfg := Fselect_config{Path: dir + "/", Width: 50, Height: 10, Title: "PlainSelector"}
	_, code, out = run(t, "PlainSelector", plainCfg, "\r")
	if code != 0 {
		t.Fatalf("RunFselect NO_COLOR = %d\n%s", code, out)
	}
	if strings.Contains(out, "38;2;") || strings.Contains(out, "48;2;") {
		t.Errorf("NO_COLOR output contains true-colour SGR:\n%q", out)
	}
}

func TestFselectWrapperSuccess(t *testing.T) {
	dir := makeTree(t)
	var wrapped string
	testutil.RunWithPTYMarker(t, 24, 80, "Wrapper", "\r", func() {
		wrapped = Fselect(Fselect_config{Path: dir + "/", Height: 10, Width: 50, Title: "Wrapper"})
	})
	if wrapped != dir+"/" {
		t.Errorf("Fselect wrapper = %q, want %q", wrapped, dir+"/")
	}
}

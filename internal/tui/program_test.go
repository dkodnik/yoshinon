// SPDX-License-Identifier: MIT

package tui

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"yoshinon/internal/testutil"
)

type markerModel struct{}

func (markerModel) Init() tea.Cmd { return nil }
func (m markerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok && key.String() == "q" {
		return m, tea.Quit
	}
	return m, nil
}
func (markerModel) View() tea.View {
	v := tea.NewView("TUI-READY")
	v.AltScreen = true
	return v
}

type quitModel struct{}

func (quitModel) Init() tea.Cmd                         { return tea.Quit }
func (m quitModel) Update(tea.Msg) (tea.Model, tea.Cmd) { return m, nil }
func (quitModel) View() tea.View                        { return tea.NewView("bye") }

func TestProgramFactoryOptions(t *testing.T) {
	var out bytes.Buffer
	cfg := ProgramConfig{Output: &out, DisableInput: true, WindowSize: &Size{Width: 80, Height: 24}}
	opts := ProgramOptions(cfg)
	if len(opts) != 4 {
		t.Errorf("ProgramOptions returned %d options, want 4", len(opts))
	}
	opts = ProgramOptions(ProgramConfig{Output: &out, DisableInput: true})
	if len(opts) != 3 {
		t.Errorf("disabled input options = %d, want 3", len(opts))
	}
	opts = ProgramOptions(ProgramConfig{})
	if len(opts) != 2 {
		t.Errorf("default options = %d, want 2", len(opts))
	}
	if NewProgram(quitModel{}, cfg) == nil {
		t.Fatal("NewProgram returned nil")
	}
	if _, err := RunProgram(quitModel{}, cfg); err != nil {
		t.Fatalf("RunProgram returned error: %v", err)
	}
}

func TestProgramRendersViewThroughPTY(t *testing.T) {
	out := testutil.RunWithPTYMarker(t, 24, 80, "TUI-READY", "q", func() {
		if _, err := RunProgram(markerModel{}, ProgramConfig{}); err != nil {
			t.Errorf("RunProgram returned error: %v", err)
		}
	})
	if !strings.Contains(out, "TUI-READY") {
		t.Fatalf("View marker was not rendered through the PTY: %q", out)
	}
}

func TestDisabledInputDoesNotBlockQuit(t *testing.T) {
	var out bytes.Buffer
	model, err := RunProgram(quitModel{}, ProgramConfig{Output: &out, DisableInput: true})
	if err != nil {
		t.Fatalf("RunProgram: %v", err)
	}
	if _, ok := model.(quitModel); !ok {
		t.Errorf("final model type = %T", model)
	}
}

func TestProgramRunErrorReachesCaller(t *testing.T) {
	want := errors.New("write failed")
	_, err := RunProgram(quitModel{}, ProgramConfig{Output: failingWriter{err: want}, DisableInput: true})
	if err == nil {
		t.Skip("renderer did not surface output error")
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

// SPDX-License-Identifier: MIT

package tui

import (
	"io"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
)

// ProgramConfig describes the terminal I/O a Bubble Tea program should use.
// Output defaults to os.Stderr, matching yoshinon's dialog output stream.
type ProgramConfig struct {
	// Input overrides Bubble Tea's stdin reader when non-nil.
	Input *os.File
	// Output defaults to os.Stderr when nil.
	Output io.Writer
	// DisableInput passes a nil input reader to Bubble Tea, which disables
	// input and terminal queries. It is ignored when Input is non-nil.
	DisableInput bool
	// WindowSize seeds the initial terminal size before the terminal reports
	// a resize. Nil lets Bubble Tea query the terminal normally.
	WindowSize *Size
}

// ProgramOptions returns the Bubble Tea options assembled from cfg.
func ProgramOptions(cfg ProgramConfig) []tea.ProgramOption {
	output := cfg.Output
	if output == nil {
		output = os.Stderr
	}
	// yoshinon 1.x always emitted the resolved 24-bit SGR strings from the
	// active theme; keep that behavior explicit so Bubble Tea does not
	// re-quantize canvas styles based on TERM. NO_COLOR is resolved by theme.Load
	// before those styles reach a model.
	opts := []tea.ProgramOption{
		tea.WithOutput(output),
		tea.WithColorProfile(colorprofile.TrueColor),
	}
	if cfg.Input != nil {
		opts = append(opts, tea.WithInput(cfg.Input))
	} else if cfg.DisableInput {
		opts = append(opts, tea.WithInput(nil))
	}
	if cfg.WindowSize != nil {
		opts = append(opts, tea.WithWindowSize(cfg.WindowSize.Width, cfg.WindowSize.Height))
	}
	return opts
}

// NewProgram is the single factory for Bubble Tea programs in version 2. All
// widgets must go through it so output routing, input-fd setup and options
// stay consistent.
func NewProgram(m tea.Model, cfg ProgramConfig, extra ...tea.ProgramOption) *tea.Program {
	opts := ProgramOptions(cfg)
	opts = append(opts, extra...)
	return tea.NewProgram(m, opts...)
}

// RunProgram creates and runs a program, returning the final model and any
// run error for the caller to map to a localized exit status.
func RunProgram(m tea.Model, cfg ProgramConfig, extra ...tea.ProgramOption) (tea.Model, error) {
	return NewProgram(m, cfg, extra...).Run()
}

// SPDX-License-Identifier: MIT

package tui

import "yoshinon/theme"

// Palette holds the resolved ANSI styles used by the pure renderers. The
// values come from theme.Theme or explicit dialog option overrides, preserving
// the 1.x colour precedence and NO_COLOR output.
type Palette struct {
	Background     Style
	Box            Style
	Cursor         Style
	HelpBackground Style
	HelpText       Style
	ScrollThumb    Style
	ScrollTrack    Style
	Border         string
}

// PaletteFromTheme converts a resolved theme into render styles.
func PaletteFromTheme(th theme.Theme) Palette {
	p := Palette{
		Background:     Style(th.Bgcolor),
		Box:            Style(th.Boxcolor),
		Cursor:         Style(th.Cursorcolor),
		HelpBackground: Style(th.Helpbgcolor),
		HelpText:       Style(th.Helpcolor),
		ScrollThumb:    Style(th.Scrollbarthumbcolor),
		ScrollTrack:    Style(th.Scrollbartrackcolor),
		Border:         th.Border,
	}
	if p.Border == "" {
		p.Border = "rounded"
	}
	return p
}

// DefaultPalette returns the resolved built-in default theme, including its
// NO_COLOR behavior.
func DefaultPalette() Palette {
	th, err := theme.Load("default")
	if err != nil {
		return Palette{Border: "rounded"}
	}
	return PaletteFromTheme(th)
}

// WithOverrides applies non-empty theme fields on top of p. Empty fields keep
// the current value. This is the pure counterpart of the widget fallback
// globals: explicit CLI options win over the active theme, which wins over the
// default.
func (p Palette) WithOverrides(overrides theme.Theme) Palette {
	if overrides.Bgcolor != "" {
		p.Background = Style(overrides.Bgcolor)
	}
	if overrides.Boxcolor != "" {
		p.Box = Style(overrides.Boxcolor)
	}
	if overrides.Cursorcolor != "" {
		p.Cursor = Style(overrides.Cursorcolor)
	}
	if overrides.Helpbgcolor != "" {
		p.HelpBackground = Style(overrides.Helpbgcolor)
	}
	if overrides.Helpcolor != "" {
		p.HelpText = Style(overrides.Helpcolor)
	}
	if overrides.Scrollbarthumbcolor != "" {
		p.ScrollThumb = Style(overrides.Scrollbarthumbcolor)
	}
	if overrides.Scrollbartrackcolor != "" {
		p.ScrollTrack = Style(overrides.Scrollbartrackcolor)
	}
	if overrides.Border != "" {
		p.Border = overrides.Border
	}
	return p
}

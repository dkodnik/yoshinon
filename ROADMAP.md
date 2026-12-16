# yoshinon roadmap

This roadmap tracks the work to make yoshinon a drop-in `dialog`/`whiptail`
replacement while keeping its Bubble Tea implementation, themes and built-in
i18n. Repository: <https://github.com/dkodnik/yoshinon>.

Every stage is considered complete only when it includes automated tests,
updated `--help` output, README documentation and `AGENTS.md` notes, and when
the full test suite (`go test ./...`) passes.

## Stage 0 — Foundation and robustness (complete)

- Repository layout, build/install targets and `dialog`/`whiptail` wrapper.
- Built-in themes (`default`, `dark`, `light`, `hacker`) plus custom
  `key=value` themes.
- Built-in i18n catalog for English, Russian, Simplified Chinese, Traditional
  Chinese, Japanese, German, Italian, Spanish and French, plus optional
  gettext-compatible catalogs and the agreed language precedence.
- Unit and PTY test infrastructure, including subprocess tests for real exit
  codes.
- Auto-fit dialogs to small terminals with a localized error below 9 rows or
  20 columns.
- Immediate initial rendering without the alternate screen, and raw-mode-safe
  frame drawing without bare newlines.
- Installation and alias documentation in [`AGENTS.md`](AGENTS.md).

## Stage 1 — Behavior and exact output compatibility (complete)

- Shared common-option parser for visual, button, input, timeout and result
  options.
- Result formatter/writer matching dialog quoting and separator rules,
  including `--output-fd`/`--stdout`.
- `--defaultno` and `--no-cancel` behavior for yes/no, input, message, menu and
  list boxes.
- Custom button labels (`--ok-label`, `--cancel-label`, `--yes-label`,
  `--no-label` and button aliases).
- `--default-item` initial selection with scroll clamping, and `--max-input`
  for input and password boxes.
- `--timeout N` inactivity timeout that resets on key presses and exits with
  status 255 on expiry.
- Correct yes/no labels, raw menu/radiolist/input/password results, checklist
  quoting, `--separate-output` and `--output-separator`.
- Wrapper forwards newly supported options natively instead of dropping or
  emulating them with `xargs`.
- Unit and PTY/subprocess coverage for all of the above, plus updated help and
  documentation.

## Stage 2 — New essential boxes (complete)

Added the remaining everyday `dialog`/`whiptail` widgets with consistent
themes, i18n, auto-fit and result conventions:

- `--textbox` / `--scrolltext` file viewer with horizontal/vertical scrolling
  and vi/arrow/PageUp/PageDown/Home/End navigation.
- `--form` multi-field input form with labels, initial values, read-only
  fields and editable-value result output.
- `--fselect` and `--dselect` file/directory selectors.
- `--calendar` and `--timebox` date/time pickers with `--date-format` and
  `--time-format` `strftime` support.
- `--pause` countdown and `--progressbox` stdin viewer helpers.
- Wrapper forwarding and compatibility tests for each new box, plus updated
  `--help` output, README, wrapper documentation and `AGENTS.md` notes.

## Stage 3 — Advanced compatibility features (planned)

- Chained widgets and `--separate-widget` result joining.
- Extra/help buttons (`--extra-label`, `--help-label`, `--help-button`,
  `--item-help`, `--help-tags`) and their exit codes.
- Additional dialog controls such as `--default-button`, `--nook`,
  `--visit-items`, `--column-separator`, `--tab-len`, `--input-fd`,
  `--no-items` and `--no-tags` where applicable.
- Mouse support, scrollbars and improved long-list/keyboard navigation.
- Theme and catalog extensions for the new widgets.

## Stage 4 — Quality, packaging and release (planned)

- Broader compatibility test matrix against real `dialog`/`whiptail` scripts.
- Race, shuffled and stress testing in CI.
- Packaging improvements, man pages and shell completion.
- Release automation, reproducible builds and versioning.
- Documentation and accessibility audit, then 1.2/2.0 release preparation.

## Tracking

Implementation work is organized in branches and pull requests against
<https://github.com/dkodnik/yoshinon>. Open issues and PRs:

- Issues: <https://github.com/dkodnik/yoshinon/issues>
- Pull requests: <https://github.com/dkodnik/yoshinon/pulls>

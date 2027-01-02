# Changelog

All notable changes to yoshinon are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and releases follow
the versioning policy below.

## Versioning

yoshinon uses Semantic Versioning (`vMAJOR.MINOR.PATCH` tags):

- **Minor releases (1.x)** add backward-compatible features: new boxes,
  options or aliases, new opt-in output modes, documentation and packaging
  improvements.
- **Patch releases (1.x.y)** contain backward-compatible fixes only.
- **Major release 2.0** is reserved for intentional behaviour changes or
  removals that can break existing scripts. Intentional compatibility
  differences are tracked in
  [`internal/compat/README.md`](internal/compat/README.md) and in this file.

The binary version is `Version_code` in `main.go`; `make dist` uses the same
value in the source tarball name. Release tags use the `vMAJOR.MINOR.PATCH`
form and trigger `.github/workflows/release.yml`.

## [Unreleased]

### Version 2.0.7a — Gauge streaming model

- Migrated `--gauge` to the pure `internal/gaugedlg` Bubble Tea model with
  explicit configuration/palette state and a cancellable stdin reader whose
  one-percent `tea.Cmd` reads are delivered as messages. The rendered frame,
  title, message and progress bar are drawn through `tea.View` with legacy
  auto-fit, colors, block counts and `NO_COLOR` reverse video preserved.
- Preserved pipe validation, blank-line/CRLF-tolerant percent parsing,
  invalid-number and read-error localization, duplicate-percent suppression,
  clamping, EOF and 100% completion, runtime resize/startup-too-small handling,
  `--no-mouse`, and opt-in `--timeout` inactivity expiry (reset by progress
  lines, exit 255). The reader is canceled on errors, EOF, 100%, timeout,
  Esc/Ctrl+C and wrapper cleanup without racing the view or blocking exit.
- Added model, wrapper, subprocess and PTY coverage for delayed/chunked pipes,
  empty streams, invalid numbers/read errors, blocked-read cancellation,
  resize mid-stream, regular-file fallback reads, timeout, `NO_COLOR`,
  `--input-fd` data-pipe behavior, wrapper pacing and race detection.

### Version 2.0.6b — File selector models

- Migrated `--fselect` and `--dselect` to the shared pure
  `internal/fselectdlg` Bubble Tea model with explicit configuration/palette
  state, deterministic directory entries (directories before files, sorted
  groups, symlinked directories followed, `--dselect` directory filtering),
  editable path/list focus and canvas-rendered path, rows, buttons and
  `--scrollbar` output through `tea.View`.
- Preserved directory filtering, path editing and file-path results, Space/
  Enter list selection, immediate list accept on Enter, default-button/
  defaultno/no-cancel/extra combinations, click/double-click/wheel mouse
  handling, `--no-mouse`, timeout reset, runtime resize/startup-too-small
  handling, silent empty listings for unreadable paths and existing 0/1/3/255
  exit codes.
- Added model and PTY coverage for deterministic ordering and symlinks, long
  and CJK filenames, path editing/results, mouse click/wheel, resize, timeout,
  scrollbar geometry/themes and `NO_COLOR`.

### Version 2.0.6a — Textbox viewer model

- Migrated `--textbox` and its `--scrolltext` alias to the pure
  `internal/textboxdlg` Bubble Tea model with explicit configuration/palette
  state, a `bubbles/v2/viewport` for vertical scrolling and canvas-rendered
  content, buttons and `--scrollbar` output through `tea.View`.
- Preserved horizontal/vertical scrolling and clamping, Home/End/PageUp/PageDown
  and vi keys, click/double-click OK activation, mouse wheel scroll,
  `--no-mouse`, timeout reset, tab expansion via `--tab-correct`/`--tab-len`,
  CRLF/CR line splitting, runtime resize and startup-too-small handling, and
  localized unreadable-file/window-too-small errors with existing exit codes.
- Added model and PTY coverage for large files, CJK and horizontal clipping,
  tabs, unreadable files, mouse wheel/click, resize, timeout, scrollbar geometry,
  themes and `NO_COLOR`.

### Version 2.0.5 — Forms, calendar and timebox

- Migrated `--form`, `--calendar` and `--timebox` to pure Bubble Tea models
  with explicit configuration/palette state and shared layout rendering.
  `internal/formdlg` embeds `bubbles/v2/textinput` fields, preserves read-only
  skipping, per-field cursor/focus, `--visit-items`, item help/help-status and
  canvas-rendered form scrollbars. `internal/pickerdlg` shares calendar/timebox
  navigation, focus/buttons, mouse grid/timefield hit testing and formatting
  with an injected clock for deterministic defaults.
- Preserved result and exit-code parity (0/1/2/3/255), default button/defaultno
  precedence, timeout reset, runtime resize and startup-too-small handling,
  `NO_COLOR`, mouse/double-click, and all button combinations; key release
  events are ignored and form fields accept bracketed paste.
- Added model and PTY coverage for leap years, month/year rollover, date/time
  formatting, keyboard/mouse grid selection, form focus/cursor/help state,
  paste, scrollbar geometry, resize recovery, themes and `NO_COLOR`.

### Version 2.0.4 — List boxes and shared list navigation

- Migrated `--menu`, `--checklist` and `--radiolist` to the shared pure
  `internal/listdlg` Bubble Tea model with explicit configuration, palette and
  status state. Lists use `bubbles/v2/viewport` for vertical scrolling and
  render through the shared canvas/frame layout; `--scrollbar` is part of View
  content and row/button hit boxes come from the same layout rectangles.
- Preserved row modes (`--no-items`, `--no-tags`, `--column-separator`),
  checklist/radiolist status markers, item help, `--help-tags`/`--help-status`,
  first-letter shortcuts, Home/End/PageUp/PageDown, `--visit-items`,
  `--default-item`, all button combinations, click/double-click/wheel mouse
  handling, `--no-mouse`, timeout reset and all exit/result codes.
- Added model and PTY coverage for 10k-item lists, long and CJK row clipping,
  item help, mouse row/button/wheel input, runtime resize recovery, all built-in
  themes, and checklist/radiolist state and result parity.

### Version 2.0.3 — Input boxes, cursor, paste and key repeat

- Migrated `--inputbox` and `--passwordbox` to a shared pure model backed by
  `bubbles/v2/textinput` and the Bubble Tea renderer. Interactive boxes use
  the alternate screen, rely on `View.Cursor` for the editing caret, and render
  button/field geometry from the same shared layout used for mouse hits.
- Added bracketed-paste (`tea.PasteMsg`) support and keyboard-enhancement
  repeat handling (`KeyPressMsg`, including `IsRepeat`) while ignoring key
  release events. Preserved `--max-input`, password masking (including CJK
  rune masking), default/extra buttons, `--nook`, `--defaultno`, timeout reset,
  focus cycling and all exit/result codes.
- Added model and PTY/subprocess coverage for paste, unicode/CJK input,
  cursor visibility and colour, max input, focus changes, mouse field/button
  focus, runtime resize recovery, timeout reset on typing and exit statuses.

### Version 2.0.2 — Button boxes on the Bubble Tea renderer

- Migrated `--msgbox`, `--infobox`, `--yesno` and `--pause` to pure Bubble
  Tea models using `internal/tui` frames, layouts and button rows. Interactive
  dialogs render on the alternate screen; `--infobox` preserves its 1.x
  main-screen output after returning immediately.
- Preserved focus cycling, extra buttons, default buttons, timeout reset on
  key/click input, double-click activation, pause countdowns, localized
  window-too-small handling and all exit codes.
- Added model-level key, mouse, timer and resize coverage plus PTY/subprocess
  tests for exit codes, runtime resize recovery, `--no-mouse`, `NO_COLOR`,
  timeout continuation and non-blocking infobox behavior.

### Version 2.0.1 — TUI foundation

- Added `internal/tui`: pure screen layout rectangles, a styled cell canvas,
  frame/message/help/button/scrollbar renderers, click tracking, timeout
  commands and the centralized `tea.Program` factory. Widgets are not switched
  yet; the 1.x renderer remains the active runtime.
- Added ANSI-normalized snapshot tests at 9x20 and 24x80, hidden-border and
  `NO_COLOR` palette coverage, and a PTY helper that waits for a View-rendered
  marker before sending keystrokes.

### Test coverage

- Expanded automated tests across all widgets, the runner, compatibility
  helpers, i18n discovery and catalogs, UI helpers, themes, dialog option
  parsing, version and error handling, plus process-exit and terminal-error
  subprocess helpers.  Statement coverage of the default test suite rose from
  70.7% to 99.1%; the remaining uncovered statements are dead branches or
  low-level OS/syscall failures that cannot be triggered in-process.
- Added `testutil.WithoutTerminal` and a fake procfs seam in `i18n` to cover
  non-terminal and caller-script discovery paths deterministically.

### Stage 4.15 — Release 2.0 planning

- Collected the intentional incompatibilities and legacy behaviours documented
  by the Stage 4.3/4.4 compatibility corpus and recorded the 2.0 decisions:
  - Remove yoshinon's quoting of `--inputbox` and `--passwordbox` results
    under `--quoted`/`--single-quoted`; 2.0 will emit raw values to match
    dialog.
  - Quote item-help text containing spaces in `--help-status` output to match
    dialog, removing the current unquoted form.
  - Follow dialog's next-default-button traversal for Tab from list/form
    content instead of always focusing the first visible button.
  - Remove the wrapper's silent acceptance of unsupported `dialog`/`whiptail`
    options (`--backtitle`, `--fb`, `--aspect`, `--sleep`, `--begin`); 2.0
    will reject them with an error unless they are implemented by then.
- Keep these documented differences in 2.0: yoshinon's joined checklist
  `--output-separator` formatting (no leading separator), dialog-style
  checklist quoting and `--defaultno --inputbox` behaviour instead of
  whiptail's, `--scrolltext` as a `--textbox` alias, dialog-only Stage 2
  widgets, unavailable hidden buttons with `--nook`/`--default-button ok`, and
  PageUp returning to the first row instead of reproducing dialog's row
  drift.
- No compatibility option aliases are removed in 2.0: `--no-cancel`/
  `--nocancel`, `--no-items`/`--noitem`, `--no-tags`/`--notags`,
  `--nook`/`--no-ok`, the button-label aliases and `--scrolltext` remain
  accepted for dialog/whiptail interchangeability.

## [1.2.0] - 2026-12-27

Changes since yoshinon 1.1, organised by roadmap substage.

### Stage 3.1 — Chaining engine refactor

- Moved per-box dispatch out of `main()` into `internal/runner`: each widget
  is an invocation with its own parsed options, positional arguments and
  result buffer; plans execute in order and write results in plan order.
- No command-line change: a single box is a one-invocation plan.

### Stage 3.2 — `--and-widget` chaining

- A second box option starts the next widget. Plain adjacent widgets run only
  after exit status `0` (OK/Yes); `--and-widget` also continues after
  Cancel/No.
- Esc/Ctrl+C and `--timeout` expiry (`255`) always stop the chain. The exit
  status is that of the last widget that ran, and cancelled widgets emit no
  result.
- The wrapper forwards `--and-widget` and reorders each widget independently.

### Stage 3.3 — `--separate-widget` result joining

- `--separate-widget STR` joins chained widget results with `STR` (a tab by
  default; an explicit empty value disables the separator).
- Single invocations are unchanged; widgets without a result contribute
  nothing; checklists using `--separate-output` keep their own separators.

### Stage 3.4 — Extra button for yesno and msgbox

- Added `--extra-button` and `--extra-label` for `--yesno` and `--msgbox`.
  The Extra button sits between the affirmative and cancel buttons, exits
  with status `3`, and is localized in all nine built-in languages.
- Generalized button focus cycling to an arbitrary number of buttons while
  keeping the two-button layout unchanged.

### Stage 3.5 — Extra button for the remaining widgets

- `--extra-button`/`--extra-label` also work for `--menu`, `--checklist`,
  `--radiolist`, `--inputbox`, `--passwordbox`, `--form`, `--fselect` and
  `--dselect`, exiting `3` and writing results like OK.
- Combinations with `--no-cancel`, `--defaultno` and hidden buttons behave
  consistently.

### Stage 3.6 — Help button in list widgets

- Added `--help-button` and `--help-label` for `--menu`, `--checklist` and
  `--radiolist`. Selecting Help exits `2` and writes `HELP` followed by the
  focused tag (quoted when `--quoted` is active).
- The localized Help button is included in Tab/Shift+Tab and arrow-key
  focus traversal.

### Stage 3.7 — `--item-help`

- `--item-help` adds a help field to `--menu`
  (`tag item help`), `--checklist`/`--radiolist`
  (`tag item status help`) and `--form` rows. The focused help text is shown
  on the bottom line.
- With `--help-button`, the Help exit writes the item-help text after `HELP`;
  the ordinary result still uses the tag. Without the flag, row arity is
  unchanged.

### Stage 3.8 — `--help-tags` and `--help-status`

- `--help-tags` makes the Help exit always print the tag (or form label) even
  when `--item-help` is active.
- `--help-status` appends the current checklist tags, radiolist tag or
  editable form values to the Help result while keeping exit status `2`.

### Stage 3.9 — `--nook` (`--no-ok`)

- `--nook`/`--no-ok` hides the OK button in `--menu`, `--checklist`,
  `--radiolist` and `--inputbox`; Enter still confirms the value.
- Works with `--extra-button`, `--help-button` and `--no-cancel`; the OK
  button is retained if it would otherwise be the only button.

### Stage 3.10 — `--default-button`

- `--default-button NAME` preselects the focused button on open. `NAME` is
  case-insensitive and accepts `ok`, `yes`, `no`, `cancel`, `help` and
  `extra`, with exit codes `0`, `0`, `1`, `1`, `2` and `3`.
- Missing or hidden buttons fall back to the first visible button;
  `--defaultno` and `--default-button` override each other by last occurrence;
  an unknown name exits `1` with a localized error.

### Stage 3.11 — `--no-items` and `--no-tags`

- `--no-items`/`--noitem` omits the item field from menu/list rows
  (`tag [help]` or `tag status [help]`) and renders only tags.
- `--no-tags`/`--notags` hides tags so descriptions fill rows while results
  still print tags. When both are given, `--no-items` is ignored as in dialog.

### Stage 3.12 — `--visit-items`

- `--visit-items` makes the item list a focus state in Tab/Shift+Tab
  traversal for `--menu`, `--checklist`, `--radiolist` and `--form`, starting
  on the list.
- Works with `--default-item`, `--defaultno` and `--default-button`;
  first-letter shortcuts follow the focused area.

### Stage 3.13 — `--column-separator`

- `--column-separator SEP` splits menu/checklist/radiolist item descriptions
  on `SEP` and aligns the parts into padded columns without displaying the
  separator. Tags and results are unchanged.

### Stage 3.14 — `--tab-correct` and `--tab-len`

- `--tab-correct` expands tabs to spaces in displayed text; `--tab-len N`
  sets the tab stop width for `--textbox` (default `8`).
- Other widgets display a tab as a single space; without `--tab-correct`
  rendering is unchanged.

### Stage 3.15 — `--input-fd`

- `--input-fd N` reads keyboard input from file descriptor `N` instead of
  stdin, keeping stdin available for `--gauge` and `--progressbox` data
  pipes. Invalid or unreadable descriptors exit `1` with a localized error.
- The wrapper forwards `--input-fd`.

### Stage 3.16 — Mouse support

- Mouse tracking is enabled by default: clicks focus buttons, list rows and
  input fields; double-clicks activate buttons; the wheel scrolls lists and
  `--textbox`.
- `--no-mouse` emits no tracking sequences and ignores mouse events without
  changing results or other terminal output.

### Stage 3.17 — `--scrollbar`

- `--scrollbar` draws a right-margin scroll indicator when `--textbox`,
  `--menu`, `--checklist`, `--radiolist` or `--form` content overflows. It is
  visual-only and ignores mouse events.
- Without the flag nothing is drawn; auto-fit and minimum-size errors are
  unchanged.

### Stage 3.18 — Long-list and keyboard navigation

- Added Home/End, PageUp/PageDown and case-insensitive first-letter
  shortcuts to `--menu`, `--checklist` and `--radiolist`, with
  Up/Down/`j`/`k` and cursor visibility maintained in the viewport.
- Shortcuts match the displayed row and follow focus with `--visit-items`,
  `--default-item`, `--no-items` and `--no-tags`.

### Stage 3.19 — Theme and i18n coverage for new widgets

- Added theme keys `helpbg`/`helpfg` and `scrollbarthumb*`/
  `scrollbartrack*` for the help line and scrollbar, with defaults in all
  built-in themes and support in custom themes.
- Localized all new labels and error messages in the nine built-in languages;
  catalog parity tests fail on missing or unknown keys.

### Stage 4.1 — CI baseline

- Added GitHub Actions CI on pushes and pull requests with Go 1.26:
  `gofmt -s -l .`, `go vet ./...` and `go test ./...`.

### Stage 4.2 — Compatibility harness against real dialog/whiptail

- Added an opt-in `YOSHINON_COMPAT=1` harness that compares exit codes and
  result streams with installed `dialog`/`whiptail` and skips cleanly when
  they are missing.

### Stage 4.3 — Compatibility corpus for Stages 0–2

- Added compatibility cases covering boxes and options shipped through
  Stage 2, with intentional differences documented in
  `internal/compat/README.md`.

### Stage 4.4 — Compatibility corpus for Stage 3 flags

- Added Stage 3 compatibility cases and a CI `compat` job that runs the
  corpus in a Go container with `dialog` and `whiptail` installed.

### Stage 4.5 — Race and shuffled testing

- Added `go test -race ./...` and `go test -shuffle=on ./...` CI jobs and
  fixed shared-state test issues.

### Stage 4.6 — Fuzzing and stress tests

- Added fuzz targets for common-option parsing and positional list/form
  parsing, a nightly fuzz workflow, and stress tests for large lists, large
  `textbox` files, the 9x20 minimum terminal, rapid keys and resizes.

### Stage 4.7 — Man pages

- Added `yoshinon(1)` and `yoshinon-wrapper(1)` manual pages installed by
  `make install`, plus a test comparing the man-page option list with
  `--help`.

### Stage 4.8 — Shell completions

- Added Bash, zsh and fish completions for boxes, options, option values and
  file/directory arguments, installed by `make install`, with coverage and
  shell smoke tests.

### Stage 4.9 — Makefile and packaging

- Added `make test`, `make vet`, `make check` and `make dist` (source
  tarball). `make dist` stamps the commit into the archive so builds without
  `.git` still report the commit hash in `--version`.
- Reviewed and tested `PREFIX`/`BINDIR`/`DESTDIR` install layout and removal
  completeness for `make install`, `install-compat`, `install-aliases` and
  `uninstall`.

### Stage 4.10 — Reproducible builds

- Builds now default to `CGO_ENABLED=0` static binaries with `-trimpath`
  and `-buildvcs=false`, explicit `VERSION`/`COMMIT` linker flags and
  `SOURCE_DATE_EPOCH` support.
- Added `make static`, `make reproducible` and
  `scripts/check-reproducible.sh`, which builds twice from different paths
  and dates, verifies static builds and compares SHA-256 sums.

### Stage 4.11 — Release automation

- Added `.github/workflows/release.yml`: `v*` tag pushes run tests,
  cross-build static `linux/amd64` and `linux/arm64` binaries with
  `scripts/build-release.sh`, write `dist/SHA256SUMS`, upload artifacts and
  create a GitHub Release with generated notes. Manual `workflow_dispatch`
  runs the same pipeline as a dry run without publishing a Release.

### Stage 4.12 — Versioning and changelog

- Added this changelog with an Unreleased section filled for each roadmap
  substage and documented the semantic-versioning policy: 1.x minor for
  backward-compatible additions, patch for compatible fixes, and 2.0 for
  intentional behaviour changes.


### Stage 4.13 — Documentation and accessibility audit

- Fixed built-in theme contrast: default and light cursor/scrollbar thumbs
  are distinguishable from box/track backgrounds (>= 3:1), dark cursor/thumb
  text meets WCAG AA (4.5:1), and the gauge bar uses the cursor color pair so
  it stays visible in every theme (#42).
- Added `NO_COLOR` support: a non-empty value disables color sequences in
  widgets, themes, explicit color options, `--help`, `--version` and errors,
  while focus stays visible with reverse video and the item-help line stays
  bold (#41).
- Fixed documentation drift: refreshed the README built-in theme table,
  documented missing options in `AGENTS.md`, and added a parity test that
  requires every `--help` option in README.md, `AGENTS.md` and the man page
  (#45).
- Audited keyboard reachability of every control across the box types and
  added hidden-border readability coverage: hidden borders paint the full box
  background without outline glyphs while title, content and focus styling
  remain visible in every built-in theme and with `NO_COLOR`.

### Stage 4.14 — Release 1.2 preparation

- Fixed the compatibility corpus CI job: the corpus binary is built with
  `-trimpath -buildvcs=false`, and the PTY harness supplies a default `TERM`
  when CI leaves it unset (#47).
- Released yoshinon 1.2.0: bumped `Version_code` to `1.2.0`, updated the
  man-page version headers and README, and closed this changelog. All Stage 3
  substages are merged, CI and the compatibility corpus pass, and the
  `v1.2.0` tag publishes static `linux/amd64` and `linux/arm64` release
  artifacts with `SHA256SUMS`.

[Unreleased]: https://github.com/dkodnik/yoshinon/compare/v1.2.0...main
[1.2.0]: https://github.com/dkodnik/yoshinon/releases/tag/v1.2.0

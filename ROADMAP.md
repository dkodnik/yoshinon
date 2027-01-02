# yoshinon roadmap

This roadmap tracks the work to make yoshinon a drop-in `dialog`/`whiptail`
replacement while keeping its Bubble Tea implementation, themes and built-in
i18n. Repository: <https://github.com/dkodnik/yoshinon>.

Every stage is considered complete only when it includes automated tests,
updated `--help` output, README documentation and `AGENTS.md` notes, and when
the full test suite (`go test ./...`) passes.

Stages 3 and 4 are split into substages. Each substage is one independent
branch and pull request that can be merged on its own: the project builds,
`go test ./...` passes and every existing invocation behaves exactly as before.
New behaviour is opt-in through new flags; a substage never leaves the tree
half-way through a feature. Where a substage depends on another one, this is
stated explicitly.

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

## Stage 3 — Advanced compatibility features (complete)

Exit codes follow `dialog`: `0` OK/Yes, `1` Cancel/No, `2` Help, `3` Extra and
`255` Esc/Ctrl+C/timeout. Dependency graph inside the stage: 3.2 and 3.3 build
on 3.1; 3.5 builds on 3.4; 3.7–3.8 build on 3.6; 3.10 builds on 3.4 and 3.6;
3.19 goes last. Every other substage is independent and only touches its own
widget family or option.

### Stage 3.1 — Chaining engine refactor (no CLI change) (complete)

- Move per-box dispatch out of `main()` into an internal `runner` package: an
  invocation is one box with its parsed options, and a plan is an ordered list
  of invocations; today's single-box path becomes a plan of one.
- Each invocation gets its own result buffer; writing to `output_fd` happens
  in plan order.
- Acceptance: no change in `--help`, exit codes or output; existing unit and
  PTY tests pass unchanged; new unit tests for plan building and execution
  order.

### Stage 3.2 — `--and-widget` chaining (complete)

- Parse argv into a chain: a second box option starts the next widget; common
  options given before a box apply only to that box (dialog resets them per
  widget).
- `--and-widget` forces the next widget to run unless Esc/Ctrl+C was pressed;
  a plain adjacent widget runs only when the previous one exited with `0`
  (OK/Yes).
- Exit status is the status of the last widget that ran; a cancelled widget
  emits no result.
- Without a chain nothing changes. Wrapper forwards `--and-widget`.
- Tests: msgbox → yesno chain, Cancel stops the chain, Esc stops even after
  `--and-widget`, exit codes and result stream per widget.
- Depends on 3.1.

### Stage 3.3 — `--separate-widget` result joining (complete)

- Joins the results of widgets in a chain with the given string; without the
  flag a chain uses a tab, as dialog does. A single invocation is unchanged.
- Works with `--separate-output` and `--output-separator` for checklists
  inside a chain; boxes that produced no result contribute nothing.
- Depends on 3.1 (first exercised together with 3.2).

### Stage 3.4 — Extra button for yesno and msgbox (complete)

- `--extra-button` and `--extra-label`: third button placed between OK and
  Cancel (between Yes and No for yesno); pressing it exits with code `3`.
- Generalize the button row and focus cycling (Tab/Shift+Tab/arrows, Enter) to
  an arbitrary number of buttons; the two-button layout stays pixel-identical.
- Localized default "Extra" label in all nine languages; `--help`, README,
  wrapper and tests.

### Stage 3.5 — Extra button for the remaining widgets (complete)

- `menu`, `checklist`, `radiolist`, `inputbox`, `passwordbox`, `form`,
  `fselect`/`dselect` honor `--extra-button`/`--extra-label`: exit code `3`,
  result written the same way as for OK.
- Combinations with `--no-cancel` and `--defaultno` behave consistently.
- Depends on 3.4 (shared button model and label plumbing).

### Stage 3.6 — Help button in list widgets (complete)

- `--help-button` and `--help-label` for `menu`, `checklist` and `radiolist`:
  the Help button sits after OK/Cancel and exits with code `2`.
- Output follows dialog: the token `HELP` followed by the focused item's tag
  (item-help text takes over in 3.7); no ordinary result is written.
- Localized default "Help" label in all nine languages; wrapper, help, docs
  and tests.

### Stage 3.7 — `--item-help` (complete)

- List rows accept an extra help field per item (menu: `tag item help`;
  checklist/radiolist: `tag item status help`); without the flag the existing
  row arity is untouched and wrong arity stays an error.
- The help text of the focused item is displayed on the bottom line while
  navigating; the result format does not change.
- With `--item-help` and `--help-button`, the help exit writes the item-help
  text after `HELP` instead of the tag.
- Depends on 3.6 for the help exit path.

### Stage 3.8 — `--help-tags` and `--help-status` (complete)

- `--help-tags`: the help exit always prints just the item's tag, even when
  `--item-help` is set.
- `--help-status`: after the `HELP` text, write the current checklist,
  radiolist or form state, as dialog does, so a script can reconstruct the
  selection.
- Only the help exit path changes; exit code stays `2`.
- Depends on 3.6 and 3.7.

### Stage 3.9 — `--nook` (`--no-ok`) (complete)

- Suppresses the OK button in `menu`, `checklist` and `inputbox` (dialog's
  `--nook`/`--no-ok`); Enter still confirms the data.
- Alone and together with `--extra-button`/`--help-button`; Cancel/Esc
  behaviour is unchanged.

### Stage 3.10 — `--default-button` (complete)

- `--default-button ok|yes|no|cancel|help|extra` preselects the focused button
  on open so Enter activates it; an unknown name is a localized argument
  error.
- Keeps `--defaultno`/`--nook` precedence rules; `help` and `extra` work only
  when the matching button is present.
- Depends on 3.4 and 3.6 for the help/extra button names, though
  ok/yes/no/cancel can be verified without them.

### Stage 3.11 — `--no-items` and `--no-tags` (complete)

- `--no-items`: menu/checklist/radiolist rows omit the item field (menu rows
  are `tag`, checklist/radiolist rows are `tag status`); the list is rendered
  from tags only.
- `--no-tags`: rows omit the tag; the description fills the row, while the
  result still prints tags. When both are given, `--no-items` is ignored, as
  in dialog.
- Row-arity errors in other modes are unchanged.

### Stage 3.12 — `--visit-items` (complete)

- Tab traversal includes the item list as a focus state in `menu`,
  `checklist`, `radiolist` and `form`; the cursor starts on the list and
  first-letter shortcuts apply to whichever area has focus.
- Interaction with `--defaultno` (dialog: `--visit-items` makes Yes/OK the
  default) and with `--default-item` is covered by tests.

### Stage 3.13 — `--column-separator` (complete)

- Splits item text on the given separator for menu, radiolist and checklist
  rows and aligns the parts into columns; tags and results are unchanged.
- Without the flag rows render as today.

### Stage 3.14 — `--tab-correct` and `--tab-len` (complete)

- `--tab-correct` expands tab characters to spaces; `--tab-len N` sets the tab
  width (default 8) and applies to `--textbox` only, matching dialog.
- Other widgets keep converting a tab to a single space; without
  `--tab-correct` text is rendered as today.

### Stage 3.15 — `--input-fd` (complete)

- `--input-fd N` reads keyboard input from file descriptor N instead of stdin,
  so widgets that use stdin as a data pipe (`gauge`, `progressbox`) keep
  working from scripts that pass a separate terminal descriptor.
- Raw mode and Bubble Tea input are attached to that descriptor; an unusable
  descriptor is a localized error. Without the flag stdin is used as today.
- Wrapper stops listing `--input-fd` as ignored and forwards it.

### Stage 3.16 — Mouse support (complete)

- Click selects a focused button/list row, double-click activates the button,
  wheel scrolls lists and `textbox`; `--no-mouse` disables mouse tracking so
  the terminal receives no tracking sequences.
- Mouse is on by default like in dialog; PTY/subprocess tests confirm that
  non-mouse runs and captured output do not change.

### Stage 3.17 — `--scrollbar` (complete)

- `--scrollbar` (already accepted as a no-op) draws a scroll indicator on the
  right margin of scrollable widgets (`textbox`, `menu`, `checklist`,
  `radiolist`, `form`) when content overflows; it does not react to the mouse.
- Without the flag nothing is drawn; auto-fit and minimum-size errors stay
  unchanged.

### Stage 3.18 — Long-list and keyboard navigation (complete)

- First-letter tag shortcuts in `menu`, `radiolist` and `checklist`, plus
  Home/End and PageUp/PageDown; the cursor always stays visible while
  scrolling.
- Works together with `--default-item`, `--no-items`/`--no-tags` and
  `--visit-items` (shortcut target follows focus).

### Stage 3.19 — Theme and i18n coverage for new widgets (complete)

- Theme keys for the help line and scrollbar (with defaults in `default`,
  `dark`, `light`, `hacker` and documented in README), overridable from
  custom `key=value` themes.
- All new labels and error messages localized in the nine built-in
  languages, plus a catalog parity test that fails when any locale is missing
  a key or ships an unknown one.
- Do last in the stage, after the widgets that introduce the keys exist.

## Stage 4 — Quality, packaging and release (complete)

Each substage below is independent: test-only and packaging changes do not
alter runtime behaviour, and every one can be merged in any order unless a
dependency is stated.

### Stage 4.1 — CI baseline (complete)

- GitHub Actions workflow on push and pull request: gofmt check, `go vet`, and
  `go test ./...` on Linux with Go 1.26. No source changes.

### Stage 4.2 — Compatibility harness against real dialog/whiptail (complete)

- Opt-in harness (`YOSHINON_COMPAT=1` or a build tag) that runs the same
  invocation through yoshinon and the installed `dialog`/`whiptail` and
  compares exit code and result stream (stdout/stderr), not screen drawing.
- Skips cleanly when the reference binaries are missing, so the default
  `go test ./...` and CI stay green.

### Stage 4.3 — Compatibility corpus for Stages 0–2 (complete)

- Cases for every box and option already shipped (raw/quoted results,
  separators, `--output-fd`, `--defaultno`, `--timeout`, `--date-format`,
  wrapper reordering, etc.), with intentional differences documented in the
  harness README.
- Depends on 4.2.

### Stage 4.4 — Compatibility corpus for Stage 3 flags (complete)

- Cases for every 3.x option as it lands; each 3.x PR adds its own cases, this
  substage owns the CI job that runs them in a container with `dialog`
  installed, and keeps the known-differences list current.
- Depends on 4.2; grows with Stage 3 in any order.

### Stage 4.5 — Race and shuffled testing (complete)

- Run `go test -race -shuffle=on ./...`, fix findings caused by shared state
  (theme/border globals, terminal setup, i18n initialization) in separate
  small PRs, then add `-race` and `-shuffle=on` as CI jobs.
- No behaviour changes intended; tests may get explicit ordering helpers.

### Stage 4.6 — Fuzzing and stress tests (complete)

- Fuzz targets for `dialogopt.Parse` and positional list/form argument
  parsing, seeded from existing tests; short fuzz runs nightly in CI.
- Stress tests: 10k-item lists, large `textbox` files, the 9x20 minimum
  terminal, rapid key sequences and window resizes; asserts no panic, no
  hang and exit codes stay within the convention.

### Stage 4.7 — Man pages (complete)

- `yoshinon(1)` covering all boxes, options, themes, i18n and exit codes, plus
  a page for the compatibility wrapper; installed by `make install` under
  `$(PREFIX)/share/man/man1`.
- A test compares the option list in the man page with `--help` so they cannot
  drift apart.

### Stage 4.8 — Shell completions (complete)

- bash, zsh and fish completions in `contrib/completions/` for box types and
  options, installed by `make install`; smoke-tested when the shell is
  available, skipped otherwise.

### Stage 4.9 — Makefile and packaging (complete)

- `make test`, `make vet`, `make check`, `make dist` (source tarball) targets;
  review of `PREFIX`/`BINDIR`/`DESTDIR` install layout and uninstall
  completeness; `--version` reports the commit hash for builds made without
  `.git` too.

### Stage 4.10 — Reproducible builds (complete)

- `-trimpath`, explicit commit via ldflags, `SOURCE_DATE_EPOCH` support and a
  static (`CGO_ENABLED=0`) check; a script builds twice from different paths
  and dates and compares SHA-256 sums.

### Stage 4.11 — Release automation (complete)

- Workflow on a `v*` tag: tests → cross-build (linux amd64/arm64) → SHA-256
  checksums → GitHub Release with notes; `workflow_dispatch` dry run.

### Stage 4.12 — Versioning and changelog (complete)

- Semantic-versioning policy: 1.x minor for backward-compatible additions,
  2.0 for intentional behaviour changes; `CHANGELOG.md` with an Unreleased
  section filled per substage.

### Stage 4.13 — Documentation and accessibility audit (complete)

- Parity test between `--help`, README, `AGENTS.md` and the man page so new
  options cannot be documented in only one place.
- Audit: every control reachable from the keyboard, contrast of the four
  built-in themes, `NO_COLOR` behaviour, hidden-border mode readability;
  findings filed as issues, fixes merged as separate PRs.

### Stage 4.14 — Release 1.2 preparation (complete)

- Checklist: Stage 3 substages merged, CI green, compatibility corpus passing,
  docs updated, version bumped, changelog closed, tag pushed, release workflow
  verified on the published artifacts.

### Stage 4.15 — Release 2.0 planning (complete)

- Collected intentional incompatibilities and deprecations found in 4.3/4.4 in
  `CHANGELOG.md` and `internal/compat/README.md`, after 1.2.0 was released.
- Scheduled for breaking 2.0 changes: dialog-style `--quoted` handling on
  input/password boxes, quoting space-containing item-help text in
  `--help-status`, dialog's Tab traversal from list/form content, and rejecting
  unsupported wrapper options instead of silently ignoring them.
- Decided to keep the corrected joined checklist separator, dialog-over-
  whiptail quoting/defaultno behaviour, `--scrolltext`, dialog-only Stage 2
  widgets, unavailable hidden buttons and deterministic PageUp reset; no
  compatibility option aliases are removed.

## Version 2.0 — Native Bubble Tea rewrite (planned)

Version 2.0 makes Bubble Tea the owner of yoshinon's terminal UI instead of
using it only as an input/event-loop shim. Today widget `View` methods draw
directly to `stderr` with cursor-position escapes, query the terminal size
with `TIOCGWINSZ`, emit SGR mouse sequences themselves and return an empty
`tea.View` while Bubble Tea's renderer writes to `io.Discard`. The rewrite
turns every dialog into a pure Bubble Tea model: `View` returns the complete
screen content and terminal metadata, and Bubble Tea manages rendering,
raw-mode input, mouse, cursor, resizing, commands and terminal teardown.

### Goals and compatibility contract

- All visible UI goes through `tea.View`; widget packages no longer write to
  `os.Stderr`, emit raw positioning/clear/mouse sequences, call
  `TIOCGWINSZ`, or reset the terminal with hand-written escapes.
- Dialogs are full-window Bubble Tea views (`View.AltScreen = true`); the
  renderer clears, redraws and restores the terminal, including after errors
  and panics. The existing `Draw_borders`/`Show_message` side effects become
  pure layout/render functions.
- Terminal size arrives through `tea.WindowSizeMsg`; every model reflows on
  resize. Startup below 9x20 keeps the localized error and exit status `1`;
  shrinking below 9x20 during a dialog shows the localized too-small notice,
  ignores layout-dependent hits, and restores the dialog when the size grows.
- Input arrives as Bubble Tea messages (`KeyPressMsg`, `MouseClickMsg`,
  `MouseReleaseMsg`, `MouseWheelMsg`, `MouseMotionMsg`, `PasteMsg`, `FocusMsg`
  / `BlurMsg`, `WindowSizeMsg`). `View.MouseMode` replaces the manual SGR
  mouse setup and `--no-mouse` selects `MouseModeNone`.
- Timers and data streams run as `tea.Cmd` work and deliver messages;
  `Update` and `View` remain pure with respect to terminal I/O.
- Configuration is carried by explicit model/config values, not the current
  package-level `width`, `height`, colors, labels and feature globals.
- The CLI, result formatting, exit codes, chaining rules, wrapper fd routing,
  themes, `NO_COLOR`, built-in i18n catalogs and custom i18n loaders stay
  compatible. The already scheduled Stage 4.15 breaking changes are included
  in the 2.0 release as described in 2.0.10.
- Using every Bubble Tea API is not a goal: capabilities that conflict with
  dialog/whiptail semantics (image protocols, clipboard, editor `Exec`,
  WebAssembly/remote-session integration) stay out of scope and are recorded
  as intentionally unused.

### Target architecture

- `internal/tui` holds the Bubble Tea-native framework layer: program factory
  (`WithInput`, `WithOutput`, error propagation), theme/style conversion,
  pure frame composition, centered box/frame layout, button rows, help line,
  list/viewport primitives, scrollbar rendering, hit-test rectangles, click
  tracking, timeout commands and the shared `WindowSizeMsg` handling.
- Widget packages keep their CLI config structs and parsing adapters but
  expose pure `tea.Model` implementations (`Init`/`Update`/`View`) plus a
  result/exit-code accessor. Result rendering and `result` package behavior
  stay outside the Bubble Tea models.
- `internal/runner` and the program factory own terminal input selection
  (`--input-fd` duplication/close), program options, `Program.Run()` error
  mapping, and result buffering. Only the factory calls `tea.NewProgram`.
- Streaming boxes (`gauge`, `progressbox`) separate the terminal input
  descriptor from the stdin data pipe: a `tea.Cmd`/reader goroutine sends
  data messages to the model, and EOF/error/quit cancellation closes the
  reader without racing `View`.
- `bubbles/v2` primitives are reused where they preserve dialog behavior:
  `textinput` for input/password/form fields and `viewport` for scrollable
  panes; dialog-specific list rows, calendar/timebox grids and themed
  rendering stay custom where the generic components would change semantics.
- The old `ui` drawing/terminal-sequence helpers are replaced by pure math
  and style helpers in `internal/tui`. A guard test forbids direct terminal
  writes, `unix.IoctlGetWinsize` and raw mouse sequences in widget packages.

Decisions made up front:

- Full-screen dialogs use the alternate screen; the 1.x blank-frame problem
  existed because `View` output was discarded and drawing happened outside
  Bubble Tea before the renderer initialized. The first frame is now rendered
  by Bubble Tea after entering the alternate screen.
- One `tea.Program` still runs each widget invocation; plan chaining remains
  in `internal/runner`. A single long-lived Program for a whole
  `--and-widget` chain is deferred because it would complicate per-widget
  `--input-fd` and stdin data-pipe semantics.
- Text fields use `View.Cursor` with theme colors and blink, bracketed paste
  inserts `PasteMsg` text, and keyboard enhancements request key-repeat/release
  events where input widgets benefit while ignoring release events.
- `WindowSizeMsg`, mouse modes, cursor, paste and terminal progress/status
  protocols are adopted in the relevant widget stages below rather than in one
  late feature pass.

Version 2 substages are ordered and build on each other. Until 2.0 is ready,
the 1.x `main` line stays free of the breaking renderer cutover; version 2
work lands on a `version-2` integration branch and releases as `2.0.0` after
2.0.11. Every substage keeps the tree building and tested; user-visible
changes update `--help`, README, man pages and `AGENTS.md` as usual.

### Version 2.0.1 — TUI foundation and pure frame components (complete)

- Add `internal/tui` with the program factory and pure frame, layout,
  button-row, help-line, scrollbar, click-tracker and timeout primitives.
- Represent layout as explicit rectangles computed from the terminal size and
  config so `View` rendering and `Update` hit-testing share the same geometry.
- Convert theme colors/labels into pure styled content while keeping existing
  color precedence, hidden-border behavior and `NO_COLOR` semantics.
- Add model-level render snapshot tests (ANSI-normalized cell grids), layout
  tests at 9x20 and large sizes, and PTY helpers that wait for a View-rendered
  marker rather than raw pre-render writes.
- No widget is switched yet; all existing tests and runtime behavior remain
  unchanged.

### Version 2.0.2 — Button boxes on the Bubble Tea renderer (complete)

- Migrate `msgbox`, `infobox`, `yesno` and `pause` to pure models using the
  shared frame and the real Bubble Tea renderer/output path.
- Preserve focus cycling, extra buttons, default button, timeout/double-click,
  pause countdown, exit codes and non-blocking `infobox` behavior.
- Handle `WindowSizeMsg`, `View.MouseMode` and `View.AltScreen`; delete manual
  drawing, mouse enable/disable and terminal-reset code from these widgets.
- Tests: model-level key/mouse/timeout flows plus PTY/subprocess coverage for
  exit codes, resize, `--no-mouse`, `NO_COLOR`, and timeout reset.

### Version 2.0.3 — Input boxes, cursor, paste and key repeat (complete)

- Migrate `inputbox` and `passwordbox` to `bubbles/v2/textinput` inside pure
  models: `--max-input`, password masking, default buttons, extra buttons,
  `--nook`, `--defaultno` and timeout remain unchanged.
- Use `View.Cursor` for the editing caret, `PasteMsg` for bracketed paste,
  and keyboard-enhancement repeat handling without treating release events as
  key presses.
- Mouse field/button hits come from the shared layout; text width, CJK input
  and clipping are computed with the same width functions as rendering.
- Tests: paste, unicode/CJK, cursor visibility, max input, focus changes,
  mouse field focus, timeout reset on typing and all exit/result codes.

### Version 2.0.4 — List boxes and shared list navigation (complete)

- Migrate `menu`, `checklist` and `radiolist` to a shared pure list model with
  viewport scrolling from `bubbles/v2/viewport` where it preserves existing
  behavior.
- Keep row modes (`--no-items`, `--no-tags`, `--column-separator`), status
  markers, item help, `--help-tags`/`--help-status`, scrollbar, first-letter
  shortcuts, Home/End/PageUp/PageDown, `--visit-items`, `--default-item` and
  all button combinations.
- Render the scrollbar as part of View content; derive button/row hit boxes
  from layout rectangles; handle click, double-click and wheel messages.
- Tests: 10k-item lists, long/CJK rows, item help, mouse row/button/wheel,
  resize, all themes, and checklist/radiolist state/result parity.

### Version 2.0.5 — Forms, calendar and timebox (complete)

- Migrate `form`, `calendar` and `timebox` to pure models.
- Form fields use embedded `textinput` models, read-only handling, per-field
  cursor/focus, `--visit-items`, item help and help-status; calendar/timebox
  use shared grid selection, cursor focus, date/time formatting and an
  injected clock for deterministic defaults instead of package variables.
- Tests: leap years, month/year rollover, formatting, keyboard/mouse grid
  selection, form focus/cursor/help status, `NO_COLOR`, timeout and resize.

### Version 2.0.6 — File and scroll viewers (complete)

#### Version 2.0.6a — Textbox viewer model (complete)

- Migrate `textbox` (`--textbox`/`--scrolltext`) to a pure model with a
  scrollable viewport rendered through `tea.View`.
- Keep horizontal/vertical scrolling, tab expansion (`--tab-correct`,
  `--tab-len`), scrollbar, timeout, mouse click/wheel navigation and localized
  unreadable-file errors with existing exit codes.
- Tests: large files, CJK/horizontal clipping, tabs, unreadable files, mouse
  wheel/click, resize, timeout and scrollbar.

#### Version 2.0.6b — File selector models (complete)

- Migrate `fselect` and `dselect` to a shared pure model with scrollable
  listings and deterministic directory entries.
- Keep directory filtering, path editing, file-path results, timeout, mouse
  navigation and localized read/list errors with existing exit codes.
- Tests: directory filtering, path editing/results, long/CJK filenames,
  mouse wheel/click, resize, timeout and scrollbar.
- Stage 2.0.6 is complete when 2.0.6a and 2.0.6b are merged.

### Version 2.0.7 — Streaming gauge and progressbox

#### Version 2.0.7a — Gauge streaming model (complete)

- Migrate `gauge` so stdin is consumed by a cancellable `tea.Cmd`/reader and
  delivered as messages; preserve pipe validation, percent parsing,
  invalid-input errors, timeout and wrapper pacing.
- Tests: delayed/chunked pipes, empty streams, invalid numbers, resize
  mid-stream, error/quit cancellation and race detector coverage.

#### Version 2.0.7b — Progressbox streaming model

- Migrate `progressbox` with cancellable stdin reading, line retention and
  scrolling, CRLF/tab handling, EOF completion, timeout and wrapper pacing.
- Optionally expose `View.ProgressBar` for terminals supporting terminal
  progress reporting without changing the in-dialog output.
- Tests: more lines than rows, oversized input, delayed chunks, resize
  mid-stream, error/quit cancellation and race detector coverage.
- Stage 2.0.7 is complete when 2.0.7a and 2.0.7b are merged.

### Version 2.0.8 — Runner, lifecycle and capability audit

#### Version 2.0.8a — Runner lifecycle and error propagation

- Centralize `tea.NewProgram` option assembly and input-fd lifecycle; widget
  packages stop touching `os.Stdin`, `os.Stderr`, ioctls or programs.
- Propagate `Program.Run()` errors into localized errors/exit statuses instead
  of ignoring them; keep result buffering, chaining order and `--output-fd`
  behavior in `internal/runner`.
- Add the architecture guard test forbidding direct terminal I/O in widget
  packages, and migrate any remaining widget I/O sequence to `tea.View`.
- Tests: program error/exit mapping, input-fd lifecycle, guard test across all
  widget packages and chaining regression tests.

#### Version 2.0.8b — Capability audit and obsolete UI cleanup

- Audit and wire remaining applicable Bubble Tea v2 capabilities: bracket
  paste, keyboard enhancements, focus/blur where harmless, terminal
  progress/status reporting for long-running boxes, and document capabilities
  intentionally left unused.
- Remove obsolete `ui` drawing/mouse sequence helpers and package globals;
  keep pure width/clip/scrollbar math where still shared.
- Acceptance: all boxes render through Bubble Tea; full suite, race/shuffle,
  stress and compatibility corpus pass; PTY tests capture alternate-screen
  output correctly.
- Stage 2.0.8 is complete when 2.0.8a and 2.0.8b are merged.

### Version 2.0.9 — Accessibility, themes and parity gate

#### Version 2.0.9a — Theme, NO_COLOR and accessibility audit

- Verify every built-in and custom theme, `NO_COLOR`, hidden borders, focus
  visibility, keyboard-only access, mouse-disabled mode, wide/combining
  characters and the 9x20 minimum; fix any parity gaps found.
- Keep i18n catalog parity complete and confirm result streams/exit codes are
  unchanged except for the scheduled 2.0 changes.
- Tests: theme/NO_COLOR/hidden-border snapshots and keyboard/mouse-disabled
  accessibility flows for every widget family.

#### Version 2.0.9b — Resize, stress and coverage gate

- Test runtime resize below and back above the minimum, rapid `SIGWINCH`
  sequences, long content and slow terminals for no panic, hang or stale
  frame.
- Coverage gate: new/changed TUI packages stay above 95% statement coverage
  and the default suite remains at or near the 99% baseline; fix any uncovered
  behavior introduced by the Version 2 migration.
- Tests: resize/stress matrix plus coverage verification documentation.
- Stage 2.0.9 is complete when 2.0.9a and 2.0.9b are merged.

### Version 2.0.10 — Scheduled 2.0 compatibility changes

#### Version 2.0.10a — Result quoting compatibility

- Implement dialog-style raw `--quoted` handling on input/password boxes and
  quoting of space-containing item-help text in `--help-status`.
- Update the compatibility corpus expectations and remove the corresponding
  obsolete `allowResultDiff` exceptions.
- Tests: raw quoted input/password, quoted item-help help-status for
  menu/checklist/radiolist/form, plus updated corpus cases.

#### Version 2.0.10b — Dialog Tab traversal compatibility

- Follow dialog's next-default-button traversal for Tab from list/form content
  instead of always focusing the first visible button, preserving
  `--visit-items`, `--default-button` and `--defaultno` precedence.
- Update the compatibility corpus expectations and remove the corresponding
  obsolete `allowResultDiff` exceptions.
- Tests: Tab traversal from list/form content with every button combination
  and default-focus option.

#### Version 2.0.10c — Wrapper unsupported-option rejection

- Reject the previously ignored wrapper options (`--backtitle`, `--fb`,
  `--aspect`, `--sleep`, `--begin`) with a localized error and non-zero exit
  instead of silently dropping them; keep all documented option aliases and
  retained differences.
- Update wrapper docs, help/man text and compatibility corpus; remove obsolete
  exceptions.
- Tests: every rejected wrapper option, alias preservation and wrapper error
  status/streams.
- Stage 2.0.10 is complete when 2.0.10a, 2.0.10b and 2.0.10c are merged.

### Version 2.0.11 — Release 2.0.0 preparation

#### Version 2.0.11a — Version, docs and changelog finalization

- Bump `Version_code`, man-page `.TH` headers and README version references to
  2.0.0; close the `CHANGELOG.md` Unreleased section and mark Version 2 stages
  complete in this roadmap.
- Update README/AGENTS/man pages with the Bubble Tea-native architecture,
  terminal behavior (alternate screen, resize, paste, mouse) and intentionally
  unused Bubble Tea capabilities.
- Tests: changelog/version/man-page/help consistency tests.

#### Version 2.0.11b — Full validation matrix

- Run the full validation matrix: `make check`, race/shuffle, stress tests,
  compatibility corpus, static build and reproducible build; fix any findings
  in focused follow-up commits.
- Verify published `linux/amd64` and `linux/arm64` artifacts and `--version`
  output for `v2.0.0`; record results in the release checklist.
- Stage 2.0.11 and Version 2.0 are complete when 2.0.11a and 2.0.11b are
  merged and validated.

## Tracking

Implementation work is organized in branches and pull requests against
<https://github.com/dkodnik/yoshinon>. Open issues and PRs:

- Issues: <https://github.com/dkodnik/yoshinon/issues>
- Pull requests: <https://github.com/dkodnik/yoshinon/pulls>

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

## Tracking

Implementation work is organized in branches and pull requests against
<https://github.com/dkodnik/yoshinon>. Open issues and PRs:

- Issues: <https://github.com/dkodnik/yoshinon/issues>
- Pull requests: <https://github.com/dkodnik/yoshinon/pulls>

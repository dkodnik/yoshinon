# AGENTS.md: build, install, and alias setup for AI agents

This file is a non-interactive runbook for AI and automation agents that need
to build Yoshinon, install it, and configure it as a `dialog`/`whiptail`
replacement on Linux. Run commands from the repository root. For the complete
option and behavior reference, see [README.md](README.md),
[contrib/whiptail/README.md](contrib/whiptail/README.md) and the staged plan in
[ROADMAP.md](ROADMAP.md). Installed manual pages are available through
`man yoshinon` and `man yoshinon-wrapper`.

## Rules for automated agents

- Do not launch interactive boxes (`--menu`, `--yesno`, `--msgbox`, ...)
  without a real TTY/PTY: they wait for keyboard input. Use `--version`,
  `--list-themes`, and `--list-langs` as non-blocking smoke checks.
- Aliases work only in interactive shells. They are not inherited by scripts
  or subprocesses. Use `install-compat` (symlinks in `PATH`) when
  non-interactive scripts, CI steps, or other programs must resolve
  `dialog`/`whiptail` to Yoshinon.
- Prefer `PREFIX="$HOME/.local"` when root is not required. Use `sudo` only
  for system locations (`/usr/local/bin`, `/etc`).
- Preserve existing shell configuration. Add the alias block once, after
  `PATH` setup, and do not delete unrelated lines.
- Do not assume an alias is active in `sh -c`, a shebang script, `sudo`, or
  any non-interactive shell.

## 1. Prerequisites and build

Requirements:

- Go 1.26 or newer (`go.mod` declares `go 1.26.0`).
- `make` and `bash` (the compatibility wrapper is a bash script).
- Network access for `go mod download`, or a populated Go module cache.

```sh
go version          # must report go1.26.0 or newer
make --version
bash --version
```

Build and run non-blocking smoke checks:

```sh
make
./yoshinon --version
./yoshinon --list-themes
./yoshinon --list-langs
```

Development and packaging targets:

- `make test` runs `go test ./...`, `make vet` runs `go vet ./...`, and
  `make check` verifies `gofmt -s -l .` is clean before running vet and tests.
- Builds default to `CGO_ENABLED=0` (static), `-trimpath` and
  `-buildvcs=false`, with `VERSION` and `COMMIT` passed explicitly through
  `-ldflags`. `make static` builds the static binary directly; set
  `CGO_ENABLED=1` to opt out of static linking.
- `make reproducible` runs `scripts/check-reproducible.sh`, building twice
  from different paths and `SOURCE_DATE_EPOCH` values, checking the static
  build and comparing SHA-256 sums.
- `make dist` creates a source tarball named `yoshinon-$(VERSION).tar.gz`
  (version from `Version_code` in `main.go`) in the current directory, or
  under `DISTDIR=/path`. It excludes `.git` and build artifacts and writes
  the current short commit hash to `version/commit.txt` inside the archive,
  so `make` and `go build` from the extracted tree still report the commit
  in `--version` without a `.git` directory. Archive mtimes and the
  `gzip -n` header honor `SOURCE_DATE_EPOCH` (default: last Git commit time,
  or the stamped `version/epoch.txt` in a source tarball).

`make` builds the `yoshinon` binary in the repository root. To run the test
suite after changes:

```sh
go test ./...
```

CI (`.github/workflows/ci.yml`) runs on Linux with Go 1.26 for every push and
pull request: `gofmt -s -l .` must report no files, then `go vet ./...` and
`go test ./...`. Separate CI jobs run `go test -race ./...`,
`go test -shuffle=on ./...`, and `make static` plus `make reproducible`; run
`go test -race -shuffle=on ./...` locally before changing shared state or
tests. The opt-in compatibility harness runs against real
`dialog`/`whiptail` with `YOSHINON_COMPAT=1 go test .` and skips cleanly when
no reference binary is installed or the variable is unset (see
`internal/compat/README.md`). The Stages 0-3 compatibility corpus runs with
`YOSHINON_COMPAT=1 go test -run TestCompatCorpus .` and compares exit codes
and result streams while listing intentional differences in that README. CI's
`compat` job runs it in a container with `dialog` and `whiptail` installed.
`.github/workflows/fuzz.yml` runs short fuzz targets nightly (and on
`workflow_dispatch`): `FuzzParse` in `internal/dialogopt`, plus
`FuzzParseListArgs` and `FuzzParseFormArgs` in `internal/runner`. Run the same
seed corpus in the default `go test ./...`; for a local fuzz run use
`go test -run '^$' -fuzz '^FuzzParse$' -fuzztime=15s ./internal/dialogopt`
(and the matching package/target for the runner). `.github/workflows/release.yml`
runs on pushed `v*` tags and on manual `workflow_dispatch`: `make check`,
then `scripts/build-release.sh` cross-builds static `linux/amd64` and
`linux/arm64` binaries into `dist/` with `SHA256SUMS`, uploads the artifacts,
and on tags publishes a GitHub Release with generated notes; the manual
dispatch run is a dry run and does not publish a Release.

Versioning follows Semantic Versioning (`vMAJOR.MINOR.PATCH` tags):
backward-compatible additions bump the 1.x minor, compatible fixes use a
patch release, and intentional behaviour changes or removals are reserved for
2.0. `CHANGELOG.md` holds the policy and an Unreleased section filled per
roadmap substage; `Version_code` in `main.go` is the binary version. The Stage
4.15 2.0 plan in `CHANGELOG.md` and `internal/compat/README.md` lists which
documented compatibility differences stay in 1.x and which breaking changes
are scheduled for 2.0; do not change those behaviours in a 1.x release.

To prepare a release, update `Version_code`, the man-page `.TH` version
headers, README version references and `CHANGELOG.md` (move the Unreleased
entries under `## [MAJOR.MINOR.PATCH] - YYYY-MM-DD` and add the comparison
links), merge with CI green including the compatibility corpus, then push the
tag `vMAJOR.MINOR.PATCH`. Verify the release workflow run, the published
GitHub Release assets (`linux/amd64`, `linux/arm64`, `SHA256SUMS`), and the
downloaded binary's `--version` output before starting the next stage.

Stress tests cover
10k-item lists, large `textbox` files, the 9x20 minimum terminal, rapid key
sequences and window resizes, asserting no panic/hang and conventional exit
codes.
The suite includes unit tests plus PTY/subprocess tests for
the real exit codes and exact result output (`--timeout` exit 255, `--max-input` truncation,
`--output-fd`, `--defaultno`, `--no-cancel`, custom labels, `--default-item`,
checklist quoting/separators, Extra/Help buttons, item help, `--default-button`,
`--visit-items`, `--column-separator`, `--tab-correct`/`--tab-len`,
`--input-fd`, `--no-mouse`, `--scrollbar`, long-list navigation and
first-letter tag/button shortcuts (`--default-item`, `--no-items`/`--no-tags`,
`--visit-items`), theme help-line/scrollbar colors and strict i18n catalog
parity, Stage 2 boxes, date/time formats and wrapper forwarding).
Tests that launch a box always use a PTY helper; do not run interactive boxes
directly in automation.

## 2. Install

Makefile variables and defaults:

```text
PREFIX=/usr/local
BINDIR=$(PREFIX)/bin
MANDIR=$(PREFIX)/share/man
BASHCOMPDIR=$(PREFIX)/share/bash-completion/completions
ZSHCOMPDIR=$(PREFIX)/share/zsh/site-functions
FISHCOMPDIR=$(PREFIX)/share/fish/vendor_completions.d
SYSCONFDIR=/etc
DESTDIR=            # staging/packaging root only; empty for normal installs
DISTDIR=.           # output directory for make dist
```

`VERSION` defaults to `Version_code` in `main.go`; `COMMIT` defaults to the
short Git commit, falling back to the stamped `version/commit.txt` in source
tarballs. Both can be overridden on the `make` command line if needed.

Choose the installation mode based on what should be replaced:

| Goal | System-wide command | Per-user command |
| --- | --- | --- |
| `yoshinon` binary only | `sudo make install` | `make install PREFIX="$HOME/.local"` |
| Replace `dialog`/`whiptail` for scripts and shells | `sudo make install-compat` | `make install-compat PREFIX="$HOME/.local"` |
| Interactive-shell aliases only | `sudo make install-aliases` (then configure shells below) | Install wrapper and aliases manually (see below) |

Both `install-compat` and `install-aliases` depend on `install`, so they also
install `yoshinon` itself. To package into a staging directory, add
`DESTDIR`:

```sh
make install-compat DESTDIR=/tmp/pkg PREFIX=/usr
```

### Compatibility mode (`install-compat`)

Installs `yoshinon`, `yoshinon-wrapper`, the `yoshinon(1)` and
`yoshinon-wrapper(1)` manual pages under `MANDIR/man1`, shell completions
under `BASHCOMPDIR`, `ZSHCOMPDIR` and `FISHCOMPDIR`, and these relative
symlinks into `BINDIR`:

```text
dialog   -> yoshinon-wrapper
whiptail -> yoshinon-wrapper
```

This affects non-interactive scripts as well as interactive shells, provided
`BINDIR` is found before a distro-provided `dialog`/`whiptail` in `PATH`.
System binaries in `/usr/bin` are not modified, but existing entries at
`BINDIR/dialog` or `BINDIR/whiptail` would be replaced by the symlinks, so
inspect them first. Verify after installation:

```sh
hash -r 2>/dev/null || true
command -v dialog      # must resolve to BINDIR/dialog
command -v whiptail    # must resolve to BINDIR/whiptail
readlink -f "$(command -v dialog)"   # must end in yoshinon-wrapper
```

If `command -v dialog` prints `/usr/bin/dialog`, put `BINDIR` earlier in
`PATH` (for example add `export PATH="$HOME/.local/bin:$PATH"` to the shell
configuration or use `/usr/local/bin` as the prefix).

## 3. Configure aliases

### A. System-wide alias file (`make install-aliases`)

```sh
sudo make install-aliases
```

This installs:

- `BINDIR/yoshinon`
- `BINDIR/yoshinon-wrapper`
- `MANDIR/man1/yoshinon.1`
- `MANDIR/man1/yoshinon-wrapper.1`
- `BASHCOMPDIR/yoshinon`
- `ZSHCOMPDIR/_yoshinon`
- `FISHCOMPDIR/yoshinon.fish`
- `SYSCONFDIR/profile.d/yoshinon.sh` (default
  `/etc/profile.d/yoshinon.sh`)

It does **not** create `dialog`/`whiptail` symlinks. The installed file
contains:

```sh
if command -v yoshinon-wrapper >/dev/null 2>&1; then
    alias dialog='yoshinon-wrapper'
    alias whiptail='yoshinon-wrapper'
fi
```

Activation and shell configuration:

- Login shells that read `/etc/profile.d/*.sh` pick the file up
  automatically. In an existing shell, load it with
  `. /etc/profile.d/yoshinon.sh` (or `source`).
- Many non-login interactive shells (for example `bash -i` or terminal
  emulators that only read `~/.bashrc`/`~/.zshrc`) do not read
  `/etc/profile.d`. Add the alias block below to the user's rc file instead.
- Aliases are silently skipped if `yoshinon-wrapper` is not in `PATH` at the
  moment the file is sourced. Ensure `BINDIR` is on `PATH` first.
- Fish does not use shell aliases in the same syntax and does not source
  `/etc/profile.d`; configure it separately.

For Bash (or Zsh), append this block **once** to `~/.bashrc` (or
`~/.zshrc`), after any `PATH` setup, unless the file already contains the
installed `/etc/profile.d/yoshinon.sh` source line:

```sh
# yoshinon dialog/whiptail aliases
if command -v yoshinon-wrapper >/dev/null 2>&1; then
    alias dialog='yoshinon-wrapper'
    alias whiptail='yoshinon-wrapper'
fi
```

Alternatively, source the system file after ensuring `PATH` is ready:

```sh
if [ -r /etc/profile.d/yoshinon.sh ]; then
    . /etc/profile.d/yoshinon.sh
fi
```

For Fish, add to `~/.config/fish/config.fish`:

```fish
if command -q yoshinon-wrapper
    alias dialog yoshinon-wrapper
    alias whiptail yoshinon-wrapper
end
```

Check the rc file for an existing marker/alias before appending to keep the
setup idempotent. Start a new interactive shell or source the rc file after
editing it.

### B. Rootless/per-user aliases

Install the binary and wrapper without root:

```sh
make install PREFIX="$HOME/.local"
install -m 0755 contrib/whiptail/yoshinon-wrapper.sh \
    "$HOME/.local/bin/yoshinon-wrapper"
```

Then add the `PATH` setup and alias block from section A to `~/.bashrc` or
`~/.zshrc`:

```sh
case ":$PATH:" in
    *":$HOME/.local/bin:"*) ;;
    *) PATH="$HOME/.local/bin:$PATH"; export PATH ;;
esac

# yoshinon dialog/whiptail aliases
if command -v yoshinon-wrapper >/dev/null 2>&1; then
    alias dialog='yoshinon-wrapper'
    alias whiptail='yoshinon-wrapper'
fi
```

For Fish, use `fish_add_path "$HOME/.local/bin"` before the Fish alias block.
For a user-local script-compatible setup instead of aliases, use
`make install-compat PREFIX="$HOME/.local"` and ensure
`$HOME/.local/bin` is on `PATH` for the scripts.

### Alias limitations (important)

- Shell aliases are expanded only in an interactive shell that sourced them.
  A script executed via a shebang (for example `#!/bin/sh`) keeps using the
  system `dialog`/`whiptail` even if the parent interactive shell has an
  alias. Use `install-compat` or invoke `yoshinon-wrapper` explicitly in
  automation.
- Aliases are not inherited across `sudo`; `sudo` also usually resets `PATH`.
  Use the compatibility symlinks, or call `sudo /usr/local/bin/yoshinon-wrapper`.
- If an agent runs a command with `bash -c` or non-interactively, test the
  wrapper/symlink path rather than assuming the alias exists.
- New alias definitions take effect on the next command/shell; open a fresh
  interactive shell for verification.

## 4. Optional runtime configuration

The wrapper inherits these environment variables, and aliases invoke the
wrapper. Set them in the shell rc before launching interactive commands if
desired:

```sh
export YOSHINON_THEME=dark   # default, dark, light, hacker, or a custom name
export YOSHINON_LANG=ru      # en, ru, zh_CN, zh_TW, ja, de, it, es, fr
export NO_COLOR=1            # optional: disable colors, keep focus visible
```

- `YOSHINON_THEME`: default `default`; `--theme` overrides it. Custom themes
  are `key=value` files looked up in `$YOSHINON_THEME_DIR`,
  `$XDG_CONFIG_HOME/yoshinon/themes` (or `~/.config/yoshinon/themes`), then
  `/etc/yoshinon/themes`. Besides the box/cursor keys, themes define
  `helpbg`/`helpfg` for `--item-help` and `scrollbarthumb*`/`scrollbartrack*`
  for `--scrollbar` (all four built-ins have defaults); see README for the
  full key/alias list and color format.
- `YOSHINON_LANG`: `--lang` overrides it. Language precedence is
  `--lang` > `YOSHINON_LANG` > `~/.config/yoshinon/i18n.conf` or
  `/etc/yoshinon/i18n.conf` > `LC_ALL` > `LC_MESSAGES` > `LANGUAGE` > `LANG`
  > `en`.
- `YOSHINON=/absolute/path/to/yoshinon`: wrapper-only override for locating
  the binary when `yoshinon` is not on `PATH`. Example:

  ```sh
  export YOSHINON="$HOME/.local/bin/yoshinon"
  ```

- `NO_COLOR`: a non-empty value disables all color escape sequences, including
  themes, explicit `--bgcolor`/`--boxcolor`/`--cursorcolor` options,
  `--help`, `--version` and error output. Focus remains visible via reverse
  video for selected rows, buttons, cursor cells, the gauge bar and the
  scrollbar thumb, and bold for the `--item-help` line. An empty value is
  ignored. The setting is inherited by the wrapper.
- `YOSHINON_THEME` and `YOSHINON_LANG` are passed through to wrapped
  `dialog`/`whiptail` calls. The wrapper also forwards `--theme`, `--lang` /
  `--language`, `--i18n-dir`, `--i18n-domain`, `--no-i18n`, and
  `--list-langs`.

## 4.1 Compatibility options

Box types and shared presentation options:

- Box types: `--msgbox`, `--yesno`, `--infobox`, `--inputbox`,
  `--passwordbox`, `--menu`, `--checklist`, `--radiolist`, `--gauge`,
  `--textbox` (alias `--scrolltext`), `--form`, `--fselect`, `--dselect`,
  `--calendar`, `--timebox`, `--pause` and `--progressbox`.
- Presentation: `--bgcolor R;G;B`, `--boxcolor R;G;B`,
  `--cursorcolor R;G;B`, `--border rounded/normal/thick/double/hidden`,
  `--title TITLE`, `--theme NAME` and `--lang CODE`. `--border hidden`
  paints the full box background without outline glyphs; title, content and
  focus styling stay unchanged, and `hidden_border_test.go` covers all
  themes and `NO_COLOR`.
- Introspection: `--help`/`-h` prints the usage summary, `--version` prints
  the version banner, and `--list-themes`/`--list-langs` list available
  themes and languages.

The common compatibility options are implemented natively by yoshinon and
forwarded by the wrapper:

- `--defaultno`, `--default-button NAME` (`ok`/`yes`, `no`/`cancel`, `help`,
  `extra`; case-insensitive), `--no-cancel`/`--nocancel`, `--nook`/`--no-ok`
- custom button labels: `--ok-label`, `--cancel-label`, `--yes-label`,
  `--no-label` and the `--ok-button`/`--cancel-button`/`--yes-button`/
  `--no-button` aliases
- `--extra-button`/`--extra-label`: adds a localized Extra button between the
  affirmative button and Cancel/No (or after OK with `--no-cancel`) in
  `--yesno`, `--msgbox`, `--menu`, `--checklist`, `--radiolist`, `--inputbox`,
  `--passwordbox`, `--form`, `--fselect` and `--dselect`; it exits with
  status `3`, writes its result the same way as OK, and `--extra-label`
  overrides the label
- `--help-button`/`--help-label`: adds a localized Help button after
  OK/Cancel in `--menu`, `--checklist`, `--radiolist` and `--form`; it exits
  with status `2`, writes `HELP` followed by the focused item's tag (or form
  field label; no ordinary result; the tag is quoted when `--quoted` is
  active), and `--help-label` overrides the label
- `--item-help`: adds a help field to `--menu` (`tag item help`),
  `--checklist`/`--radiolist` (`tag item status help`) and `--form` rows (a
  ninth field after the eight form tokens), displays the focused item's help
  on the bottom terminal line, and makes the Help exit write that help text
  after `HELP` instead of the tag; the OK/Extra result still uses the tag
- `--no-items`/`--noitem`: omits the item field from `--menu` (`tag [help]`)
  and `--checklist`/`--radiolist` (`tag status [help]`) rows and renders only
  the tags; `--no-tags`/`--notags` hides tags in rows so the description fills
  the row, while results still print tags. When both are given, `--no-items`
  is ignored as in dialog and row arity stays normal. `--item-help` composes
  with both flags.
- `--nook`/`--no-ok`: hides the OK button in `--menu`, `--checklist`,
  `--radiolist` and `--inputbox` while Enter still confirms the value; works
  with Extra/Help/Cancel buttons and keeps OK if it would be the only button
- `--default-button NAME`: preselects the focused button so Enter activates it
  immediately (`ok`/`yes` → 0, `no`/`cancel` → 1, `help` → 2, `extra` → 3;
  names are case-insensitive). Hidden or missing buttons fall back to the
  first visible button; the last of `--defaultno`/`--default-button` wins and
  `no`/`cancel` set the default-no state. Unknown names exit `1` with a
  localized error.
- `--help-tags`: the Help exit always prints the item's tag (or form field
  label), even when `--item-help` is active
- `--help-status`: after the Help text, append the current state (checked
  checklist tags, the selected radiolist tag, or editable form values) while
  keeping exit status `2`; `--menu` ignores it as dialog does
- `--visit-items`: starts on the item list in `--menu`, `--checklist`,
  `--radiolist` and `--form` and keeps the list as a Tab/Shift+Tab focus
  state; it overrides `--defaultno`/`--default-button` initial focus so Enter
  on the list confirms the current item, while `--default-item` still picks
  the initial row
- `--column-separator SEP`: splits `--menu`/`--checklist`/`--radiolist`
  item descriptions on `SEP` and aligns the parts into padded columns without
  displaying the separator; tags and results are unchanged
- `--tab-correct`: expands tabs to spaces in displayed text; `--tab-len N`
  sets the tab stop width for `--textbox` (default 8), while other widgets
  display a tab as a single space
- long-list keyboard navigation in `--menu`, `--checklist` and `--radiolist`
  via `ui.MoveListCursor`, `ui.FindListHotkey`, `ui.FindButtonHotkey` and
  `ui.HotkeyRune` in `ui/listnav.go`: Up/Down (`j`/`k`), Home/End,
  PageUp/PageDown, and case-insensitive first-letter shortcuts that cycle
  through matching rows and keep the cursor in the visible viewport;
  shortcuts match the displayed row (tag, or description under `--no-tags`),
  work with `--default-item` and `--no-items`/`--no-tags`, and follow focus so
  with `--visit-items` button focus applies letter shortcuts to button labels
  (first uppercase label letter) instead of the list
- `--default-item TAG`, `--max-input N`, `--timeout SECONDS` (the inactivity
  timer resets on progress values for `--gauge`)
- `--input-fd N` reads keyboard input from file descriptor `N` instead of
  stdin, keeping stdin available for `--gauge`/`--progressbox` data pipes;
  raw mode and Bubble Tea input use that descriptor, and invalid/unreadable
  descriptors exit `1` with a localized error
- mouse support is on by default: migrated 2.0 widgets select tracking via
  `tea.View.MouseMode` (`--no-mouse` selects `MouseModeNone`), while legacy
  widgets still use `ui.EnableMouse`/`ui.DisableMouse` in `ui/mouse.go`; left clicks
  focus buttons, list rows, input fields and file-selector paths/rows, button
  double-clicks activate, and the wheel scrolls list widgets, `textbox` and
  the file selectors; `--no-mouse` emits no tracking sequences and ignores
  mouse messages while leaving other output unchanged
- result formatting: `--separate-output`, `--output-separator`/`--separator`,
  `--separate-widget`, `--quoted`, `--single-quoted`, `--output-fd N`,
  `--stdout`
- chaining: `--and-widget` is forwarded and a second box starts the next widget
- date/time display: `--date-format` and `--time-format` (`strftime`
  directives)
- `--scrolltext` accepted as a whiptail-compatible flag; `--scrollbar` draws a
  non-interactive right-margin scrollbar through the shared canvas/frame
  helpers on overflowing `--textbox`, `--menu`, `--checklist`, `--radiolist`,
  `--form`, `--fselect` and `--dselect`; thumb/track colors come from the theme
  `scrollbarthumb*`/`scrollbartrack*` keys, no indicator is drawn without the
  flag and auto-fit/minimum-size behavior is unchanged
- `--item-help` line colors come from the theme `helpbg`/`helpfg` keys
- built-in i18n catalogs are checked against every `Msg*` constant and
  `CoreKeys` by `TestCatalogParity` in `i18n/i18n_test.go`, failing on missing
  or unknown keys in any locale

Stage 2 boxes are available natively and through the wrapper:

- `--textbox FILE HEIGHT WIDTH` (also `--scrolltext`) shows a scrollable file;
  Enter/OK exits 0, Esc/Ctrl+C exits 255 and unreadable files exit 1;
  `--scrollbar` adds a visual scroll indicator when the file overflows.
- `--form TEXT HEIGHT WIDTH FORMHEIGHT LABEL Y X ITEM Y X FLEN ILEN ...`
  repeating 8-token items; only `FLEN > 0` fields are editable and printed
  (one per line with trailing separator, or `--output-separator`).
- `--fselect FILEPATH HEIGHT WIDTH` / `--dselect DIRECTORY HEIGHT WIDTH` select
  a file or directory path (`--dselect` lists directories only); entries sort
  directories before files, Tab cycles focus, Space copies a list entry into
  the path, Enter in the list accepts it immediately and OK returns the path;
  `--scrollbar` adds a visual scroll indicator when the listing overflows.
- `--calendar TEXT HEIGHT WIDTH [DAY MONTH YEAR]` and
  `--timebox TEXT HEIGHT WIDTH [HOUR MINUTE SECOND]` default to the current
  date/time; defaults are `dd/mm/yyyy` and `hh:mm:ss`.
- `--pause TEXT HEIGHT WIDTH SECONDS` ignores `--timeout` and exits 0 on
  countdown/OK, 1 on Cancel and 255 on Esc.
- `--progressbox [TEXT] HEIGHT WIDTH` reads stdin lines, exits 0 at EOF and has
  no OK button.

Native yoshinon syntax still puts the box type first, then options, then
positional arguments (`yoshinon --menu --title T "Pick" 10 40 3 a Alpha`). The
wrapper reorders global options found before the box type, per widget in a
chain, and forwards `--and-widget`. A `--timeout` expiry acts like Esc/Cancel
and exits with status `255`; `0` disables it. A second box option starts the
next widget: plain adjacent widgets run only after exit `0`, while
`--and-widget` continues after Cancel/No but not after Esc/Ctrl+C/timeout.
Chained results are joined with `--separate-widget` (a tab by default) per
output descriptor; widgets with no result contribute nothing, and
`--separate-output` checklists keep their own separators.

### Internals: TUI models and runner

Per-box dispatch and plan execution live in `internal/runner`, not `main.go`.
`BuildPlan` parses an argument list into an ordered `Plan` of `Invocation`s;
each invocation owns its box type, parsed common options, positional arguments
and result buffer. A second box option starts a new invocation, `--and-widget`
marks the next invocation as forced, and common options are reset to the theme
defaults for every invocation. `Executor.Run` executes the chain according to
dialog's rules (Esc/255 always stops, `--and-widget` continues after Cancel/No,
plain adjacent widgets continue only after `0`), then joins the non-empty
results of the widgets that ran with `--separate-widget` (tab by default,
unless `--separate-output` supplies its own separators) and writes them to
their `output_fd` in plan order, returning the exit status of the last widget
that ran. A single invocation's result is written unchanged. A
`SeparateWidgetSet` flag on `dialogopt.Options` distinguishes an explicit empty
separator from an unset one. New box or chaining options belong in
`internal/runner`, with unit tests for plan building and execution order.

Stage 2.0.2 migrated `msgbox`, `infobox`, `yesno` and `pause` to pure Bubble Tea
models built on `internal/tui`. Their `Init`/`Update`/`View` methods own all
keyboard, mouse, timer and `WindowSizeMsg` handling, and `View` returns the full
screen plus `AltScreen`/`MouseMode` metadata; the program factory
(`tui.RunProgram`) is the only path that constructs `tea.Program` and selects
the true-color output profile. Widget code must not write to `os.Stderr`, emit
cursor/mouse/reset escapes or call `TIOCGWINSZ`; model tests feed messages
directly and PTY tests cover the real renderer and exit codes. Runtime resize
below 9x20 renders the localized too-small notice and ignores layout hits,
then restores the dialog when the terminal grows; startup below 9x20 exits 1
with the localized error. `--infobox` renders once without input or mouse and
redraws inline before quitting so its output remains visible on the main
screen.

Stage 2.0.3 migrated `inputbox` and `passwordbox` to the shared pure
`internal/inputdlg` model backed by `bubbles/v2/textinput`. The model carries
its own explicit configuration and palette, renders fields and buttons through
the shared layout/canvas, and tests hit boxes against the same layout. Editing
uses `SetVirtualCursor(false)` and exposes the caret through `View.Cursor`
(`internal/tui.NewCursor`/`CursorColor` map the palette's 24-bit cursor colour
to the terminal cursor while `NO_COLOR` keeps the default colour). Bracketed
paste arrives as `tea.PasteMsg`, repeated `KeyPressMsg` events (including
`IsRepeat`) edit normally, and `KeyReleaseMsg` events are ignored. Text width,
CJK clipping, horizontal scrolling and password masking use the same width
helpers as the canvas; password masking remains one asterisk per rune to
preserve 1.x CJK behavior. Invalid terminals follow the same startup/runtime
too-small handling and status-1 error mapping as the 2.0.2 boxes, and widget
packages only keep thin config-to-model runners around `tui.RunProgram`.

Stage 2.0.4 migrated `menu`, `checklist` and `radiolist` to the shared pure
`internal/listdlg` model. Each model owns explicit configuration and palette
state (including copied tags/items/status and item-help text), uses a
`bubbles/v2/viewport` for vertical list offsets, and draws rows, markers, item
help, buttons and the `--scrollbar` through the shared layout/canvas/frame
helpers. Row and button mouse hit boxes come from the same layout rectangles,
with click/double-click/wheel messages routed through `tui.ClickTracker`; the
scrollbar is rendered inside View content and is not clickable. Row modes
(`--no-items`, `--no-tags`, `--column-separator`), checklist/radiolist state
and result semantics, first-letter shortcuts, Home/End/PageUp/PageDown,
`--visit-items`, `--default-item`, all button combinations, runtime/startup
resize handling and the 255/1/2/3/0 exit codes are preserved. Widget packages
are thin config-to-model wrappers around `tui.RunProgram`; shared tests cover
10k-item lists, long/CJK clipping, item help, mouse input, resize, every
built-in theme and checklist/radiolist state parity.

Stage 2.0.5 migrated `form`, `calendar` and `timebox` to pure models.
`internal/pickerdlg` owns the shared calendar/timebox grid/timefield selection,
focus/button state, date/time validation and explicit injected clock, while
`internal/formdlg` owns form fields backed by `bubbles/v2/textinput`, read-only
skipping, per-field focus/cursor, `--visit-items`, item help/help-status and
the form `--scrollbar`. Both models take explicit `Config` structs and palettes
(no package-level option globals), render everything through `tea.View`, use
shared layout rectangles for field/button mouse hits, handle runtime resize and
startup-too-small handling, and ignore key release events while supporting
bracketed paste for form fields. The widget packages are thin config-to-model
wrappers around `tui.RunProgram`.

Stage 2.0.6a migrated `textbox` (`--textbox`/`--scrolltext`) to the pure
`internal/textboxdlg` model. It takes explicit `Config`/palette state plus
split file lines, expands tabs only with `--tab-correct`/`--tab-len`, uses a
`bubbles/v2/viewport` for vertical offsets, and renders lines, buttons and the
optional scrollbar through the shared canvas/frame layout and `tea.View`. It
preserves horizontal/CJK clipping, all navigation keys, mouse click/double-click
and wheel handling, timeout reset, runtime resize/startup-too-small handling,
and localized unreadable-file/window-too-small errors with existing exit codes.
The widget package is a thin config-to-model wrapper around `tui.RunProgram`.

Stage 2.0.6b migrated `fselect` and `dselect` to the shared pure
`internal/fselectdlg` model. It takes explicit `Config`/palette state,
deterministic directory entries (directories first, alphabetical groups,
symlinked directories followed, `--dselect` filtering to directories, silent
empty listings for unreadable paths), editable path/list focus state, and
renders the path field, clipped list rows (including long/CJK names), buttons
and optional scrollbar through the shared canvas/frame layout and `tea.View`.
It preserves path editing, Space/Enter selection and immediate list accept,
default-button/defaultno/no-cancel/extra behavior, mouse click/double-click/
wheel, `--no-mouse`, timeout reset, runtime resize/startup-too-small handling
and the existing 0/1/3/255 exit codes. The widget package is a thin
config-to-model wrapper around `tui.RunProgram`.

Stage 2.0.7a migrated `gauge` to the pure `internal/gaugedlg` model. It takes
explicit `Config`/palette/geometry state and an `io.Reader`, wraps that stream
in a cancel-safe reader (using `cancelreader` for pipes with a fallback for
regular files) and delivers one-percent line reads through `tea.Cmd`
messages. Blank lines and CR are ignored, invalid values or read errors stop
with the localized not-a-number error and exit 1, duplicate consecutive
values are not redrawn, values clamp to 0..100, and EOF, 100% or timeout/Esc
cancel the reader without racing `tea.View`. The model preserves the legacy
bar geometry/block counts/cursor-and-box styles, auto-fit, `NO_COLOR` reverse
video, startup-too-small handling, runtime resize mid-stream, `--no-mouse`
and the optional inactivity `--timeout` (exit 255; progress resets it);
`--input-fd` still supplies keyboard input while stdin remains the data pipe.
The widget package is a thin config-to-model wrapper around `tui.RunProgram`
that validates stdin and maps localized errors.

## 5. Verify the installation

Non-blocking checks:

```sh
yoshinon --version
yoshinon --list-themes
yoshinon --list-langs
command -v yoshinon
command -v yoshinon-wrapper
```

For compatibility symlinks:

```sh
command -v dialog
command -v whiptail
readlink -f "$(command -v dialog)"
```

For interactive aliases, run in a fresh interactive shell of the configured
user (the output must say `aliased to`):

```sh
bash -ic 'type dialog; type whiptail'
# or, when installed:
zsh -ic 'type dialog; type whiptail'
fish -ic 'type dialog; type whiptail'   # fish alias is shown as a function
```

Do not run an actual box (`--msgbox`, `--yesno`, etc.) in a non-TTY CI job.
If you need an automated UI check, run it under a PTY (the repository's
`go test ./...` suite does this). Dialogs need a terminal of at least 9 rows
by 20 columns; larger requested boxes are automatically shrunk to fit.

## 6. Troubleshooting

| Symptom | Cause and fix |
| --- | --- |
| `yoshinon-wrapper: yoshinon not found` | `yoshinon` is not on `PATH`. Add its directory to `PATH` or set `YOSHINON=/absolute/path/to/yoshinon`. |
| Aliases are not defined after sourcing `aliases.sh`/`/etc/profile.d/yoshinon.sh` | `yoshinon-wrapper` was not in `PATH` when the file was sourced, or that shell never sourced the file. Fix `PATH` first and add the block to the shell's rc file. |
| `dialog` still runs the system binary | Compatibility symlinks were not installed, or `BINDIR` is later in `PATH`. Check `type -a dialog` and move `BINDIR` earlier. |
| A script ignores the alias | Aliases are interactive-shell only. Use `install-compat` or call `yoshinon-wrapper` explicitly. |
| `sudo dialog` uses the system command | `sudo` does not inherit aliases and may reset `PATH`. Use compatibility symlinks or an absolute path to the wrapper. |
| `make install-aliases` fails with permission denied | It writes to `/etc/profile.d`. Use `sudo` for a system install, or use the rootless per-user recipe. |
| `go: go.mod requires go >= 1.26.0` | Upgrade the Go toolchain to 1.26 or newer and rerun `make`. |
| Dialog is blank or does not react to keys | You are not on a real TTY/PTY, or the terminal is too small (below 9x20). Run it from a terminal/PTY with adequate size. |
| Installed files are missing after a `DESTDIR` build | `DESTDIR` is a staging prefix, not a runtime prefix. Use the files under `DESTDIR` to build a package, or omit `DESTDIR` for a direct install. |
| `--version` reports `Commit ID : unknown` | The binary was built outside Git without a stamped `version/commit.txt`. Build from a `make dist` source tarball or pass `COMMIT=<hash>`. |

## 7. Uninstall

Use the same `PREFIX`, `BINDIR`, `SYSCONFDIR`, and `DESTDIR` overrides that
were used for installation:

```sh
sudo make uninstall
# or, for a per-user install:
make uninstall PREFIX="$HOME/.local"
```

`make uninstall` removes `BINDIR/yoshinon`, `BINDIR/yoshinon-wrapper`,
`MANDIR/man1/yoshinon.1`, `MANDIR/man1/yoshinon-wrapper.1`,
`BASHCOMPDIR/yoshinon`, `ZSHCOMPDIR/_yoshinon`,
`FISHCOMPDIR/yoshinon.fish`, `BINDIR/dialog` and `BINDIR/whiptail` only when
they are symlinks to `yoshinon-wrapper`, and `SYSCONFDIR/profile.d/yoshinon.sh`.
It does not remove
manually added rc alias blocks, custom themes, i18n configuration, or
environment variables; remove those manually if desired.

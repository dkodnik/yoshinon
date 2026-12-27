# Compatibility harness

`internal/compat` is an opt-in test harness that runs the same widget
invocation through yoshinon (or its dialog/whiptail wrapper) and an installed
reference `dialog` or `whiptail` binary, then compares:

- the process exit code,
- the result stream (stdout for native yoshinon, stderr for dialog/whiptail,
  or an explicit `--output-fd` descriptor),
- timeout state.

Terminal screen drawing is captured only for diagnostics and is intentionally
not compared. The harness uses a pseudo-terminal for the UI, waits for the
initial render (or a named screen marker) before sending keystrokes, and
supports a controlling `/dev/tty` for reference widgets such as whiptail's
`--gauge`.

## Running

The default `go test ./...` and CI run stay green without reference binaries.
Enable comparison tests explicitly:

```sh
YOSHINON_COMPAT=1 go test .
YOSHINON_COMPAT=1 go test -run TestCompatCorpus .
YOSHINON_COMPAT=1 go test -run TestCompatCorpusStage3 .
YOSHINON_COMPAT=1 go test -run TestCompat ./...
```

The harness skips cleanly when no real `dialog`/`whiptail` executable is
installed. Symlinks and scripts belonging to `yoshinon-wrapper` are rejected
so the test never compares yoshinon with itself. To point at an explicit
reference executable, set `YOSHINON_COMPAT_DIALOG` and/or
`YOSHINON_COMPAT_WHIPTAIL` to its absolute path.

## Conventions

- Native yoshinon takes the box type first and writes its result to stdout;
  the UI is drawn on stderr.
- dialog/whiptail take global options anywhere and write results to stderr
  (the UI occupies stdout on a terminal or `/dev/tty` through the wrapper).
- The corpus invokes yoshinon through `contrib/whiptail/yoshinon-wrapper.sh`,
  so wrapper argument reordering, option forwarding, checklist status
  normalization and legacy result-stream conventions are exercised end to end.
- Reference binaries that do not support a box or option are skipped for that
  case. The whiptail subset covers the classic boxes/options it ships;
  dialog-only widgets and options always run when dialog is installed.

## Compatibility corpus (Stages 0-2)

`TestCompatCorpusStages0To2` covers the boxes, options and wrapper behaviour
shipped in Stages 0-2:

- `--msgbox`, `--yesno`, `--infobox`, `--inputbox`, `--passwordbox`,
  `--menu`, `--checklist`, `--radiolist`, `--gauge`, `--textbox` (including
  the whiptail `--scrolltext` flag), `--form`, `--fselect`, `--dselect`,
  `--calendar`, `--timebox`, `--pause` and `--progressbox`;
- Enter, Esc/Cancel, `--defaultno`, `--nocancel`/`--no-cancel`, custom button
  labels, `--default-item` and `--max-input`;
- raw, `--quoted` and `--single-quoted` results, checklist quoting and
  escaping, `--separate-output`, `--output-separator`/`--separator`,
  `--separate-output` with a custom separator;
- `--output-fd`, `--stdout`, `--timeout`, `--date-format`, `--time-format`;
- title/global options placed before the box (wrapper reordering).

Exit codes and result streams must agree for every case except the documented
differences below. Each corpus case has an explicit `allowResultDiff` reason
or is skipped for a reference that does not implement it.

## Known differences and reference quirks

| Area | Reference behaviour | Yoshinon behaviour |
| --- | --- | --- |
| `--quoted` on `inputbox`/`passwordbox` | dialog leaves both results unquoted | yoshinon applies dialog-style quoting to these results as documented in README |
| Joined checklist with `--output-separator` | dialog emits the separator before the first item (`,a,"hello world"`) | yoshinon only separates adjacent items (`a,"hello world"`) |
| whiptail checklist quoting | whiptail quotes every selected tag and does not escape `$` | yoshinon follows dialog: minimal quoting and shell escaping |
| whiptail `--defaultno --inputbox` | whiptail keeps OK focused and accepts the value (exit 0) | yoshinon follows dialog (Cancel focused, exit 1); this case is marked dialog-only in the corpus |
| `--scrolltext` | whiptail-only flag; requires Tab to focus OK then Enter in this terminal setup | yoshinon also accepts `--scrolltext` as a native `--textbox` alias; checked against whiptail with the same key sequence |
| Stage 2 widgets | whiptail does not implement `form`/`fselect`/`dselect`/`calendar`/`timebox`/`pause`/`progressbox` | covered against dialog; skipped for whiptail |
| Tab focus from list/form content | dialog advances to the button after the current default (skipping OK on the first Tab); yoshinon focuses the first visible button | the Stage 3 corpus uses arrow keys or `--default-button` for deterministic button activation, and direct Tab traversal stays covered by yoshinon unit tests |
| `--nook` with `--extra-button` or `--default-button ok` | dialog still accepts the hidden OK path and exits 0 for Extra/OK in these combinations | yoshinon treats hidden buttons as unavailable (Cancel fallback, or Extra exits 3); both flags are covered separately in the corpus |
| `--help-status` with item-help containing spaces | dialog quotes the help text (`HELP "Hint Alpha" a b`) | yoshinon writes the help text unquoted (`HELP Hint Alpha a b`); these cases are marked `allowResultDiff` |
| PageUp after list navigation | dialog can select a different row after PageUp following movement | yoshinon returns to the first row; this case is marked `allowResultDiff` |

Screen layout, colours and animation are intentionally outside the
comparison. Corpus cases spell the option `--nocancel` so both reference
binaries accept it; the wrapper's legacy `--no-cancel` alias stays covered by
the wrapper unit tests.

## Release 2.0 planning

The Stage 4.15 decisions for the differences above are recorded in
`CHANGELOG.md`:

- Scheduled for 2.0: dialog-compatible `--quoted` handling on input/password
  boxes, quoting space-containing item-help text in `--help-status`, dialog's
  next-default-button Tab traversal from list/form content, and rejecting
  unsupported wrapper options instead of silently ignoring them.
- Kept in 2.0: yoshinon's joined checklist `--output-separator` formatting
  without a leading separator, dialog rather than whiptail behaviour for
  checklist quoting and `--defaultno --inputbox`, `--scrolltext`,
  dialog-only Stage 2 widgets, hidden buttons remaining unavailable, and the
  deterministic PageUp reset.
- All compatibility option aliases, including `--no-cancel`/`--nocancel`,
  remain accepted.

The 1.x corpus keeps asserting the current documented behaviour until a 2.0
branch implements these changes.

## Compatibility corpus (Stage 3)

`TestCompatCorpusStage3` covers the Stage 3 options against `dialog` (whiptail
does not implement these extensions, so the whiptail subset is skipped):

- `--and-widget` chaining, forced continuation, cancel/Esc stopping, adjacent
  widgets without `--and-widget`, and `--separate-widget` joining (including
  per-widget separators and a checklist with `--separate-output`);
- `--extra-button`/`--extra-label` on yes/no, msgbox, inputbox, passwordbox,
  menu, checklist, radiolist, form, fselect and dselect;
- `--help-button`/`--help-label`, `--item-help`, `--help-tags` and
  `--help-status` for menu, checklist, radiolist and form, including quoted
  help tags;
- `--nook`/`--no-ok` and `--default-button` for yes/no, msgbox, inputbox,
  list and form widgets, including `--defaultno` and hidden-button fallbacks;
- `--no-items`, `--no-tags`, both together and item-help rows;
- `--visit-items` focus/default interaction and `--default-item`;
- `--column-separator`, `--tab-correct`/`--tab-len`, `--input-fd`,
  `--no-mouse` and `--scrollbar`;
- Home/End, PageUp/PageDown, arrow navigation and first-letter tag shortcuts;
- localized help labels through `YOSHINON_LANG` (the `--lang` option is
  yoshinon-specific and is not sent to the reference), plus custom themes and
  scrollbar theme keys exercised by the unit tests because their visible
  output is not part of the result-stream comparison.

All Stage 3 corpus cases run through `contrib/whiptail/yoshinon-wrapper.sh`,
so forwarding of every Stage 3 option and wrapper chain parsing are exercised
end to end. Options that produce only screen changes are still invoked so
that unsupported-option errors and exit codes are covered.

## CI

`.github/workflows/ci.yml` has a `compat` job in a `golang:1.26-bookworm`
container that installs `dialog` and `whiptail`, sets `YOSHINON_COMPAT=1` and
runs `go test -count=1 -v -run '^TestCompat' .`.

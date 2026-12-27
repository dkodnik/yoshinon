# dialog/whiptail compatibility wrapper

`yoshinon-wrapper.sh` lets existing `dialog`/`whiptail` scripts run against
yoshinon without changes. It translates the command line and emulates the
output conventions of the original tools.

## What it emulates

- Global options may appear **before** the box type
  (`whiptail --title T --yesno ...`).
- Results are written to **stderr**, so the classic fd-swap idiom works:

  ```sh
  choice=$(whiptail --menu "Pick" 15 60 5 a A b B 3>&1 1>&2 2>&3)
  ```

  The UI is drawn on `/dev/tty` when available, so redirecting stdout/stderr
  in the calling script does not break rendering.
- `--output-fd N` and `--stdout` (forwarded natively while the wrapper routes
  legacy stdout/stderr conventions).
- `--defaultno`, `--default-button NAME`, `--no-cancel` (`--nocancel`), custom button labels
  (`--ok-label`, `--cancel-label`, `--yes-label`, `--no-label` and the
  `--ok-button`/`--cancel-button`/`--yes-button`/`--no-button` aliases),
  `--nook`/`--no-ok`, `--extra-button`/`--extra-label`,
  `--help-button`/`--help-label`,
  `--item-help`, `--help-tags`, `--help-status`, `--no-items`/`--noitem`,
  `--no-tags`/`--notags`, `--default-item`, `--visit-items`,
  `--column-separator`, `--tab-correct`, `--tab-len`, `--input-fd`, `--no-mouse`, `--scrollbar`, `--max-input`, `--timeout` and
  `--separate-output`,
  `--output-separator`/`--separator`, `--separate-widget`, `--quoted` and
  `--single-quoted` are forwarded natively to yoshinon.
- List keyboard navigation (Home/End, PageUp/PageDown and first-letter
  tag/button shortcuts) reaches yoshinon unchanged for `--menu`,
  `--checklist` and `--radiolist`.
- Case-insensitive `on`/`off` checklist/radiolist statuses.
- Mouse reporting is enabled by default in yoshinon; `--no-mouse` is forwarded
  and disables terminal mouse tracking. `--scrollbar` is forwarded for a
  purely visual right-margin scroll indicator on overflowing scrollable boxes.
- Chained widgets: a second box option starts the next box, `--and-widget` is
  forwarded, each widget's options are reordered independently, and checklist
  statuses are normalized per widget.
- `--infobox` returns immediately instead of waiting for Enter.
- `--gauge` input is paced and terminated with `100`, so fast producers and
  pipes that close early work.
- Every Stage 2 box is forwarded natively: `--textbox`, `--scrolltext` (as a
  whiptail-compatible flag), `--form`, `--fselect`, `--dselect`, `--calendar`,
  `--timebox`, `--pause` and `--progressbox`. `--date-format` and
  `--time-format` are forwarded to yoshinon as well.
- Unsupported dialog/whiptail options are ignored instead of being forwarded
  to yoshinon as the message text. This currently includes `--backtitle`,
  `--fb`, `--aspect`, `--sleep` and `--begin`.
- Theme selection works for wrapped scripts too: `--theme NAME` is forwarded
  and `YOSHINON_THEME` is inherited by yoshinon. No script changes are needed:

  ```sh
  YOSHINON_THEME=hacker update-script.sh
  whiptail --theme dark --yesno "Continue?" 10 40
  ```

- Language selection and script catalogs also work without changes:
  `--lang/--language`, `--i18n-dir`, `--i18n-domain`, `--no-i18n` and
  `--list-langs` are forwarded, while `YOSHINON_LANG` and the usual locale
  variables are inherited. See the project README for the catalog layout.

  ```sh
  YOSHINON_LANG=ru update-script.sh
  whiptail --lang de --yesno "Weiter?" 10 40
  ```

## Installation

The tools are installed through the top-level Makefile:

```sh
# Replace dialog/whiptail for scripts and interactive use.
make install-compat

# Or only add aliases for interactive shells (scripts keep the system tools).
make install-aliases

# Remove everything installed by this project.
make uninstall
```

`install-compat` installs `yoshinon`, `yoshinon-wrapper`, the `yoshinon(1)`
and `yoshinon-wrapper(1)` manual pages, and the `dialog`/`whiptail` symlinks
into `$(PREFIX)/bin` (`/usr/local/bin` by default). `install-aliases` installs
the manual pages plus the wrapper and `$(SYSCONFDIR)/profile.d/yoshinon.sh`
with shell aliases. See `man yoshinon-wrapper` for the complete wrapper
reference.

Manual installation is also possible. Make sure `yoshinon` is in `PATH`
(or set `YOSHINON=/path/to/yoshinon`), then:

```sh
install -m 0755 contrib/whiptail/yoshinon-wrapper.sh /usr/local/bin/yoshinon-wrapper
ln -sf yoshinon-wrapper /usr/local/bin/dialog
ln -sf yoshinon-wrapper /usr/local/bin/whiptail
```

`/usr/local/bin` normally precedes `/usr/bin` in `PATH`, so `dialog` and
`whiptail` resolve to the wrapper. The original binaries are left untouched.
If you prefer shell aliases:

```sh
. contrib/whiptail/aliases.sh
```

For automated, non-interactive setup instructions aimed at AI agents, see
[`AGENTS.md`](../../AGENTS.md).

## Known limitations

- Options not implemented by yoshinon (for example `--backtitle`, `--fb`,
  `--aspect`, `--sleep` and `--begin`)
  are accepted and ignored. Silent ignoring is scheduled for removal in 2.0,
  which will reject these options with an error unless they are implemented.
- `--infobox` is handled by the wrapper: it prints the message immediately
  instead of drawing a full box.
- `--gauge` is paced by the wrapper and always terminated with `100`.
- `--progressbox` forwards stdin to yoshinon and exits when stdin reaches EOF;
  `--pause` uses its own countdown and ignores `--timeout`. `--calendar` and
  `--timebox` honor `--date-format`/`--time-format` (`strftime` directives),
  and `--form` returns editable field values one per line (or separated by
  `--output-separator`) with a trailing separator.
- `--separate-widget` is forwarded and joins chained widget results (a tab by
  default); widgets using `--separate-output` keep their own separators.
- Esc/Ctrl+C and `--timeout` expiry exit with code 255, Extra with 3, Help
  with 2, Cancel/No with 1, and OK/Yes with 0. Yes/No, OK/Cancel, Extra and
  Help labels are localized unless overridden with the custom-label options;
  `--extra-button` is honored by all widgets with OK/Cancel-style buttons
  (`--yesno`, `--msgbox`, `--menu`, `--checklist`, `--radiolist`,
  `--inputbox`, `--passwordbox`, `--form` and `--fselect`/`--dselect`).
  `--nook`/`--no-ok` hides the OK button in list and input boxes while Enter
  still confirms. `--default-button NAME` preselects a button on open
  (`ok`/`yes`, `no`/`cancel`, `help`, `extra`; case-insensitive), falling back
  to the first visible button when the named button is missing or hidden; an
  unknown name fails with exit code 1 and a localized error.
  `--help-button` is honored by `--menu`, `--checklist`, `--radiolist` and
  `--form`; it writes `HELP` followed by the focused item's tag (or form field
  label) and exits with code 2. With `--item-help`, list and form rows carry
  an extra help field, that text is shown on the bottom line while navigating,
  and the Help exit writes the help text instead of the tag. `--help-tags`
  keeps the tag in the Help result and `--help-status` appends the current
  selection state.

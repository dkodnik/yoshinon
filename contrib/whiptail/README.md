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
- `--output-fd N` and `--stdout`.
- `--separate-output` for checklists (one unquoted tag per line).
- Case-insensitive `on`/`off` checklist/radiolist statuses.
- `--infobox` returns immediately instead of waiting for Enter.
- `--gauge` input is paced and terminated with `100`, so fast producers and
  pipes that close early work.
- Unsupported dialog/whiptail options are ignored instead of being forwarded
  to yoshinon as the message text.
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

`install-compat` installs `yoshinon`, `yoshinon-wrapper` and the
`dialog`/`whiptail` symlinks into `$(PREFIX)/bin` (`/usr/local/bin` by
default). `install-aliases` installs the wrapper plus
`$(SYSCONFDIR)/profile.d/yoshinon.sh` with shell aliases.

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

- `--defaultno` is not emulated; Enter still selects OK.
- `--nocancel` is ignored.
- Box buttons keep yoshinon's look (localised `<OK>`/`<Cancel>`) rather
  than whiptail's `<Yes>`/`<No>`.
- Esc/Ctrl+C exit with code 255, Cancel with 1, OK/Yes with 0.

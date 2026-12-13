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

## Installation

Make sure `yoshinon` is in `PATH` (or set `YOSHINON=/path/to/yoshinon`), then:

```sh
install -m 0755 contrib/whiptail/yoshinon-wrapper.sh /usr/local/bin/yoshinon-wrapper
ln -sf yoshinon-wrapper /usr/local/bin/dialog
ln -sf yoshinon-wrapper /usr/local/bin/whiptail
```

`/usr/local/bin` normally precedes `/usr/bin` in `PATH`, so `dialog` and
`whiptail` resolve to the wrapper. The original binaries are left untouched.
If you prefer shell aliases:

```sh
alias dialog='/usr/local/bin/dialog'
alias whiptail='/usr/local/bin/whiptail'
```

## Known limitations

- `--defaultno` is not emulated; Enter still selects OK.
- `--nocancel` is ignored.
- Box titles/buttons keep yoshinon's look (`<OK>`/`<CANCEL>`) rather than
  whiptail's `<Yes>`/`<No>`.
- Esc/Ctrl+C exit with code 255, Cancel with 1, OK/Yes with 0.

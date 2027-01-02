<p align="center">
    <img src="https://github.com/dkodnik/yoshinon/raw/main/logo.png", width="75%"/>
</p>

## About:       
Yoshinon ~~(よしのん)~~ is a whiptail-like dialog box written with Bubble Tea (Go).          
The command-line usage is very similar to dialog/whiptail.      
## Notes: 
Yoshinon uses stderr/stdout for output, stderr for the dialog box and stdout for returnd values. So just use `$(yoshinon command)` for reading the output.

`--infobox` draws the message and returns immediately (it does not wait for a key press).
Since 2.0.2, `--msgbox`, `--infobox`, `--yesno` and `--pause` render through Bubble Tea: interactive dialogs use the alternate screen and restore the terminal on exit, while `--infobox` redraws its box on the main screen so it stays visible after returning. Since 2.0.3, `--inputbox` and `--passwordbox` use the same renderer with a real terminal cursor, bracketed paste support and keyboard-enhancement repeat handling. Since 2.0.4, `--menu`, `--checklist` and `--radiolist` use the same renderer with viewport-backed scrolling, canvas-rendered scrollbars and shared layout hit boxes for rows and buttons. Since 2.0.5, `--form`, `--calendar` and `--timebox` use the same renderer with embedded `textinput` form fields and pure calendar/timebox models (deterministic clock injection, shared grid/timefield hit boxes and canvas-rendered scrollbars). Since 2.0.6, `--textbox`/`--scrolltext` use the same renderer with a viewport-backed file viewer, horizontal/vertical scrolling, tab expansion, CJK-aware clipping and canvas-rendered scrollbars, and `--fselect`/`--dselect` use the same renderer with a shared pure file-selector model, deterministic directory listings, an editable path field and scrollable mouse-aware lists. Since 2.0.7, `--gauge` uses the same renderer with a cancellable streaming stdin reader, live resize and the `--timeout` inactivity timer; EOF or `100` completes with status `0`.
If the requested box is larger than the terminal, it is automatically shrunk to fit (including list height and width). Terminals smaller than 9 rows or 20 columns print a localized "window is too small!" error.
Exit codes follow the dialog/whiptail convention: `0` for OK/Yes, `1` for Cancel/No, `2` for Help (`--help-button`), `3` for Extra (`--extra-button`) and `255` when Esc, Ctrl+C or a `--timeout` expires.
Results for a single plain box (menu, radiolist, inputbox, passwordbox) are written raw unless `--quoted` is given; checklist results follow dialog quoting rules (only tags that need quoting are quoted, separated by spaces, with no trailing separator) unless `--separate-output` or `--output-separator` changes the layout.
`--scrolltext` is accepted as a whiptail-compatible flag and also as a native alias for `--textbox`; `--scrollbar` draws a right-margin scroll indicator when `--textbox`, `--menu`, `--checklist`, `--radiolist`, `--form`, `--fselect` or `--dselect` content overflows. The scrollbar is purely visual and does not react to mouse clicks; without the flag nothing is drawn.
Long `--menu`, `--checklist` and `--radiolist` lists support Home/End, PageUp/PageDown and first-letter shortcuts that cycle through matching rows while keeping the cursor visible.
The Stage 2 boxes follow the same result and exit-code conventions:

- `--textbox FILE HEIGHT WIDTH` shows a file with arrow/vi/PageUp/PageDown/Home/End scrolling and an `<OK>` button. Enter/OK exits `0`, Esc/Ctrl+C exits `255`, and unreadable files exit `1` with a localized error.
- `--form TEXT HEIGHT WIDTH FORMHEIGHT LABEL Y X ITEM Y X FLEN ILEN ...` takes repeating 8-token field descriptions (9 tokens with `--item-help`, the last being the field help). Fields with `FLEN > 0` are editable (initialized from `ITEM`); fields with `FLEN <= 0` are read-only and omitted from the result. Enter accepts from any field or button. Editable values are emitted one per line with a trailing separator (or separated by `--output-separator`), quoted when `--quoted` is active.
- `--fselect FILEPATH HEIGHT WIDTH` and `--dselect DIRECTORY HEIGHT WIDTH` combine an editable path entry with a deterministic directory/file list (directories sorted first, then files; `--dselect` lists directories only). Tab cycles between the path, list, OK and Cancel; Space copies the highlighted entry into the path; Enter in the list accepts the highlighted entry immediately, while Enter on OK returns the path; `--scrollbar` shows an indicator when the listing overflows.
- `--calendar TEXT HEIGHT WIDTH [DAY MONTH YEAR]` and `--timebox TEXT HEIGHT WIDTH [HOUR MINUTE SECOND]` default to the current date/time. `--date-format` and `--time-format` accept `strftime` formats; the defaults are `dd/mm/yyyy` and `hh:mm:ss`.
- `--pause TEXT HEIGHT WIDTH SECONDS` shows a countdown bar and ignores `--timeout`. Finishing the countdown or pressing OK/Enter exits `0`, Cancel exits `1` and Esc/Ctrl+C exits `255`.
- `--progressbox [TEXT] HEIGHT WIDTH` (also `--progressbox TEXT HEIGHT WIDTH`) reads lines from stdin inside a scrolling box and exits `0` at EOF without an OK button.

Boxes can be chained in one invocation. A second box option starts the next widget. A plain adjacent widget runs only after the previous widget exited `0` (OK/Yes); `--and-widget` forces the next widget to run after Cancel/No as well, while Esc/Ctrl+C/timeout (`255`) always stops the chain. Common options are reset to the theme defaults for every widget, so options given for one box do not leak into the next. Widgets that produce a result contribute to the output stream in plan order: chained results are joined with `--separate-widget` (a tab by default), widgets that produced no result contribute nothing, and checklist results using `--separate-output` keep their own separators. A single invocation is unchanged. A cancelled widget emits no result, and the process exit status is the status of the last widget that ran.

```sh
yoshinon --msgbox "Ready?" 8 40 --and-widget --yesno "Continue?" 8 40
```
## Usage:
```
Box options:

  --msgbox      [options] <text> <height> <width>
  --yesno       [options] <text> <height> <width>
  --infobox     [options] <text> <height> <width>
  --inputbox    [options] <text> <height> <width> [init]
  --passwordbox [options] <text> <height> <width>
  --menu        [options] <text> <height> <width> <listheight> [tag item [help]] ...
  --checklist   [options] <text> <height> <width> <listheight> [tag item status [help]]...
  --radiolist   [options] <text> <height> <width> <listheight> [tag item status [help]]...
  --gauge       [options] <text> <height> <width>
  --textbox     [options] <file> <height> <width>   (--scrolltext alias)
  --form        [options] <text> <height> <width> <formheight> [label y x item y x flen ilen [help]]...
  --fselect     [options] <filepath> <height> <width>
  --dselect     [options] <directory> <height> <width>
  --calendar    [options] <text> <height> <width> [day month year]
  --timebox     [options] <text> <height> <width> [hour minute second]
  --pause       [options] <text> <height> <width> <seconds>
  --progressbox [options] <text> <height> <width>

Options:

  --bgcolor     <R;G;B>
  --boxcolor    <R;G;B>
  --cursorcolor <R;G;B>
  --border      <rounded/normal/thick/double/hidden>
  --title       <title>
  --theme       <default/dark/light/hacker/name>
  --lang        <code>      interface language
  --ok-label    <label>     override OK / use --ok-button alias
  --cancel-label <label>    override Cancel / use --cancel-button alias
  --yes-label   <label>     override Yes / use --yes-button alias
  --no-label    <label>     override No / use --no-button alias
  --extra-button            add an extra button (exit code 3)
  --extra-label <label>     override the Extra button label
  --help-button             add a Help button (exit code 2)
  --help-label <label>      override the Help button label
  --item-help               show per-item help text (adds a help field to list rows)
  --help-tags               always print the item tag on Help, even with --item-help
  --help-status             append the current selection state to the Help result
  --no-items                omit the item field from menu/checklist/radiolist rows
  --no-tags                 hide tags in list rows (descriptions only; tags still returned)
  --defaultno               make No/Cancel the default choice
  --default-button <name>   initially focused button (ok, yes, no, cancel, help, extra)
  --no-cancel               hide the Cancel button (--nocancel alias)
  --nook                    hide the OK button (--no-ok alias; Enter still confirms)
  --default-item <tag>      initially selected menu/checklist/radiolist tag
  --visit-items             include the item list in Tab focus (starts on the list)
  --column-separator <sep>  split and align item text into columns on <sep>
  --tab-correct             expand tabs to spaces in displayed text
  --tab-len     <n>         tab width for --textbox expansion (default 8)
  --max-input   <n>         maximum input length for inputbox/passwordbox
  --timeout     <seconds>   close after N seconds without input (0 disables)
  --date-format <fmt>       strftime format for the calendar result
  --time-format <fmt>       strftime format for the timebox result
  --separate-output         print checklist results one per line
  --output-separator <str>  string separating result items (--separator alias)
  --separate-widget <str>   string separating chained widgets (default: tab)
  --and-widget              run next chained box even after Cancel/No
  --quoted                  quote string results when needed
  --single-quoted           use single quotes for quoted results
  --input-fd    <n>         read keyboard input from file descriptor N
  --no-mouse                disable mouse tracking
  --scrollbar               draw a scrollbar when content overflows
  --output-fd   <n>         write the result to file descriptor N
  --stdout                  write the result to stdout
  --list-themes             print available themes
  --list-langs              list available languages
  --help                    print this message
  --version                 print version information
```

### Compatibility options

Yoshinon accepts the box type first, then common options, then positional
arguments (`yoshinon --menu --title T "Pick" 10 40 3 a Alpha`). The
`dialog`/`whiptail` wrapper reorders global options that appear before the box
type for legacy scripts.

- `--defaultno` selects No/Cancel initially. For `inputbox`/`passwordbox` the
  focus starts on Cancel (or OK with `--no-cancel`); typing is ignored until
  the input field is focused with Tab. For list boxes Enter from the content
  area cancels unless you Tab to OK.
- `--default-button NAME` preselects the focused button when a box opens, so
  Enter activates it immediately. `NAME` is case-insensitive and accepts `ok`,
  `yes`, `no`, `cancel`, `help` and `extra` (exit codes `0`, `0`, `1`, `1`, `2`
  and `3`). A button that is not present or is hidden (for example `cancel`
  with `--no-cancel`, `ok` with `--nook`, or `help`/`extra` without
  `--help-button`/`--extra-button`) falls back to the first visible button.
  `--defaultno` and `--default-button` override each other by the last
  occurrence; `--default-button no`/`cancel` also sets the default-no state.
  An unknown name exits `1` with a localized error.
- `--no-cancel` hides Cancel; Tab cycles through the content and the remaining buttons (OK, plus Extra and Help when enabled).
- `--nook` (or `--no-ok`) hides the OK button in `--menu`, `--checklist`, `--radiolist` and `--inputbox`; Enter still confirms the value. It combines with `--extra-button`/`--help-button`/`--no-cancel`; if no other button would remain, the OK button is kept so the box still has a button. Cancel and Esc behave as before.
- Custom labels are enclosed in angle brackets, e.g. `--ok-label Save` renders
  `<Save>`. `--ok-button`/`--cancel-button` are accepted as aliases.
- `--extra-button` adds an Extra button between the affirmative button and
  Cancel/No in `--msgbox`, `--yesno`, `--menu`, `--checklist`, `--radiolist`,
  `--inputbox`, `--passwordbox`, `--form`, `--fselect` and `--dselect`.
  Selecting it exits with status `3` and writes the result the same way as OK
  (for `--msgbox`/`--yesno` there is no result). `--extra-label` overrides the
  localized Extra label; Tab/Shift+Tab cycle focus including Extra, and the
  arrow keys move between buttons when Extra is present.
- `--help-button` adds a Help button after OK/Cancel in `--menu`, `--checklist`,
  `--radiolist` and `--form`; selecting it exits with status `2` and writes
  `HELP <focused-tag>` instead of the ordinary result (the tag is quoted when
  `--quoted` is active; for `--form` the focused field's label or help text is
  used). `--help-label` overrides the localized Help label; it is ignored
  without `--help-button`. Tab/Shift+Tab and arrow keys include Help when it
  is present.
- `--item-help` adds one help field to every row of `--menu`, `--checklist`,
  `--radiolist` and `--form` (`tag item help`, `tag item status help`, or one
  extra field after the eight form tokens). The help text of the focused row
  is shown on the bottom terminal line while navigating; without the flag the
  existing row arity is unchanged and wrong arity is an error. With
  `--help-button`, the Help exit writes `HELP <item-help>` instead of the tag;
  the OK/Extra result still uses the tag.
- `--no-items` omits the item field from `--menu` (`tag [help]`),
  `--checklist` and `--radiolist` (`tag status [help]`) rows, so the list is
  rendered from tags only. `--no-tags` hides the tag instead and lets the
  description fill each row, but results and `--help-button` still use tags.
  When both flags are given, `--no-items` is ignored as in dialog (the
  description is shown and row arity stays normal).
- `--help-tags` makes the Help exit always print the item's tag (or form field
  label), even when `--item-help` is active. `--help-status` appends the
  current state to the Help result: checked checklist tags, the selected
  radiolist tag, or the editable form values (one per line with a trailing
  separator). Both leave the exit code at `2`.
- `--default-item TAG` matches a list tag exactly and positions the cursor and
  scroll offset so it is visible initially.
- Long lists in `--menu`, `--checklist` and `--radiolist` navigate with
  Up/Down (or `j`/`k`), Home/End, PageUp/PageDown and first-letter shortcuts
  (case-insensitive). Repeated shortcut presses cycle through matching rows
  after the cursor and wrap around, and every movement keeps the cursor inside
  the visible viewport. Shortcuts match the row's displayed label: the tag
  normally and with `--no-items`, or the description with `--no-tags`; button
  letter shortcuts (the capitalized letter of each label, e.g. `o`/`c` for
  OK/Cancel) follow focus. With `--visit-items`, Tab from the list reaches the
  buttons and letter shortcuts then target buttons instead of moving the list.
- `--visit-items` makes the item list a focus state in Tab/Shift+Tab traversal
  for `--menu`, `--checklist`, `--radiolist` and `--form`; the cursor starts
  on the list. When combined with `--defaultno` or `--default-button`, the
  list focus wins and Enter on the list confirms the current item (dialog
  treats OK/Yes as the default in this mode). `--default-item` still selects
  the initial list row.
- `--column-separator SEP` splits each `--menu`, `--checklist` and
  `--radiolist` item description on `SEP` and pads the parts into aligned
  columns (the separator itself is not shown). Tags and results are unchanged;
  without the flag rows render as before.
- `--tab-correct` expands tab characters to spaces. `--textbox` aligns tabs to
  tab stops using `--tab-len N` (default 8; `0` also selects 8), while other
  widgets display each tab as a single space. Without `--tab-correct`, text is
  rendered as before.
- `--max-input N` limits the number of characters accepted by input boxes.
- `--timeout N` resets the inactivity timer on every key press (for
  `--gauge`, on every received progress value). Expiry acts like Esc/Cancel
  and exits with status `255`; `0` disables the timer. `--pause` ignores
  `--timeout` because it has its own countdown.
- `--date-format` and `--time-format` use `strftime` directives for
  `--calendar` and `--timebox`. `--scrolltext` is accepted for whiptail
  compatibility (and as a `--textbox` alias).
- `--scrollbar` draws a vertical scroll indicator on the right margin of
  `--textbox`, `--menu`, `--checklist`, `--radiolist`, `--form`, `--fselect`
  and `--dselect` only when the content overflows the visible area. The
  track/thumb are display-only and ignore the mouse; without the flag no
  scrollbar is drawn, and auto-fit and minimum-size errors are unchanged.
- `--separate-output` emits one checklist tag per line (raw unless `--quoted`),
  and `--output-separator` (or `--separator`) overrides the separator. Joined
  checklist output uses dialog's quoting rules. `--quoted`/`--single-quoted`
  affect menu, radiolist, inputbox, passwordbox and separated checklist items.
- `--input-fd N` reads keyboard input from file descriptor `N` instead of
  stdin. Raw mode and Bubble Tea input are attached to that descriptor, so
  stdin remains available as a data pipe for `--gauge` and `--progressbox`.
  An invalid or unreadable descriptor exits with status `1` and a localized
  error; without the flag stdin is used as before.
- Mouse reporting is enabled by default with SGR tracking sequences written to
  stderr and cleared before the cursor is restored on exit. Clicking focuses a
  button, list row, input field or file-selector path/row; double-clicking a
  button activates it; the wheel scrolls `--menu`, `--checklist`,
  `--radiolist`, `--fselect`, `--dselect` and `--textbox`. `--no-mouse` emits
  no tracking sequences and ignores mouse events, leaving results and other
  terminal output unchanged. A `--scrollbar` indicator is purely visual and
  ignores mouse events as well.
- `--output-fd N` writes the result to file descriptor `N`; `--stdout` writes
  to standard output. The UI itself is drawn on stderr.
- `--separate-widget STR` joins the results of chained widgets with `STR`
  (a tab by default; `--separate-widget ""` disables the separator). A single
  widget's result is unchanged, widgets that produced no result contribute
  nothing, and a widget using `--separate-output` keeps its own separators.
  The last `--separate-widget` on a chain wins.
- `--and-widget` continues with the next box in a chain after Cancel/No;
  Esc/Ctrl+C/timeout (`255`) still stops the chain. Without it, the next box
  runs only after `0` (OK/Yes).

## Themes:
Themes set the window background, box background/text, cursor, `--item-help`
line, `--scrollbar` colors and border style. Built-in themes are `default`,
`dark`, `light` and `hacker` (green-on-black 1980s/1990s terminal). Use one for
a single call, or export it for a session:

```sh
yoshinon --theme hacker --msgbox "Hello" 10 40
export YOSHINON_THEME=dark
yoshinon --list-themes
```

Box-specific `--bgcolor`, `--boxcolor`, `--cursorcolor` and `--border` flags
override the corresponding box colors from the theme; the help line and
scrollbar use the dedicated `help*` and `scrollbar*` keys below. A theme
selected with `--theme` overrides `YOSHINON_THEME`; without either, `default`
is used.

Custom themes are simple `key=value` files. They may override a built-in theme
by using the same name:

```sh
mkdir -p ~/.config/yoshinon/themes
cat > ~/.config/yoshinon/themes/amber <<'EOF'
# Amber CRT
bgcolor=0;0;0
boxbg=30;15;0
textcolor=255;176;0
cursorcolor=255;120;0
helpbg=30;15;0
helpfg=255;176;0
scrollbarthumb=255;120;0
scrollbarthumbfg=0;0;0
scrollbartrack=30;15;0
scrollbartrackfg=255;176;0
border=double
EOF
yoshinon --theme amber --msgbox "Amber" 10 40
```

Recognised keys:

- Box and cursor: `bgcolor`, `boxbg` (alias `boxcolor`), `textcolor` (alias
  `fgcolor`), `cursorcolor`, `cursorfg` (alias `cursortextcolor`, text drawn
  on the cursor/selection; defaults to `textcolor`) and `border`.
- `--item-help` line: `helpbg` (aliases `helpbgcolor`, `helplinebg`,
  `helplinebgcolor`) is the line background and `helpfg` (aliases `helpcolor`,
  `helpfgcolor`, `helptext`, `helptextcolor`, `helplinefg`, `helplinefgcolor`,
  `helplinetextcolor`) is the text foreground.
- `--scrollbar`: `scrollbarthumb` and `scrollbartrack` set the thumb and track
  backgrounds (aliases `scrollbarthumbbg`, `scrollbarthumbbgcolor`,
  `scrollbarthumbcolor`, `scrollbarcolor`; and `scrollbartrackbg`,
  `scrollbartrackbgcolor`, `scrollbartrackcolor`, `scrollbarbg`,
  `scrollbarbgcolor` respectively); `scrollbarthumbfg` (aliases
  `scrollbarthumbfgcolor`, `scrollbarthumbtextcolor`) and `scrollbartrackfg`
  (aliases `scrollbartrackfgcolor`, `scrollbartracktextcolor`) set their
  foregrounds.

Colors are `R;G;B` with each component in `0..255`. Omitted keys inherit the
built-in `default` theme. The built-in defaults for the help line and
scrollbar are:

| Theme | `helpbg` | `helpfg` | `scrollbarthumb` | `scrollbarthumbfg` | `scrollbartrack` | `scrollbartrackfg` |
| --- | --- | --- | --- | --- | --- | --- |
| `default` | `254;228;208` | `0;0;0` | `0;135;115` | `0;0;0` | `254;228;208` | `0;0;0` |
| `dark` | `40;40;40` | `230;230;230` | `80;120;200` | `0;0;0` | `40;40;40` | `230;230;230` |
| `light` | `255;255;255` | `30;30;30` | `90;135;205` | `30;30;30` | `255;255;255` | `30;30;30` |
| `hacker` | `0;0;0` | `51;255;51` | `0;160;0` | `0;0;0` | `0;0;0` | `51;255;51` |

Theme lookup order: `$YOSHINON_THEME_DIR`, `$XDG_CONFIG_HOME/yoshinon/themes`
(or `~/.config/yoshinon/themes`), then `/etc/yoshinon/themes`.

### Accessibility and `NO_COLOR`

When `NO_COLOR` is set to a non-empty value, yoshinon suppresses all color
escape sequences: built-in and custom themes, explicit `--bgcolor`,
`--boxcolor` and `--cursorcolor` options, widget output, `--help`, `--version`
and error output. An empty `NO_COLOR` has no effect. Keyboard focus stays
visible without color: the focused button, list row, cursor cell, calendar
cell, gauge bar and scrollbar thumb use reverse video, and the `--item-help`
line uses bold text.

With `--border hidden`, the frame is painted in the box background without
border glyphs, so the box keeps the same footprint and its title, content and
focused control remain readable in all built-in themes and under `NO_COLOR`.

## Languages (i18n):
The built-in interface — help, version, buttons, errors and status messages —
is translated into English, Russian, Simplified Chinese, Traditional Chinese,
Japanese, German, Italian, Spanish and French. English is the source language
and the fallback for unsupported locales.

The language is selected in this order:

1. `--lang CODE` / `--language CODE`
2. `YOSHINON_LANG`
3. `lang=` in `~/.config/yoshinon/i18n.conf` or `/etc/yoshinon/i18n.conf`
4. `LC_ALL`, `LC_MESSAGES`, `LANGUAGE`, `LANG`
5. `en` (also used for the `C`/`POSIX` locales)

```sh
yoshinon --list-langs
YOSHINON_LANG=ru yoshinon --help
yoshinon --lang zh_CN --msgbox "你好" 10 40
```

Locale names are normalised, so `ru_RU.UTF-8`, `ru-RU` and `ru` all select
Russian, and `zh-Hant`/`zh-HK` select Traditional Chinese. Supported codes:
`en`, `ru`, `zh_CN`, `zh_TW`, `ja`, `de`, `it`, `es`, `fr`.

### Translating script text
Scripts that call `yoshinon` (or `dialog`/`whiptail` through the wrapper) do
not need to change. Their message, title and menu/list item strings can be
translated with ordinary gettext `.mo` (or `.po`) catalogs. Tags, input
defaults and `on`/`off` statuses are never translated, so script logic keeps
working.

```sh
mkdir -p /usr/local/share/locale/ru/LC_MESSAGES
# catalog: mybackup.mo with entries such as
#   msgctxt "message"
#   msgid "Backup"
#   msgstr "Резервное копирование"
yoshinon --i18n-dir /usr/local/share/locale --i18n-domain mybackup \
    --msgbox "Backup" 10 40
```

By default yoshinon looks for a catalog next to the calling script
(`<script-dir>/locale`, `i18n` or `.i18n`) and uses the script's base name as
the gettext domain. This discovery is a Linux `/proc` convenience; explicit
settings are more reliable:

- `--i18n-dir DIR`, `YOSHINON_I18N_DIR`, `TEXTDOMAINDIR`, or `dir=` in the
  config file; defaults include `$XDG_DATA_HOME/yoshinon/i18n`,
  `/usr/local/share/yoshinon/i18n`, `/usr/share/yoshinon/i18n`,
  `/usr/local/share/locale` and `/usr/share/locale`.
- `--i18n-domain NAME`, `YOSHINON_I18N_DOMAIN`, `TEXTDOMAIN`, or `domain=` in
  the config file; otherwise the script basename is used.
- `YOSHINON_I18N_AUTO=0` (or `auto=no`) disables automatic discovery.
- `--no-i18n` forces English and ignores external catalogs.

`msgctxt` values are `message`, `title` and `item`; entries without a context
are also used as a fallback. A minimal config file:

```ini
# ~/.config/yoshinon/i18n.conf
lang=ru
# dir=/path/to/locale
# domain=myscript
# auto=yes
```

## Install:
Building from source requires Go 1.26 or newer.
```sh
make
sudo make install            # install yoshinon
sudo make install-compat     # + installable dialog/whiptail tools (scripts too)
sudo make install-aliases    # + aliases for interactive shells only
```
`make install` also installs the `yoshinon(1)` and `yoshinon-wrapper(1)`
manual pages under `$(PREFIX)/share/man/man1` (default
`/usr/local/share/man/man1`), covering all boxes, options, themes, i18n and
exit codes. View them with `man yoshinon` and `man yoshinon-wrapper`;
`make uninstall` removes them as well.
Shell completions from `contrib/completions/` are installed into the standard
per-shell directories:

- Bash: `$(PREFIX)/share/bash-completion/completions/yoshinon`
- zsh: `$(PREFIX)/share/zsh/site-functions/_yoshinon`
- fish: `$(PREFIX)/share/fish/vendor_completions.d/yoshinon.fish`

They complete box types, options, option values (borders, themes, languages,
default buttons) and file/directory positional arguments. `BASHCOMPDIR`,
`ZSHCOMPDIR` and `FISHCOMPDIR` override those directories, and
`make uninstall` removes the installed completion files.
`PREFIX`, `BINDIR`, `MANDIR`, `SYSCONFDIR` and `DESTDIR` can be overridden,
e.g. `make install PREFIX=/usr DESTDIR=/tmp/pkg`. See
[`contrib/whiptail/README.md`](contrib/whiptail/README.md) for the
dialog/whiptail compatibility tools and their limitations.

The Makefile also provides development and packaging targets:

- `make test` runs `go test ./...` and `make vet` runs `go vet ./...`.
- `make check` verifies that `gofmt -s -l .` reports no files, then runs
  `go vet ./...` and `go test ./...`.
- Normal builds use `CGO_ENABLED=0`, `-trimpath` and `-buildvcs=false`, and
  pass `VERSION` and `COMMIT` explicitly through `-ldflags`. `make static`
  builds that static binary directly (set `CGO_ENABLED=1` to opt out).
- `make reproducible` runs `scripts/check-reproducible.sh`, which builds the
  source twice in different directory paths with different
  `SOURCE_DATE_EPOCH` values and file mtimes, verifies both binaries are
  static, and compares their SHA-256 sums.
- `make dist` creates the source tarball `yoshinon-$(VERSION).tar.gz`
  (`yoshinon-1.2.0.tar.gz` by default; `DISTDIR=/path` puts it elsewhere and
  `VERSION` defaults to `Version_code` in `main.go`). The archive excludes
  `.git` and built binaries and stamps the current short commit hash into
  `version/commit.txt`, so building the extracted tree with either `make` or
  `go build` still reports that hash in `--version`. `SOURCE_DATE_EPOCH`
  (by default the last Git commit time, or `version/epoch.txt` in a source
  tarball) sets archive mtimes and the `gzip -n` header for reproducible
  tarballs.

CI (`.github/workflows/ci.yml`) runs on every push and pull request on Linux
with Go 1.26: `gofmt -s -l .` must be clean, followed by `go vet ./...`, and
the test suite runs normally, with `-race`, and with `-shuffle=on` in separate
jobs. A separate job runs `make static` and `make reproducible` to verify the
static reproducible build.

`.github/workflows/release.yml` runs on pushed `v*` tags: it runs `make check`,
cross-builds static `linux/amd64` and `linux/arm64` binaries with
`scripts/build-release.sh`, writes `dist/SHA256SUMS`, uploads the artifacts
and creates a GitHub Release with generated notes from the binaries and
checksum file. A manual `workflow_dispatch` run performs the same test,
cross-build, checksum and artifact-upload steps as a dry run without creating
a Release.

For an opt-in comparison against installed `dialog` or `whiptail`, run
`YOSHINON_COMPAT=1 go test .`; see
[`internal/compat/README.md`](internal/compat/README.md). The baseline smoke
test and the Stages 0-3 compatibility corpus (`YOSHINON_COMPAT=1 go test
-run TestCompatCorpus .`) skip cleanly when no reference binary is installed
and the default test suite/CI stays green. CI runs the corpus in a Go
container with `dialog` and `whiptail` installed. The harness README documents
the intentional differences (for example `--quoted` on input boxes and joined
checklist `--output-separator` formatting). The planned 2.0 changes to those
differences, and the ones that will stay, are recorded in
[`CHANGELOG.md`](CHANGELOG.md) and
[`internal/compat/README.md`](internal/compat/README.md).

`.github/workflows/fuzz.yml` runs short nightly (and manual `workflow_dispatch`)
fuzzing for `dialogopt.Parse` and the positional list/form parsers, seeded from
the unit and integration tests. The default test suite also runs the seed
corpus and stress tests for 10k-item lists, large `textbox` files, the 9x20
minimum terminal, rapid key sequences and window resizes, checking for panics,
hangs and exit codes outside the dialog convention. Run one fuzz target
locally with, for example:

```sh
go test -run '^$' -fuzz '^FuzzParse$' -fuzztime=15s ./internal/dialogopt
go test -run '^$' -fuzz '^FuzzParseListArgs$' -fuzztime=15s ./internal/runner
go test -run '^$' -fuzz '^FuzzParseFormArgs$' -fuzztime=15s ./internal/runner
```

For an automated, non-interactive setup runbook for AI agents (build,
install, PATH/alias configuration, verification, troubleshooting and
uninstall), see [`AGENTS.md`](AGENTS.md). The staged feature plan is in
[`ROADMAP.md`](ROADMAP.md).

## Contributing
Box dispatch and plan execution live in `internal/runner`. An `Invocation` is
one box with its parsed common options and positional arguments; a `Plan` is
an ordered list of invocations, and the `Executor` runs them in order, buffering
each invocation's result and writing non-empty results to their `output_fd` in
plan order. The current CLI builds a single-invocation plan, which is the
foundation for dialog-style widget chaining in later roadmap substages.

Contributions are welcome.
Project repository: <https://github.com/dkodnik/yoshinon>. Issues:
<https://github.com/dkodnik/yoshinon/issues>. Pull requests:
<https://github.com/dkodnik/yoshinon/pulls>.

## Versioning and changelog:
yoshinon follows Semantic Versioning: 1.x minor releases add
backward-compatible features, patch releases (`1.x.y`) contain compatible
fixes, and 2.0 is reserved for intentional behaviour changes or removals.
The binary version is `Version_code` in `main.go` and release tags use
`vMAJOR.MINOR.PATCH`. Releases are published from `v*` tags as static
`linux/amd64` and `linux/arm64` binaries with `SHA256SUMS` attached to the
GitHub Release. See [`CHANGELOG.md`](CHANGELOG.md) for the policy, the 1.2.0
release notes and the current Unreleased section.

## Thanks:
[Bubble Tea](https://charm.land/bubbletea)
```
●   ●  ●●●   ●●●  ●   ●  ●●●  ●   ●  ●●●  ●   ●
 ● ●  ●   ● ●     ●   ●   ●   ●●  ● ●   ● ●●  ●
  ●   ●   ●  ●●●  ●●●●●   ●   ● ● ● ●   ● ● ● ●
  ●   ●   ●     ● ●   ●   ●   ●  ●● ●   ● ●  ●●
  ●    ●●●   ●●●  ●   ●  ●●●  ●   ●  ●●●  ●   ●
```
<p align="center">「鸟になって云をつかんで、</p>    
<p align="center">风になって遥远くへ</p>   
<p align="center">希望を抱いて飞んだ」</p>   

## License:
Yoshinon is licensed under the [MIT License](LICENSE).

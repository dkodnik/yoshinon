<p align="center">
    <img src="https://github.com/dkodnik/yoshinon/raw/main/logo.png", width="75%"/>
</p>

## About:       
Yoshinon ~~(よしのん)~~ is a whiptail-like dialog box written with Bubble Tea (Go).          
The command-line usage is very similar to dialog/whiptail.      
## Notes: 
Yoshinon uses stderr/stdout for output, stderr for the dialog box and stdout for returnd values. So just use `$(yoshinon command)` for reading the output.

`--infobox` draws the message and returns immediately (it does not wait for a key press).
If the requested box is larger than the terminal, it is automatically shrunk to fit (including list height and width). Terminals smaller than 9 rows or 20 columns print a localized "window is too small!" error.
Exit codes follow the dialog/whiptail convention: `0` for OK/Yes, `1` for Cancel/No and `255` when Esc or Ctrl+C is pressed.
## Usage:
```
Box options:

  --msgbox      [options] <text> <height> <width>
  --yesno       [options] <text> <height> <width>
  --infobox     [options] <text> <height> <width>
  --inputbox    [options] <text> <height> <width> [init]
  --passwordbox [options] <text> <height> <width>
  --menu        [options] <text> <height> <width> <listheight> [tag item] ...
  --checklist   [options] <text> <height> <width> <listheight> [tag item status]...
  --radiolist   [options] <text> <height> <width> <listheight> [tag item status]...
  --gauge       [options] <text> <height> <width>

Options:

  --bgcolor     <R;G;B>
  --boxcolor    <R;G;B>
  --cursorcolor <R;G;B>
  --border      <rounded/normal/thick/double/hidden>
  --title       <title>
  --theme       <default/dark/light/hacker/name>
  --lang        <code>      interface language
  --list-themes             print available themes
  --list-langs              list available languages
  --help                    print this message
  --version                 print version information
```

## Themes:
Themes set the window background, box background/text, cursor and border style.
Built-in themes are `default`, `dark`, `light` and `hacker` (green-on-black
1980s/1990s terminal). Use one for a single call, or export it for a session:

```sh
yoshinon --theme hacker --msgbox "Hello" 10 40
export YOSHINON_THEME=dark
yoshinon --list-themes
```

Box-specific `--bgcolor`, `--boxcolor`, `--cursorcolor` and `--border` flags
override the theme. A theme selected with `--theme` overrides
`YOSHINON_THEME`; without either, `default` is used.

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
border=double
EOF
yoshinon --theme amber --msgbox "Amber" 10 40
```

Recognised keys: `bgcolor`, `boxbg` (alias `boxcolor`), `textcolor`
(alias `fgcolor`), `cursorcolor`, `cursorfg` (alias `cursortextcolor`, text
drawn on the cursor/selection; defaults to `textcolor`) and `border`. Colors
are `R;G;B` with each component in `0..255`. Omitted keys inherit the built-in
`default` theme.
Theme lookup order: `$YOSHINON_THEME_DIR`, `$XDG_CONFIG_HOME/yoshinon/themes`
(or `~/.config/yoshinon/themes`), then `/etc/yoshinon/themes`.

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
`PREFIX`, `BINDIR`, `SYSCONFDIR` and `DESTDIR` can be overridden, e.g.
`make install PREFIX=/usr DESTDIR=/tmp/pkg`. See
[`contrib/whiptail/README.md`](contrib/whiptail/README.md) for the
dialog/whiptail compatibility tools and their limitations.

For an automated, non-interactive setup runbook for AI agents (build,
install, PATH/alias configuration, verification, troubleshooting and
uninstall), see [`AGENTS.md`](AGENTS.md).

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

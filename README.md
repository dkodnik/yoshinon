<p align="center">
    <img src="https://github.com/Moe-hacker/yoshinon/raw/main/logo.png", width="75%"/>
</p>

## About:       
Yoshinon ~~(よしのん)~~ is a whiptail-like dialog box written with Bubble Tea (Go).          
The command-line usage is very similar to dialog/whiptail.      
## Notes: 
Yoshinon uses stderr/stdout for output, stderr for the dialog box and stdout for returnd values. So just use `$(yoshinon command)` for reading the output.

`--infobox` draws the message and returns immediately (it does not wait for a key press).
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
  --list-themes print available themes
  --help        print this message
  --version     print version information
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

## Install:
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

## Thanks:
[Bubble Tea](https://github.com/charmbracelet/bubbletea)      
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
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
  --help        print this message
  --version     print version information
```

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
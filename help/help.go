// SPDX-License-Identifier: MIT
/*
 *
 * This file is part of yoshinon, with ABSOLUTELY NO WARRANTY.
 *
 * MIT License
 *
 * Copyright (c) 2023 Moe-hacker
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software\n"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 *
 *
 *
 */

package help

import (
	"fmt"

	i18n "yoshinon/i18n"
	"yoshinon/internal/ansi"
)

func Help() {
	style, reset := "\033[1;38;2;254;228;208m", "\033[0m"
	if ansi.Disabled() {
		style, reset = "", ""
	}
	fmt.Print(style + i18n.T(i18n.MsgBoxOptions) + "\n")
	fmt.Print("\n")
	fmt.Print("  --msgbox      [options] <text> <height> <width>\n")
	fmt.Print("  --yesno       [options] <text> <height> <width>\n")
	fmt.Print("  --infobox     [options] <text> <height> <width>\n")
	fmt.Print("  --inputbox    [options] <text> <height> <width> [init]\n")
	fmt.Print("  --passwordbox [options] <text> <height> <width>\n")
	fmt.Print("  --menu        [options] <text> <height> <width> <listheight> [tag item [help]] ...\n")
	fmt.Print("  --checklist   [options] <text> <height> <width> <listheight> [tag item status [help]]...\n")
	fmt.Print("  --radiolist   [options] <text> <height> <width> <listheight> [tag item status [help]]...\n")
	fmt.Print("  --gauge       [options] <text> <height> <width>\n")
	fmt.Print("  --textbox     [options] <file> <height> <width>   (--scrolltext alias)\n")
	fmt.Print("  --form        [options] <text> <height> <width> <formheight> [label y x item y x flen ilen]...\n")
	fmt.Print("  --fselect     [options] <filepath> <height> <width>\n")
	fmt.Print("  --dselect     [options] <directory> <height> <width>\n")
	fmt.Print("  --calendar    [options] <text> <height> <width> [day month year]\n")
	fmt.Print("  --timebox     [options] <text> <height> <width> [hour minute second]\n")
	fmt.Print("  --pause       [options] <text> <height> <width> <seconds>\n")
	fmt.Print("  --progressbox [options] <text> <height> <width>\n")
	fmt.Print("\n")
	fmt.Print(i18n.T(i18n.MsgOptions) + "\n")
	fmt.Print("\n")
	fmt.Printf("  %-26s %s\n", "--bgcolor <R;G;B>", i18n.T(i18n.MsgHelpBgcolor))
	fmt.Printf("  %-26s %s\n", "--boxcolor <R;G;B>", i18n.T(i18n.MsgHelpBoxcolor))
	fmt.Printf("  %-26s %s\n", "--cursorcolor <R;G;B>", i18n.T(i18n.MsgHelpCursorcolor))
	fmt.Printf("  %-26s %s\n", "--border <style>", i18n.T(i18n.MsgHelpBorder))
	fmt.Printf("  %-26s %s\n", "--title <title>", i18n.T(i18n.MsgHelpTitle))
	fmt.Printf("  %-26s %s\n", "--theme <name>", i18n.T(i18n.MsgHelpTheme))
	fmt.Printf("  %-26s %s\n", "--lang <code>", i18n.T(i18n.MsgHelpLang))
	fmt.Printf("  %-26s %s\n", "--ok-label <label>", i18n.T(i18n.MsgHelpOkLabel))
	fmt.Printf("  %-26s %s\n", "--cancel-label <label>", i18n.T(i18n.MsgHelpCancelLabel))
	fmt.Printf("  %-26s %s\n", "--yes-label <label>", i18n.T(i18n.MsgHelpYesLabel))
	fmt.Printf("  %-26s %s\n", "--no-label <label>", i18n.T(i18n.MsgHelpNoLabel))
	fmt.Printf("  %-26s %s\n", "--extra-button", i18n.T(i18n.MsgHelpExtraButton))
	fmt.Printf("  %-26s %s\n", "--extra-label <label>", i18n.T(i18n.MsgHelpExtraLabel))
	fmt.Printf("  %-26s %s\n", "--help-button", i18n.T(i18n.MsgHelpHelpButton))
	fmt.Printf("  %-26s %s\n", "--help-label <label>", i18n.T(i18n.MsgHelpHelpLabel))
	fmt.Printf("  %-26s %s\n", "--item-help", i18n.T(i18n.MsgHelpItemHelp))
	fmt.Printf("  %-26s %s\n", "--help-tags", i18n.T(i18n.MsgHelpHelpTags))
	fmt.Printf("  %-26s %s\n", "--help-status", i18n.T(i18n.MsgHelpHelpStatus))
	fmt.Printf("  %-26s %s\n", "--no-items", i18n.T(i18n.MsgHelpNoItems))
	fmt.Printf("  %-26s %s\n", "--no-tags", i18n.T(i18n.MsgHelpNoTags))
	fmt.Printf("  %-26s %s\n", "--defaultno", i18n.T(i18n.MsgHelpDefaultNo))
	fmt.Printf("  %-26s %s\n", "--default-button <name>", i18n.T(i18n.MsgHelpDefaultButton))
	fmt.Printf("  %-26s %s\n", "--no-cancel", i18n.T(i18n.MsgHelpNoCancel))
	fmt.Printf("  %-26s %s\n", "--nook (--no-ok)", i18n.T(i18n.MsgHelpNoOK))
	fmt.Printf("  %-26s %s\n", "--default-item <tag>", i18n.T(i18n.MsgHelpDefaultItem))
	fmt.Printf("  %-26s %s\n", "--visit-items", i18n.T(i18n.MsgHelpVisitItems))
	fmt.Printf("  %-26s %s\n", "--column-separator <sep>", i18n.T(i18n.MsgHelpColumnSeparator))
	fmt.Printf("  %-26s %s\n", "--tab-correct", i18n.T(i18n.MsgHelpTabCorrect))
	fmt.Printf("  %-26s %s\n", "--tab-len <n>", i18n.T(i18n.MsgHelpTabLen))
	fmt.Printf("  %-26s %s\n", "--max-input <n>", i18n.T(i18n.MsgHelpMaxInput))
	fmt.Printf("  %-26s %s\n", "--timeout <seconds>", i18n.T(i18n.MsgHelpTimeout))
	fmt.Printf("  %-26s %s\n", "--date-format <fmt>", i18n.T(i18n.MsgHelpDateFormat))
	fmt.Printf("  %-26s %s\n", "--time-format <fmt>", i18n.T(i18n.MsgHelpTimeFormat))
	fmt.Printf("  %-26s %s\n", "--separate-output", i18n.T(i18n.MsgHelpSeparateOutput))
	fmt.Printf("  %-26s %s\n", "--output-separator <str>", i18n.T(i18n.MsgHelpOutputSep))
	fmt.Printf("  %-26s %s\n", "--separate-widget <str>", i18n.T(i18n.MsgHelpSeparateWidget))
	fmt.Printf("  %-26s %s\n", "--and-widget", i18n.T(i18n.MsgHelpAndWidget))
	fmt.Printf("  %-26s %s\n", "--quoted", i18n.T(i18n.MsgHelpQuoted))
	fmt.Printf("  %-26s %s\n", "--single-quoted", i18n.T(i18n.MsgHelpSingleQuoted))
	fmt.Printf("  %-26s %s\n", "--input-fd <n>", i18n.T(i18n.MsgHelpInputFD))
	fmt.Printf("  %-26s %s\n", "--no-mouse", i18n.T(i18n.MsgHelpNoMouse))
	fmt.Printf("  %-26s %s\n", "--scrollbar", i18n.T(i18n.MsgHelpScrollbar))
	fmt.Printf("  %-26s %s\n", "--output-fd <n>", i18n.T(i18n.MsgHelpOutputFD))
	fmt.Printf("  %-26s %s\n", "--stdout", i18n.T(i18n.MsgHelpStdout))
	fmt.Printf("  %-26s %s\n", "--list-themes", i18n.T(i18n.MsgListThemes))
	fmt.Printf("  %-26s %s\n", "--list-langs", i18n.T(i18n.MsgListLangs))
	fmt.Printf("  %-26s %s\n", "--help", i18n.T(i18n.MsgPrintHelp))
	fmt.Printf("  %-26s %s\n", "--version", i18n.T(i18n.MsgPrintVer)+reset)
}

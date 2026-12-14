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
)

func Help() {
	fmt.Print("\033[1;38;2;254;228;208m" + i18n.T(i18n.MsgBoxOptions) + "\n")
	fmt.Print("\n")
	fmt.Print("  --msgbox      [options] <text> <height> <width>\n")
	fmt.Print("  --yesno       [options] <text> <height> <width>\n")
	fmt.Print("  --infobox     [options] <text> <height> <width>\n")
	fmt.Print("  --inputbox    [options] <text> <height> <width> [init]\n")
	fmt.Print("  --passwordbox [options] <text> <height> <width>\n")
	fmt.Print("  --menu        [options] <text> <height> <width> <listheight> [tag item] ...\n")
	fmt.Print("  --checklist   [options] <text> <height> <width> <listheight> [tag item status]...\n")
	fmt.Print("  --radiolist   [options] <text> <height> <width> <listheight> [tag item status]...\n")
	fmt.Print("  --gauge       [options] <text> <height> <width>\n")
	fmt.Print("\n")
	fmt.Print(i18n.T(i18n.MsgOptions) + "\n")
	fmt.Print("\n")
	fmt.Printf("  %-20s %s\n", "--bgcolor <R;G;B>", i18n.T(i18n.MsgHelpBgcolor))
	fmt.Printf("  %-20s %s\n", "--boxcolor <R;G;B>", i18n.T(i18n.MsgHelpBoxcolor))
	fmt.Printf("  %-20s %s\n", "--cursorcolor <R;G;B>", i18n.T(i18n.MsgHelpCursorcolor))
	fmt.Printf("  %-20s %s\n", "--border <style>", i18n.T(i18n.MsgHelpBorder))
	fmt.Printf("  %-20s %s\n", "--title <title>", i18n.T(i18n.MsgHelpTitle))
	fmt.Printf("  %-20s %s\n", "--theme <name>", i18n.T(i18n.MsgHelpTheme))
	fmt.Printf("  %-20s %s\n", "--lang <code>", i18n.T(i18n.MsgHelpLang))
	fmt.Printf("  %-20s %s\n", "--list-themes", i18n.T(i18n.MsgListThemes))
	fmt.Printf("  %-20s %s\n", "--list-langs", i18n.T(i18n.MsgListLangs))
	fmt.Printf("  %-20s %s\n", "--help", i18n.T(i18n.MsgPrintHelp))
	fmt.Printf("  %-20s %s\n", "--version", i18n.T(i18n.MsgPrintVer)+"\033[0m")
}

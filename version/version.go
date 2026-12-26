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
 * of this software and associated documentation files (the "Software"), to deal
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
package version

import (
	"fmt"
	"runtime/debug"
	"strings"

	i18n "yoshinon/i18n"
	"yoshinon/internal/ansi"
)

const bubbleTeaModule = "charm.land/bubbletea/v2"

// readBuildInfo is a variable so tests can supply module information; Go test
// binaries do not include dependency versions in runtime build info.
var readBuildInfo = debug.ReadBuildInfo

// BubbleTeaVersion returns the Bubble Tea module version linked into the
// binary, or an empty string when build information is unavailable.
func BubbleTeaVersion() string {
	info, ok := readBuildInfo()
	if !ok {
		return ""
	}
	for _, dep := range info.Deps {
		if dep.Path != bubbleTeaModule {
			continue
		}
		version := dep.Version
		if dep.Replace != nil && dep.Replace.Version != "" {
			version = dep.Replace.Version
		}
		return strings.TrimSpace(version)
	}
	return ""
}

func poweredBy() string {
	line := i18n.T(i18n.MsgPoweredBy)
	if version := BubbleTeaVersion(); version != "" {
		line += " " + version
	}
	return line
}

func Version(Version_code string, Commit_id string) {
	style, reset := "\033[1;38;2;254;228;208m", "\033[0m"
	if ansi.Disabled() {
		style, reset = "", ""
	}
	fmt.Print("\n" + style)
	fmt.Print("●   ●  ●●●   ●●●  ●   ●  ●●●  ●   ●  ●●●  ●   ●\n")
	fmt.Print(" ● ●  ●   ● ●     ●   ●   ●   ●●  ● ●   ● ●●  ●\n")
	fmt.Print("  ●   ●   ●  ●●●  ●●●●●   ●   ● ● ● ●   ● ● ● ●\n")
	fmt.Print("  ●   ●   ●     ● ●   ●   ●   ●  ●● ●   ● ●  ●●\n")
	fmt.Print("  ●    ●●●   ●●●  ●   ●  ●●●  ●   ●  ●●●  ●   ●\n")
	fmt.Print("             " + i18n.T(i18n.MsgModernTUI) + "\n")
	fmt.Print("        " + i18n.T(i18n.MsgMITLicense) + "\n")
	fmt.Print("          <https://mit-license.org>\n")
	fmt.Print("        Copyright (C) 2023 Moe-hacker, 2026 dkodnik\n")
	fmt.Print("             yoshinon : " + Version_code + "\n")
	fmt.Print("            Commit ID : " + Commit_id + "\n")
	fmt.Print("           " + poweredBy() + "\n" + reset)
}

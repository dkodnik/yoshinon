// SPDX-License-Identifier: MIT
/*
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
 */

package i18n

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode"
)

var ignoredScriptNames = map[string]bool{
	"yoshinon":         true,
	"yoshinon-wrapper": true,
	"dialog":           true,
	"whiptail":         true,
	"sh":               true,
	"bash":             true,
	"dash":             true,
	"zsh":              true,
	"ksh":              true,
	"ash":              true,
	"sudo":             true,
	"doas":             true,
	"env":              true,
}

// procFS is the procfs mount point; tests replace it with a fake tree.
var procFS = "/proc"

// openScript opens a candidate script; tests replace it to exercise errors.
var openScript = os.Open

// findCallerScript returns the script that most likely invoked yoshinon.  It
// walks the parent process chain on Linux, skipping shells and the
// dialog/whiptail wrapper.  This is a convenience for catalogs stored next to
// a script; explicit --i18n-dir/YOSHINON_I18N_DIR is always more reliable.
func findCallerScript() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	pid := os.Getppid()
	for depth := 0; depth < 8 && pid > 1; depth++ {
		cmdline, err := os.ReadFile(procFS + "/" + strconv.Itoa(pid) + "/cmdline")
		if err != nil {
			break
		}
		parts := strings.Split(strings.TrimRight(string(cmdline), "\x00"), "\x00")
		cwd, _ := os.Readlink(procFS + "/" + strconv.Itoa(pid) + "/cwd")
		for _, arg := range parts[1:] {
			if script := scriptArgument(arg, cwd); script != "" {
				return script
			}
		}
		pid = parentPID(pid)
	}
	return ""
}

func scriptArgument(arg, cwd string) string {
	if arg == "" || strings.HasPrefix(arg, "-") {
		return ""
	}
	path := arg
	if !filepath.IsAbs(path) {
		if cwd == "" {
			return ""
		}
		path = filepath.Join(cwd, path)
	}
	path = filepath.Clean(path)
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return ""
	}
	if ignoredScriptNames[strings.ToLower(filepath.Base(path))] {
		return ""
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".sh" || ext == ".bash" || ext == ".zsh" || ext == ".ksh" ||
		ext == ".dash" || ext == ".ash" {
		return path
	}
	file, err := openScript(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	head := make([]byte, 128)
	n, _ := file.Read(head)
	if n >= 2 && string(head[:2]) == "#!" {
		return path
	}
	return ""
}

func parentPID(pid int) int {
	name := procFS + "/" + strconv.Itoa(pid)
	data, err := os.ReadFile(name + "/status")
	if err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "PPid:") {
				value := strings.TrimSpace(strings.TrimPrefix(line, "PPid:"))
				if ppid, err := strconv.Atoi(value); err == nil {
					return ppid
				}
			}
		}
	}
	data, err = os.ReadFile(name + "/stat")
	if err != nil {
		return 1
	}
	// The comm field can contain spaces and parentheses; skip it.
	end := strings.LastIndex(string(data), ")")
	if end < 0 {
		return 1
	}
	fields := strings.Fields(string(data[end+1:]))
	if len(fields) < 2 {
		return 1
	}
	ppid, err := strconv.Atoi(fields[1])
	if err != nil {
		return 1
	}
	return ppid
}

func domainFromScript(path string) string {
	base := filepath.Base(path)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	var builder strings.Builder
	for _, r := range base {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' || r == '.' {
			builder.WriteRune(r)
		} else {
			builder.WriteByte('_')
		}
	}
	domain := builder.String()
	if domain == "" {
		return "yoshinon-scripts"
	}
	return domain
}

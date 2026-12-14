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
	"strings"
)

func languageVariants(lang string) []string {
	base := lang
	if index := strings.IndexAny(base, "_@"); index >= 0 {
		base = base[:index]
	}
	variants := []string{lang, strings.ReplaceAll(lang, "_", "-"), base}
	switch lang {
	case "zh_CN":
		variants = append(variants, "zh_Hans", "zh-Hans", "zh")
	case "zh_TW":
		variants = append(variants, "zh_Hant", "zh-Hant", "zh")
	case "ru":
		variants = append(variants, "ru_RU", "ru-RU")
	}
	seen := make(map[string]bool)
	var result []string
	for _, value := range variants {
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

func validDomain(domain string) bool {
	return domain != "" && domain != "." && domain != ".." &&
		!strings.ContainsAny(domain, `/\`) && !strings.ContainsRune(domain, 0)
}

// catalogCandidates lists possible catalog paths for a directory, language and
// gettext domain.  Both standard gettext layouts and compact layouts are
// accepted; .mo is preferred over .po.
func catalogCandidates(dir, lang, domain string) []string {
	var bases []string
	for _, code := range languageVariants(lang) {
		bases = append(bases,
			filepath.Join(dir, code, "LC_MESSAGES", domain),
			filepath.Join(dir, code, domain),
			filepath.Join(dir, domain, code),
			filepath.Join(dir, domain+"."+code),
			filepath.Join(dir, domain+"_"+code),
		)
	}
	// A compact "locale/<lang>.mo" is the last resort.
	for _, code := range languageVariants(lang) {
		bases = append(bases, filepath.Join(dir, code))
	}
	var result []string
	for _, base := range bases {
		result = append(result, base+".mo", base+".po")
	}
	return result
}

func loadExternalCatalogs(dirs []string, lang, domain string) map[string]string {
	if !validDomain(domain) {
		domain = "yoshinon-scripts"
	}
	domains := []string{domain}
	for _, fallback := range []string{"yoshinon-scripts", "yoshinon"} {
		if fallback != domain {
			domains = append(domains, fallback)
		}
	}

	result := make(map[string]string)
	loaded := make(map[string]bool)
	for _, currentDomain := range domains {
		if !validDomain(currentDomain) {
			continue
		}
		for _, dir := range dirs {
			found := false
			for _, path := range catalogCandidates(dir, lang, currentDomain) {
				if loaded[path] {
					continue
				}
				entries, err := loadCatalogFile(path)
				if err != nil || entries == nil {
					continue
				}
				loaded[path] = true
				for key, value := range entries {
					if _, exists := result[key]; !exists {
						result[key] = value
					}
				}
				found = true
				break
			}
			if found {
				break
			}
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func loadCatalogFile(path string) (map[string]string, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mo":
		return loadMO(path)
	case ".po":
		return loadPO(path)
	}
	return nil, os.ErrInvalid
}

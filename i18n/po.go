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
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

type poField int

const (
	poNone poField = iota
	poContext
	poID
	poPluralID
	poStringField
	poPluralString
)

type poState struct {
	ctx      string
	id       string
	pluralID string
	value    string
	plurals  map[int]string
	field    poField
	index    int
	fuzzy    bool
	invalid  bool
	have     bool
}

func (state *poState) reset() {
	*state = poState{plurals: make(map[int]string)}
}

func (state *poState) append(value string) {
	switch state.field {
	case poContext:
		state.ctx += value
	case poID:
		state.id += value
	case poPluralID:
		state.pluralID += value
	case poStringField:
		state.value += value
	case poPluralString:
		state.plurals[state.index] += value
	}
}

func parsePOString(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if !strings.HasPrefix(value, "\"") {
		return value, nil
	}
	if unquoted, err := strconv.Unquote(value); err == nil {
		return unquoted, nil
	}
	// Be tolerant of minor quoting differences, but do not try to interpret
	// arbitrary escapes.
	if strings.HasSuffix(value, "\"") {
		return value[1 : len(value)-1], nil
	}
	return "", fmt.Errorf("invalid quoted string")
}

func loadPO(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) > maxCatalogSize {
		return nil, fmt.Errorf("%s: catalog is too large", path)
	}

	entries := make(map[string]string)
	state := poState{plurals: make(map[int]string)}

	flush := func() {
		if state.have && state.id != "" && !state.fuzzy && !state.invalid {
			value := state.value
			if value == "" {
				value = state.plurals[0]
			}
			if value != "" && utf8.ValidString(value) {
				key := state.id
				if state.ctx != "" {
					key = state.ctx + "\x04" + state.id
				}
				addCatalogEntry(entries, key, value)
			}
		}
		state.reset()
	}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 1024), 8<<20)
	for scanner.Scan() {
		if !utf8.ValidString(scanner.Text()) {
			state.invalid = true
			continue
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, "#") {
			if strings.HasPrefix(line, "#,") && strings.Contains(strings.ToLower(line), "fuzzy") {
				state.fuzzy = true
			}
			continue
		}
		if strings.HasPrefix(line, "\"") {
			value, err := parsePOString(line)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			state.append(value)
			continue
		}

		switch {
		case strings.HasPrefix(line, "msgctxt "):
			if state.have && state.id != "" {
				flush()
			}
			value, err := parsePOString(strings.TrimSpace(strings.TrimPrefix(line, "msgctxt ")))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			state.ctx = value
			state.field = poContext
			state.have = true
		case strings.HasPrefix(line, "msgid_plural "):
			value, err := parsePOString(strings.TrimSpace(strings.TrimPrefix(line, "msgid_plural ")))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			state.pluralID = value
			state.field = poPluralID
			state.have = true
		case strings.HasPrefix(line, "msgid "):
			if state.have && state.id != "" {
				flush()
			}
			value, err := parsePOString(strings.TrimSpace(strings.TrimPrefix(line, "msgid ")))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			state.id = value
			state.field = poID
			state.have = true
		case strings.HasPrefix(line, "msgstr["):
			closeIndex := strings.IndexByte(line, ']')
			if closeIndex < 0 {
				return nil, fmt.Errorf("%s: invalid msgstr index", path)
			}
			index, err := strconv.Atoi(line[len("msgstr["):closeIndex])
			if err != nil {
				return nil, fmt.Errorf("%s: invalid msgstr index", path)
			}
			value, err := parsePOString(strings.TrimSpace(line[closeIndex+1:]))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			state.index = index
			state.plurals[index] = value
			state.field = poPluralString
			state.have = true
		case strings.HasPrefix(line, "msgstr "):
			value, err := parsePOString(strings.TrimSpace(strings.TrimPrefix(line, "msgstr ")))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			state.value = value
			state.field = poStringField
			state.have = true
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	flush()
	return entries, nil
}

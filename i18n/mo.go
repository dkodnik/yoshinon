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
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

const maxCatalogSize = 64 << 20

func loadMO(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) > maxCatalogSize {
		return nil, fmt.Errorf("%s: catalog is too large", path)
	}
	if len(data) < 20 {
		return nil, fmt.Errorf("%s: invalid MO file", path)
	}

	var order binary.ByteOrder
	switch binary.LittleEndian.Uint32(data[0:4]) {
	case 0x950412de:
		order = binary.LittleEndian
	case 0xde120495:
		order = binary.BigEndian
	default:
		return nil, fmt.Errorf("%s: invalid MO magic", path)
	}

	count := order.Uint32(data[8:12])
	originalOffset := uint64(order.Uint32(data[12:16]))
	translationOffset := uint64(order.Uint32(data[16:20]))
	if count > 1_000_000 {
		return nil, fmt.Errorf("%s: too many messages", path)
	}

	entries := make(map[string]string)
	for i := uint32(0); i < count; i++ {
		originalEntry := originalOffset + uint64(i)*8
		translationEntry := translationOffset + uint64(i)*8
		originalID, err := moString(data, order, originalEntry)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		translation, err := moString(data, order, translationEntry)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if originalID == "" {
			// Header entry with metadata.
			continue
		}
		if index := strings.IndexByte(originalID, 0); index >= 0 {
			originalID = originalID[:index]
		}
		if index := strings.IndexByte(translation, 0); index >= 0 {
			translation = translation[:index]
		}
		if translation == "" || !utf8.ValidString(translation) {
			continue
		}
		addCatalogEntry(entries, originalID, translation)
	}
	return entries, nil
}

func moString(data []byte, order binary.ByteOrder, entry uint64) (string, error) {
	if entry+8 > uint64(len(data)) {
		return "", fmt.Errorf("invalid MO table offset")
	}
	length := uint64(order.Uint32(data[entry : entry+4]))
	offset := uint64(order.Uint32(data[entry+4 : entry+8]))
	if offset+length > uint64(len(data)) {
		return "", fmt.Errorf("invalid MO string range")
	}
	return string(data[offset : offset+length]), nil
}

func addCatalogEntry(entries map[string]string, msgid, translation string) {
	if _, exists := entries[msgid]; !exists {
		entries[msgid] = translation
	}
	// A contextual msgid is "context\x04msgid".  Keep a plain fallback so
	// callers that do not know the context can still use the translation.
	if index := strings.IndexByte(msgid, '\x04'); index >= 0 {
		plain := msgid[index+1:]
		if _, exists := entries[plain]; !exists {
			entries[plain] = translation
		}
	}
}

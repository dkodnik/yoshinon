// SPDX-License-Identifier: MIT
package help

import (
	"strings"
	"testing"

	i18n "yoshinon/i18n"
	"yoshinon/internal/testutil"
)

func TestHelpEnglish(t *testing.T) {
	out := testutil.CaptureStdout(t, Help)
	boxes := []string{
		"--msgbox", "--yesno", "--infobox", "--inputbox", "--passwordbox",
		"--menu", "--checklist", "--radiolist", "--gauge",
	}
	for _, box := range boxes {
		if !strings.Contains(out, box) {
			t.Errorf("help does not mention %s", box)
		}
	}
	options := []string{
		"--bgcolor", "--boxcolor", "--cursorcolor", "--border", "--title",
		"--theme", "--lang", "--list-themes", "--list-langs", "--help", "--version",
		"--ok-label", "--cancel-label", "--yes-label", "--no-label",
		"--extra-button", "--extra-label", "--help-button", "--help-label",
		"--item-help", "--no-items", "--no-tags", "--defaultno", "--default-button", "--no-cancel", "--default-item", "--visit-items", "--column-separator", "--tab-correct", "--tab-len", "--max-input",
		"--timeout", "--separate-output", "--output-separator",
		"--separate-widget", "--quoted", "--single-quoted", "--input-fd", "--no-mouse", "--scrollbar", "--output-fd", "--stdout",
	}
	for _, option := range options {
		if !strings.Contains(out, option) {
			t.Errorf("help does not mention %s", option)
		}
	}
	if !strings.Contains(out, "Box options:") || !strings.Contains(out, "Options:") {
		t.Errorf("help headings are missing:\n%s", out)
	}
}

func TestHelpTranslated(t *testing.T) {
	if err := i18n.Init(i18n.Options{Lang: "ru"}); err != nil {
		t.Fatal(err)
	}
	defer i18n.Init(i18n.Options{Disable: true})
	out := testutil.CaptureStdout(t, Help)
	for _, want := range []string{"Параметры диалога:", "Параметры:", "язык интерфейса", "показать это сообщение", "добавить кнопку «Справка» (код выхода 2)", "показывать справку по пункту (добавляет поле справки в строку списка)", "не показывать описание в строках списка", "скрывать теги в строках списка", "включить список пунктов в обход по Tab (фокус изначально на списке)", "разделять и выравнивать колонки описания по SEP", "преобразовывать табуляции в пробелы", "ширина табуляции для --textbox (по умолчанию 8)", "сделать выбор «Нет/Отмена» по умолчанию", "кнопка, выбранная изначально", "читать ввод с клавиатуры из файлового дескриптора N", "отключить отслеживание мыши", "показывать полосу прокрутки при переполнении содержимого", "записать результат в файловый дескриптор N"} {
		if !strings.Contains(out, want) {
			t.Errorf("translated help does not contain %q:\n%s", want, out)
		}
	}
}

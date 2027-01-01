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
		"--menu", "--checklist", "--radiolist", "--gauge", "--form",
		"--calendar", "--timebox",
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

func TestHelpNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	out := testutil.CaptureStdout(t, Help)
	if strings.Contains(out, "\033[") {
		t.Errorf("--help emitted ANSI escapes with NO_COLOR:\n%q", out)
	}
	for _, want := range []string{"--msgbox", "Box options:", "Options:", "--version"} {
		if !strings.Contains(out, want) {
			t.Errorf("--help with NO_COLOR does not contain %q", want)
		}
	}
}

func TestHelpColorWhenNoColorEmpty(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	out := testutil.CaptureStdout(t, Help)
	if !strings.Contains(out, "\033[1;38;2;254;228;208m") {
		t.Errorf("--help did not use color when NO_COLOR is empty:\n%q", out)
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

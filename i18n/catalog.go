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

// Message IDs for the strings built into yoshinon itself.  English is the
// source language, so it has no catalog and T() returns the ID unchanged.
const (
	MsgOK          = "OK"
	MsgCancel      = "Cancel"
	MsgBoxOptions  = "Box options:"
	MsgOptions     = "Options:"
	MsgListThemes  = "print available themes"
	MsgPrintHelp   = "print this message"
	MsgPrintVer    = "print version information"
	MsgListLangs   = "list available languages"
	MsgInvalidNum  = "Invalid number: %s"
	MsgMissingArgs = "Missing arguments!"
	MsgMissingArg  = "Missing arguments"
	MsgMissingVal  = "Missing value for %s"
	MsgMenuBroken  = "Incomplete menu item!"
	MsgListBroken  = "Incomplete list item!"
	MsgWindowSmall = "window is too small!"
	MsgNoStdin     = "Cannot read stdin!"
	MsgNoPipe      = "not running with a pipe!"
	MsgNotNumber   = "Not a number!"
	MsgUnknownArg  = "Unknown argument: %s"
	MsgReport      = "If you think something is wrong, please report at:"
	MsgModernTUI   = "#Meet the modern TUI"
	MsgMITLicense  = "Licensed under the MIT License"
	MsgPoweredBy   = "Powered by Bubble Tea"

	MsgHelpBgcolor     = "background color"
	MsgHelpBoxcolor    = "box and border color"
	MsgHelpCursorcolor = "selection color"
	MsgHelpBorder      = "border style"
	MsgHelpTitle       = "box title"
	MsgHelpTheme       = "theme name"
	MsgHelpLang        = "interface language"
)

// CoreKeys are the strings every non-English built-in catalog must provide.
var CoreKeys = []string{
	MsgOK, MsgCancel, MsgBoxOptions, MsgOptions, MsgListThemes, MsgPrintHelp,
	MsgPrintVer, MsgListLangs, MsgInvalidNum, MsgMissingArgs, MsgMissingArg,
	MsgMissingVal, MsgMenuBroken, MsgListBroken, MsgWindowSmall, MsgNoStdin,
	MsgNoPipe, MsgNotNumber, MsgUnknownArg, MsgReport, MsgModernTUI,
	MsgMITLicense, MsgPoweredBy, MsgHelpBgcolor, MsgHelpBoxcolor,
	MsgHelpCursorcolor, MsgHelpBorder, MsgHelpTitle, MsgHelpTheme,
	MsgHelpLang,
}

// catalogs contains the translations compiled into the binary.  English is
// intentionally absent: its source strings are used directly.
var catalogs = map[string]map[string]string{
	"ru": {
		MsgOK:              "ОК",
		MsgCancel:          "Отмена",
		MsgBoxOptions:      "Параметры диалога:",
		MsgOptions:         "Параметры:",
		MsgListThemes:      "показать доступные темы",
		MsgPrintHelp:       "показать это сообщение",
		MsgPrintVer:        "показать сведения о версии",
		MsgListLangs:       "показать доступные языки",
		MsgInvalidNum:      "Недопустимое число: %s",
		MsgMissingArgs:     "Недостаточно аргументов!",
		MsgMissingArg:      "Недостаточно аргументов",
		MsgMissingVal:      "Отсутствует значение для %s",
		MsgMenuBroken:      "Неполный пункт меню!",
		MsgListBroken:      "Неполный элемент списка!",
		MsgWindowSmall:     "Окно слишком маленькое!",
		MsgNoStdin:         "Не удалось прочитать stdin!",
		MsgNoPipe:          "Запуск без канала (pipe)!",
		MsgNotNumber:       "Это не число!",
		MsgUnknownArg:      "Неизвестный аргумент: %s",
		MsgReport:          "Если вы считаете, что что-то не так, сообщите здесь:",
		MsgModernTUI:       "#Современный TUI",
		MsgMITLicense:      "Лицензия MIT",
		MsgPoweredBy:       "Работает на Bubble Tea",
		MsgHelpBgcolor:     "цвет фона",
		MsgHelpBoxcolor:    "цвет окна и рамки",
		MsgHelpCursorcolor: "цвет выделения",
		MsgHelpBorder:      "стиль рамки",
		MsgHelpTitle:       "заголовок окна",
		MsgHelpTheme:       "имя темы",
		MsgHelpLang:        "язык интерфейса",
	},
	"de": {
		MsgOK:              "OK",
		MsgCancel:          "Abbrechen",
		MsgBoxOptions:      "Dialogoptionen:",
		MsgOptions:         "Optionen:",
		MsgListThemes:      "verfügbare Themes anzeigen",
		MsgPrintHelp:       "diese Hilfe anzeigen",
		MsgPrintVer:        "Versionsinformationen anzeigen",
		MsgListLangs:       "verfügbare Sprachen anzeigen",
		MsgInvalidNum:      "Ungültige Zahl: %s",
		MsgMissingArgs:     "Fehlende Argumente!",
		MsgMissingArg:      "Fehlende Argumente",
		MsgMissingVal:      "Wert für %s fehlt",
		MsgMenuBroken:      "Unvollständiger Menüeintrag!",
		MsgListBroken:      "Unvollständiger Listeneintrag!",
		MsgWindowSmall:     "Fenster ist zu klein!",
		MsgNoStdin:         "stdin kann nicht gelesen werden!",
		MsgNoPipe:          "Läuft nicht über eine Pipe!",
		MsgNotNumber:       "Keine Zahl!",
		MsgUnknownArg:      "Unbekanntes Argument: %s",
		MsgReport:          "Wenn etwas nicht stimmt, melden Sie es bitte hier:",
		MsgModernTUI:       "#Die moderne TUI",
		MsgMITLicense:      "Unter der MIT-Lizenz lizenziert",
		MsgPoweredBy:       "Angetrieben von Bubble Tea",
		MsgHelpBgcolor:     "Hintergrundfarbe",
		MsgHelpBoxcolor:    "Fenster- und Rahmenfarbe",
		MsgHelpCursorcolor: "Auswahlfarbe",
		MsgHelpBorder:      "Rahmenstil",
		MsgHelpTitle:       "Fenstertitel",
		MsgHelpTheme:       "Theme-Name",
		MsgHelpLang:        "Sprache der Oberfläche",
	},
	"it": {
		MsgOK:              "OK",
		MsgCancel:          "Annulla",
		MsgBoxOptions:      "Opzioni finestra:",
		MsgOptions:         "Opzioni:",
		MsgListThemes:      "mostra i temi disponibili",
		MsgPrintHelp:       "mostra questo messaggio",
		MsgPrintVer:        "mostra le informazioni sulla versione",
		MsgListLangs:       "mostra le lingue disponibili",
		MsgInvalidNum:      "Numero non valido: %s",
		MsgMissingArgs:     "Argomenti mancanti!",
		MsgMissingArg:      "Argomenti mancanti",
		MsgMissingVal:      "Valore mancante per %s",
		MsgMenuBroken:      "Voce di menu incompleta!",
		MsgListBroken:      "Elemento di elenco incompleto!",
		MsgWindowSmall:     "Finestra troppo piccola!",
		MsgNoStdin:         "Impossibile leggere stdin!",
		MsgNoPipe:          "Non è in esecuzione tramite pipe!",
		MsgNotNumber:       "Non è un numero!",
		MsgUnknownArg:      "Argomento sconosciuto: %s",
		MsgReport:          "Se pensi che qualcosa non vada, segnalalo qui:",
		MsgModernTUI:       "#La TUI moderna",
		MsgMITLicense:      "Concesso in licenza MIT",
		MsgPoweredBy:       "Basato su Bubble Tea",
		MsgHelpBgcolor:     "colore di sfondo",
		MsgHelpBoxcolor:    "colore finestra e bordo",
		MsgHelpCursorcolor: "colore di selezione",
		MsgHelpBorder:      "stile del bordo",
		MsgHelpTitle:       "titolo della finestra",
		MsgHelpTheme:       "nome del tema",
		MsgHelpLang:        "lingua dell'interfaccia",
	},
	"es": {
		MsgOK:              "Aceptar",
		MsgCancel:          "Cancelar",
		MsgBoxOptions:      "Opciones de diálogo:",
		MsgOptions:         "Opciones:",
		MsgListThemes:      "mostrar los temas disponibles",
		MsgPrintHelp:       "mostrar este mensaje",
		MsgPrintVer:        "mostrar información de la versión",
		MsgListLangs:       "mostrar los idiomas disponibles",
		MsgInvalidNum:      "Número no válido: %s",
		MsgMissingArgs:     "¡Faltan argumentos!",
		MsgMissingArg:      "Faltan argumentos",
		MsgMissingVal:      "Falta el valor de %s",
		MsgMenuBroken:      "¡Elemento de menú incompleto!",
		MsgListBroken:      "¡Elemento de lista incompleto!",
		MsgWindowSmall:     "¡La ventana es demasiado pequeña!",
		MsgNoStdin:         "¡No se puede leer stdin!",
		MsgNoPipe:          "¡No se está ejecutando con una tubería!",
		MsgNotNumber:       "¡No es un número!",
		MsgUnknownArg:      "Argumento desconocido: %s",
		MsgReport:          "Si crees que algo va mal, informa aquí:",
		MsgModernTUI:       "#La TUI moderna",
		MsgMITLicense:      "Licenciado bajo la licencia MIT",
		MsgPoweredBy:       "Impulsado por Bubble Tea",
		MsgHelpBgcolor:     "color de fondo",
		MsgHelpBoxcolor:    "color de la ventana y el borde",
		MsgHelpCursorcolor: "color de selección",
		MsgHelpBorder:      "estilo del borde",
		MsgHelpTitle:       "título de la ventana",
		MsgHelpTheme:       "nombre del tema",
		MsgHelpLang:        "idioma de la interfaz",
	},
	"fr": {
		MsgOK:              "OK",
		MsgCancel:          "Annuler",
		MsgBoxOptions:      "Options de boîte :",
		MsgOptions:         "Options :",
		MsgListThemes:      "afficher les thèmes disponibles",
		MsgPrintHelp:       "afficher ce message",
		MsgPrintVer:        "afficher les informations de version",
		MsgListLangs:       "afficher les langues disponibles",
		MsgInvalidNum:      "Nombre invalide : %s",
		MsgMissingArgs:     "Arguments manquants !",
		MsgMissingArg:      "Arguments manquants",
		MsgMissingVal:      "Valeur manquante pour %s",
		MsgMenuBroken:      "Élément de menu incomplet !",
		MsgListBroken:      "Élément de liste incomplet !",
		MsgWindowSmall:     "Fenêtre trop petite !",
		MsgNoStdin:         "Impossible de lire stdin !",
		MsgNoPipe:          "N'est pas exécuté via un tube !",
		MsgNotNumber:       "Ce n'est pas un nombre !",
		MsgUnknownArg:      "Argument inconnu : %s",
		MsgReport:          "Si vous pensez qu'il y a un problème, signalez-le ici :",
		MsgModernTUI:       "#La TUI moderne",
		MsgMITLicense:      "Sous licence MIT",
		MsgPoweredBy:       "Propulsé par Bubble Tea",
		MsgHelpBgcolor:     "couleur de fond",
		MsgHelpBoxcolor:    "couleur de la boîte et de la bordure",
		MsgHelpCursorcolor: "couleur de sélection",
		MsgHelpBorder:      "style de bordure",
		MsgHelpTitle:       "titre de la boîte",
		MsgHelpTheme:       "nom du thème",
		MsgHelpLang:        "langue de l'interface",
	},
	"ja": {
		MsgOK:              "OK",
		MsgCancel:          "キャンセル",
		MsgBoxOptions:      "ボックスオプション:",
		MsgOptions:         "オプション:",
		MsgListThemes:      "利用可能なテーマを表示",
		MsgPrintHelp:       "このヘルプを表示",
		MsgPrintVer:        "バージョン情報を表示",
		MsgListLangs:       "利用可能な言語を表示",
		MsgInvalidNum:      "無効な数値: %s",
		MsgMissingArgs:     "引数が足りません！",
		MsgMissingArg:      "引数が足りません",
		MsgMissingVal:      "%s の値がありません",
		MsgMenuBroken:      "メニュー項目が不完全です！",
		MsgListBroken:      "リスト項目が不完全です！",
		MsgWindowSmall:     "ウィンドウが小さすぎます！",
		MsgNoStdin:         "標準入力を読み取れません！",
		MsgNoPipe:          "パイプ経由で実行されていません！",
		MsgNotNumber:       "数値ではありません！",
		MsgUnknownArg:      "不明な引数: %s",
		MsgReport:          "問題があると思われる場合は、こちらで報告してください:",
		MsgModernTUI:       "#モダンなTUI",
		MsgMITLicense:      "MITライセンスで提供",
		MsgPoweredBy:       "Bubble Tea 搭載",
		MsgHelpBgcolor:     "背景色",
		MsgHelpBoxcolor:    "ボックスと枠の色",
		MsgHelpCursorcolor: "選択色",
		MsgHelpBorder:      "枠のスタイル",
		MsgHelpTitle:       "ボックスのタイトル",
		MsgHelpTheme:       "テーマ名",
		MsgHelpLang:        "表示言語",
	},
	"zh_CN": {
		MsgOK:              "确定",
		MsgCancel:          "取消",
		MsgBoxOptions:      "对话框选项：",
		MsgOptions:         "选项：",
		MsgListThemes:      "显示可用主题",
		MsgPrintHelp:       "显示此帮助信息",
		MsgPrintVer:        "显示版本信息",
		MsgListLangs:       "显示可用语言",
		MsgInvalidNum:      "无效数字：%s",
		MsgMissingArgs:     "缺少参数！",
		MsgMissingArg:      "缺少参数",
		MsgMissingVal:      "%s 缺少值",
		MsgMenuBroken:      "菜单项不完整！",
		MsgListBroken:      "列表项不完整！",
		MsgWindowSmall:     "窗口太小！",
		MsgNoStdin:         "无法读取标准输入！",
		MsgNoPipe:          "未通过管道运行！",
		MsgNotNumber:       "不是数字！",
		MsgUnknownArg:      "未知参数：%s",
		MsgReport:          "如果认为有问题，请在此报告：",
		MsgModernTUI:       "#遇见现代 TUI",
		MsgMITLicense:      "基于 MIT 许可证授权",
		MsgPoweredBy:       "由 Bubble Tea 提供支持",
		MsgHelpBgcolor:     "背景颜色",
		MsgHelpBoxcolor:    "窗口和边框颜色",
		MsgHelpCursorcolor: "选中项颜色",
		MsgHelpBorder:      "边框样式",
		MsgHelpTitle:       "窗口标题",
		MsgHelpTheme:       "主题名称",
		MsgHelpLang:        "界面语言",
	},
	"zh_TW": {
		MsgOK:              "確定",
		MsgCancel:          "取消",
		MsgBoxOptions:      "對話框選項：",
		MsgOptions:         "選項：",
		MsgListThemes:      "顯示可用主題",
		MsgPrintHelp:       "顯示此說明訊息",
		MsgPrintVer:        "顯示版本資訊",
		MsgListLangs:       "顯示可用語言",
		MsgInvalidNum:      "無效數字：%s",
		MsgMissingArgs:     "缺少參數！",
		MsgMissingArg:      "缺少參數",
		MsgMissingVal:      "%s 缺少值",
		MsgMenuBroken:      "選單項目不完整！",
		MsgListBroken:      "清單項目不完整！",
		MsgWindowSmall:     "視窗太小！",
		MsgNoStdin:         "無法讀取標準輸入！",
		MsgNoPipe:          "未透過管道執行！",
		MsgNotNumber:       "不是數字！",
		MsgUnknownArg:      "未知參數：%s",
		MsgReport:          "如果認為有問題，請在此回報：",
		MsgModernTUI:       "#遇見現代 TUI",
		MsgMITLicense:      "依 MIT 授權條款發布",
		MsgPoweredBy:       "由 Bubble Tea 強力驅動",
		MsgHelpBgcolor:     "背景顏色",
		MsgHelpBoxcolor:    "視窗與邊框顏色",
		MsgHelpCursorcolor: "選取項目顏色",
		MsgHelpBorder:      "邊框樣式",
		MsgHelpTitle:       "視窗標題",
		MsgHelpTheme:       "主題名稱",
		MsgHelpLang:        "介面語言",
	},
}

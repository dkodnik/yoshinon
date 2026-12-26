package error

import (
	"fmt"
	"io"
	"os"

	i18n "yoshinon/i18n"
	"yoshinon/internal/ansi"
)

// Fprint writes an error message and the report footer to w.
func Fprint(w io.Writer, msg string) {
	errStyle, catStyle, linkStyle, reset := "\033[31m", "\033[1;38;2;254;228;208m", "\033[4;1;38;2;254;228;208m", "\033[0m"
	if ansi.Disabled() {
		errStyle, catStyle, linkStyle, reset = "", "", "", ""
	}
	fmt.Fprintf(w, "%s%s%s\n", errStyle, msg, reset)
	// A very cute catgirl nya~~
	for _, line := range []string{
		"  .^.   .^.",
		"  /⋀\\_ﾉ_/⋀\\",
		" /ﾉｿﾉ\\ﾉｿ丶)|",
		" ﾙﾘﾘ >  x )ﾘ",
		"ﾉノ㇏  ^ ﾉ|ﾉ",
		"      ⠁⠁",
		i18n.T(i18n.MsgReport),
	} {
		fmt.Fprintf(w, "%s%s%s\n", catStyle, line, reset)
	}
	fmt.Fprintf(w, "%s%s%s\n", linkStyle, "https://github.com/dkodnik/yoshinon/issues", reset)
}

// Error writes an error message and terminates the process with status 1.
func Error(msg string) {
	Fprint(os.Stderr, msg)
	os.Exit(1)
}

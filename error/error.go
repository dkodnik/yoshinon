package error

import (
	"fmt"
	"io"
	"os"

	i18n "yoshinon/i18n"
)

// Fprint writes an error message and the report footer to w.
func Fprint(w io.Writer, msg string) {
	fmt.Fprintf(w, "\033[31m%s\033[0m\n", msg)
	// A very cute catgirl nya~~
	fmt.Fprintf(w, "\033[1;38;2;254;228;208m%s\033[0m\n", "  .^.   .^.")
	fmt.Fprintf(w, "\033[1;38;2;254;228;208m%s\033[0m\n", "  /⋀\\_ﾉ_/⋀\\")
	fmt.Fprintf(w, "\033[1;38;2;254;228;208m%s\033[0m\n", " /ﾉｿﾉ\\ﾉｿ丶)|")
	fmt.Fprintf(w, "\033[1;38;2;254;228;208m%s\033[0m\n", " ﾙﾘﾘ >  x )ﾘ")
	fmt.Fprintf(w, "\033[1;38;2;254;228;208m%s\033[0m\n", "ﾉノ㇏  ^ ﾉ|ﾉ")
	fmt.Fprintf(w, "\033[1;38;2;254;228;208m%s\033[0m\n", "      ⠁⠁")
	fmt.Fprintf(w, "\033[1;38;2;254;228;208m%s\033[0m\n", i18n.T(i18n.MsgReport))
	fmt.Fprintf(w, "\033[4;1;38;2;254;228;208m%s\033[0m\n", "https://github.com/Moe-hacker/yoshinon/issues")
}

// Error writes an error message and terminates the process with status 1.
func Error(msg string) {
	Fprint(os.Stderr, msg)
	os.Exit(1)
}

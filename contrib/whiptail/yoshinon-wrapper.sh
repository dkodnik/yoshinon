#!/usr/bin/env bash
# yoshinon-wrapper - dialog/whiptail compatibility shim for yoshinon.
#
# Compatibility notes:
#  * dialog/whiptail accept global options (e.g. --title) BEFORE the box type;
#    yoshinon wants the box type first.  We reorder arguments.
#  * dialog/whiptail write the RESULT to stderr (hence the classic
#        3>&1 1>&2 2>&3
#    fd-swap idiom), while yoshinon writes the result to stdout.
#    By default we swap stdout/stderr around yoshinon, so legacy scripts work.
#  * --output-fd N / --stdout are honoured.
#  * --separate-output for checklists is emulated.
#  * --infobox is non-blocking here (yoshinon has no infobox).
#  * --gauge input is paced and terminated with 100, so fast producers and
#    pipes that close early do not hang/error.
#  * --theme and YOSHINON_THEME select a theme for all calls made through the
#    wrapper.  Box-specific color flags still win over theme values.
#  * --lang/--language, --i18n-dir, --i18n-domain, --no-i18n and --list-langs
#    are passed through to yoshinon.  YOSHINON_LANG and the usual locale
#    variables work without wrapper changes.
#
# Override the binary with YOSHINON=/path/to/yoshinon if needed.
set -u

YOSHINON="${YOSHINON:-yoshinon}"

# command -v resolves both names from PATH and absolute paths.
YOSHINON=$(command -v "$YOSHINON" 2>/dev/null) || {
    echo "yoshinon-wrapper: yoshinon not found (set YOSHINON=/path/to/yoshinon)" >&2
    exit 127
}
[ -x "$YOSHINON" ] || { echo "yoshinon-wrapper: $YOSHINON not found" >&2; exit 127; }

BOXES=(--msgbox --yesno --infobox --inputbox --passwordbox --menu --checklist --radiolist --gauge)

is_box() {
    local b
    for b in "${BOXES[@]}"; do
        [ "$1" = "$b" ] && return 0
    done
    return 1
}

# Prefer the controlling terminal for the UI (like whiptail/dialog do), so
# redirections of stdout/stderr by the calling script do not break rendering.
tty_fd=""
if { exec 9>/dev/tty; } 2>/dev/null; then
    tty_fd=9
fi

args=("$@")
n=${#args[@]}
box=""
opts=()
pos=()
output_fd=""
separate_output=0
i=0

while (( i < n )); do
    a=${args[i]}
    if [ -z "$box" ] && is_box "$a"; then
        box=$a
        ((i++))
        continue
    fi
    case "$a" in
        # Options yoshinon supports and that take a value: keep as-is.
        --title|--bgcolor|--boxcolor|--cursorcolor|--border|--theme|\
        --lang|--language|--i18n-dir|--i18n-domain)
            if (( i + 1 < n )); then
                opts+=("$a" "${args[i+1]}")
                ((i += 2))
            else
                ((i++))
            fi
            ;;
        # Result destination options.
        --output-fd)
            if (( i + 1 < n )); then
                output_fd=${args[i+1]}
                ((i += 2))
            else
                ((i++))
            fi
            ;;
        --stdout)
            output_fd=1
            ((i++))
            ;;
        --separate-output)
            separate_output=1
            ((i++))
            ;;
        --no-i18n|--list-langs)
            opts+=("$a")
            ((i++))
            ;;
        # --lang=CODE and similar already-joined options.
        --theme=*|--lang=*|--language=*|--i18n-dir=*|--i18n-domain=*)
            opts+=("$a")
            ((i++))
            ;;
        # dialog/whiptail options taking a value that yoshinon lacks: drop both.
        --backtitle|--cancel-button|--ok-button|--fb|--aspect|--sleep|--timeout|\
        --begin|--default-item|--input-fd|--tab-len|--max-input|\
        --help-label|--date-format|--time-format|--output-separator|\
        --column-separator)
            ((i += 2))
            ;;
        # Any other long option: unsupported switch, drop it.
        --*)
            ((i++))
            ;;
        # Positional argument (message, sizes, tags, items, ...): keep.
        *)
            pos+=("$a")
            ((i++))
            ;;
    esac
done

if [ -z "$box" ]; then
    # No box found: let yoshinon print its help/version/error.
    exec "$YOSHINON" "$@"
fi

# whiptail/dialog accept lowercase status for checklist/radiolist.
# Layout: text height width listheight [tag item status]...
if [ "$box" = "--checklist" ] || [ "$box" = "--radiolist" ]; then
    for (( j = 6; j < ${#pos[@]}; j += 3 )); do
        case "${pos[j]}" in
            [Oo][Nn]) pos[j]=ON ;;
            [Oo][Ff][Ff]) pos[j]=OFF ;;
        esac
    done
fi

# yoshinon has no --infobox.  Show the text without blocking.
if [ "$box" = "--infobox" ]; then
    msg=${pos[0]:-}
    if [ -n "$tty_fd" ]; then
        printf '%s\n' "$msg" >&"$tty_fd"
    else
        printf '%s\n' "$msg" >&2
    fi
    exit 0
fi

# --separate-output: one unquoted tag per line.
if [ "$separate_output" = 1 ] && [ "$box" = "--checklist" ]; then
    tmp=$(mktemp) || exit 1
    if [ -n "$output_fd" ]; then
        # UI to the terminal, raw result to a temp file.
        if [ -n "$tty_fd" ]; then
            "$YOSHINON" "$box" "${opts[@]}" "${pos[@]}" >"$tmp" 2>&"$tty_fd"
        else
            "$YOSHINON" "$box" "${opts[@]}" "${pos[@]}" >"$tmp"
        fi
        rc=$?
        if [ "$rc" -eq 0 ]; then
            xargs -r -n1 printf '%s\n' <"$tmp" >&"$output_fd"
        fi
    else
        # UI to the terminal, raw result to a temp file; print the separated
        # result to stderr (where whiptail puts it).
        if [ -n "$tty_fd" ]; then
            "$YOSHINON" "$box" "${opts[@]}" "${pos[@]}" >"$tmp" 2>&"$tty_fd"
        else
            "$YOSHINON" "$box" "${opts[@]}" "${pos[@]}" 3>&1 1>"$tmp" 2>&3
        fi
        rc=$?
        if [ "$rc" -eq 0 ]; then
            xargs -r -n1 printf '%s\n' <"$tmp" >&2
        fi
    fi
    rm -f "$tmp"
    exit "$rc"
fi

# --gauge: feed lines slowly (yoshinon uses a fresh buffered reader per line)
# and make sure the stream ends with 100 so it exits successfully.
if [ "$box" = "--gauge" ]; then
    if [ -n "$tty_fd" ]; then
        exec "$YOSHINON" "$box" "${opts[@]}" "${pos[@]}" 2>&"$tty_fd" \
            < <(while IFS= read -r line; do printf '%s\n' "$line"; sleep 0.02; done; printf '100\n')
    else
        exec "$YOSHINON" "$box" "${opts[@]}" "${pos[@]}" \
            < <(while IFS= read -r line; do printf '%s\n' "$line"; sleep 0.02; done; printf '100\n')
    fi
fi

# Default: emit the result on stderr like whiptail/dialog do.
if [ -n "$output_fd" ]; then
    if [ -n "$tty_fd" ]; then
        exec "$YOSHINON" "$box" "${opts[@]}" "${pos[@]}" 1>&"$output_fd" 2>&"$tty_fd"
    else
        exec "$YOSHINON" "$box" "${opts[@]}" "${pos[@]}" 1>&"$output_fd"
    fi
fi

if [ -n "$tty_fd" ]; then
    exec "$YOSHINON" "$box" "${opts[@]}" "${pos[@]}" 1>&2 2>&"$tty_fd"
fi

exec "$YOSHINON" "$box" "${opts[@]}" "${pos[@]}" 3>&1 1>&2 2>&3

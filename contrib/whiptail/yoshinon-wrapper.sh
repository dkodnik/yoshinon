#!/usr/bin/env bash
# yoshinon-wrapper - dialog/whiptail compatibility shim for yoshinon.
#
# Compatibility notes:
#  * dialog/whiptail accept global options (e.g. --title) BEFORE the box type;
#    yoshinon wants the box type first.  We reorder arguments, per widget in a
#    chain.
#  * dialog/whiptail write the RESULT to stderr (hence the classic
#        3>&1 1>&2 2>&3
#    fd-swap idiom), while yoshinon writes the result to stdout.
#    By default we swap stdout/stderr around yoshinon, so legacy scripts work.
#  * --output-fd N / --stdout are honoured.
#  * Compatibility options such as --defaultno, --no-cancel, custom button
#    labels, --default-button, --nook/--no-ok, --extra-button/--extra-label,
#    --help-button/--help-label,
#    --item-help, --help-tags, --help-status, --no-items/--noitem,
#    --no-tags/--notags, --default-item, --visit-items, --column-separator,
#    --tab-correct, --tab-len, --input-fd, --no-mouse, --max-input,
#    --timeout, --date-format, --time-format, --scrolltext, --scrollbar and
#    result formatting options
#    (--separate-output, --output-separator, --quoted, ...) are forwarded
#    natively to yoshinon.
#  * --scrollbar draws a non-interactive right-margin scrollbar on overflowing
#    scrollable boxes; --tab-correct/--tab-len and --no-mouse are forwarded.
#  * List navigation keys (Home/End/PageUp/PageDown and first-letter shortcuts)
#    are not translated and reach yoshinon unchanged for menu/checklist/radiolist.
#  * Stage 2 boxes (--textbox, --form, --fselect, --dselect, --calendar,
#    --timebox, --pause, --progressbox) are forwarded to yoshinon.
#  * --infobox is non-blocking here (yoshinon has no infobox).
#  * --gauge input is paced and terminated with 100, so fast producers and
#    pipes that close early do not hang/error.
#  * --theme and YOSHINON_THEME select a theme for all calls made through the
#    wrapper.  Box-specific color flags still win over theme values.
#  * --lang/--language, --i18n-dir, --i18n-domain, --no-i18n and --list-langs
#    are passed through to yoshinon.  YOSHINON_LANG and the usual locale
#    variables work without wrapper changes.
#  * --and-widget is forwarded so chained widgets can run in one invocation.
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

BOXES=(--msgbox --yesno --infobox --inputbox --passwordbox --menu --checklist --radiolist --gauge --textbox --form --fselect --dselect --calendar --timebox --pause --progressbox)

is_box() {
    local b
    for b in "${BOXES[@]}"; do
        [ "$1" = "$b" ] && return 0
    done
    return 1
}

min_positional() {
    case "$1" in
        --progressbox) echo 2 ;;
        --menu|--checklist|--radiolist|--form|--pause) echo 4 ;;
        *) echo 3 ;;
    esac
}

# Prefer the controlling terminal for the UI (like whiptail/dialog do), so
# redirections of stdout/stderr by the calling script do not break rendering.
tty_fd=""
if { exec 9>/dev/tty; } 2>/dev/null; then
    tty_fd=9
fi

args=("$@")
n=${#args[@]}
output_fd=""
has_output_fd=0

# Parsed widgets are emitted into out as "box options... positionals...".
out=()
seg_boxes=()
seg_first_pos=()

have_box=0
cur_box=""
cur_and=0
cur_min=0
cur_opts=()
cur_pos=()
pending_opts=()
pending_pos=()
next_and=0

append_widget() {
    if [ "$cur_box" = "--checklist" ] || [ "$cur_box" = "--radiolist" ]; then
        local j step=3 status_offset=2 opt has_item_help=0 has_no_items=0 has_no_tags=0
        for opt in "${cur_opts[@]}"; do
            case "$opt" in
                --item-help) has_item_help=1 ;;
                --no-items|--noitem) has_no_items=1 ;;
                --no-tags|--notags) has_no_tags=1 ;;
            esac
        done
        # --no-items is ignored when --no-tags is also present, as in dialog.
        if [ "$has_no_items" = 1 ] && [ "$has_no_tags" = 0 ]; then
            step=2
            status_offset=1
        fi
        step=$((step + has_item_help))
        for (( j = 4 + status_offset; j < ${#cur_pos[@]}; j += step )); do
            case "${cur_pos[j]}" in
                [Oo][Nn]) cur_pos[j]=ON ;;
                [Oo][Ff][Ff]) cur_pos[j]=OFF ;;
            esac
        done
    fi
    if [ "$cur_and" = 1 ]; then
        out+=(--and-widget)
    fi
    out+=("$cur_box")
    if [ "${#cur_opts[@]}" -gt 0 ]; then
        out+=("${cur_opts[@]}")
    fi
    if [ "${#cur_pos[@]}" -gt 0 ]; then
        out+=("${cur_pos[@]}")
    fi
    seg_boxes+=("$cur_box")
    local first=""
    if [ "${#cur_pos[@]}" -gt 0 ]; then
        first=${cur_pos[0]}
    fi
    seg_first_pos+=("$first")
}

add_option_tokens() {
    # Options directly after a box (before its positional arguments) belong
    # to that box.  Options after complete positionals are buffered for the
    # next widget, unless the command ends first (then they stay on the last
    # widget, preserving legacy anywhere-on-the-command-line behavior).
    if [ "$have_box" = 1 ] && [ "${#cur_pos[@]}" -lt "$cur_min" ]; then
        cur_opts+=("$@")
    else
        pending_opts+=("$@")
    fi
}

i=0
while (( i < n )); do
    a=${args[i]}
    if [ "$a" = "--and-widget" ]; then
        if [ "$have_box" = 1 ]; then
            if [ "${#pending_opts[@]}" -gt 0 ]; then
                cur_opts+=("${pending_opts[@]}")
                pending_opts=()
            fi
            append_widget
            have_box=0
            cur_box=""
            cur_and=0
            cur_min=0
            cur_opts=()
            cur_pos=()
        fi
        next_and=1
        ((i++))
        continue
    fi
    if is_box "$a"; then
        if [ "$have_box" = 1 ]; then
            append_widget
            cur_box=""
            cur_and=0
            cur_min=0
            cur_opts=()
            cur_pos=()
        fi
        cur_box=$a
        cur_and=$next_and
        next_and=0
        cur_min=$(min_positional "$a")
        if [ "${#pending_opts[@]}" -gt 0 ]; then
            cur_opts+=("${pending_opts[@]}")
            pending_opts=()
        fi
        if [ "${#pending_pos[@]}" -gt 0 ]; then
            cur_pos+=("${pending_pos[@]}")
            pending_pos=()
        fi
        have_box=1
        ((i++))
        continue
    fi
    item=()
    is_option=0
    case "$a" in
        # Options yoshinon supports and that take a value: keep as-is.
        --title|--bgcolor|--boxcolor|--cursorcolor|--border|--theme|\
        --lang|--language|--i18n-dir|--i18n-domain|\
        --ok-label|--ok-button|--cancel-label|--cancel-button|\
        --yes-label|--yes-button|--no-label|--no-button|\
        --default-button|--extra-label|--help-label|\
        --default-item|--column-separator|--tab-len|--input-fd|--max-input|--timeout|\
        --date-format|--time-format|\
        --output-separator|--separator|--separate-widget)
            if (( i + 1 < n )); then
                item=("$a" "${args[i+1]}")
                ((i += 2))
            else
                ((i++))
            fi
            is_option=1
            ;;
        # Result destination options are forwarded and also used to route
        # the compatibility wrapper's stdout/stderr swap.
        --output-fd)
            if (( i + 1 < n )); then
                output_fd=${args[i+1]}
                has_output_fd=1
                item=("$a" "$output_fd")
                ((i += 2))
            else
                ((i++))
            fi
            is_option=1
            ;;
        --stdout)
            output_fd=1
            has_output_fd=1
            item=("$a")
            ((i++))
            is_option=1
            ;;
        --defaultno|--no-cancel|--nocancel|--nook|--no-ok|\
        --no-items|--noitem|--no-tags|--notags|--visit-items|--tab-correct|\
        --extra-button|--help-button|--item-help|\
        --help-tags|--help-status|\
        --separate-output|--quoted|--single-quoted|--no-i18n|--list-langs|--scrolltext|\
        --no-mouse|--scrollbar)
            item=("$a")
            ((i++))
            is_option=1
            ;;
        # --lang=CODE and similar already-joined options.
        --theme=*|--lang=*|--language=*|--i18n-dir=*|--i18n-domain=*)
            item=("$a")
            ((i++))
            is_option=1
            ;;
        # dialog/whiptail options taking a value that yoshinon lacks: drop both.
        --backtitle|--fb|--aspect|--sleep|--begin)
            if (( i + 1 < n )); then
                ((i += 2))
            else
                ((i++))
            fi
            is_option=1
            ;;
        # Any other long option: unsupported switch, drop it.
        --*)
            ((i++))
            is_option=1
            ;;
        # Positional argument (message, sizes, tags, items, ...): keep.
        *)
            ((i++))
            is_option=0
            ;;
    esac
    if [ "$is_option" = 1 ]; then
        if [ "${#item[@]}" -gt 0 ]; then
            add_option_tokens "${item[@]}"
        fi
    else
        if [ "$have_box" = 1 ]; then
            cur_pos+=("$a")
        else
            pending_pos+=("$a")
        fi
    fi
done

if [ "$have_box" = 1 ]; then
    if [ "${#pending_opts[@]}" -gt 0 ]; then
        cur_opts+=("${pending_opts[@]}")
        pending_opts=()
    fi
    append_widget
    have_box=0
fi

if [ "${#seg_boxes[@]}" -eq 0 ]; then
    # No box found: let yoshinon print its help/version/error.
    exec "$YOSHINON" "$@"
fi

if [ "$next_and" = 1 ]; then
    out+=(--and-widget)
fi

box_count=${#seg_boxes[@]}
first_box=${seg_boxes[0]}

# yoshinon has no --infobox.  Show the text without blocking.
if [ "$box_count" -eq 1 ] && [ "$first_box" = "--infobox" ]; then
    msg=${seg_first_pos[0]:-}
    if [ -n "$tty_fd" ]; then
        printf '%s\n' "$msg" >&"$tty_fd"
    else
        printf '%s\n' "$msg" >&2
    fi
    exit 0
fi

# --gauge: feed lines slowly (yoshinon uses a fresh buffered reader per line)
# and make sure the stream ends with 100 so it exits successfully.
if [ "$box_count" -eq 1 ] && [ "$first_box" = "--gauge" ]; then
    if [ -n "$tty_fd" ]; then
        exec "$YOSHINON" "${out[@]}" 2>&"$tty_fd" \
            < <(while IFS= read -r line; do printf '%s\n' "$line"; sleep 0.02; done; printf '100\n')
    else
        exec "$YOSHINON" "${out[@]}" \
            < <(while IFS= read -r line; do printf '%s\n' "$line"; sleep 0.02; done; printf '100\n')
    fi
fi

# Default: emit the result on stderr like whiptail/dialog do.
if [ "$has_output_fd" = 1 ]; then
    if [ -n "$tty_fd" ]; then
        exec "$YOSHINON" "${out[@]}" 1>&"$output_fd" 2>&"$tty_fd"
    else
        exec "$YOSHINON" "${out[@]}" 1>&"$output_fd"
    fi
fi

if [ -n "$tty_fd" ]; then
    exec "$YOSHINON" "${out[@]}" 1>&2 2>&"$tty_fd"
fi

exec "$YOSHINON" "${out[@]}" 3>&1 1>&2 2>&3

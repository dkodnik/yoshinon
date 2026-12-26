# bash completion for yoshinon
# Install as /usr/share/bash-completion/completions/yoshinon (or source it).

_yoshinon() {
    local cur prev cword i box=""
    cword=${COMP_CWORD:-0}
    cur="${COMP_WORDS[cword]:-}"
    prev=""
    if (( cword > 0 )); then
        prev="${COMP_WORDS[cword - 1]:-}"
    fi

    local boxes="--msgbox --yesno --infobox --inputbox --passwordbox --menu --checklist --radiolist --gauge --textbox --scrolltext --form --fselect --dselect --calendar --timebox --pause --progressbox"
    local options="--bgcolor --boxcolor --cursorcolor --border --title --theme --lang --language --i18n-dir --i18n-domain --no-i18n --ok-label --cancel-label --yes-label --no-label --extra-button --extra-label --help-button --help-label --item-help --help-tags --help-status --no-items --noitem --no-tags --notags --defaultno --default-button --no-cancel --nocancel --nook --no-ok --default-item --visit-items --column-separator --tab-correct --tab-len --max-input --timeout --date-format --time-format --separate-output --output-separator --separator --separate-widget --and-widget --quoted --single-quoted --input-fd --no-mouse --scrollbar --output-fd --stdout --list-themes --list-langs --help --version -h -v -V --ok-button --cancel-button --yes-button --no-button"

    case "$prev" in
        --border)
            COMPREPLY=( $(compgen -W "rounded normal thick double hidden" -- "$cur") )
            return
            ;;
        --theme)
            COMPREPLY=( $(compgen -W "default dark light hacker" -- "$cur") )
            return
            ;;
        --lang|--language)
            COMPREPLY=( $(compgen -W "en ru zh_CN zh_TW ja de it es fr" -- "$cur") )
            return
            ;;
        --default-button)
            COMPREPLY=( $(compgen -W "ok yes no cancel help extra" -- "$cur") )
            return
            ;;
        --i18n-dir)
            COMPREPLY=( $(compgen -d -- "$cur") )
            return
            ;;
        --bgcolor|--boxcolor|--cursorcolor|--title|\
        --ok-label|--cancel-label|--yes-label|--no-label|\
        --extra-label|--help-label|--default-item|--column-separator|\
        --tab-len|--max-input|--timeout|--date-format|--time-format|\
        --output-separator|--separator|--separate-widget|\
        --input-fd|--output-fd|--ok-button|--cancel-button|\
        --yes-button|--no-button|--i18n-domain)
            COMPREPLY=()
            return
            ;;
    esac

    for ((i = 1; i < cword; i++)); do
        case "${COMP_WORDS[i]}" in
            --msgbox|--yesno|--infobox|--inputbox|--passwordbox|\
            --menu|--checklist|--radiolist|--gauge|--textbox|--scrolltext|\
            --form|--fselect|--dselect|--calendar|--timebox|--pause|--progressbox)
                box="${COMP_WORDS[i]}"
                break
                ;;
        esac
    done

    if [[ "$cur" == -* ]]; then
        COMPREPLY=( $(compgen -W "$boxes $options" -- "$cur") )
        return
    fi

    case "$box" in
        --textbox|--scrolltext|--fselect)
            COMPREPLY=( $(compgen -f -- "$cur") )
            ;;
        --dselect)
            COMPREPLY=( $(compgen -d -- "$cur") )
            ;;
        *)
            COMPREPLY=()
            ;;
    esac
}

complete -F _yoshinon yoshinon

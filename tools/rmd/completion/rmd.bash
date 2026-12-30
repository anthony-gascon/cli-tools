_rmd_completions() {
    local cur prev opts
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"

    opts="-d --duplicates --name --min-size --max-size --move --exclude -l --list -h --help"

    case "$prev" in
        --move|--exclude)
            COMPREPLY=( $(compgen -d -- "$cur") )
            return 0
            ;;
        --min-size|--max-size)
            if [[ -z "$cur" ]]; then
                COMPREPLY=( $(compgen -W "100b 1k 10k 100k 1M 10M 100M 1G" -- "$cur") )
            elif [[ "$cur" =~ ^[0-9]+([.][0-9]+)?$ ]]; then
                COMPREPLY=( $(compgen -W "${cur}b ${cur}k ${cur}M ${cur}G" -- "$cur") )
            fi
            return 0
            ;;
        --name)
            if [[ -z "$cur" ]]; then
                COMPREPLY=( $(compgen -W "'*.mp4' '*.jpg' '*.webp' '*.png' '*.tmp'" -- "$cur") )
            fi
            return 0
            ;;
    esac

    if [[ "$cur" == -* || -z "$cur" ]]; then
        COMPREPLY=( $(compgen -W "$opts" -- "$cur") )
        return 0
    fi
}

complete -F _rmd_completions rmd

#compdef rmd

_rmd() {
    _arguments \
        '(-d --duplicates)'{-d,--duplicates}'[Enable duplicate search mode]' \
        '--name[Filter files by wildcard]:pattern:('\''*.mp4'\'' '\''*.jpg'\'' '\''*.webp'\'' '\''*.png'\'' '\''*.tmp'\'')' \
        '--min-size[Minimum file size]:size:(100b 1k 10k 100k 1M 10M 100M 1G)' \
        '--max-size[Maximum file size]:size:(100b 1k 10k 100k 1M 10M 100M 1G)' \
        '--move[Move files to target directory]:directory:_directories' \
        '--exclude[Exclude directory from scan]:directory:_directories' \
        '(-l --list)'{-l,--list}'[List results only]' \
        '(-h --help)'{-h,--help}'[Show help message]'
}

_rmd "$@"

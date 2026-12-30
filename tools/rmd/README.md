# `rmd` — Parallel Duplicate Finder & Bulk File Manager

[← Back to CLI Tools](../../README.md)

`rmd` recursively scans directories to find exact binary duplicates using parallel SHA-256 hashing, or filters files by wildcard pattern and byte size to safely delete or move them with interactive confirmation.

## Key Features
- **High-speed parallel deduplication (`-d`)**: Pre-groups files by exact byte size in memory to skip unique files immediately, then computes SHA-256 hashes across all available CPU cores, keeping the newest file.
- **0-byte cleanup**: Automatically flags groups of empty (`0 B`) files for complete removal without leaving a residual empty file behind.
- **Flexible filtering**: Filter by wildcard (`--name`), minimum size (`--min-size`), and maximum size (`--max-size`) with `b`, `k`, `m`, and `g` units (case-insensitive, supports decimals like `1.5G`).
- **Directory exclusions (`--exclude`)**: Skip specific directory names (e.g., `.git`, `node_modules`) or paths during recursive scans, supporting comma-separated lists or repeated flags.
- **Dynamic output formatting**: Automatically formats file sizes and recoverable space in the unit specified in your size filter (`B`, `KB`, `MB`, or `GB`).
- **Safe workflow**: Interactive confirmation before deleting or moving (`--move`), plus read-only preview mode (`-l`) and grouped short flags (`-dl`).
- **Auto-localized**: Automatically detects system locale (`LC_ALL`, `LC_MESSAGES`, `LANG`) for English (`en`) and Spanish (`es`), defaulting to English.

## Options

| Flag | Description |
| :--- | :--- |
| `-d`, `--duplicates` | Enable duplicate search mode (keeps the most recently modified file). |
| `--name <pattern>` | Filter files using wildcards (e.g., `'*.mp4'`, `'*_vid.*'`). Always quote wildcards in the shell. |
| `--min-size <size>` | Minimum file size, inclusive (e.g., `10b`, `500k`, `10M`, `1.5G`). |
| `--max-size <size>` | Maximum file size, inclusive (e.g., `100b`, `10k`, `50M`, `2G`). |
| `--move <dir>` | Move matched or duplicate files to `<dir>` instead of deleting them (excludes `<dir>` from the scan). |
| `--exclude <dir>` | Exclude a directory name or path from the scan. Can be used multiple times or as a comma-separated list. |
| `-l`, `--list` | Read-only mode: list results without modifying files or prompting for confirmation. |
| `-h`, `--help` | Show help message and exit. |

## Usage Examples

```bash
# Preview duplicate files (green = keep, red = delete)
rmd -dl

# Find and delete older duplicate files interactively
rmd -d

# Find duplicates while excluding specific folders
rmd -dl --exclude .git,node_modules --exclude ./backups

# Find duplicates larger than 10 MB and move them to a backup folder
rmd -d --min-size 10M --move ./duplicates_backup

# List all files smaller than 1 KB (output formatted in KB)
rmd -l --max-size 1k

# Delete all files matching a wildcard pattern
rmd --name '*.tmp'

# Move all .mp4 files to a specific directory
rmd --name '*.mp4' --move ./videos
```

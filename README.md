# CLI Tools

A collection of fast, lightweight, zero-dependency cross-platform command-line utilities written in Go, distributed as an all-in-one self-extracting installer bundle.

## Included Tools

| Tool | Description | Documentation |
| :--- | :--- | :--- |
| **`rmd`** | Parallel SHA-256 duplicate finder and wildcard/size bulk file manager. | [Read docs →](tools/rmd/README.md) |

---

## Installation (Prebuilt Releases)

Download the archive for your operating system and architecture from the [Releases](https://github.com) page, extract it, and run the installer.

The installer unpacks all bundled tools, sets up native shell autocompletion (**Bash** on Linux, **Zsh** on macOS, **PowerShell** on Windows), and copies itself to your binary folder for future updates or uninstallation.

### Linux
```bash
tar -xzf cli-tools-installer-linux-amd64.tar.gz
./cli-tools-installer-linux-amd64
```
*(Use `cli-tools-installer-linux-arm64.tar.gz` for ARM64 systems).*

### macOS
```bash
# Apple Silicon (M1/M2/M3/M4)
tar -xzf cli-tools-installer-darwin-arm64.tar.gz
./cli-tools-installer-darwin-arm64

# Intel
tar -xzf cli-tools-installer-darwin-amd64.tar.gz
./cli-tools-installer-darwin-amd64
```

### Windows (PowerShell)
```powershell
Expand-Archive -Path .\cli-tools-installer-windows-amd64.zip -DestinationPath .
.\cli-tools-installer-windows-amd64.exe
```

During installation, you can choose between:
1. **Local install** (current user only — no administrator/sudo privileges required).
2. **System-wide install** (all users — uses `sudo` on Linux/macOS or `Program Files` on Windows).

### Uninstalling
Run the installed `cli-tools-installer` with `--uninstall` to cleanly remove all tools, shell completion scripts, and the installer itself:
```bash
cli-tools-installer --uninstall
```

---

## Building from Source

### Prerequisites
- **Go 1.22** or higher ([go.dev/dl](https://go.dev))
- **GNU Make** (pre-installed on most Linux/macOS systems)

### 1. Clone the Repository
```bash
git clone https://github.com
cd cli-tools
```

### 2. Build for Your Current OS
Compiles all tools in `tools/*`, bundles them inside the installer, and outputs the single executable `bin/cli-tools-installer`:
```bash
make
```
Run the newly compiled installer:
```bash
./bin/cli-tools-installer
```

### 3. Cross-Compile for All Platforms
Generates standalone installer bundles for Linux (`amd64`, `arm64`), macOS (`amd64`, `arm64`), and Windows (`amd64`) inside `bin/`:
```bash
make cross
```

### 4. Clean Build Artifacts
Removes the `bin/` directory and temporary build payloads:
```bash
make clean
```

---

## Project Structure

```text
cli-tools/
├── .github/workflows/release.yml   # Automated multi-platform GitHub Releases (.tar.gz / .zip)
├── Makefile                        # Build & self-extracting installer packaging pipeline
├── go.mod
├── shared/                         # Reusable core packages
│   ├── i18n/                       # Dynamic locale detection and translation engine
│   └── ui/                         # ANSI terminal color definitions
├── tools/                          # Self-contained CLI utilities (each with its own README.md)
│   └── rmd/                        # Duplicate finder and bulk file manager
└── installer/                      # Standalone cross-platform installer bundle
    ├── main.go
    ├── platform_*.go               # OS-specific installation & uninstallation logic
    └── bundle/
        ├── embed.go                # //go:embed payload and shell completions
        └── completions/            # Bash, Zsh, and PowerShell completion scripts
```

## Adding a New Tool
1. Create a new self-contained tool under `tools/<tool-name>/` with its `main.go` and `README.md`.
2. Add its shell completion scripts (`<tool-name>.bash`, `<tool-name>.zsh`, `<tool-name>.ps1`) under `installer/bundle/completions/<tool-name>/`.
3. Add a row to the **Included Tools** table in this `README.md`.
4. Run `make` — the `Makefile` and `installer` automatically discover, compile, and bundle the new tool.

## License
MIT

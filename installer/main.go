package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"cli-tools/installer/bundle"
	insti18n "cli-tools/installer/i18n"
	"cli-tools/shared/i18n"
	"cli-tools/shared/ui"
)

// Injected at compile time via -ldflags="-X 'main.InstallerName=...'"
var InstallerName = "cli-tools-installer"

func main() {
	tr := insti18n.NewTranslator()

	uninstall := false
	for _, arg := range os.Args[1:] {
		switch arg {
		case "-h", "--help":
			fmt.Println(tr.T("HELP_USAGE", InstallerName))
			fmt.Println()
			fmt.Println(tr.T("HELP_DESC"))
			fmt.Println()
			fmt.Println(tr.T("HELP_OPT_UNINST"))
			fmt.Println(tr.T("HELP_OPT_H"))
			return
		case "--uninstall":
			uninstall = true
		}
	}

	tools, err := bundle.DiscoverTools()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, err.Error(), ui.ColorReset)
		os.Exit(1)
	}
	if len(tools) == 0 {
		fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, tr.T("NO_TOOLS"), ui.ColorReset)
		os.Exit(1)
	}

	var names []string
	for _, t := range tools {
		names = append(names, t.Name)
	}
	fmt.Printf("%s%s%s\n\n", ui.ColorCyan, tr.T("INCLUDED_TOOLS", len(tools), strings.Join(names, ", ")), ui.ColorReset)

	systemWide, err := promptScope(uninstall, tr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, err.Error(), ui.ColorReset)
		os.Exit(1)
	}

	if uninstall {
		if err := UninstallPlatform(tools, InstallerName, systemWide, tr); err != nil {
			fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, err.Error(), ui.ColorReset)
			os.Exit(1)
		}
		fmt.Printf("\n%s%s%s\n", ui.ColorGreen, tr.T("DONE_UNINSTALL"), ui.ColorReset)
		return
	}

	if err := InstallPlatform(tools, InstallerName, systemWide, tr); err != nil {
		fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, err.Error(), ui.ColorReset)
		os.Exit(1)
	}
	fmt.Printf("\n%s%s%s\n", ui.ColorGreen, tr.T("DONE_INSTALL"), ui.ColorReset)
}

func promptScope(uninstall bool, tr *i18n.Translator) (bool, error) {
	if uninstall {
		fmt.Println(tr.T("PROMPT_UNINST"))
	} else {
		fmt.Println(tr.T("PROMPT_TITLE"))
	}
	fmt.Println(tr.T("OPT_1"))
	fmt.Println(tr.T("OPT_2"))
	fmt.Print(tr.T("READ_OPT"))

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	choice := strings.TrimSpace(input)

	switch choice {
	case "", "1":
		return false, nil
	case "2":
		return true, nil
	default:
		return false, fmt.Errorf(tr.T("INVALID_OPT"))
	}
}

func copySelf(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cli-tools/installer/bundle"
	"cli-tools/shared/i18n"
	"cli-tools/shared/ui"
)

func InstallPlatform(tools []bundle.ToolPackage, installerName string, systemWide bool, tr *i18n.Translator) error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	fmt.Println(tr.T("INSTALLING"))

	var binDir, compDir string
	if systemWide {
		progFiles := os.Getenv("ProgramFiles")
		if progFiles == "" {
			progFiles = `C:\Program Files`
		}
		binDir = filepath.Join(progFiles, "cli-tools")
		compDir = binDir
	} else {
		localApp := os.Getenv("LOCALAPPDATA")
		if localApp == "" {
			home, _ := os.UserHomeDir()
			localApp = filepath.Join(home, "AppData", "Local")
		}
		binDir = filepath.Join(localApp, "Programs", "cli-tools")
		home, _ := os.UserHomeDir()
		compDir = filepath.Join(home, "Documents", "PowerShell")
	}

	if err := os.MkdirAll(binDir, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(compDir, 0755); err != nil {
		return err
	}

	for _, t := range tools {
		binDest := filepath.Join(binDir, t.BinaryName)
		if err := os.WriteFile(binDest, t.BinaryData, 0755); err != nil {
			return err
		}
		fmt.Printf("%s%s%s %s\n", ui.ColorGreen, tr.T("OK_TOOL"), ui.ColorReset, binDest)

		if t.PsScript != "" {
			compDest := filepath.Join(compDir, t.Name+"_completion.ps1")
			if err := os.WriteFile(compDest, []byte(t.PsScript), 0644); err != nil {
				return err
			}
			fmt.Printf("%s%s%s %s\n", ui.ColorGreen, tr.T("OK_COMP"), ui.ColorReset, compDest)
		}
	}

	selfDest := filepath.Join(binDir, installerName+".exe")
	if !strings.EqualFold(exePath, selfDest) {
		if err := copySelf(exePath, selfDest, 0755); err != nil {
			return err
		}
	}
	fmt.Printf("%s%s%s %s\n", ui.ColorGreen, tr.T("OK_SELF"), ui.ColorReset, selfDest)

	if !strings.Contains(strings.ToLower(os.Getenv("PATH")), strings.ToLower(binDir)) {
		fmt.Printf("%s%s%s\n", ui.ColorYellow, tr.T("PATH_WARN", binDir), ui.ColorReset)
	}
	fmt.Printf("%s Get-ChildItem \"%s\\*_completion.ps1\" | ForEach-Object { . $_.FullName }\n", tr.T("SOURCE_HINT"), compDir)
	return nil
}

func UninstallPlatform(tools []bundle.ToolPackage, installerName string, systemWide bool, tr *i18n.Translator) error {
	fmt.Println(tr.T("UNINSTALLING"))

	var binDir, compDir string
	if systemWide {
		progFiles := os.Getenv("ProgramFiles")
		if progFiles == "" {
			progFiles = `C:\Program Files`
		}
		binDir = filepath.Join(progFiles, "cli-tools")
		compDir = binDir
	} else {
		localApp := os.Getenv("LOCALAPPDATA")
		if localApp == "" {
			home, _ := os.UserHomeDir()
			localApp = filepath.Join(home, "AppData", "Local")
		}
		binDir = filepath.Join(localApp, "Programs", "cli-tools")
		home, _ := os.UserHomeDir()
		compDir = filepath.Join(home, "Documents", "PowerShell")
	}

	for _, t := range tools {
		for _, target := range []string{
			filepath.Join(binDir, t.BinaryName),
			filepath.Join(compDir, t.Name+"_completion.ps1"),
		} {
			if os.Remove(target) == nil {
				fmt.Printf("%s%s%s %s\n", ui.ColorYellow, tr.T("REM_ITEM"), ui.ColorReset, target)
			}
		}
	}
	selfTarget := filepath.Join(binDir, installerName+".exe")
	if os.Remove(selfTarget) == nil {
		fmt.Printf("%s%s%s %s\n", ui.ColorYellow, tr.T("REM_ITEM"), ui.ColorReset, selfTarget)
	}
	return nil
}

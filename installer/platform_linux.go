//go:build linux

package main

import (
	"fmt"
	"os"
	"os/exec"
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

	binDir := "/usr/local/bin"
	compDir := "/etc/bash_completion.d"
	if !systemWide {
		home, _ := os.UserHomeDir()
		binDir = filepath.Join(home, ".local", "bin")
		compDir = filepath.Join(home, ".local", "share", "bash-completion", "completions")
	}

	if err := ensureDir(binDir, systemWide); err != nil {
		return err
	}
	if err := ensureDir(compDir, systemWide); err != nil {
		return err
	}

	for _, t := range tools {
		binDest := filepath.Join(binDir, t.BinaryName)
		if err := writeBytes(binDest, t.BinaryData, 0755, systemWide); err != nil {
			return err
		}
		fmt.Printf("%s%s%s %s\n", ui.ColorGreen, tr.T("OK_TOOL"), ui.ColorReset, binDest)

		if t.BashScript != "" {
			compDest := filepath.Join(compDir, t.Name)
			if err := writeBytes(compDest, []byte(t.BashScript), 0644, systemWide); err != nil {
				return err
			}
			fmt.Printf("%s%s%s %s\n", ui.ColorGreen, tr.T("OK_COMP"), ui.ColorReset, compDest)
		}
	}

	selfDest := filepath.Join(binDir, installerName)
	if exePath != selfDest {
		if err := copyBin(exePath, selfDest, systemWide); err != nil {
			return err
		}
	}
	fmt.Printf("%s%s%s %s\n", ui.ColorGreen, tr.T("OK_SELF"), ui.ColorReset, selfDest)

	if !systemWide && !strings.Contains(os.Getenv("PATH"), binDir) {
		fmt.Printf("%s%s%s\n", ui.ColorYellow, tr.T("PATH_WARN", binDir), ui.ColorReset)
	}
	fmt.Printf("%s for f in \"%s\"/*; do source \"$f\"; done\n", tr.T("SOURCE_HINT"), compDir)
	return nil
}

func UninstallPlatform(tools []bundle.ToolPackage, installerName string, systemWide bool, tr *i18n.Translator) error {
	fmt.Println(tr.T("UNINSTALLING"))

	binDir := "/usr/local/bin"
	compDir := "/etc/bash_completion.d"
	if !systemWide {
		home, _ := os.UserHomeDir()
		binDir = filepath.Join(home, ".local", "bin")
		compDir = filepath.Join(home, ".local", "share", "bash-completion", "completions")
	}

	for _, t := range tools {
		removePath(filepath.Join(binDir, t.BinaryName), systemWide, tr)
		removePath(filepath.Join(compDir, t.Name), systemWide, tr)
	}
	removePath(filepath.Join(binDir, installerName), systemWide, tr)
	return nil
}

func ensureDir(dir string, sudo bool) error {
	if !sudo || os.Geteuid() == 0 {
		return os.MkdirAll(dir, 0755)
	}
	return runSudo("mkdir", "-p", dir)
}

func writeBytes(dest string, data []byte, perm os.FileMode, sudo bool) error {
	if !sudo || os.Geteuid() == 0 {
		return os.WriteFile(dest, data, perm)
	}
	tmp, err := os.CreateTemp("", "cli-inst-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	tmp.Close()

	if err := runSudo("cp", "-f", tmp.Name(), dest); err != nil {
		return err
	}
	return runSudo("chmod", fmt.Sprintf("%o", perm), dest)
}

func copyBin(src, dest string, sudo bool) error {
	if !sudo || os.Geteuid() == 0 {
		return copySelf(src, dest, 0755)
	}
	if err := runSudo("cp", "-f", src, dest); err != nil {
		return err
	}
	return runSudo("chmod", "755", dest)
}

func removePath(target string, sudo bool, tr *i18n.Translator) {
	if _, err := os.Stat(target); err != nil {
		return
	}
	if !sudo || os.Geteuid() == 0 {
		if os.Remove(target) == nil {
			fmt.Printf("%s%s%s %s\n", ui.ColorYellow, tr.T("REM_ITEM"), ui.ColorReset, target)
		}
		return
	}
	if runSudo("rm", "-f", target) == nil {
		fmt.Printf("%s%s%s %s\n", ui.ColorYellow, tr.T("REM_ITEM"), ui.ColorReset, target)
	}
}

func runSudo(args ...string) error {
	cmd := exec.Command("sudo", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

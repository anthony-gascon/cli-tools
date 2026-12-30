package action

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cli-tools/shared/i18n"
	"cli-tools/shared/ui"
	"cli-tools/tools/rmd/scanner"
)

func PrintDirectTargets(targets []scanner.FileEntry, listOnly bool, isMove bool, unit string, totalBytes int64, tr *i18n.Translator) {
	for _, f := range targets {
		szFmt := scanner.FormatSize(f.Size, unit)
		if listOnly && !isMove {
			fmt.Printf("%s%s  %s%s\n", ui.ColorCyan, szFmt, f.Path, ui.ColorReset)
		} else if isMove {
			fmt.Printf("%s%s %s  %s%s\n", ui.ColorYellow, tr.T("LBL_MOVE"), szFmt, f.Path, ui.ColorReset)
		} else {
			fmt.Printf("%s%s %s  %s%s\n", ui.ColorRed, tr.T("LBL_DELETE"), szFmt, f.Path, ui.ColorReset)
		}
	}

	totalFmt := strings.TrimSpace(scanner.FormatSize(totalBytes, unit))
	fmt.Printf("\n%s\n", tr.T("TOTAL_FILES", len(targets), totalFmt))
}

func PrintDuplicateGroups(groups []scanner.DuplicateGroup, isMove bool, unit string, totalBytes int64, tr *i18n.Translator) {
	actionColor := ui.ColorRed
	actionLabel := tr.T("LBL_DELETE")
	if isMove {
		actionColor = ui.ColorYellow
		actionLabel = tr.T("LBL_MOVE")
	}

	for _, g := range groups {
		szFmt := scanner.FormatSize(g.Size, unit)
		if g.Keep != nil {
			fmt.Printf("%s%s %s  %s%s\n", ui.ColorGreen, tr.T("LBL_KEEP"), szFmt, g.Keep.Path, ui.ColorReset)
		}
		for _, t := range g.Targets {
			fmt.Printf("%s%s %s  %s%s\n", actionColor, actionLabel, szFmt, t.Path, ui.ColorReset)
		}
		fmt.Printf("%s------------------------------------------------------------%s\n", ui.ColorGray, ui.ColorReset)
	}

	if totalBytes > 0 {
		totalFmt := strings.TrimSpace(scanner.FormatSize(totalBytes, unit))
		fmt.Printf("\n%s %s\n", tr.T("SPACE_RECOVERABLE"), totalFmt)
	}
}

func Execute(targets []scanner.FileEntry, moveDir string, tr *i18n.Translator) error {
	fmt.Println()
	reader := bufio.NewReader(os.Stdin)

	if moveDir != "" {
		fmt.Print(tr.T("CONFIRM_MOVE", len(targets), moveDir))
		resp, _ := reader.ReadString('\n')
		resp = strings.TrimSpace(strings.ToLower(resp))

		if resp != "s" && resp != "y" {
			fmt.Println(tr.T("CANCEL_MOVE"))
			return nil
		}

		if err := os.MkdirAll(moveDir, 0755); err != nil {
			return err
		}

		for _, f := range targets {
			base := filepath.Base(f.Path)
			dest := filepath.Join(moveDir, base)
			if _, err := os.Stat(dest); err == nil {
				dest = filepath.Join(moveDir, fmt.Sprintf("%d_%s", time.Now().Unix(), base))
			}
			if err := os.Rename(f.Path, dest); err != nil {
				return err
			}
		}

		fmt.Printf("%s%s%s\n", ui.ColorGreen, tr.T("DONE_MOVE", len(targets), moveDir), ui.ColorReset)
		return nil
	}

	fmt.Print(tr.T("CONFIRM_DELETE", len(targets)))
	resp, _ := reader.ReadString('\n')
	resp = strings.TrimSpace(strings.ToLower(resp))

	if resp != "s" && resp != "y" {
		fmt.Println(tr.T("CANCEL_DELETE"))
		return nil
	}

	for _, f := range targets {
		if err := os.Remove(f.Path); err != nil {
			return err
		}
	}

	fmt.Printf("%s%s%s\n", ui.ColorGreen, tr.T("DONE_DELETE", len(targets)), ui.ColorReset)
	return nil
}

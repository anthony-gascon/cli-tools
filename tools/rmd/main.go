package main

import (
	"fmt"
	"os"
	"strings"

	"cli-tools/shared/i18n"
	"cli-tools/shared/ui"
	"cli-tools/tools/rmd/action"
	rmdi18n "cli-tools/tools/rmd/i18n"
	"cli-tools/tools/rmd/scanner"
)

type Config struct {
	DuplicatesMode bool
	NamePattern    string
	MinSizeRaw     string
	MaxSizeRaw     string
	MoveDir        string
	ExcludeDirs    []string
	ListOnly       bool
	ShowHelp       bool
}


func main() {
	tr := rmdi18n.NewTranslator()

	cfg, err := parseArgs(os.Args[1:], tr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, err.Error(), ui.ColorReset)
		os.Exit(1)
	}

	if cfg.ShowHelp {
		printHelp(tr)
		return
	}

	if !cfg.DuplicatesMode && cfg.NamePattern == "" && cfg.MinSizeRaw == "" && cfg.MaxSizeRaw == "" {
		fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, tr.T("ERR_NO_FILTER"), ui.ColorReset)
		fmt.Fprintln(os.Stderr, tr.T("ERR_SEE_HELP"))
		os.Exit(1)
	}

	var minBytes, maxBytes int64 = -1, -1
	outputUnit := "M"

	if cfg.MinSizeRaw != "" {
		minBytes, outputUnit, err = scanner.ParseSize(cfg.MinSizeRaw)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, tr.T("ERR_MIN_FMT", cfg.MinSizeRaw), ui.ColorReset)
			os.Exit(1)
		}
	}

	if cfg.MaxSizeRaw != "" {
		maxBytes, outputUnit, err = scanner.ParseSize(cfg.MaxSizeRaw)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, tr.T("ERR_MAX_FMT", cfg.MaxSizeRaw), ui.ColorReset)
			os.Exit(1)
		}
	}

	excluded := append([]string{}, cfg.ExcludeDirs...)
    if cfg.MoveDir != "" {
 	  excluded = append(excluded, cfg.MoveDir)
    }

    filter := scanner.FilterOptions{
 	  RootDir:     ".",
 	  NamePattern: cfg.NamePattern,
 	  MinBytes:    minBytes,
 	  MaxBytes:    maxBytes,
 	  ExcludeDirs: excluded,
    }

	if cfg.DuplicatesMode {
		fmt.Println(tr.T("SCANNING_DUP"))
		groups, targets, totalBytes, err := scanner.FindDuplicates(filter)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, err.Error(), ui.ColorReset)
			os.Exit(1)
		}

		if len(targets) == 0 {
			fmt.Println(tr.T("NO_DUP"))
			return
		}

		action.PrintDuplicateGroups(groups, cfg.MoveDir != "", outputUnit, totalBytes, tr)

		if cfg.ListOnly {
			fmt.Println(tr.T("TOTAL_DUP_READONLY", len(targets)))
			return
		}

		if err := action.Execute(targets, cfg.MoveDir, tr); err != nil {
			fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, err.Error(), ui.ColorReset)
			os.Exit(1)
		}
		return
	}

	targets, totalBytes, err := scanner.FindByFilter(filter)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, err.Error(), ui.ColorReset)
		os.Exit(1)
	}

	if len(targets) == 0 {
		fmt.Println(tr.T("NO_MATCH"))
		return
	}

	action.PrintDirectTargets(targets, cfg.ListOnly, cfg.MoveDir != "", outputUnit, totalBytes, tr)

	if cfg.ListOnly {
		return
	}

	if err := action.Execute(targets, cfg.MoveDir, tr); err != nil {
		fmt.Fprintf(os.Stderr, "%s%s%s\n", ui.ColorRed, err.Error(), ui.ColorReset)
		os.Exit(1)
	}
}

func parseArgs(rawArgs []string, tr *i18n.Translator) (Config, error) {
	var cfg Config
	var args []string

	for _, arg := range rawArgs {
		if len(arg) > 2 && strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") {
			for _, ch := range arg[1:] {
				args = append(args, "-"+string(ch))
			}
		} else {
			args = append(args, arg)
		}
	}

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-d", "--duplicates":
			cfg.DuplicatesMode = true
		case "--name":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf(tr.T("ERR_NAME_REQ"))
			}
			i++
			cfg.NamePattern = args[i]
		case "--min-size":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf(tr.T("ERR_MIN_REQ"))
			}
			i++
			cfg.MinSizeRaw = args[i]
		case "--max-size":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf(tr.T("ERR_MAX_REQ"))
			}
			i++
			cfg.MaxSizeRaw = args[i]
		case "--move":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf(tr.T("ERR_MOVE_REQ"))
			}
			i++
			cfg.MoveDir = args[i]
		case "-l", "--list":
			cfg.ListOnly = true
		case "-h", "--help":
			cfg.ShowHelp = true
        case "--exclude":
 		if i+1 >= len(args) {
 			return cfg, fmt.Errorf(tr.T("ERR_EXCL_REQ"))
 		}
 		i++
 		for _, part := range strings.Split(args[i], ",") {
 			if trimmed := strings.TrimSpace(part); trimmed != "" {
 				cfg.ExcludeDirs = append(cfg.ExcludeDirs, trimmed)
 			}
 		}

		default:
			return cfg, fmt.Errorf(tr.T("ERR_OPT_UNKNOWN", args[i]))
		}
	}

	return cfg, nil
}

func printHelp(tr *i18n.Translator) {
	fmt.Println(tr.T("HELP_USAGE", "rmd"))
	fmt.Println()
	fmt.Println(tr.T("HELP_DESC"))
	fmt.Println()
	fmt.Println(tr.T("HELP_OPTS"))
	fmt.Println(tr.T("HELP_OPT_D"))
	fmt.Println(tr.T("HELP_OPT_NAME"))
	fmt.Println(tr.T("HELP_OPT_MIN"))
	fmt.Println(tr.T("HELP_OPT_MAX"))
	fmt.Println(tr.T("HELP_OPT_MOVE"))
	fmt.Println(tr.T("HELP_OPT_L"))
	fmt.Println(tr.T("HELP_OPT_H"))
	fmt.Println(tr.T("HELP_OPT_EXCL"))
}

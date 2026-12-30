package scanner

import (
	"fmt"
	"io/fs"
	"math"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type FileEntry struct {
	Path    string
	Size    int64
	ModTime time.Time
}

type FilterOptions struct {
	RootDir     string
	NamePattern string
	MinBytes    int64
	MaxBytes    int64
	ExcludeDirs []string
}


var sizeRegex = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?)([bBkKmMgG]?)$`)

func ParseSize(raw string) (int64, string, error) {
	matches := sizeRegex.FindStringSubmatch(strings.TrimSpace(raw))
	if matches == nil {
		return 0, "", fmt.Errorf("invalid size format: %s", raw)
	}

	val, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return 0, "", err
	}

	unit := strings.ToUpper(matches[2])
	if unit == "" {
		unit = "B"
	}

	var mult float64 = 1
	switch unit {
	case "K":
		mult = 1024
	case "M":
		mult = 1024 * 1024
	case "G":
		mult = 1024 * 1024 * 1024
	}

	return int64(math.Round(val * mult)), unit, nil
}

func FormatSize(bytes int64, unit string) string {
	switch unit {
	case "B":
		return fmt.Sprintf("%8d B ", bytes)
	case "K":
		return fmt.Sprintf("%8.2f KB", float64(bytes)/1024.0)
	case "G":
		return fmt.Sprintf("%8.2f GB", float64(bytes)/(1024.0*1024.0*1024.0))
	default:
		return fmt.Sprintf("%8.2f MB", float64(bytes)/(1024.0*1024.0))
	}
}

func FindByFilter(opts FilterOptions) ([]FileEntry, int64, error) {
	var results []FileEntry
	var totalBytes int64

	excludeAbs := make(map[string]bool)
	excludeNames := make(map[string]bool)

	for _, dir := range opts.ExcludeDirs {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		if abs, err := filepath.Abs(dir); err == nil {
			excludeAbs[abs] = true
		}
		// Si no tiene separadores de ruta (ej. ".git" o "node_modules"), también excluir por nombre base
		if !strings.ContainsAny(dir, `/\`) {
			excludeNames[dir] = true
		}
	}

	err := filepath.WalkDir(opts.RootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if d.IsDir() && path != opts.RootDir {
			if excludeNames[d.Name()] {
				return filepath.SkipDir
			}
			if absPath, err := filepath.Abs(path); err == nil && excludeAbs[absPath] {
				return filepath.SkipDir
			}
			return nil
		}

		if !d.Type().IsRegular() {
			return nil
		}

		if opts.NamePattern != "" {
			matched, err := filepath.Match(opts.NamePattern, d.Name())
			if err != nil || !matched {
				return nil
			}
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		sz := info.Size()
		if opts.MinBytes >= 0 && sz < opts.MinBytes {
			return nil
		}
		if opts.MaxBytes >= 0 && sz > opts.MaxBytes {
			return nil
		}

		results = append(results, FileEntry{
			Path:    path,
			Size:    sz,
			ModTime: info.ModTime(),
		})
		totalBytes += sz
		return nil
	})

	sort.Slice(results, func(i, j int) bool {
		return results[i].Path < results[j].Path
	})

	return results, totalBytes, err
}

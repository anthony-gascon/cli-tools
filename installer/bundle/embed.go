package bundle

import (
	"embed"
	"io/fs"
	"path"
	"sort"
	"strings"
)

//go:embed all:payload all:completions
var embeddedFS embed.FS

type ToolPackage struct {
	Name       string
	BinaryName string
	BinaryData []byte
	BashScript string
	ZshScript  string
	PsScript   string
}

func DiscoverTools() ([]ToolPackage, error) {
	entries, err := fs.ReadDir(embeddedFS, "payload")
	if err != nil {
		return nil, err
	}

	var tools []ToolPackage
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == ".gitkeep" {
			continue
		}

		binName := entry.Name()
		toolName := strings.TrimSuffix(binName, ".exe")

		binData, err := fs.ReadFile(embeddedFS, path.Join("payload", binName))
		if err != nil {
			return nil, err
		}

		bashBytes, _ := fs.ReadFile(embeddedFS, path.Join("completions", toolName, toolName+".bash"))
		zshBytes, _ := fs.ReadFile(embeddedFS, path.Join("completions", toolName, toolName+".zsh"))
		psBytes, _ := fs.ReadFile(embeddedFS, path.Join("completions", toolName, toolName+".ps1"))

		tools = append(tools, ToolPackage{
			Name:       toolName,
			BinaryName: binName,
			BinaryData: binData,
			BashScript: string(bashBytes),
			ZshScript:  string(zshBytes),
			PsScript:   string(psBytes),
		})
	}

	sort.Slice(tools, func(i, j int) bool {
		return tools[i].Name < tools[j].Name
	})

	return tools, nil
}

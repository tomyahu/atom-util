package commands

import (
	"fmt"
	"io"
	"strings"
)

var SubCommandHelpTemplate = `NAME:
   {{template "helpNameTemplate" .}}

USAGE:
   {{if .UsageText}}{{wrap .UsageText 3}}{{else}}{{.FullName}}{{if .VisibleCommands}} [command [command options]]{{end}}{{if .ArgsUsage}} {{.ArgsUsage}}{{else}}{{if .Arguments}} [arguments...]{{end}}{{end}}{{end}}{{if .Category}}

CATEGORY:
   {{.Category}}{{end}}{{if .Description}}

DESCRIPTION:
   {{template "descriptionTemplate" .}}{{end}}{{if .Arguments}}

ARGUMENTS:{{range .Arguments}}
   {{.Name}} - {{.UsageText}} {{end}}{{end}}{{if .VisibleCommands}}

COMMANDS:{{template "visibleCommandTemplate" .}}{{end}}{{if .VisibleFlagCategories}}

OPTIONS:{{template "visibleFlagCategoryTemplate" .}}{{else if .VisibleFlags}}

OPTIONS:{{template "visibleFlagTemplate" .}}{{end}}
`

func insertTextAtFileLine(text string, file io.ReadWriter, line int, insertBeforeLine bool) error {
	targetOriginalData, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("could not read from target file: %w", err)
	}
	splittedTargetOriginalData := strings.Split(string(targetOriginalData), "\n")

	if line < 1 {
		line = max(len(splittedTargetOriginalData) + line)
	}

	result := []string{}
	for i, lineContent := range splittedTargetOriginalData {
		index := i + 1
		if insertBeforeLine {
			if index == line {
				result = append(result, text)
			}
			result = append(result, lineContent)

		} else {
			result = append(result, lineContent)
			if index == line {
				result = append(result, text)
			}
		}
	}

	_, err = io.WriteString(file, strings.Join(result, "\n"))
	if err != nil {
		return fmt.Errorf("failed to override target file: %w", err)
	}

	return nil
}

func getLineContent(data string, line int) (string, error) {
	splittedData := strings.Split(data, "\n")

	if line < 1 || line > len(splittedData) {
		return "", fmt.Errorf("attempted to extract line %d from a string with %d lines", line, len(splittedData))
	}

	return splittedData[line-1], nil
}

func getCommentByExtension(extension string) string {
	if extension == "py" {
		return "#"
	}

	if extension == "lua" {
		return "--"
	}

	return "//"
}

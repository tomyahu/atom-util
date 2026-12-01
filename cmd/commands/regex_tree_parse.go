package commands

import (
	"context"
	"fmt"
	"os"

	"example.com/atom-util/cmd/commands/regex_tree"
	"github.com/urfave/cli/v3"
	"go.yaml.in/yaml/v3"
)

var RegexTreeParse = &cli.Command{
	Name:               "regex_tree_parse",
	Usage:              "Takes a regex tree in YAML format and a file to parse and creates a YAML file with the result of applying the regex tree to the target file",
	CustomHelpTemplate: SubCommandHelpTemplate,
	Arguments: []cli.Argument{
		&cli.StringArg{
			Name:      "regex_tree_file",
			UsageText: "The regex tree to use over the file",
		},
		&cli.StringArg{
			Name:      "target_file",
			UsageText: "The target file to extract information from",
		},
	},
	Flags: []cli.Flag{},
	Action: func(ctx context.Context, cmd *cli.Command) error {
		regexTreeFilePath := cmd.StringArg("regex_tree_file")
		targetFilePath := cmd.StringArg("target_file")

		regexTreeFile, err := os.OpenFile(regexTreeFilePath, os.O_RDONLY, 0644)
		if err != nil {
			return fmt.Errorf("could not open regex tree file '%s': %w", regexTreeFilePath, err)
		}
		defer regexTreeFile.Close() //nolint:errcheck

		regexTree := map[string]regex_tree.RegexTreeNode{}
		err = yaml.NewDecoder(regexTreeFile).Decode(&regexTree)
		if err != nil {
			return fmt.Errorf("error while decoding regex tree file '%s': %w", regexTreeFilePath, err)
		}

		targetFileContent, err := os.ReadFile(targetFilePath)
		if err != nil {
			return fmt.Errorf("could not read target file: %w", err)
		}

		result, err := regex_tree.Parse(regexTree, string(targetFileContent))
		if err != nil {
			return fmt.Errorf("failed to parse regex tree over target file content: %w", err)
		}

		err = yaml.NewEncoder(os.Stdout).Encode(result)
		if err != nil {
			return fmt.Errorf("failed to print resulting yaml to stdout: %w", err)
		}

		return nil
	},
}

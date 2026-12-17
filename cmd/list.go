package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/snippet"
	runewidth "github.com/mattn/go-runewidth"
	"github.com/spf13/cobra"
)

const (
	column = 40
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Show all snippets",
	Long:  `Show all snippets`,
	RunE:  list,
}

func list(cmd *cobra.Command, args []string) error {
	return _list(os.Stdout)
}

func _list(out io.Writer) error {
	var snippets snippet.Snippets
	if err := snippets.Load(true); err != nil {
		return err
	}

	if config.Flag.FilterTag != "" {
		snippets.Snippets = snippets.FilterByTags(strings.Split(config.Flag.FilterTag, ","))
	}

	format, err := resolveOutputFormat()
	if err != nil {
		return err
	}
	if format != "text" {
		return writeStructuredOutput(out, format, snippets)
	}

	col := config.Conf.General.Column
	if col == 0 {
		col = column
	}

	for _, s := range snippets.Snippets {
		if config.Flag.OneLine {
			description := runewidth.FillRight(runewidth.Truncate(s.Description, col, "..."), col)
			command := s.Command
			// make sure multiline command printed as oneline
			command = strings.Replace(command, "\n", "\\n", -1)
			fmt.Fprintf(color.Output, "%s : %s\n",
				color.HiGreenString(description), color.HiYellowString(command))
		} else {
			if config.Flag.Debug {
				fmt.Fprintf(color.Output, "%12s %s\n",
					color.RedString("   Filename:"), s.Filename)
			}
			fmt.Fprintf(color.Output, "%12s %s\n",
				color.HiGreenString("Description:"), s.Description)
			if strings.Contains(s.Command, "\n") {
				lines := strings.Split(s.Command, "\n")
				firstLine, restLines := lines[0], lines[1:]
				fmt.Fprintf(color.Output, "%12s %s\n",
					color.HiYellowString("    Command:"), firstLine)
				for _, line := range restLines {
					fmt.Fprintf(color.Output, "%12s %s\n",
						" ", line)
				}
			} else {
				fmt.Fprintf(color.Output, "%12s %s\n",
					color.HiYellowString("    Command:"), s.Command)
			}
			if s.Tag != nil {
				tag := strings.Join(s.Tag, " ")
				fmt.Fprintf(color.Output, "%12s %s\n",
					color.HiCyanString("        Tag:"), tag)
			}
			if len(s.Shell) > 0 {
				fmt.Fprintf(color.Output, "%12s %s\n",
					color.HiMagentaString("      Shell:"), strings.Join(s.Shell, " "))
			}
			if s.WorkDir != "" {
				fmt.Fprintf(color.Output, "%12s %s\n",
					color.HiBlueString("    WorkDir:"), s.WorkDir)
			}
			if s.Output != "" {
				output := strings.Replace(s.Output, "\n", "\n             ", -1)
				fmt.Fprintf(color.Output, "%12s %s\n",
					color.HiRedString("     Output:"), output)
			}
			fmt.Println(strings.Repeat("-", 30))
		}
	}
	return nil
}

func init() {
	RootCmd.AddCommand(listCmd)
	listCmd.Flags().BoolVarP(&config.Flag.OneLine, "oneline", "", false,
		`Display snippets in one line`)
	listCmd.Flags().StringVarP(&config.Flag.FilterTag, "tags", "t", "", "list by specified tags as comma separated values")
	listCmd.Flags().BoolVar(&config.Flag.JSON, "json", false, "Output snippets as JSON")
	listCmd.Flags().BoolVar(&config.Flag.YAML, "yaml", false, "Output snippets as YAML")
	listCmd.Flags().StringVarP(&config.Flag.OutputFormat, "output", "o", "", "Output format (text, json, yaml)")
}

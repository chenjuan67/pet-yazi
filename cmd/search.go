package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/knqyf263/pet/config"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"gopkg.in/alessio/shellescape.v1"
)

// searchCmd represents the search command
var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search snippets",
	Long:  `Search snippets interactively (default filtering tool: peco)`,
	RunE:  search,
}

func search(cmd *cobra.Command, args []string) (err error) {
	flag := config.Flag

	format, err := resolveOutputFormat()
	if err != nil {
		return err
	}

	var options []string
	if flag.Query != "" {
		options = append(options, fmt.Sprintf("--query %s", shellescape.Quote(flag.Query)))
	}
	selected, err := filterSnippets(options, flag.FilterTag, flag.Raw)
	if err != nil {
		return err
	}

	if format != "text" {
		return writeStructuredOutput(os.Stdout, format, selected)
	}

	commands := make([]string, 0, len(selected))
	for _, s := range selected {
		commands = append(commands, s.Command)
	}

	fmt.Print(strings.Join(commands, flag.Delimiter))
	if term.IsTerminal(1) {
		fmt.Print("\n")
	}
	return nil
}

func init() {
	RootCmd.AddCommand(searchCmd)
	searchCmd.Flags().BoolVarP(&config.Flag.Raw, "raw", "", false,
		`Output raw command without entering parameter dialog`)
	searchCmd.Flags().BoolVarP(&config.Flag.Color, "color", "", false,
		`Enable colorized output (only fzf)`)
	searchCmd.Flags().StringVarP(&config.Flag.Query, "query", "q", "",
		`Initial value for query`)
	searchCmd.Flags().StringVarP(&config.Flag.FilterTag, "tag", "t", "",
		`Filter tag`)
	searchCmd.Flags().StringVarP(&config.Flag.Delimiter, "delimiter", "d", "; ",
		`Use delim as the command delimiter character`)
	searchCmd.Flags().BoolVar(&config.Flag.InlineParams, "inline-params", false,
		`Prompt for parameters inline in the terminal instead of full-screen TUI`)
	searchCmd.Flags().BoolVar(&config.Flag.JSON, "json", false, "Output selected snippets as JSON")
	searchCmd.Flags().BoolVar(&config.Flag.YAML, "yaml", false, "Output selected snippets as YAML")
	searchCmd.Flags().StringVarP(&config.Flag.OutputFormat, "output", "o", "", "Output format (text, json, yaml)")
}

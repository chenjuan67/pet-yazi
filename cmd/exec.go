package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/snippet"
	"github.com/spf13/cobra"
	"gopkg.in/alessio/shellescape.v1"
)

// execCmd represents the exec command
var execCmd = &cobra.Command{
	Use:   "exec",
	Short: "Run the selected commands",
	Long:  `Run the selected commands directly`,
	RunE:  execute,
}

func _execute(in io.ReadCloser, out io.Writer) (err error) {
	flag := config.Flag

	var options []string
	if flag.Query != "" {
		options = append(options, fmt.Sprintf("--query %s", shellescape.Quote(flag.Query)))
	}

	selected, err := filterSnippets(options, flag.FilterTag, false)
	if err != nil {
		return err
	}

	if len(selected) == 0 {
		if !flag.Silent {
			fmt.Fprintf(out, "> \n")
		}
		return run("", in, out)
	}

	if len(selected) == 1 {
		item := selected[0]
		command := item.Command
		if !flag.Silent {
			fmt.Fprintf(out, "> %s\n", command)
		}
		var shellOverride []string
		if snippet.IsSnippetTrusted(item.Snippet) {
			shellOverride = item.Snippet.Shell
		}
		_ = snippet.SaveLastExec(snippet.LastExec{
			Description: item.Snippet.Description,
			RawCommand:  item.Snippet.Command,
			Command:     command,
			Params:      item.Params,
			Shell:       shellOverride,
			WorkDir:     item.Snippet.WorkDir,
			ExecutedAt:  time.Now().UTC(),
		})
		return runWithOptions(command, in, out, shellOverride, item.Snippet.WorkDir)
	}

	commands := make([]string, 0, len(selected))
	for _, item := range selected {
		commands = append(commands, item.Command)
	}
	command := strings.Join(commands, "; ")

	// Show final command before executing it
	if !flag.Silent {
		fmt.Fprintf(out, "> %s\n", command)
	}

	_ = snippet.SaveLastExec(snippet.LastExec{
		RawCommand: command,
		Command:    command,
		ExecutedAt: time.Now().UTC(),
	})

	return run(command, in, out)
}

func execute(cmd *cobra.Command, args []string) error {
	return _execute(os.Stdin, os.Stdout)
}

func init() {
	RootCmd.AddCommand(execCmd)
	execCmd.Flags().BoolVarP(&config.Flag.Color, "color", "", false,
		`Enable colorized output (only fzf)`)
	execCmd.Flags().StringVarP(&config.Flag.Query, "query", "q", "",
		`Initial value for query`)
	execCmd.Flags().StringVarP(&config.Flag.FilterTag, "tag", "t", "",
		`Filter tag`)
	execCmd.Flags().BoolVarP(&config.Flag.Silent, "silent", "s", false,
		`Suppress the command output`)
	execCmd.Flags().BoolVar(&config.Flag.InlineParams, "inline-params", false,
		`Prompt for parameters inline in the terminal instead of full-screen TUI`)
}

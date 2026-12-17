package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/snippet"
	"github.com/spf13/cobra"
)

// prevCmd represents the prev command
var prevCmd = &cobra.Command{
	Use:   "prev",
	Short: "Re-run the last executed snippet",
	Long:  `Re-run or inspect the most recently executed snippet (including its parameters, shell, and workdir)`,
	RunE:  prev,
}

func prev(cmd *cobra.Command, args []string) error {
	return _prev(os.Stdin, os.Stdout)
}

func _prev(in io.ReadCloser, out io.Writer) error {
	rec, err := snippet.LoadLastExec()
	if err != nil {
		return fmt.Errorf("no previous snippet execution found: %v", err)
	}

	command := rec.Command
	if config.Flag.EditParams && rec.RawCommand != "" {
		specs := dialog.ParseParams(rec.RawCommand)
		if len(specs) > 0 {
			// Pre-populate defaults with previously entered parameter values when available
			for i := range specs {
				if prevVal, ok := rec.Params[specs[i].Name]; ok && prevVal != "" && specs[i].DynamicCmd == "" && len(specs[i].MultiValues) == 0 {
					specs[i].DefaultValue = prevVal
				}
			}
			var filled map[string]string
			if config.Flag.InlineParams || config.Conf.General.InlineParams {
				command, filled, err = dialog.PromptParamsInline(specs, rec.RawCommand, in, os.Stderr)
				if err != nil {
					return err
				}
			} else {
				dialog.GenerateParamsLayoutWithSpecs(specs, rec.RawCommand)
				command = dialog.FinalCommand
				filled = dialog.FinalParams
			}
			rec.Command = command
			rec.Params = filled
			_ = snippet.SaveLastExec(*rec)
		}
	}

	if config.Flag.PrintOnly {
		fmt.Fprintln(out, command)
		return nil
	}

	if !config.Flag.Silent {
		fmt.Fprintf(out, "> %s\n", command)
	}

	return runWithOptions(command, in, out, rec.Shell, rec.WorkDir)
}

func init() {
	RootCmd.AddCommand(prevCmd)
	prevCmd.Flags().BoolVarP(&config.Flag.PrintOnly, "print", "p", false,
		`Print the last executed command without running it`)
	prevCmd.Flags().BoolVarP(&config.Flag.Silent, "silent", "s", false,
		`Suppress the command header output`)
	prevCmd.Flags().BoolVarP(&config.Flag.EditParams, "edit-params", "e", false,
		`Re-prompt for parameters before running`)
	prevCmd.Flags().BoolVar(&config.Flag.InlineParams, "inline-params", false,
		`Prompt for parameters inline in the terminal instead of full-screen TUI`)
}

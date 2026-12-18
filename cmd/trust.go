package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/knqyf263/pet/snippet"
	"github.com/spf13/cobra"
)

var untrustFlag bool

var trustCmd = &cobra.Command{
	Use:   "trust [path-to-.pet.toml]",
	Short: "Trust (or untrust) a project-level .pet.toml file",
	Long: `Approve a project-level .pet.toml file (by path and SHA-256 content hash) so its
dynamic parameter commands ($(cmd)) and custom shell overrides are allowed to run.
Without arguments, trusts the .pet.toml discovered from the current working directory.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var targets []string
		if len(args) == 1 {
			p := args[0]
			if info, err := os.Stat(p); err == nil && info.IsDir() {
				p = filepath.Join(p, snippet.ProjectSnippetFileName)
			}
			targets = []string{p}
		} else {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			targets = snippet.DiscoverProjectSnippetFiles(cwd)
			if len(targets) == 0 {
				return fmt.Errorf("no %s found in current directory or parent git repo", snippet.ProjectSnippetFileName)
			}
		}

		for _, t := range targets {
			if untrustFlag {
				if err := snippet.UntrustProjectFile(t); err != nil {
					return err
				}
				fmt.Fprintf(os.Stdout, "Untrusted: %s\n", t)
			} else {
				if err := snippet.TrustProjectFile(t); err != nil {
					return err
				}
				fmt.Fprintf(os.Stdout, "Trusted: %s\n", t)
			}
		}
		return nil
	},
}

func init() {
	RootCmd.AddCommand(trustCmd)
	trustCmd.Flags().BoolVar(&untrustFlag, "revoke", false, "Revoke trust for the specified .pet.toml")
}

package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/path"
	"github.com/knqyf263/pet/snippet"
	petSync "github.com/knqyf263/pet/sync"
	"github.com/spf13/cobra"
	"gopkg.in/alessio/shellescape.v1"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:     "delete",
	Aliases: []string{"rm"},
	Short:   "Delete selected snippet(s)",
	Long:    `Interactively select and delete one or more snippets from their source TOML file`,
	RunE:    deleteSnippet,
}

func deleteSnippet(cmd *cobra.Command, args []string) error {
	flag := config.Flag

	var options []string
	if flag.Query != "" {
		options = append(options, fmt.Sprintf("--query %s", shellescape.Quote(flag.Query)))
	}

	selected, err := selectSnippetsRaw(options, flag.FilterTag)
	if err != nil {
		return err
	}
	if len(selected) == 0 {
		return nil
	}

	return deleteSnippets(selected, os.Stdin, os.Stdout, flag.Force)
}

func deleteSnippets(targets []snippet.SnippetInfo, in io.Reader, out io.Writer, force bool) error {
	reader := bufio.NewReader(in)
	mainModified := false

	mainAbsPath, _ := path.NewAbsolutePath(config.Conf.General.SnippetFile)
	mainClean := ""
	if mainAbsPath != nil {
		mainClean = filepath.Clean(mainAbsPath.Get())
	}

	for _, s := range targets {
		if !force {
			fmt.Fprintf(out, "Delete snippet [%s] (%s)? [y/N]: ",
				color.HiRedString(s.Description), s.Command)
			resp, err := reader.ReadString('\n')
			if err != nil && err != io.EOF {
				return err
			}
			ans := strings.ToLower(strings.TrimSpace(resp))
			if ans != "y" && ans != "yes" {
				fmt.Fprintf(out, "Skipped [%s]\n", s.Description)
				continue
			}
		}

		if err := snippet.DeleteFromFile(s); err != nil {
			return err
		}
		fmt.Fprintf(out, "Deleted snippet [%s]\n", s.Description)

		if targetAbs, err := path.NewAbsolutePath(s.Filename); err == nil {
			if filepath.Clean(targetAbs.Get()) == mainClean {
				mainModified = true
			}
		} else if s.Filename == "" {
			mainModified = true
		}
	}

	if mainModified && config.Conf.IsAutoSyncEnabled() && mainAbsPath != nil {
		return petSync.AutoSync(mainAbsPath)
	}
	return nil
}

func init() {
	RootCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().BoolVarP(&config.Flag.Color, "color", "", false,
		`Enable colorized output (only fzf)`)
	deleteCmd.Flags().StringVarP(&config.Flag.Query, "query", "q", "",
		`Initial value for query`)
	deleteCmd.Flags().StringVarP(&config.Flag.FilterTag, "tag", "t", "",
		`Filter tag`)
	deleteCmd.Flags().BoolVarP(&config.Flag.Force, "force", "f", false,
		`Delete without confirmation prompt`)
}

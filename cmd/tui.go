package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/path"
	"github.com/knqyf263/pet/snippet"
	petSync "github.com/knqyf263/pet/sync"
	"github.com/knqyf263/pet/tui"
	"github.com/spf13/cobra"
)

var tuiCmdFile string

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Launch the Yazi-style three-column interactive TUI",
	Long: `Launch pet's standalone three-column interactive TUI (Categories/Tags | Snippets | Preview).
Tip: Running 'pet' without subcommands launches this TUI directly.
Use 'eval "$(pet init zsh)"' (or bash/fish/pwsh) to bind 'p' for instant shell-integrated launch.`,
	RunE: runTUI,
}

func runTUI(cmd *cobra.Command, args []string) error {
	var snippets snippet.Snippets
	if err := snippets.Load(true); err != nil {
		return err
	}

	frec, _ := snippet.LoadFrecency()

	var syncFn func() error
	if config.Conf.IsAutoSyncEnabled() {
		syncFn = func() error {
			absPath, err := path.NewAbsolutePath(config.Conf.General.SnippetFile)
			if err != nil {
				return err
			}
			return petSync.AutoSync(absPath)
		}
	}

	model := tui.NewModel(snippets.Snippets, frec, tui.Options{
		InitialTag:  config.Flag.FilterTag,
		Query:       config.Flag.Query,
		SortBy:      config.Conf.General.SortBy,
		StartFilter: true,
		SyncFunc:    syncFn,
	})

	prog := tea.NewProgram(model, tea.WithAltScreen())
	finalModel, err := prog.Run()
	if err != nil {
		return err
	}

	m, ok := finalModel.(tui.Model)
	if !ok {
		return nil
	}
	res := m.Result()

	switch res.Action {
	case tui.ActionInsert:
		for _, s := range res.Snippets {
			_ = snippet.RecordUsage(s)
		}
		if len(res.Snippets) == 0 && res.Snippet.Command != "" {
			_ = snippet.RecordUsage(res.Snippet)
		}

		// Hand command back to parent shell to place into the prompt buffer without executing.
		// Note: Do not overwrite last_exec.json here since the command has not been executed yet.
		if tuiCmdFile != "" {
			return os.WriteFile(tuiCmdFile, []byte("INSERT\n"+res.Command+"\n"), 0o600)
		}
		fmt.Fprintln(os.Stdout, res.Command)
		return nil

	case tui.ActionExec:
		for _, s := range res.Snippets {
			_ = snippet.RecordUsage(s)
		}
		if len(res.Snippets) == 0 && res.Snippet.Command != "" {
			_ = snippet.RecordUsage(res.Snippet)
		}

		isBatch := len(res.Snippets) > 1
		var shellOverride []string
		var workDir string
		if !isBatch {
			workDir = res.Snippet.WorkDir
			// Only honor custom shell override for trusted snippet sources.
			if snippet.IsSnippetTrusted(res.Snippet) {
				shellOverride = res.Snippet.Shell
			}
			_ = snippet.SaveLastExec(snippet.LastExec{
				Description: res.Snippet.Description,
				RawCommand:  res.Snippet.Command,
				Command:     res.Command,
				Params:      res.Params,
				Shell:       shellOverride,
				WorkDir:     workDir,
				ExecutedAt:  time.Now().UTC(),
			})
		} else {
			_ = snippet.SaveLastExec(snippet.LastExec{
				RawCommand: res.Command,
				Command:    res.Command,
				Params:     res.Params,
				ExecutedAt: time.Now().UTC(),
			})
		}

		// When launched via the `p` shell wrapper (--cmd-file), hand the command back
		// to the parent shell so `cd`/`export` take effect and it enters shell history.
		if tuiCmdFile != "" && len(shellOverride) == 0 && workDir == "" {
			return os.WriteFile(tuiCmdFile, []byte("EXEC\n"+res.Command+"\n"), 0o600)
		}

		if !config.Flag.Silent {
			fmt.Fprintf(os.Stdout, "> %s\n", res.Command)
		}
		return runWithOptions(res.Command, os.Stdin, os.Stdout, shellOverride, workDir)

	case tui.ActionClip:
		for _, s := range res.Snippets {
			_ = snippet.RecordUsage(s)
		}
		if len(res.Snippets) == 0 && res.Snippet.Command != "" {
			_ = snippet.RecordUsage(res.Snippet)
		}
		if err := clipboard.WriteAll(res.Command); err != nil {
			return err
		}
		fmt.Fprintf(os.Stdout, "Copied: %s\n", res.Command)
		return nil

	case tui.ActionEdit:
		targetFile := res.Snippet.Filename
		if targetFile == "" {
			targetFile = config.Conf.General.SnippetFile
		}
		absPath, err := path.NewAbsolutePath(targetFile)
		if err != nil {
			return err
		}
		before := fileContent(absPath)
		if err := editFile(config.Conf.General.Editor, absPath, 1); err != nil {
			return err
		}
		if before != fileContent(absPath) && config.Conf.IsAutoSyncEnabled() {
			if mainAbs, err := path.NewAbsolutePath(config.Conf.General.SnippetFile); err == nil {
				if filepath.Clean(mainAbs.Get()) == filepath.Clean(absPath.Get()) {
					return petSync.AutoSync(mainAbs)
				}
			}
		}
		return nil

	case tui.ActionPrev:
		if tuiCmdFile != "" {
			if rec, err := snippet.LoadLastExec(); err == nil && rec.Command != "" && len(rec.Shell) == 0 && rec.WorkDir == "" {
				return os.WriteFile(tuiCmdFile, []byte("EXEC\n"+rec.Command+"\n"), 0o600)
			}
		}
		return _prev(os.Stdin, os.Stdout)
	}

	return nil
}

func init() {
	RootCmd.AddCommand(tuiCmd)
	tuiCmd.Flags().StringVarP(&config.Flag.Query, "query", "q", "", "Initial search query")
	tuiCmd.Flags().StringVarP(&config.Flag.FilterTag, "tag", "t", "", "Initial tag category to focus")
	tuiCmd.Flags().BoolVarP(&config.Flag.Silent, "silent", "s", false, "Suppress command header before executing")
}

package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/path"
	"github.com/knqyf263/pet/snippet"
	petSync "github.com/knqyf263/pet/sync"
	"github.com/knqyf263/pet/tui"
	"github.com/spf13/cobra"
)

var saveTags string

var saveCmd = &cobra.Command{
	Use:   "save [command...]",
	Short: "Save a command as a snippet in your external editor",
	Long: `Open a pre-filled [[snippets]] TOML template in $EDITOR/vim so you can quickly
turn a command into a reusable snippet.

Tip: When using the 'p' shell wrapper from 'pet init', running 'p save' with no
arguments automatically captures your previous shell command.`,
	Args: cobra.ArbitraryArgs,
	RunE: runSave,
}

func resolveSaveEditor() string {
	if e := strings.TrimSpace(config.Conf.General.Editor); e != "" {
		return e
	}
	if e := strings.TrimSpace(os.Getenv("VISUAL")); e != "" {
		return e
	}
	if e := strings.TrimSpace(os.Getenv("EDITOR")); e != "" {
		return e
	}
	return "vim"
}

func runSave(cmd *cobra.Command, args []string) error {
	var initialCmd string
	var promptIn io.Reader = os.Stdin

	if len(args) > 0 {
		initialCmd = strings.TrimSpace(strings.Join(args, " "))
	} else if isPipedStdin(os.Stdin) {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		initialCmd = strings.TrimSpace(string(data))
		if tty, err := os.Open("/dev/tty"); err == nil {
			defer tty.Close()
			promptIn = tty
		} else {
			promptIn = nil
		}
	}

	editor := resolveSaveEditor()
	openEditor := func(filePath string, line int) error {
		absPath, err := path.NewAbsolutePath(filePath)
		if err != nil {
			return err
		}
		return editFile(editor, absPath, line)
	}

	return _save(promptIn, os.Stdout, initialCmd, parseTagsFlag(saveTags), openEditor)
}

func _save(promptIn io.Reader, out io.Writer, initialCmd string, defaultTags []string, openEditor func(filePath string, line int) error) error {
	initialCmd = strings.TrimSpace(initialCmd)
	template := tui.FormatNewSnippetTemplate(defaultTags, initialCmd)

	f, err := os.CreateTemp("", "pet-save-*.toml")
	if err != nil {
		return fmt.Errorf("create temp snippet file: %w", err)
	}
	tmpPath := f.Name()
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("chmod temp snippet file: %w", err)
	}
	if _, err := f.WriteString(template); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write temp snippet file: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp snippet file: %w", err)
	}
	defer os.Remove(tmpPath)

	var reader *bufio.Reader
	if promptIn != nil {
		reader = bufio.NewReader(promptIn)
	}

	for {
		// Open with cursor on line 2 (`description = ""`).
		if err := openEditor(tmpPath, 2); err != nil {
			return err
		}

		rawBytes, err := os.ReadFile(tmpPath)
		if err != nil {
			return fmt.Errorf("read temp snippet file: %w", err)
		}
		raw := string(rawBytes)
		if strings.TrimSpace(raw) == "" || raw == template {
			fmt.Fprintln(out, "Canceled")
			return nil
		}

		parsed, parseErr := tui.ParseSnippetTOML(raw, snippet.SnippetInfo{})
		if parseErr == nil {
			var snippets snippet.Snippets
			if err := snippets.Load(false); err != nil {
				return err
			}
			for _, s := range snippets.Snippets {
				if s.Description == parsed.Description {
					parseErr = fmt.Errorf("snippet [%s] already exists", parsed.Description)
					break
				}
			}
			if parseErr == nil {
				parsed.Filename = config.Conf.General.SnippetFile
				snippets.Snippets = append(snippets.Snippets, parsed)
				if err := snippets.Save(); err != nil {
					return err
				}
				fmt.Fprintf(out, "Added [%s]\n", parsed.Description)

				if config.Conf.IsAutoSyncEnabled() && config.Conf.General.SnippetFile != "" {
					filePath, err := path.NewAbsolutePath(config.Conf.General.SnippetFile)
					if err != nil {
						return err
					}
					return petSync.AutoSync(filePath)
				}
				return nil
			}
		}

		fmt.Fprintf(out, "Invalid snippet TOML: %v\n", parseErr)
		if reader == nil {
			return parseErr
		}
		fmt.Fprint(out, "Re-open in editor to fix? [Y/n]: ")
		answer, readErr := reader.ReadString('\n')
		answer = strings.ToLower(strings.TrimSpace(answer))
		if (readErr != nil && answer == "") || answer == "n" || answer == "no" {
			fmt.Fprintln(out, "Canceled")
			return nil
		}
	}
}

func init() {
	RootCmd.AddCommand(saveCmd)
	saveCmd.Flags().StringVar(&saveTags, "tags", "", `Comma or space separated default tags`)
}

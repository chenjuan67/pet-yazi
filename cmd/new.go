package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chzyer/readline"
	"github.com/fatih/color"
	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/path"
	"github.com/knqyf263/pet/snippet"
	petSync "github.com/knqyf263/pet/sync"
	"github.com/spf13/cobra"
)

// newCmd represents the new command
var newCmd = &cobra.Command{
	Use:   "new COMMAND",
	Short: "Create a new snippet",
	Long:  `Create a new snippet (default: $HOME/.config/pet/snippet.toml). Supports interactive prompts, flags (-d/--description, --tags), and piped stdin.`,
	RunE:  new,
}

func CanceledError() error {
	return errors.New("canceled")
}

func scan(prompt string, out io.Writer, in io.ReadCloser, allowEmpty bool) (string, error) {
	f, err := os.CreateTemp("", "pet-")
	if err != nil {
		return "", err
	}
	tempFile := f.Name()
	_ = f.Close()
	defer os.Remove(tempFile) // clean up temp file

	l, err := readline.NewEx(&readline.Config{
		Stdout:            out,
		Stdin:             in,
		Prompt:            prompt,
		HistoryFile:       tempFile,
		InterruptPrompt:   "^C",
		EOFPrompt:         "exit",
		HistorySearchFold: true,
	})

	if err != nil {
		return "", err
	}
	defer l.Close()

	for {
		line, err := l.Readline()
		if err == readline.ErrInterrupt {
			if len(line) == 0 {
				break
			} else {
				continue
			}
		} else if err == io.EOF {
			break
		}

		// If empty string, just ignore tags
		line = strings.TrimSpace(line)
		if line == "" && !allowEmpty {
			continue
		} else if line == "" {
			return "", nil
		}
		return line, nil
	}
	return "", CanceledError()
}

// States of scanMultiLine state machine
const (
	start = iota
	lastLineNotEmpty
	lastLineEmpty
)

func scanMultiLine(prompt string, secondMessage string, out io.Writer, in io.ReadCloser) (string, error) {
	f, err := os.CreateTemp("", "pet-ml-*")
	if err != nil {
		return "", err
	}
	tempFile := f.Name()
	_ = f.Close()
	defer os.Remove(tempFile)

	l, err := readline.NewEx(&readline.Config{
		Stdout:            out,
		Stdin:             in,
		Prompt:            prompt,
		HistoryFile:       tempFile,
		InterruptPrompt:   "^C",
		EOFPrompt:         "exit",
		VimMode:           false,
		HistorySearchFold: true,
	})
	if err != nil {
		return "", err
	}
	defer l.Close()

	state := start
	multiline := ""
	for {
		line, err := l.Readline()
		if err == readline.ErrInterrupt {
			if len(line) == 0 {
				break
			} else {
				continue
			}
		} else if err == io.EOF {
			break
		}

		switch state {
		case start:
			if line == "" {
				continue
			}
			multiline += line
			state = lastLineNotEmpty
			l.SetPrompt(secondMessage)
		case lastLineNotEmpty:
			if line == "" {
				state = lastLineEmpty
				continue
			}
			multiline += "\n" + line
		case lastLineEmpty:
			if line == "" {
				return multiline, nil
			}
			multiline += "\n" + line
			state = lastLineNotEmpty
		}
	}
	return "", errors.New("canceled")
}

// createAndEditSnippet creates and saves a given snippet to the main snippet file
// then opens the configured editor to edit the snippet file at startLine.
func createAndEditSnippet(newSnippet snippet.SnippetInfo, snippets snippet.Snippets, startLine int) error {
	snippets.Snippets = append(snippets.Snippets, newSnippet)
	if err := snippets.Save(); err != nil {
		return err
	}

	// Open snippet for editing
	snippetFile := config.Conf.General.SnippetFile
	snippetFilePath, err := path.NewAbsolutePath(snippetFile)
	if err != nil {
		return err
	}

	editor := config.Conf.General.Editor
	err = editFile(editor, snippetFilePath, startLine)
	if err != nil {
		return err
	}

	if config.Conf.IsAutoSyncEnabled() {
		return petSync.AutoSync(snippetFilePath)
	}

	return nil
}

func countSnippetLines() (int, error) {
	// Count lines in snippet file
	p, err := path.NewAbsolutePath(config.Conf.General.SnippetFile)
	if err != nil {
		return 0, fmt.Errorf("error getting snippet file path: %w", err)
	}

	f, err := os.Open(p.Get())
	if err != nil {
		return 0, fmt.Errorf("could not read snippet file: %w", err)
	}
	defer f.Close()

	lineCount, err := CountLines(f)
	if err != nil {
		return 0, fmt.Errorf("error counting lines in snippet file: %w", err)
	}

	return lineCount, nil
}

func parseTagsFlag(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t'
	})
	var tags []string
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f != "" {
			tags = append(tags, f)
		}
	}
	return tags
}

func isTerminalReader(in io.ReadCloser) bool {
	f, ok := in.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func isPipedStdin(in io.ReadCloser) bool {
	f, ok := in.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) == 0
}

// new creates a new snippet and saves it to the main snippet file
// then syncs the snippet file if configured to do so.
func new(cmd *cobra.Command, args []string) (err error) {
	return _new(os.Stdin, os.Stdout, args)
}

func _new(in io.ReadCloser, out io.Writer, args []string) (err error) {
	var filename string = ""
	var command string
	var description string
	var tags []string

	// Load snippets from the main file only
	var snippets snippet.Snippets
	if err := snippets.Load(false); err != nil {
		return err
	}

	nonInteractive := config.Flag.Description != ""

	if len(args) > 0 {
		command = strings.Join(args, " ")
		if !nonInteractive {
			fmt.Fprintf(color.Output, "%s %s\n", color.HiYellowString("Command>"), command)
		}
	} else if config.Flag.UseEditor {
		lineCount, err := countSnippetLines()
		if err != nil {
			return err
		}
		// Create and save empty snippet
		newSnippet := snippet.SnippetInfo{
			Description: config.Flag.Description,
			Command:     command,
			Tag:         parseTagsFlag(config.Flag.Tags),
		}
		if config.Flag.Shell != "" {
			newSnippet.Shell = strings.Fields(config.Flag.Shell)
		}
		if config.Flag.WorkDir != "" {
			newSnippet.WorkDir = config.Flag.WorkDir
		}

		return createAndEditSnippet(newSnippet, snippets, lineCount+3)
	} else if !config.Flag.UseMultiLine && (isPipedStdin(in) || (nonInteractive && !isTerminalReader(in))) {
		data, readErr := io.ReadAll(in)
		if readErr != nil {
			return readErr
		}
		command = strings.TrimSpace(string(data))
		if command == "" {
			return errors.New("command cannot be empty")
		}
	} else if nonInteractive && isTerminalReader(in) && !config.Flag.UseMultiLine {
		return errors.New("command is required when using -d without piped stdin (pass COMMAND as argument or pipe via stdin)")
	} else {
		if config.Flag.UseMultiLine {
			command, err = scanMultiLine(
				color.YellowString("Command> "),
				color.YellowString(".......> "),
				out, in,
			)
		} else {
			command, err = scan(color.HiYellowString("Command> "), out, in, false)
		}

		if err != nil {
			return err
		}
	}

	if config.Flag.Description != "" {
		description = strings.TrimSpace(config.Flag.Description)
	} else {
		description, err = scan(color.HiGreenString("Description> "), out, in, false)
		if err != nil {
			return err
		}
	}

	if config.Flag.Tags != "" {
		tags = parseTagsFlag(config.Flag.Tags)
	} else if config.Flag.Tag {
		var t string
		if t, err = scan(color.HiCyanString("Tag> "), out, in, true); err != nil {
			return err
		}

		if t != "" {
			tags = strings.Fields(t)
		}
	}

	for _, s := range snippets.Snippets {
		if s.Description == description {
			return fmt.Errorf("snippet [%s] already exists", description)
		}
	}

	if config.Conf.General.SnippetFile != "" {
		filename = config.Conf.General.SnippetFile
	}

	newSnippet := snippet.SnippetInfo{
		Filename:    filename,
		Description: description,
		Command:     command,
		Tag:         tags,
	}
	if config.Flag.Shell != "" {
		newSnippet.Shell = strings.Fields(config.Flag.Shell)
	}
	if config.Flag.WorkDir != "" {
		newSnippet.WorkDir = config.Flag.WorkDir
	}

	snippets.Snippets = append(snippets.Snippets, newSnippet)
	if err = snippets.Save(); err != nil {
		return err
	}

	if config.Conf.IsAutoSyncEnabled() {
		filePath, err := path.NewAbsolutePath(filename)
		if err != nil {
			return err
		}
		return petSync.AutoSync(filePath)
	}

	return nil
}

func init() {
	RootCmd.AddCommand(newCmd)
	newCmd.Flags().BoolVarP(&config.Flag.Tag, "tag", "t", false,
		`Display tag prompt (delimiter: space)`)
	newCmd.Flags().StringVarP(&config.Flag.Description, "description", "d", "",
		`Snippet description (enables non-interactive creation)`)
	newCmd.Flags().StringVar(&config.Flag.Tags, "tags", "",
		`Comma or space separated tags (non-interactive)`)
	newCmd.Flags().StringVar(&config.Flag.Shell, "shell", "",
		`Per-snippet shell override (e.g. "bash -c")`)
	newCmd.Flags().StringVar(&config.Flag.WorkDir, "workdir", "",
		`Per-snippet working directory override`)
	newCmd.Flags().BoolVarP(&config.Flag.UseMultiLine, "multiline", "m", false,
		`Can enter multiline snippet (Double \n to quit)`)
	newCmd.Flags().BoolVarP(&config.Flag.UseEditor, "editor", "e", false,
		`Use editor to create snippet`)
}

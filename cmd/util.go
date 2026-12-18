package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/path"
	"github.com/knqyf263/pet/snippet"
	"gopkg.in/yaml.v3"
)

// SelectedSnippet holds a selected snippet along with its expanded command and parameter values.
type SelectedSnippet struct {
	Snippet snippet.SnippetInfo `json:"snippet" yaml:"snippet"`
	Command string              `json:"command" yaml:"command"`
	Params  map[string]string   `json:"params,omitempty" yaml:"params,omitempty"`
}

func formatSnippetLines(snippets snippet.Snippets) (string, map[string]snippet.SnippetInfo) {
	snippetTexts := map[string]snippet.SnippetInfo{}
	var text string
	for _, s := range snippets.Snippets {
		command := s.Command
		if strings.ContainsAny(command, "\n") {
			command = strings.Replace(command, "\n", "\\n", -1)
		}

		tags := ""
		for _, tag := range s.Tag {
			tags += fmt.Sprintf("#%s ", tag)
		}

		format := "[$description]: $command $tags"
		if config.Conf.General.Format != "" {
			format = config.Conf.General.Format
		}

		t := strings.Replace(format, "$command", command, 1)
		t = strings.Replace(t, "$description", s.Description, 1)
		t = strings.Replace(t, "$tags", tags, 1)

		snippetTexts[t] = s
		if config.Flag.Color || config.Conf.General.Color {
			t = strings.Replace(format, "$command", command, 1)
			t = strings.Replace(t, "$description", color.HiRedString(s.Description), 1)
			t = strings.Replace(t, "$tags", color.HiCyanString(tags), 1)
		}
		text += t + "\n"
	}
	return text, snippetTexts
}

func loadAndFilterTag(tag string) (snippet.Snippets, error) {
	var snippets snippet.Snippets
	if err := snippets.Load(true); err != nil {
		return snippets, fmt.Errorf("load snippet failed: %v", err)
	}

	if len(tag) > 0 {
		var filteredSnippets snippet.Snippets
		for _, s := range snippets.Snippets {
			for _, t := range s.Tag {
				if tag == t {
					filteredSnippets.Snippets = append(filteredSnippets.Snippets, s)
					break
				}
			}
		}
		snippets = filteredSnippets
	}
	return snippets, nil
}

// selectSnippetsRaw runs the interactive selector and returns the raw selected SnippetInfo entries
// without expanding parameters or recording usage.
func selectSnippetsRaw(options []string, tag string) ([]snippet.SnippetInfo, error) {
	snippets, err := loadAndFilterTag(tag)
	if err != nil {
		return nil, err
	}

	text, snippetTexts := formatSnippetLines(snippets)

	var buf bytes.Buffer
	selectCmd := fmt.Sprintf("%s %s",
		config.Conf.General.SelectCmd, strings.Join(options, " "))
	err = run(selectCmd, strings.NewReader(text), &buf)
	if err != nil {
		return nil, nil
	}

	rawOut := strings.TrimSuffix(buf.String(), "\n")
	if rawOut == "" {
		return nil, nil
	}
	lines := strings.Split(rawOut, "\n")
	selected := make([]snippet.SnippetInfo, 0, len(lines))
	for _, line := range lines {
		if s, ok := snippetTexts[line]; ok {
			selected = append(selected, s)
		}
	}
	return selected, nil
}

func filterSnippets(options []string, tag string, raw bool) ([]SelectedSnippet, error) {
	selected, err := selectSnippetsRaw(options, tag)
	if err != nil {
		return nil, err
	}
	if len(selected) == 0 {
		return nil, nil
	}

	// Single snippet selected: handle parameter expansion if not raw
	if len(selected) == 1 && !raw {
		snippetInfo := selected[0]
		specs := dialog.ParseParams(snippetInfo.Command)
		var finalCmd string
		var filledParams map[string]string

		if len(specs) > 0 {
			allowDynamic := snippet.IsSnippetTrusted(snippetInfo)
			if config.Flag.InlineParams || config.Conf.General.InlineParams {
				finalCmd, filledParams, err = dialog.PromptParamsInlineWithOptions(specs, snippetInfo.Command, os.Stdin, os.Stderr, allowDynamic)
				if err != nil {
					return nil, err
				}
			} else {
				finalCmd, filledParams, err = dialog.PromptParamsTUI(specs, snippetInfo.Command, allowDynamic)
				if err != nil {
					return nil, err
				}
			}
		} else {
			finalCmd = dialog.UnescapeParams(snippetInfo.Command)
		}

		_ = snippet.RecordUsage(snippetInfo)
		return []SelectedSnippet{{
			Snippet: snippetInfo,
			Command: finalCmd,
			Params:  filledParams,
		}}, nil
	}

	results := make([]SelectedSnippet, 0, len(selected))
	for _, s := range selected {
		cmdStr := s.Command
		if !raw {
			cmdStr = dialog.UnescapeParams(cmdStr)
		}
		_ = snippet.RecordUsage(s)
		results = append(results, SelectedSnippet{
			Snippet: s,
			Command: cmdStr,
		})
	}
	return results, nil
}

func filter(options []string, tag string, raw bool) (commands []string, err error) {
	selected, err := filterSnippets(options, tag, raw)
	if err != nil {
		return nil, err
	}
	for _, s := range selected {
		commands = append(commands, s.Command)
	}
	return commands, nil
}

// resolveOutputFormat returns "json", "yaml", or "text" based on CLI flags.
func resolveOutputFormat() (string, error) {
	if config.Flag.JSON && config.Flag.YAML {
		return "", errors.New("cannot specify both --json and --yaml")
	}
	if config.Flag.JSON {
		return "json", nil
	}
	if config.Flag.YAML {
		return "yaml", nil
	}
	switch strings.ToLower(strings.TrimSpace(config.Flag.OutputFormat)) {
	case "", "text":
		return "text", nil
	case "json":
		return "json", nil
	case "yaml", "yml":
		return "yaml", nil
	default:
		return "", fmt.Errorf("unsupported output format %q (expected text, json, or yaml)", config.Flag.OutputFormat)
	}
}

func writeStructuredOutput(w io.Writer, format string, data any) error {
	switch format {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(data)
	case "yaml":
		out, err := yaml.Marshal(data)
		if err != nil {
			return err
		}
		_, err = w.Write(out)
		return err
	default:
		return fmt.Errorf("unsupported structured format: %s", format)
	}
}

// selectFile returns a snippet file path from the list of snippets
// options are simply the list of arguments to pass to the select command (ex. --query for fzf)
// tag is used to filter the list of snippets by the tag field in the snippet
func selectFile(options []string, tag string) (snippetFile path.AbsolutePath, err error) {
	var snippets snippet.Snippets
	if err := snippets.Load(true); err != nil {
		return snippetFile, fmt.Errorf("load snippet failed: %v", err)
	}

	// Filter the snippets by specified tag if any
	if 0 < len(tag) {
		var filteredSnippets snippet.Snippets
		for _, snippet := range snippets.Snippets {
			for _, t := range snippet.Tag {
				if tag == t {
					filteredSnippets.Snippets = append(filteredSnippets.Snippets, snippet)
				}
			}
		}
		snippets = filteredSnippets
	}

	// Create a map of (desc, command, tags) string to SnippetInfo
	snippetTexts := map[string]snippet.SnippetInfo{}
	var text string
	for _, s := range snippets.Snippets {
		command := s.Command
		if strings.ContainsAny(command, "\n") {
			command = strings.Replace(command, "\n", "\\n", -1)
		}
		t := fmt.Sprintf("[%s]: %s", s.Description, command)

		tags := ""
		for _, tag := range s.Tag {
			tags += fmt.Sprintf(" #%s", tag)
		}
		t += tags

		snippetTexts[t] = s
		text += t + "\n"
	}

	// Build the select command with options and run it
	var buf bytes.Buffer
	selectCmd := fmt.Sprintf("%s %s",
		config.Conf.General.SelectCmd, strings.Join(options, " "))
	err = run(selectCmd, strings.NewReader(text), &buf)
	if err != nil {
		return nil, err
	}

	// Parse the selected line and return the corresponding snippet file
	// We might have multiple lines selected, but we only care about the first one
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) == 0 {
		return nil, errors.New("no snippet file selected")
	}

	snippetInfo := snippetTexts[lines[0]]
	snippetFile, err = path.NewAbsolutePath(snippetInfo.Filename)
	if err != nil {
		return nil, err
	}
	return snippetFile, nil
}

// CountLines returns the number of lines in a certain buffer
func CountLines(r io.Reader) (int, error) {
	buf := make([]byte, 32*1024)
	count := 0
	lineSep := []byte{'\n'}

	for {
		c, err := r.Read(buf)
		count += bytes.Count(buf[:c], lineSep)

		switch {
		case err == io.EOF:
			return count, nil

		case err != nil:
			return count, err
		}
	}
}

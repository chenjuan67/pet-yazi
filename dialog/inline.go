package dialog

import (
	"fmt"
	"io"
	"strings"

	"github.com/chzyer/readline"
)

// PromptParamsInline prompts for each parameter sequentially in the terminal without
// entering a full-screen TUI. It supports default values, $ENV expansion,
// optional parameters, static multi-value defaults, and dynamic $(cmd) candidates with Tab completion.
func PromptParamsInline(specs []ParamSpec, command string, in io.ReadCloser, out io.Writer) (string, map[string]string, error) {
	return PromptParamsInlineWithOptions(specs, command, in, out, true)
}

// PromptParamsInlineWithOptions is like PromptParamsInline but controls whether dynamic $(cmd)
// expressions may be executed (set allowDynamic=false for untrusted project snippets).
func PromptParamsInlineWithOptions(specs []ParamSpec, command string, in io.ReadCloser, out io.Writer, allowDynamic bool) (string, map[string]string, error) {
	if len(specs) == 0 {
		return UnescapeParams(command), nil, nil
	}

	fmt.Fprintf(out, "Template: %s\n", command)

	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "> ",
		Stdin:           in,
		Stdout:          out,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		return "", nil, err
	}
	defer rl.Close()

	filled := make(map[string]string, len(specs))
	for _, spec := range specs {
		var defaultVal string
		var candidates []string
		if allowDynamic {
			defaultVal, candidates = ResolveSpecCandidates(spec)
		} else {
			defaultVal, candidates = ResolveSpecStatic(spec)
		}

		// Build prompt string with helpful hints
		var hints []string
		if spec.Optional {
			hints = append(hints, "optional")
		}
		if spec.DynamicCmd != "" && !allowDynamic {
			hints = append(hints, "untrusted: dynamic command skipped")
		}
		if defaultVal != "" {
			hints = append(hints, "default: "+defaultVal)
		}
		if len(candidates) > 1 {
			preview := candidates
			if len(preview) > 5 {
				preview = preview[:5]
			}
			hints = append(hints, "options: "+strings.Join(preview, ", "))
		}

		prompt := spec.Name
		if len(hints) > 0 {
			prompt = fmt.Sprintf("%s (%s)", spec.Name, strings.Join(hints, "; "))
		}
		prompt += "> "

		var completer readline.AutoCompleter
		if len(candidates) > 0 {
			items := make([]readline.PrefixCompleterInterface, 0, len(candidates))
			for _, c := range candidates {
				items = append(items, readline.PcItem(c))
			}
			completer = readline.NewPrefixCompleter(items...)
		}

		rl.SetPrompt(prompt)
		rl.Config.AutoComplete = completer

		line, err := rl.Readline()
		if err != nil {
			if err == readline.ErrInterrupt || err == io.EOF {
				return "", nil, ErrCanceled
			}
			return "", nil, err
		}

		val := strings.TrimSpace(line)
		if val == "" {
			if spec.Optional && defaultVal == "" {
				val = ""
			} else {
				val = defaultVal
			}
		}
		filled[spec.Name] = val
	}

	finalCmd := ApplyParams(command, filled)
	return finalCmd, filled, nil
}

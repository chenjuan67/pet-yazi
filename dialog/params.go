package dialog

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	// parameterMultipleValueRegex matches multiple default values in parameters (e.g. |_a_||_b_|).
	parameterMultipleValueRegex = `(\|_.*?_\|)`
	parameterMultipleValueRe    = regexp.MustCompile(parameterMultipleValueRegex)
)

// ParamSpec describes a parsed template parameter.
type ParamSpec struct {
	Name         string
	DefaultValue string
	Optional     bool
	DynamicCmd   string
	MultiValues  []string
}

type paramToken struct {
	start        int
	end          int
	raw          string
	name         string
	defaultValue string
	hasDefault   bool
	optional     bool
	dynamicCmd   string
}

// scanParamTokens parses <...> parameter tokens while respecting \<...\> escapes
// and nested $(...) dynamic commands.
func scanParamTokens(command string) []paramToken {
	var tokens []paramToken
	n := len(command)

	for i := 0; i < n; i++ {
		if command[i] == '\\' && i+1 < n && (command[i+1] == '<' || command[i+1] == '>') {
			i++
			continue
		}
		if command[i] != '<' {
			continue
		}

		// Try to find the matching '>' for this '<'.
		// If we encounter an unescaped '<' outside $(...) before '>', abort this start
		// so that inner '<...>' (e.g. "<a=1 <b>") is matched cleanly.
		j := i + 1
		parenDepth := 0
		valid := false
		for j < n {
			ch := command[j]
			if ch == '\\' && j+1 < n && (command[j+1] == '<' || command[j+1] == '>') {
				j += 2
				continue
			}
			if parenDepth > 0 {
				if ch == '(' {
					parenDepth++
				} else if ch == ')' {
					parenDepth--
				}
				j++
				continue
			}
			if ch == '$' && j+1 < n && command[j+1] == '(' {
				parenDepth = 1
				j += 2
				continue
			}
			if ch == '<' {
				break
			}
			if ch == '>' {
				valid = true
				break
			}
			j++
		}

		if !valid || j == i+1 {
			continue
		}

		inner := command[i+1 : j]
		// Preserve upstream rule: skip if empty or ends with whitespace.
		lastRune, _ := utf8.DecodeLastRuneInString(inner)
		if unicode.IsSpace(lastRune) {
			continue
		}

		rawKey, defaultVal, hasEq := strings.Cut(inner, "=")
		optional := false
		name := rawKey
		if strings.HasSuffix(name, "?") && len(name) > 1 {
			optional = true
			name = strings.TrimSuffix(name, "?")
		}

		dynamicCmd := ""
		if hasEq && strings.HasPrefix(defaultVal, "$(") && strings.HasSuffix(defaultVal, ")") && len(defaultVal) > 3 {
			dynamicCmd = strings.TrimSpace(defaultVal[2 : len(defaultVal)-1])
		}

		tokens = append(tokens, paramToken{
			start:        i,
			end:          j + 1,
			raw:          command[i : j+1],
			name:         name,
			defaultValue: defaultVal,
			hasDefault:   hasEq,
			optional:     optional,
			dynamicCmd:   dynamicCmd,
		})
		i = j
	}

	return tokens
}

// ScanParamRanges returns the [start, end] byte index ranges of parsed parameter tokens in command.
// Escaped \<...\> sequences are excluded, while nested $(...) inside <...> are kept intact.
func ScanParamRanges(command string) [][2]int {
	tokens := scanParamTokens(command)
	if len(tokens) == 0 {
		return nil
	}
	ranges := make([][2]int, len(tokens))
	for i, tok := range tokens {
		ranges[i] = [2]int{tok.start, tok.end}
	}
	return ranges
}

// UnescapeParams converts escaped \< and \> sequences back into literal < and >.
func UnescapeParams(command string) string {
	r := strings.NewReplacer(`\<`, `<`, `\>`, `>`)
	return r.Replace(command)
}

// ParseParams returns ordered unique ParamSpec definitions extracted from command.
func ParseParams(command string) []ParamSpec {
	tokens := scanParamTokens(command)
	if len(tokens) == 0 {
		return nil
	}

	indexByName := make(map[string]int, len(tokens))
	specs := make([]ParamSpec, 0, len(tokens))

	for _, tok := range tokens {
		idx, exists := indexByName[tok.name]
		if !exists {
			spec := ParamSpec{
				Name:         tok.name,
				DefaultValue: "",
				Optional:     tok.optional,
				DynamicCmd:   tok.dynamicCmd,
			}
			if tok.hasDefault {
				spec.DefaultValue = tok.defaultValue
			}
			specs = append(specs, spec)
			indexByName[tok.name] = len(specs) - 1
		} else {
			if tok.hasDefault {
				specs[idx].DefaultValue = tok.defaultValue
				specs[idx].DynamicCmd = tok.dynamicCmd
			}
			if tok.optional {
				specs[idx].Optional = true
			}
		}
	}

	for i := range specs {
		if specs[i].DynamicCmd == "" && specs[i].DefaultValue != "" {
			matches := parameterMultipleValueRe.FindAllStringSubmatch(specs[i].DefaultValue, -1)
			if len(matches) > 0 {
				vals := make([]string, 0, len(matches))
				for _, m := range matches {
					vals = append(vals, m[1][2:len(m[1])-2])
				}
				specs[i].MultiValues = vals
			}
		}
	}

	return specs
}

// MergeParamSpecs extracts and deduplicates ParamSpecs in order across multiple commands.
func MergeParamSpecs(commands []string) []ParamSpec {
	indexByName := make(map[string]int)
	var merged []ParamSpec
	for _, cmd := range commands {
		for _, sp := range ParseParams(cmd) {
			if idx, ok := indexByName[sp.Name]; !ok {
				indexByName[sp.Name] = len(merged)
				merged = append(merged, sp)
			} else {
				if merged[idx].DefaultValue == "" && sp.DefaultValue != "" {
					merged[idx].DefaultValue = sp.DefaultValue
				}
				if merged[idx].DynamicCmd == "" && sp.DynamicCmd != "" {
					merged[idx].DynamicCmd = sp.DynamicCmd
				}
				if len(merged[idx].MultiValues) == 0 && len(sp.MultiValues) > 0 {
					merged[idx].MultiValues = sp.MultiValues
				}
				if sp.Optional {
					merged[idx].Optional = true
				}
			}
		}
	}
	return merged
}

// SearchForParams returns variables from a command (kept compatible with existing callers).
func SearchForParams(command string) [][2]string {
	specs := ParseParams(command)
	if len(specs) == 0 {
		return nil
	}
	ordered := make([][2]string, len(specs))
	for i, s := range specs {
		ordered[i] = [2]string{s.Name, s.DefaultValue}
	}
	return ordered
}

// ApplyParams substitutes parameter tokens with filledInParams and unescapes \< and \>.
// When an optional parameter (<name?> or <name?=default>) is empty, surrounding duplicate
// spaces are collapsed cleanly.
func ApplyParams(command string, filledInParams map[string]string) string {
	tokens := scanParamTokens(command)
	if len(tokens) == 0 {
		return UnescapeParams(command)
	}

	var b strings.Builder
	cursor := 0
	for _, tok := range tokens {
		val := filledInParams[tok.name]
		before := command[cursor:tok.start]

		if tok.optional && val == "" {
			// If both sides of the optional token are spaces, drop one space so
			// "ls <flag?=-la> /tmp" becomes "ls /tmp" instead of "ls  /tmp".
			hasSpaceBefore := strings.HasSuffix(before, " ") || (before == "" && b.Len() > 0 && strings.HasSuffix(b.String(), " "))
			hasSpaceAfter := tok.end < len(command) && command[tok.end] == ' '
			if hasSpaceBefore && hasSpaceAfter {
				b.WriteString(before)
				cursor = tok.end + 1
				continue
			}
		}

		b.WriteString(before)
		b.WriteString(val)
		cursor = tok.end
	}
	b.WriteString(command[cursor:])

	return UnescapeParams(b.String())
}

func insertParams(command string, filledInParams map[string]string) string {
	return ApplyParams(command, filledInParams)
}

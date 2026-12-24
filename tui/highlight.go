package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/knqyf263/pet/dialog"
	"github.com/mattn/go-runewidth"
)

type shellTokKind uint8

const (
	tokPlain shellTokKind = iota
	tokCommand
	tokFlag
	tokOperator
	tokString
	tokParam
	tokMatch
)

// classifyShellBytes assigns a lightweight lexical token kind to every byte of cmd.
// Parsed <param> ranges and search highlight tokens take precedence over syntax colors.
func classifyShellBytes(cmd string, hlTokens []string) []shellTokKind {
	n := len(cmd)
	kinds := make([]shellTokKind, n)
	if n == 0 {
		return kinds
	}

	expectCmd := true
	i := 0
	for i < n {
		b := cmd[i]

		// Whitespace
		if b == ' ' || b == '\t' || b == '\n' || b == '\r' {
			if b == '\n' {
				expectCmd = true
			}
			i++
			continue
		}

		// Collapsed newline symbol "↵" (UTF-8: E2 86 B5)
		if strings.HasPrefix(cmd[i:], "↵") {
			for k := 0; k < len("↵"); k++ {
				kinds[i+k] = tokOperator
			}
			expectCmd = true
			i += len("↵")
			continue
		}

		// Operators: &&, ||, >>, 2>&1, |, ;, >, <
		if strings.HasPrefix(cmd[i:], "&&") || strings.HasPrefix(cmd[i:], "||") {
			kinds[i], kinds[i+1] = tokOperator, tokOperator
			expectCmd = true
			i += 2
			continue
		}
		if b == '|' || b == ';' {
			kinds[i] = tokOperator
			expectCmd = true
			i++
			continue
		}
		if strings.HasPrefix(cmd[i:], ">>") || strings.HasPrefix(cmd[i:], "2>") || strings.HasPrefix(cmd[i:], "&>") {
			kinds[i], kinds[i+1] = tokOperator, tokOperator
			i += 2
			continue
		}
		if b == '>' || b == '<' || b == '&' {
			// Skip '<' when it starts a <param> (overlaid later as tokParam)
			kinds[i] = tokOperator
			if b == '&' {
				expectCmd = true
			}
			i++
			continue
		}

		// Quoted string: '...' or "..."
		if b == '\'' || b == '"' {
			quote := b
			start := i
			i++
			for i < n {
				if quote == '"' && cmd[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if cmd[i] == quote {
					i++
					break
				}
				i++
			}
			for k := start; k < i; k++ {
				kinds[k] = tokString
			}
			expectCmd = false
			continue
		}

		// Regular word token
		start := i
		for i < n {
			c := cmd[i]
			if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '|' || c == ';' || c == '>' {
				break
			}
			if c == '&' && (strings.HasPrefix(cmd[i:], "&&") || strings.HasPrefix(cmd[i:], "&>")) {
				break
			}
			if c == '\'' || c == '"' {
				break
			}
			i++
		}
		if i == start {
			i++
			continue
		}
		word := cmd[start:i]

		if expectCmd {
			// Environment variable assignment prefix like FOO=bar stays plain and keeps expecting command
			if eq := strings.IndexByte(word, '='); eq > 0 && !strings.HasPrefix(word, "-") {
				continue
			}
			for k := start; k < i; k++ {
				kinds[k] = tokCommand
			}
			// Wrapper commands keep expecting the wrapped command next
			switch word {
			case "sudo", "env", "time", "command", "nohup", "exec":
				expectCmd = true
			default:
				expectCmd = false
			}
			continue
		}

		if strings.HasPrefix(word, "-") && len(word) > 1 {
			endFlag := i
			if eq := strings.IndexByte(word, '='); eq > 0 {
				endFlag = start + eq
			}
			for k := start; k < endFlag; k++ {
				kinds[k] = tokFlag
			}
		}
	}

	// Overlay parsed <param> ranges
	for _, r := range dialog.ScanParamRanges(cmd) {
		for k := r[0]; k < r[1] && k < n; k++ {
			kinds[k] = tokParam
		}
	}

	// Overlay active search highlight tokens (case-insensitive)
	if len(hlTokens) > 0 {
		lowerCmd := strings.ToLower(cmd)
		if len(lowerCmd) == n {
			for _, tok := range hlTokens {
				if tok == "" {
					continue
				}
				searchFrom := 0
				for searchFrom < n {
					idx := strings.Index(lowerCmd[searchFrom:], tok)
					if idx < 0 {
						break
					}
					s := searchFrom + idx
					for k := s; k < s+len(tok) && k < n; k++ {
						kinds[k] = tokMatch
					}
					searchFrom = s + len(tok)
				}
			}
		}
	}

	return kinds
}

func styleForShellTok(kind shellTokKind, active, detail bool) lipgloss.Style {
	switch kind {
	case tokParam:
		return styleParamToken
	case tokMatch:
		return styleMatchHL
	case tokOperator:
		return lipgloss.NewStyle().Foreground(activeTheme.Pink)
	case tokCommand:
		if detail || active {
			return lipgloss.NewStyle().Foreground(activeTheme.Teal)
		}
		return lipgloss.NewStyle().Foreground(activeTheme.Subtext0)
	case tokFlag:
		if detail || active {
			return lipgloss.NewStyle().Foreground(activeTheme.Blue)
		}
		return lipgloss.NewStyle().Foreground(activeTheme.Overlay2)
	case tokString:
		if detail || active {
			return lipgloss.NewStyle().Foreground(activeTheme.Green)
		}
		return lipgloss.NewStyle().Foreground(activeTheme.Overlay2)
	default:
		if detail {
			return styleDescNormal
		}
		if active {
			return styleCmdActive
		}
		return styleCmdDim
	}
}

// renderShellSingleLine renders a syntax-highlighted single-line command truncated to maxW columns.
func renderShellSingleLine(flatStr string, maxW int, active bool, hlTokens []string) string {
	s, _ := renderShellSingleLineWithBg(flatStr, maxW, active, hlTokens, "")
	return s
}

// renderShellSingleLineWithBg renders a syntax-highlighted single-line command truncated to maxW
// columns, optionally applying a uniform background color to every token (for seamless full-card
// selection highlight), and returns both the rendered string and its exact terminal column width.
func renderShellSingleLineWithBg(flatStr string, maxW int, active bool, hlTokens []string, bg lipgloss.Color) (string, int) {
	if maxW < 6 {
		maxW = 6
	}
	kinds := classifyShellBytes(flatStr, hlTokens)

	truncated := runewidth.StringWidth(flatStr) > maxW
	limitW := maxW
	if truncated {
		limitW = maxW - 1
	}

	var out strings.Builder
	var seg strings.Builder
	var curKind shellTokKind
	usedW := 0

	flush := func() {
		if seg.Len() == 0 {
			return
		}
		st := styleForShellTok(curKind, active, false)
		if bg != "" {
			st = st.Background(bg)
		}
		out.WriteString(st.Render(seg.String()))
		seg.Reset()
	}

	for byteIdx, r := range flatStr {
		rw := runewidth.RuneWidth(r)
		if rw == 0 {
			rw = 1
		}
		if usedW+rw > limitW {
			break
		}
		k := tokPlain
		if byteIdx < len(kinds) {
			k = kinds[byteIdx]
		}
		if seg.Len() > 0 && k != curKind {
			flush()
		}
		curKind = k
		seg.WriteRune(r)
		usedW += rw
	}
	flush()
	if truncated {
		ellSt := styleMuted
		if bg != "" {
			ellSt = ellSt.Background(bg)
		}
		out.WriteString(ellSt.Render("…"))
		usedW++
	}
	return out.String(), usedW
}

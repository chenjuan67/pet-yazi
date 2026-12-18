package dialog

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ErrCanceled is returned when the user cancels a parameter prompt.
var ErrCanceled = errors.New("canceled")

type promptField struct {
	spec       ParamSpec
	input      textinput.Model
	candidates []string
	candIdx    int
	loading    bool
	userEdited bool
}

type dynamicCandidatesMsg struct {
	fieldIdx   int
	candidates []string
	err        error
}

type paramsPromptModel struct {
	command      string
	fields       []promptField
	focus        int
	allowDynamic bool
	width        int
	height       int
	canceled     bool
	confirmed    bool
}

var (
	promptBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("81")).
				Padding(1, 2)
	promptLabelStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("114"))
	promptDimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))
	promptCmdStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Background(lipgloss.Color("235")).
			Padding(0, 1)
)

func newParamsPromptModel(specs []ParamSpec, command string, allowDynamic bool) paramsPromptModel {
	fields := make([]promptField, len(specs))
	for i, sp := range specs {
		defVal, cands := ResolveSpecStatic(sp)
		ti := textinput.New()
		ti.SetValue(defVal)
		ti.CharLimit = 1024
		if sp.Optional {
			ti.Placeholder = "(optional)"
		}
		if sp.DynamicCmd != "" {
			if allowDynamic {
				ti.Placeholder = "loading candidates..."
			} else {
				ti.Placeholder = "(untrusted: dynamic command skipped)"
			}
		}
		if i == 0 {
			ti.Focus()
		}
		fields[i] = promptField{
			spec:       sp,
			input:      ti,
			candidates: cands,
			loading:    allowDynamic && sp.DynamicCmd != "",
		}
	}
	return paramsPromptModel{
		command:      command,
		fields:       fields,
		allowDynamic: allowDynamic,
		width:        90,
		height:       24,
	}
}

func (m paramsPromptModel) Init() tea.Cmd {
	cmds := []tea.Cmd{textinput.Blink}
	if m.allowDynamic {
		for i, f := range m.fields {
			if f.spec.DynamicCmd == "" {
				continue
			}
			idx := i
			dynCmd := f.spec.DynamicCmd
			cmds = append(cmds, func() tea.Msg {
				cands, err := ResolveDynamicCandidates(dynCmd)
				return dynamicCandidatesMsg{fieldIdx: idx, candidates: cands, err: err}
			})
		}
	}
	return tea.Batch(cmds...)
}

func (m paramsPromptModel) currentParams() map[string]string {
	out := make(map[string]string, len(m.fields))
	for _, f := range m.fields {
		out[f.spec.Name] = strings.TrimSpace(f.input.Value())
	}
	return out
}

func (m paramsPromptModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		inW := m.width - 10
		if inW < 20 {
			inW = 20
		}
		for i := range m.fields {
			m.fields[i].input.Width = inW
		}
		return m, nil

	case dynamicCandidatesMsg:
		if msg.fieldIdx >= 0 && msg.fieldIdx < len(m.fields) {
			f := &m.fields[msg.fieldIdx]
			f.loading = false
			if msg.err == nil && len(msg.candidates) > 0 {
				f.candidates = msg.candidates
				if !f.userEdited && strings.TrimSpace(f.input.Value()) == "" {
					f.input.SetValue(msg.candidates[0])
					f.input.CursorEnd()
				}
			}
			if f.spec.Optional {
				f.input.Placeholder = "(optional)"
			} else {
				f.input.Placeholder = ""
			}
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.canceled = true
			return m, tea.Quit
		case "tab":
			if len(m.fields) > 0 {
				m.fields[m.focus].input.Blur()
				m.focus = (m.focus + 1) % len(m.fields)
				m.fields[m.focus].input.Focus()
			}
			return m, nil
		case "shift+tab":
			if len(m.fields) > 0 {
				m.fields[m.focus].input.Blur()
				m.focus = (m.focus - 1 + len(m.fields)) % len(m.fields)
				m.fields[m.focus].input.Focus()
			}
			return m, nil
		case "down":
			if len(m.fields) > 0 {
				f := &m.fields[m.focus]
				if len(f.candidates) > 1 {
					f.candIdx = (f.candIdx + 1) % len(f.candidates)
					f.input.SetValue(f.candidates[f.candIdx])
					f.input.CursorEnd()
					f.userEdited = true
				}
			}
			return m, nil
		case "up":
			if len(m.fields) > 0 {
				f := &m.fields[m.focus]
				if len(f.candidates) > 1 {
					f.candIdx = (f.candIdx - 1 + len(f.candidates)) % len(f.candidates)
					f.input.SetValue(f.candidates[f.candIdx])
					f.input.CursorEnd()
					f.userEdited = true
				}
			}
			return m, nil
		case "ctrl+u", "ctrl+k":
			if len(m.fields) > 0 {
				m.fields[m.focus].input.SetValue("")
				m.fields[m.focus].userEdited = true
			}
			return m, nil
		case "enter":
			m.confirmed = true
			return m, tea.Quit
		}

		if len(m.fields) > 0 {
			before := m.fields[m.focus].input.Value()
			var cmd tea.Cmd
			m.fields[m.focus].input, cmd = m.fields[m.focus].input.Update(msg)
			if m.fields[m.focus].input.Value() != before {
				m.fields[m.focus].userEdited = true
			}
			return m, cmd
		}
	}
	return m, nil
}

func (m paramsPromptModel) View() string {
	w := m.width
	if w < 48 {
		w = 48
	}
	innerW := w - 8
	if innerW < 30 {
		innerW = 30
	}

	var b strings.Builder
	b.WriteString(promptLabelStyle.Render("Fill Parameters") + "  " +
		promptDimStyle.Render("Tab/Shift+Tab: switch · ↑/↓: candidates · Ctrl+U: clear · Enter: confirm · Esc: cancel") + "\n\n")

	preview := ApplyParams(m.command, m.currentParams())
	b.WriteString(promptDimStyle.Render("Live Command Preview") + "\n")
	b.WriteString(promptCmdStyle.Width(innerW).MaxWidth(innerW).Render(preview) + "\n\n")

	for i, f := range m.fields {
		lbl := f.spec.Name
		if f.spec.Optional {
			lbl += " (optional)"
		}
		if f.loading {
			lbl += " [loading...]"
		} else if len(f.candidates) > 1 {
			lbl += fmt.Sprintf(" [↑/↓ %d/%d]", f.candIdx+1, len(f.candidates))
		}
		if i == m.focus {
			b.WriteString(promptLabelStyle.Render("▸ "+lbl) + "\n")
		} else {
			b.WriteString(promptDimStyle.Render("  "+lbl) + "\n")
		}
		b.WriteString("  " + f.input.View() + "\n\n")
	}

	return promptBorderStyle.Width(w - 2).Render(strings.TrimRight(b.String(), "\n"))
}

// PromptParamsTUI launches a Bubble Tea parameter prompt with live preview, $ENV expansion,
// optional parameters, static multi-values, and async dynamic $(cmd) candidates.
func PromptParamsTUI(specs []ParamSpec, command string, allowDynamic bool) (string, map[string]string, error) {
	if len(specs) == 0 {
		return UnescapeParams(command), nil, nil
	}

	m := newParamsPromptModel(specs, command, allowDynamic)
	prog := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := prog.Run()
	if err != nil {
		return "", nil, err
	}
	pm, ok := finalModel.(paramsPromptModel)
	if !ok || pm.canceled || !pm.confirmed {
		return "", nil, ErrCanceled
	}
	filled := pm.currentParams()
	return ApplyParams(command, filled), filled, nil
}

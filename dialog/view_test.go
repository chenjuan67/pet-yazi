package dialog

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParamsPromptModel_StaticEnvAndCandidates(t *testing.T) {
	t.Setenv("PET_TEST_HOST", "api.example.com")
	cmd := "curl https://<host=$PET_TEST_HOST>/<env=|_dev_||_prod_|> <flag?>"
	specs := ParseParams(cmd)
	require.Len(t, specs, 3)

	m := newParamsPromptModel(specs, cmd, true)
	// Field 0 resolves $PET_TEST_HOST immediately
	assert.Equal(t, "api.example.com", m.fields[0].input.Value())
	// Field 1 resolves multi-values immediately
	assert.Equal(t, "dev", m.fields[1].input.Value())
	assert.Equal(t, []string{"dev", "prod"}, m.fields[1].candidates)

	// Tab to field 1, Down cycles to "prod"
	u, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = u.(paramsPromptModel)
	assert.Equal(t, 1, m.focus)

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = u.(paramsPromptModel)
	assert.Equal(t, "prod", m.fields[1].input.Value())

	// Enter confirms
	u, quitCmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(paramsPromptModel)
	assert.NotNil(t, quitCmd)
	assert.True(t, m.confirmed)
	assert.False(t, m.canceled)

	filled := m.currentParams()
	assert.Equal(t, "curl https://api.example.com/prod ", ApplyParams(cmd, filled))
}

func TestParamsPromptModel_AsyncDynamicAndUntrusted(t *testing.T) {
	cmd := "git checkout <branch=$(echo main)>"
	specs := ParseParams(cmd)
	require.Len(t, specs, 1)

	// Trusted: marks field loading and fills on dynamicCandidatesMsg
	m := newParamsPromptModel(specs, cmd, true)
	assert.True(t, m.fields[0].loading)
	assert.Equal(t, "", m.fields[0].input.Value())

	u, _ := m.Update(dynamicCandidatesMsg{fieldIdx: 0, candidates: []string{"main", "dev"}})
	m = u.(paramsPromptModel)
	assert.False(t, m.fields[0].loading)
	assert.Equal(t, "main", m.fields[0].input.Value())
	assert.Equal(t, []string{"main", "dev"}, m.fields[0].candidates)

	// Esc cancels cleanly
	u, quitCmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = u.(paramsPromptModel)
	assert.NotNil(t, quitCmd)
	assert.True(t, m.canceled)

	// Untrusted: does NOT mark loading or execute dynamic command
	untrusted := newParamsPromptModel(specs, cmd, false)
	assert.False(t, untrusted.fields[0].loading)
	assert.Contains(t, untrusted.fields[0].input.Placeholder, "untrusted")
}

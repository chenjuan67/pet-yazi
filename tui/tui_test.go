package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildCategoriesAndFilterSort(t *testing.T) {
	s1 := snippet.SnippetInfo{
		Filename:    "/home/user/.config/pet/snippet.toml",
		Description: "git status",
		Command:     "git status",
		Tag:         []string{"git"},
	}
	s2 := snippet.SnippetInfo{
		Filename:    "/tmp/repo/.pet.toml",
		Description: "build project",
		Command:     "make build",
		Tag:         []string{"build", "go"},
	}
	s3 := snippet.SnippetInfo{
		Filename:    "/home/user/.config/pet/snippet.toml",
		Description: "docker logs",
		Command:     "docker logs -f <container>",
		Tag:         []string{"docker", "git"},
	}
	all := []snippet.SnippetInfo{s1, s2, s3}
	frec := &snippet.FrecencyStore{
		Entries: map[string]snippet.FrecencyEntry{
			snippet.SnippetKey(s1): {Count: 5, LastUsed: time.Now().UTC()},
		},
	}

	cats := BuildCategories(all, frec)
	require.GreaterOrEqual(t, len(cats), 6)
	assert.Equal(t, CategoryAll, cats[0].Kind)
	assert.Equal(t, 3, cats[0].Count)
	assert.Equal(t, CategoryRecent, cats[1].Kind)
	assert.Equal(t, 1, cats[1].Count)
	assert.Equal(t, CategoryProject, cats[2].Kind)
	assert.Equal(t, 1, cats[2].Count)
	// Most frequent tag (#git, count 2) should appear first among tags
	assert.Equal(t, CategoryTag, cats[3].Kind)
	assert.Equal(t, "git", cats[3].Name)
	assert.Equal(t, 2, cats[3].Count)

	// Filter by #git tag
	gitSnips := FilterAndSort(all, cats[3], "", SortDescription, frec)
	require.Len(t, gitSnips, 2)
	assert.Equal(t, "docker logs", gitSnips[0].Description)
	assert.Equal(t, "git status", gitSnips[1].Description)
}

func TestModel_MillerNavigationWhichKeyAndMultiSelect(t *testing.T) {
	s1 := snippet.SnippetInfo{
		Filename:    "/tmp/repo/.pet.toml",
		Description: "run tests",
		Command:     "go test ./...",
		Tag:         []string{"go"},
	}
	s2 := snippet.SnippetInfo{
		Filename:    "/home/user/.config/pet/snippet.toml",
		Description: "check branch",
		Command:     "git branch",
		Tag:         []string{"git"},
	}
	m := NewModel([]snippet.SnippetInfo{s1, s2}, nil, Options{})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = u.(Model)

	// Focus left column with 'h', move down with 'j', return to middle with 'l'
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = u.(Model)
	assert.Equal(t, focusCategories, m.focus)

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	m = u.(Model)
	assert.Equal(t, focusList, m.focus)

	// Press 'g' -> opens Which-key goto popup; press 'p' -> switches to Project category
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	m = u.(Model)
	assert.Equal(t, whichKeyGoto, m.whichKey)
	assert.Contains(t, m.View(), "Goto (g)")

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	m = u.(Model)
	assert.Equal(t, whichKeyNone, m.whichKey)
	assert.Equal(t, CategoryProject, m.activeCategory().Kind)
	require.Len(t, m.filtered, 1)
	assert.Equal(t, "run tests", m.filtered[0].Description)

	// Back to All via 'g' -> 'a'
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = u.(Model)
	require.Len(t, m.filtered, 2)

	// Multi-select both items with Space and press Enter -> chains commands with "; "
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	m = u.(Model)
	assert.Len(t, m.selected, 2)
	assert.Contains(t, m.View(), "SEL 2")

	u, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(Model)
	assert.NotNil(t, cmd)
	res := m.Result()
	assert.Equal(t, ActionInsert, res.Action)
	assert.Equal(t, "go test ./...; git branch", res.Command)

	// Pressing 'x' on a single snippet triggers immediate ActionExec
	m2 := NewModel([]snippet.SnippetInfo{s1, s2}, nil, Options{})
	u2, cmd2 := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m2 = u2.(Model)
	assert.NotNil(t, cmd2)
	assert.Equal(t, ActionExec, m2.Result().Action)
}

func TestModel_ParamsAndBatchDelete(t *testing.T) {
	origConf := config.Conf
	defer func() { config.Conf = origConf }()

	tmpDir := t.TempDir()
	snippetFile := filepath.Join(tmpDir, "snippet.toml")
	initial := &snippet.Snippets{
		Snippets: []snippet.SnippetInfo{
			{Filename: snippetFile, Description: "greet", Command: "echo <msg=hello>"},
			{Filename: snippetFile, Description: "bye", Command: "echo bye"},
		},
	}
	config.Conf.General.SnippetFile = snippetFile
	config.Conf.General.DisableProjectSnippets = true
	require.NoError(t, initial.Save())

	m := NewModel(initial.Snippets, nil, Options{})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 114, Height: 28})
	m = u.(Model)

	// Press 's' -> 'd' to sort by description (bye first, greet second)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = u.(Model)
	assert.Equal(t, whichKeySort, m.whichKey)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = u.(Model)
	assert.Equal(t, SortDescription, m.sortMode)
	assert.Equal(t, "bye", m.filtered[0].Description)

	// Move to 'greet' and press Enter -> enters modeParams
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(Model)
	assert.Equal(t, modeParams, m.mode)
	assert.Contains(t, m.View(), "Live Command Preview")

	// Esc back, delete 'greet' via 'd' -> 'y'
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = u.(Model)
	assert.Equal(t, modeConfirmDelete, m.mode)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	m = u.(Model)
	assert.Equal(t, modeBrowse, m.mode)
	require.Len(t, m.filtered, 1)
	assert.Equal(t, "bye", m.filtered[0].Description)
}

func TestModel_WrapAroundNavigation(t *testing.T) {
	snips := []snippet.SnippetInfo{
		{Filename: "/tmp/snippet.toml", Description: "first", Command: "echo 1", Tag: []string{"a"}},
		{Filename: "/tmp/snippet.toml", Description: "second", Command: "echo 2", Tag: []string{"b"}},
		{Filename: "/tmp/snippet.toml", Description: "third", Command: "echo 3", Tag: []string{"c"}},
	}
	m := NewModel(snips, nil, Options{})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	m = u.(Model)
	require.Len(t, m.filtered, 3)

	// Press 'k' at index 0 -> wraps to last (index 2)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	m = u.(Model)
	assert.Equal(t, 2, m.cursor)

	// Press 'j' at last index (2) -> wraps back to 0
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = u.(Model)
	assert.Equal(t, 0, m.cursor)

	// Categories left column also wraps both ways
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = u.(Model)
	assert.Equal(t, focusCategories, m.focus)
	lastCat := len(m.categories) - 1
	require.Greater(t, lastCat, 0)

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	m = u.(Model)
	assert.Equal(t, lastCat, m.catCursor)

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = u.(Model)
	assert.Equal(t, 0, m.catCursor)

	// Switch back to list pane; filter mode ('f') down/up also wraps
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	m = u.(Model)
	assert.True(t, m.searching)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = u.(Model)
	assert.Equal(t, 2, m.cursor)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = u.(Model)
	assert.Equal(t, 0, m.cursor)
}

func TestView_LongCommandAndCJKNeverOverflowWidthOrHeight(t *testing.T) {
	longURL := "https://example.com/api/v2/very/deep/nested/resource/path/without/any/spaces/whatsoever?token=abcdefghijklmnopqrstuvwxyz0123456789&filter=super_long_unbreakable_query_parameter_value_1234567890"
	longCmd := "curl -sS -X POST -H 'Authorization: Bearer <token=super_long_default_token_value_without_spaces_1234567890>' " + longURL + " --data '{\"key\":\"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\"}' | jq '.items[]'"
	snips := []snippet.SnippetInfo{
		{
			Filename:    "/home/user/.config/pet/snippet.toml",
			Description: "这是一个非常非常长的中文命令描述用于测试宽字符截断和右侧预览面板不会把中间栏挤走",
			Command:     longCmd,
			Tag:         []string{"中文标签", "network", "very-long-tag-name-for-testing-overflow"},
			WorkDir:     "/very/long/workspace/directory/path/that/could/otherwise/overflow/the/preview/pane",
			Output:      strings.Repeat("line output without spaces 1234567890abcdefghijklmnopqrstuvwxyz\n", 12),
		},
	}

	for _, sz := range [][2]int{{80, 24}, {100, 28}, {120, 30}} {
		w, h := sz[0], sz[1]
		m := NewModel(snips, nil, Options{})
		u, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		m = u.(Model)

		for _, wk := range []whichKeyKind{whichKeyNone, whichKeyGoto} {
			m.whichKey = wk
			out := m.View()
			lines := strings.Split(out, "\n")
			assert.LessOrEqual(t, len(lines), h, "height overflow at %dx%d (wk=%d): got %d lines", w, h, wk, len(lines))
			for i, line := range lines {
				lw := lipgloss.Width(line)
				assert.LessOrEqual(t, lw, w, "width overflow at %dx%d line %d (wk=%d): got %d > %d", w, h, i, wk, lw, w)
			}
		}
	}
}

func TestModel_DescriptionTagOnlySearchAndLeftColumnTagSearch(t *testing.T) {
	snips := []snippet.SnippetInfo{
		{
			Filename:    "/tmp/snippet.toml",
			Description: "list containers",
			Command:     "docker ps --format=secretflag123",
			Tag:         []string{"docker", "ops"},
		},
		{
			Filename:    "/tmp/snippet.toml",
			Description: "check branches",
			Command:     "git branch -a",
			Tag:         []string{"git"},
		},
	}

	m := NewModel(snips, nil, Options{})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 110, Height: 28})
	m = u.(Model)

	// Tag label should have no '#' prefix
	for _, c := range m.categories {
		if c.Kind == CategoryTag {
			assert.False(t, strings.HasPrefix(c.Label(), "#"))
		}
	}

	// Middle column search: "secretflag123" is ONLY in Command -> must NOT match
	res := FilterAndSort(snips, Category{Kind: CategoryAll}, "secretflag123", SortDescription, nil)
	assert.Empty(t, res)

	// Middle column search: matches Description ("containers") and Tag ("ops")
	res = FilterAndSort(snips, Category{Kind: CategoryAll}, "containers ops", SortDescription, nil)
	require.Len(t, res, 1)
	assert.Equal(t, "list containers", res[0].Description)

	// Focus left column and press 'f' -> activates catSearching (filter)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = u.(Model)
	assert.Equal(t, focusCategories, m.focus)

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	m = u.(Model)
	assert.True(t, m.catSearching)
	assert.False(t, m.searching)

	// Type "doc" -> filters left column to only the "docker" tag (hiding All/Recent/Project)
	for _, r := range "doc" {
		u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = u.(Model)
	}
	require.Len(t, m.categories, 1)
	assert.Equal(t, CategoryTag, m.categories[0].Kind)
	assert.Equal(t, "docker", m.categories[0].Name)
	require.Len(t, m.filtered, 1)
	assert.Equal(t, "list containers", m.filtered[0].Description)

	// Press Enter -> confirms "docker" tag, clears transient left filter, restores all categories with "docker" active, and focuses middle column
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(Model)
	assert.False(t, m.catSearching)
	assert.Equal(t, "", m.catSearchInput.Value())
	assert.Equal(t, len(m.allCategories), len(m.categories))
	assert.Equal(t, "docker", m.activeCategory().Name)
	assert.Equal(t, focusList, m.focus)

	// Middle column 'f' filter: Esc inside 'f' immediately cancels & clears (non-persistent)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	m = u.(Model)
	for _, r := range "nomatchxyz" {
		u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = u.(Model)
	}
	assert.Empty(t, m.filtered)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = u.(Model)
	assert.False(t, m.searching)
	assert.Equal(t, "", m.searchInput.Value())
	assert.Len(t, m.filtered, 1)
}

func TestModel_YaziFindAndJumpNextPrev(t *testing.T) {
	snips := []snippet.SnippetInfo{
		{Filename: "/tmp/snippet.toml", Description: "alpha task", Command: "echo a", Tag: []string{"ops"}},
		{Filename: "/tmp/snippet.toml", Description: "docker build", Command: "docker build .", Tag: []string{"docker"}},
		{Filename: "/tmp/snippet.toml", Description: "git status", Command: "git status", Tag: []string{"git"}},
		{Filename: "/tmp/snippet.toml", Description: "docker compose up", Command: "docker compose up", Tag: []string{"docker-compose"}},
	}

	m := NewModel(snips, nil, Options{})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 110, Height: 28})
	m = u.(Model)
	// Sort by description so order is deterministic: 0=alpha, 1=docker build, 2=docker compose up, 3=git status
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = u.(Model)
	require.Len(t, m.filtered, 4)

	// Press '/' in middle column -> opens Find mode (FND) without hiding any rows
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = u.(Model)
	assert.True(t, m.finding)
	assert.Contains(t, m.View(), "FND")

	for _, r := range "docker" {
		u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = u.(Model)
	}
	// List still has all 4 items (not filtered!) and cursor jumped to index 1 ("docker build")
	assert.Len(t, m.filtered, 4)
	assert.Equal(t, 1, m.cursor)

	// Enter exits find input, keeping findQuery; 'n' jumps to index 2, next 'n' wraps to 1, 'N' goes back to 2
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(Model)
	assert.False(t, m.finding)

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m = u.(Model)
	assert.Equal(t, 2, m.cursor)

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m = u.(Model)
	assert.Equal(t, 1, m.cursor)

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'N'}})
	m = u.(Model)
	assert.Equal(t, 2, m.cursor)

	// Left column '/' finds matching tags without hiding All/Recent/Project
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = u.(Model)
	totalCats := len(m.categories)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = u.(Model)
	for _, r := range "doc" {
		u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = u.(Model)
	}
	assert.Len(t, m.categories, totalCats)
	assert.Equal(t, CategoryTag, m.activeCategory().Kind)
	assert.Contains(t, m.activeCategory().Name, "docker")
}

func TestModel_RightPaneVimEditorAndJKEscape(t *testing.T) {
	origConf := config.Conf
	defer func() { config.Conf = origConf }()

	tmpDir := t.TempDir()
	snippetFile := filepath.Join(tmpDir, "snippet.toml")
	initial := &snippet.Snippets{
		Snippets: []snippet.SnippetInfo{
			{
				Filename:    snippetFile,
				Description: "old desc",
				Command:     "echo old",
				Tag:         []string{"demo"},
			},
		},
	}
	config.Conf.General.SnippetFile = snippetFile
	config.Conf.General.DisableProjectSnippets = true
	require.NoError(t, initial.Save())

	m := NewModel(initial.Snippets, nil, Options{})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 110, Height: 28})
	m = u.(Model)

	// Press 'l' from middle column -> enters right-pane Vim Normal mode (V-N)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	m = u.(Model)
	assert.Equal(t, focusPreview, m.focus)
	assert.Equal(t, vimNormal, m.editor.mode)
	assert.Contains(t, m.View(), "V-N")

	// Press 'c' on Description field -> clears field and enters Insert mode (V-I)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = u.(Model)
	assert.Equal(t, vimInsert, m.editor.mode)
	assert.Contains(t, m.View(), "V-I")

	// Type "new desc" then fast "jk" -> exits Insert mode and strips trailing 'j'
	for _, r := range "new desc" {
		u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = u.(Model)
	}
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	m = u.(Model)
	assert.Equal(t, vimNormal, m.editor.mode)
	assert.Equal(t, "new desc", m.editor.descIn.Value())
	assert.True(t, m.editor.dirty)

	// Pressing 'h' with unsaved changes stays in preview editor and warns
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = u.(Model)
	assert.Equal(t, focusPreview, m.focus)
	assert.True(t, m.statusErr)

	// Verify editor view never overflows width/height
	out := m.View()
	lines := strings.Split(out, "\n")
	assert.LessOrEqual(t, len(lines), 28)
	for i, line := range lines {
		assert.LessOrEqual(t, lipgloss.Width(line), 110, "line %d overflow", i)
	}

	// Execute ":wq" -> saves to disk and returns focus to middle column
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{':'}})
	m = u.(Model)
	assert.Equal(t, vimCommand, m.editor.mode)
	for _, r := range "wq" {
		u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = u.(Model)
	}
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(Model)
	assert.Equal(t, focusList, m.focus)
	require.Len(t, m.filtered, 1)
	assert.Equal(t, "new desc", m.filtered[0].Description)

	// Reload from disk independently to verify persistence
	var reloaded snippet.Snippets
	require.NoError(t, reloaded.Load(false))
	require.Len(t, reloaded.Snippets, 1)
	assert.Equal(t, "new desc", reloaded.Snippets[0].Description)
}

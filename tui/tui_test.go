package tui

import (
	"os"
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

func TestModel_UnifiedSearchTagPrefixAndLeftColumnTagSearch(t *testing.T) {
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
		{
			Filename:    "/tmp/snippet.toml",
			Description: "secretflag123 helper",
			Command:     "echo hi",
			Tag:         []string{"util"},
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

	// Unified search: matches Command ("secretflag123") AND Description, ranking Description match higher under SortFrecency
	res := FilterAndSort(snips, Category{Kind: CategoryAll}, "secretflag123", SortFrecency, nil)
	require.Len(t, res, 2)
	assert.Equal(t, "secretflag123 helper", res[0].Description, "Description match should rank above Command-only match")
	assert.Equal(t, "list containers", res[1].Description)

	// Explicit #tag prefix token combined with free keyword
	res = FilterAndSort(snips, Category{Kind: CategoryAll}, "#docker secretflag123", SortDescription, nil)
	require.Len(t, res, 1)
	assert.Equal(t, "list containers", res[0].Description)

	// Non-matching #tag returns empty even if free keyword matches elsewhere
	res = FilterAndSort(snips, Category{Kind: CategoryAll}, "#git docker", SortDescription, nil)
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

	// Middle column 'f' filter: 1st Esc leaves FLT into NOR preserving query; 2nd Esc clears query and restores list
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
	assert.Equal(t, "nomatchxyz", m.searchInput.Value())
	assert.Empty(t, m.filtered)

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = u.(Model)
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

func TestFormatAndParseSnippetTOML(t *testing.T) {
	orig := snippet.SnippetInfo{
		Filename:    "/tmp/snippet.toml",
		Description: "pio run",
		Command:     "pio run -t compiledb",
		Tag:         []string{"pio", "run"},
	}

	rendered := formatSnippetTOML(orig)
	assert.Contains(t, rendered, "[[snippets]]")
	assert.Contains(t, rendered, `  description = "pio run"`)
	assert.Contains(t, rendered, `  command = "pio run -t compiledb"`)
	assert.Contains(t, rendered, `  tag = ["pio", "run"]`)

	parsed, err := parseSnippetTOML(rendered, orig)
	require.NoError(t, err)
	assert.Equal(t, orig, parsed)

	// Round-trip tricky strings: quotes, backslashes, multiline, CJK, shell & workdir
	tricky := snippet.SnippetInfo{
		Filename:    "/tmp/snippet.toml",
		Description: `构建 "项目" \ 路径`,
		Command:     "echo \"hello\"\necho \"\"\"triple\"\"\"\necho \"end\"",
		Tag:         []string{"中文", "go"},
		Shell:       []string{"bash", "-c"},
		WorkDir:     "/tmp/work",
		Output:      "ok\ndone",
	}
	parsedTricky, err := parseSnippetTOML(formatSnippetTOML(tricky), tricky)
	require.NoError(t, err)
	assert.Equal(t, tricky, parsedTricky)

	// Invalid TOML syntax must fail
	_, err = parseSnippetTOML("[[snippets]]\n  description = \"unclosed", orig)
	assert.Error(t, err)

	// Unknown field typo must fail (no silent data loss)
	_, err = parseSnippetTOML("[[snippets]]\n  description = \"a\"\n  commnd = \"echo 1\"\n", orig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown field")

	// Wrong type (tag as string instead of array) must fail
	_, err = parseSnippetTOML("[[snippets]]\n  description = \"a\"\n  command = \"echo 1\"\n  tag = \"ops\"\n", orig)
	assert.Error(t, err)

	// Multiple [[snippets]] entries must fail
	_, err = parseSnippetTOML("[[snippets]]\n  description = \"a\"\n  command = \"1\"\n[[snippets]]\n  description = \"b\"\n  command = \"2\"\n", orig)
	assert.Error(t, err)

	// Empty required fields must fail
	_, err = parseSnippetTOML("[[snippets]]\n  description = \"\"\n  command = \"echo 1\"\n", orig)
	assert.Error(t, err)
}

func TestModel_ExternalSingleSnippetEditFlow(t *testing.T) {
	origConf := config.Conf
	defer func() { config.Conf = origConf }()

	tmpDir := t.TempDir()
	snippetFile := filepath.Join(tmpDir, "snippet.toml")
	origSnip := snippet.SnippetInfo{
		Filename:    snippetFile,
		Description: "old desc",
		Command:     "echo old",
		Tag:         []string{"demo"},
	}
	initial := &snippet.Snippets{Snippets: []snippet.SnippetInfo{origSnip}}
	config.Conf.General.SnippetFile = snippetFile
	config.Conf.General.DisableProjectSnippets = true
	config.Conf.General.Editor = "vim"
	require.NoError(t, initial.Save())

	synced := false
	m := NewModel(initial.Snippets, nil, Options{
		SyncFunc: func() error {
			synced = true
			return nil
		},
	})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 110, Height: 28})
	m = u.(Model)

	// Press 'l' from middle column -> returns ExecProcess cmd (stays in browse mode)
	u, launchCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	m = u.(Model)
	assert.NotNil(t, launchCmd)
	assert.Equal(t, modeBrowse, m.mode)

	// 1. Unchanged temp file -> removes temp file & reports "No changes"
	origText := formatSnippetTOML(origSnip) + "\n"
	unchangedTmp := filepath.Join(tmpDir, "unchanged.toml")
	require.NoError(t, os.WriteFile(unchangedTmp, []byte(origText), 0o600))
	u, cmd := m.Update(singleEditDoneMsg{orig: origSnip, origText: origText, tmpPath: unchangedTmp})
	m = u.(Model)
	assert.Nil(t, cmd)
	assert.Equal(t, "No changes", m.statusMsg)
	assert.False(t, m.statusErr)
	_, statErr := os.Stat(unchangedTmp)
	assert.True(t, os.IsNotExist(statErr), "temp file should be cleaned up when unchanged")

	// 2. Invalid TOML -> enters modeEditError, preserves temp file, leaves original snippet file untouched
	badTmp := filepath.Join(tmpDir, "bad.toml")
	require.NoError(t, os.WriteFile(badTmp, []byte("[[snippets]]\n  description = \"unclosed\n"), 0o600))
	u, _ = m.Update(singleEditDoneMsg{orig: origSnip, origText: origText, tmpPath: badTmp})
	m = u.(Model)
	assert.Equal(t, modeEditError, m.mode)
	assert.True(t, m.statusErr)
	require.NotNil(t, m.editRetry)
	assert.Contains(t, m.View(), "Invalid Edited TOML")
	_, statErr = os.Stat(badTmp)
	assert.NoError(t, statErr, "temp file must be preserved on validation failure so user can re-edit")

	// Pressing 'e' in modeEditError returns reopen ExecProcess cmd
	u, reopenCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	m = u.(Model)
	assert.NotNil(t, reopenCmd)

	// 3. Fix temp file to valid TOML -> saves atomically, deletes temp file, reloads, triggers sync
	validEdited := "[[snippets]]\n  description = \"new desc\"\n  command = \"echo new\"\n  tag = [\"demo\", \"updated\"]\n"
	require.NoError(t, os.WriteFile(badTmp, []byte(validEdited), 0o600))
	u, syncCmd := m.Update(singleEditDoneMsg{orig: origSnip, origText: origText, tmpPath: badTmp})
	m = u.(Model)
	assert.Equal(t, modeBrowse, m.mode)
	assert.Nil(t, m.editRetry)
	assert.Equal(t, "Saved", m.statusMsg)
	assert.False(t, m.statusErr)
	_, statErr = os.Stat(badTmp)
	assert.True(t, os.IsNotExist(statErr), "temp file must be removed after successful save")
	require.Len(t, m.filtered, 1)
	assert.Equal(t, "new desc", m.filtered[0].Description)
	assert.Equal(t, "echo new", m.filtered[0].Command)

	require.NotNil(t, syncCmd)
	u, _ = m.Update(syncCmd())
	m = u.(Model)
	assert.True(t, synced)
	assert.Contains(t, m.statusMsg, "synced")

	// Reload from disk independently to verify persistence
	var reloaded snippet.Snippets
	require.NoError(t, reloaded.Load(false))
	require.Len(t, reloaded.Snippets, 1)
	assert.Equal(t, "new desc", reloaded.Snippets[0].Description)
	assert.Equal(t, []string{"demo", "updated"}, reloaded.Snippets[0].Tag)

	// 4. Discarding from modeEditError cleans up temp file and returns to browse
	discardTmp := filepath.Join(tmpDir, "discard.toml")
	require.NoError(t, os.WriteFile(discardTmp, []byte("[[snippets]]\n  commnd = \"typo\"\n"), 0o600))
	u, _ = m.Update(singleEditDoneMsg{orig: reloaded.Snippets[0], origText: formatSnippetTOML(reloaded.Snippets[0]), tmpPath: discardTmp})
	m = u.(Model)
	assert.Equal(t, modeEditError, m.mode)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = u.(Model)
	assert.Equal(t, modeBrowse, m.mode)
	assert.Nil(t, m.editRetry)
	_, statErr = os.Stat(discardTmp)
	assert.True(t, os.IsNotExist(statErr))
}

func TestModel_ExternalFullFileEditFlow(t *testing.T) {
	origConf := config.Conf
	defer func() { config.Conf = origConf }()

	tmpDir := t.TempDir()
	snippetFile := filepath.Join(tmpDir, "snippet.toml")
	initial := &snippet.Snippets{
		Snippets: []snippet.SnippetInfo{
			{Filename: snippetFile, Description: "first", Command: "echo 1"},
		},
	}
	config.Conf.General.SnippetFile = snippetFile
	config.Conf.General.DisableProjectSnippets = true
	config.Conf.General.Editor = "vim"
	require.NoError(t, initial.Save())

	beforeBytes, err := os.ReadFile(snippetFile)
	require.NoError(t, err)

	synced := false
	m := NewModel(initial.Snippets, nil, Options{
		SyncFunc: func() error {
			synced = true
			return nil
		},
	})

	// Press 'e' -> launches external full-file editor without quitting TUI
	u, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	m = u.(Model)
	assert.NotNil(t, cmd)
	assert.Equal(t, ActionNone, m.Result().Action)

	// Simulate external editor saving an extra snippet to the file
	updated := &snippet.Snippets{
		Snippets: []snippet.SnippetInfo{
			{Filename: snippetFile, Description: "first", Command: "echo 1"},
			{Filename: snippetFile, Description: "second", Command: "echo 2"},
		},
	}
	require.NoError(t, updated.Save())

	u, syncCmd := m.Update(fullFileEditDoneMsg{filePath: snippetFile, before: string(beforeBytes)})
	m = u.(Model)
	assert.Equal(t, "Reloaded", m.statusMsg)
	assert.Len(t, m.filtered, 2)
	require.NotNil(t, syncCmd)
	u, _ = m.Update(syncCmd())
	m = u.(Model)
	assert.True(t, synced)
	assert.Contains(t, m.statusMsg, "synced")
}

func TestModel_ExternalNewSnippetTemplateFlow(t *testing.T) {
	origConf := config.Conf
	defer func() { config.Conf = origConf }()

	tmpDir := t.TempDir()
	snippetFile := filepath.Join(tmpDir, "snippet.toml")
	initial := &snippet.Snippets{
		Snippets: []snippet.SnippetInfo{
			{Filename: snippetFile, Description: "existing", Command: "echo existing", Tag: []string{"pio"}},
		},
	}
	config.Conf.General.SnippetFile = snippetFile
	config.Conf.General.DisableProjectSnippets = true
	config.Conf.General.Editor = "vim"
	require.NoError(t, initial.Save())

	// Template contains canonical fields and optional comments
	tpl := formatNewSnippetTemplate([]string{"pio"})
	assert.Contains(t, tpl, "[[snippets]]")
	assert.Contains(t, tpl, `  description = ""`)
	assert.Contains(t, tpl, `  command = ""`)
	assert.Contains(t, tpl, `  tag = ["pio"]`)

	synced := false
	m := NewModel(initial.Snippets, nil, Options{
		SyncFunc: func() error {
			synced = true
			return nil
		},
	})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 110, Height: 28})
	m = u.(Model)

	// Press 'a' -> returns ExecProcess cmd
	u, launchCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = u.(Model)
	assert.NotNil(t, launchCmd)
	assert.Equal(t, modeBrowse, m.mode)

	// 1. Unchanged template -> canceled & temp file removed
	cancelTmp := filepath.Join(tmpDir, "new-cancel.toml")
	require.NoError(t, os.WriteFile(cancelTmp, []byte(tpl), 0o600))
	u, _ = m.Update(singleEditDoneMsg{isNew: true, origText: tpl, tmpPath: cancelTmp})
	m = u.(Model)
	assert.Equal(t, "Canceled", m.statusMsg)
	_, statErr := os.Stat(cancelTmp)
	assert.True(t, os.IsNotExist(statErr))

	// 2. Duplicate description -> enters modeEditError & preserves temp file
	dupTmp := filepath.Join(tmpDir, "new-dup.toml")
	require.NoError(t, os.WriteFile(dupTmp, []byte("[[snippets]]\n  description = \"existing\"\n  command = \"echo dup\"\n  tag = [\"pio\"]\n"), 0o600))
	u, _ = m.Update(singleEditDoneMsg{isNew: true, origText: tpl, tmpPath: dupTmp})
	m = u.(Model)
	assert.Equal(t, modeEditError, m.mode)
	assert.Contains(t, m.View(), "Invalid New Snippet TOML")
	_, statErr = os.Stat(dupTmp)
	assert.NoError(t, statErr)

	// 3. Valid new snippet (keeping template comments) -> appends, reloads, triggers sync
	validNew := "[[snippets]]\n  description = \"pio run\"\n  command = \"pio run -t compiledb\"\n  tag = [\"pio\", \"run\"]\n  # Optional fields:\n"
	require.NoError(t, os.WriteFile(dupTmp, []byte(validNew), 0o600))
	u, syncCmd := m.Update(singleEditDoneMsg{isNew: true, origText: tpl, tmpPath: dupTmp})
	m = u.(Model)
	assert.Equal(t, modeBrowse, m.mode)
	assert.Equal(t, "Added [pio run]", m.statusMsg)
	assert.False(t, m.statusErr)
	_, statErr = os.Stat(dupTmp)
	assert.True(t, os.IsNotExist(statErr))
	require.Len(t, m.filtered, 2)
	assert.Equal(t, "pio run", m.filtered[m.cursor].Description)

	require.NotNil(t, syncCmd)
	u, _ = m.Update(syncCmd())
	m = u.(Model)
	assert.True(t, synced)
	assert.Contains(t, m.statusMsg, "synced")

	var reloaded snippet.Snippets
	require.NoError(t, reloaded.Load(false))
	require.Len(t, reloaded.Snippets, 2)
	assert.Equal(t, "pio run", reloaded.Snippets[1].Description)
	assert.Equal(t, []string{"pio", "run"}, reloaded.Snippets[1].Tag)
}

func TestModel_LeftColumnBlocksDestructiveKeys(t *testing.T) {
	snips := []snippet.SnippetInfo{
		{Filename: "/tmp/snippet.toml", Description: "first", Command: "echo 1", Tag: []string{"ops"}},
	}
	m := NewModel(snips, nil, Options{})
	u, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = u.(Model)
	assert.Equal(t, focusCategories, m.focus)

	// Pressing 'd', 'y', 'c', 'e' in left column must NOT delete/clip/edit middle-pane snippets
	for _, r := range []rune{'d', 'y', 'c', 'e'} {
		u, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = u.(Model)
		assert.Equal(t, modeBrowse, m.mode)
		assert.Nil(t, cmd)
		assert.Equal(t, ActionNone, m.Result().Action)
	}
}

func TestModel_MultiSelectWithParams(t *testing.T) {
	snips := []snippet.SnippetInfo{
		{Filename: "/tmp/snippet.toml", Description: "step 1", Command: "deploy --env <env=staging>"},
		{Filename: "/tmp/snippet.toml", Description: "step 2", Command: "verify --env <env> --svc <svc=api>"},
	}
	m := NewModel(snips, nil, Options{SortBy: "description"})
	// Select both with Space
	u, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	m = u.(Model)
	require.Len(t, m.selected, 2)

	// Enter must open modeParams with merged deduplicated params (env, svc)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(Model)
	assert.Equal(t, modeParams, m.mode)
	require.Len(t, m.paramFields, 2)
	assert.Equal(t, "env", m.paramFields[0].spec.Name)
	assert.Equal(t, "svc", m.paramFields[1].spec.Name)

	// Confirm with defaults
	u, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(Model)
	assert.NotNil(t, cmd)
	assert.Equal(t, "deploy --env staging; verify --env staging --svc api", m.Result().Command)
}

func TestModel_UntrustedProjectDynamicParamAndTrustKey(t *testing.T) {
	t.Setenv("PET_TRUST_FILE", filepath.Join(t.TempDir(), "trusted.json"))

	projDir := t.TempDir()
	projFile := filepath.Join(projDir, snippet.ProjectSnippetFileName)
	projSnip := snippet.SnippetInfo{
		Filename:    projFile,
		Description: "checkout",
		Command:     "git checkout <branch=$(printf 'main\\ndev\\n')>",
	}
	require.NoError(t, (&snippet.Snippets{Snippets: []snippet.SnippetInfo{projSnip}}).Save())

	m := NewModel([]snippet.SnippetInfo{projSnip}, nil, Options{})
	assert.Contains(t, m.View(), "[untrusted")

	// Pressing Enter on untrusted .pet.toml skips dynamic command execution
	u, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(Model)
	assert.Equal(t, modeParams, m.mode)
	require.Len(t, m.paramFields, 1)
	assert.True(t, m.paramFields[0].untrustedSkipped)
	assert.False(t, m.paramFields[0].loading)

	// Esc back, press 't' to trust .pet.toml, then Enter -> starts async loading
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m = u.(Model)
	assert.True(t, snippet.IsSnippetTrusted(projSnip))

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = u.(Model)
	assert.Equal(t, modeParams, m.mode)
	assert.True(t, m.paramFields[0].loading)
	assert.False(t, m.paramFields[0].untrustedSkipped)

	// Deliver async candidates message
	u, _ = m.Update(dynamicParamLoadedMsg{
		session:    m.paramSession,
		fieldIdx:   0,
		candidates: []string{"main", "dev"},
	})
	m = u.(Model)
	assert.False(t, m.paramFields[0].loading)
	assert.Equal(t, "main", m.paramFields[0].input.Value())
}

func TestView_TwoColCardLayoutAndAdaptiveDetailStrip(t *testing.T) {
	shortSnip := snippet.SnippetInfo{
		Filename:    "/tmp/snippet.toml",
		Description: "alpha-short",
		Command:     "pio run -t compiledb",
		Tag:         []string{"pio", "run"},
	}
	longCmd := "docker build -t registry.example.com/org/service:<tag=latest> . && docker push registry.example.com/org/service:<tag=latest> && ssh prod 'docker compose up -d'"
	longSnip := snippet.SnippetInfo{
		Filename:    "/tmp/snippet.toml",
		Description: "beta-long",
		Command:     longCmd,
		Tag:         []string{"docker"},
	}

	m := NewModel([]snippet.SnippetInfo{shortSnip, longSnip}, nil, Options{SortBy: "description"})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	m = u.(Model)

	_, mainW := computeTwoColumnWidths(100)
	// Short 1-line command with no extra metadata -> NO auto detail strip!
	assert.False(t, m.needsAutoDetail(shortSnip, mainW))
	assert.Equal(t, 0, m.computeDetailHeight(mainW, m.bodyHeight()))

	lines := m.renderMainColLines(mainW, m.bodyHeight())
	descLineIdx := -1
	cmdLineIdx := -1
	for i, line := range lines {
		if strings.Contains(line, "alpha-short") {
			descLineIdx = i
			// Description and right-aligned tags share Line 1
			assert.Contains(t, line, "pio")
			assert.Contains(t, line, "run")
		}
		if strings.Contains(line, "pio run -t compiledb") {
			cmdLineIdx = i
		}
	}
	require.GreaterOrEqual(t, descLineIdx, 0)
	assert.Equal(t, descLineIdx+1, cmdLineIdx, "single-line command preview must appear directly beneath description")

	// Move cursor to long command -> does NOT auto-pop Preview panel (layout stays steady)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = u.(Model)
	assert.False(t, m.needsAutoDetail(longSnip, mainW))
	assert.Equal(t, 0, m.computeDetailHeight(mainW, m.bodyHeight()))

	// Ctrl+P manually toggles Preview panel when explicitly requested
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	m = u.(Model)
	assert.True(t, m.showDetail)
	assert.Greater(t, m.computeDetailHeight(mainW, m.bodyHeight()), 0)
	assert.Contains(t, m.View(), "$ docker build")

	// Ctrl+P again closes Preview panel
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	m = u.(Model)
	assert.False(t, m.showDetail)
	assert.Equal(t, 0, m.computeDetailHeight(mainW, m.bodyHeight()))
}

func TestFuzzySubsequence_RuneAware(t *testing.T) {
	assert.True(t, fuzzySubsequence("查看容器日志", "查志"))
	assert.False(t, fuzzySubsequence("查看容器日志", "不存在"))
}

func TestModel_StartFilterOptionAndOneStepActions(t *testing.T) {
	snips := []snippet.SnippetInfo{
		{Filename: "/tmp/snippet.toml", Description: "pio run", Command: "pio run -t compiledb", Tag: []string{"pio"}},
		{Filename: "/tmp/snippet.toml", Description: "git status", Command: "git status", Tag: []string{"git"}},
	}
	m := NewModel(snips, nil, Options{StartFilter: true, SortBy: "description"})
	assert.True(t, m.searching)
	assert.True(t, m.searchInput.Focused())
	assert.Contains(t, m.View(), "FLT")

	// Ctrl+J / Ctrl+K navigate directly inside FLT mode
	u, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlJ})
	m = u.(Model)
	assert.Equal(t, 1, m.cursor)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlK})
	m = u.(Model)
	assert.Equal(t, 0, m.cursor)

	// Typing immediately filters without pressing 'f' first
	for _, r := range "pio" {
		u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = u.(Model)
	}
	require.Len(t, m.filtered, 1)
	assert.Equal(t, "pio run", m.filtered[0].Description)

	// 1st Esc exits FLT into NOR while preserving the filter
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = u.(Model)
	assert.False(t, m.searching)
	assert.Equal(t, "pio", m.searchInput.Value())
	assert.Len(t, m.filtered, 1)

	// 2nd Esc in NOR clears the filter and restores full list
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = u.(Model)
	assert.Equal(t, "", m.searchInput.Value())
	assert.Len(t, m.filtered, 2)

	// One-step Enter in FLT directly triggers ActionInsert
	mInsert := NewModel(snips, nil, Options{StartFilter: true, Query: "pio"})
	u, cmd := mInsert.Update(tea.KeyMsg{Type: tea.KeyEnter})
	mInsert = u.(Model)
	assert.NotNil(t, cmd)
	assert.Equal(t, ActionInsert, mInsert.Result().Action)
	assert.Equal(t, "pio run -t compiledb", mInsert.Result().Command)

	// One-step Ctrl+X in FLT directly triggers ActionExec
	mExec := NewModel(snips, nil, Options{StartFilter: true, Query: "git"})
	u, cmd = mExec.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	mExec = u.(Model)
	assert.NotNil(t, cmd)
	assert.Equal(t, ActionExec, mExec.Result().Action)
	assert.Equal(t, "git status", mExec.Result().Command)

	// One-step Ctrl+Y in FLT directly triggers ActionClip
	mClip := NewModel(snips, nil, Options{StartFilter: true, Query: "git"})
	u, cmd = mClip.Update(tea.KeyMsg{Type: tea.KeyCtrlY})
	mClip = u.(Model)
	assert.NotNil(t, cmd)
	assert.Equal(t, ActionClip, mClip.Result().Action)
	assert.Equal(t, "git status", mClip.Result().Command)
}

func TestModel_HelpOverlay(t *testing.T) {
	snips := []snippet.SnippetInfo{
		{Filename: "/tmp/snippet.toml", Description: "pio run", Command: "pio run -t compiledb", Tag: []string{"pio"}},
	}

	// F1 from FLT opens help and Esc restores FLT
	m := NewModel(snips, nil, Options{StartFilter: true})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 28})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyF1})
	m = u.(Model)
	assert.Equal(t, modeHelp, m.mode)
	view := m.View()
	assert.Contains(t, view, "HLP")
	assert.Contains(t, view, "Keybindings")
	assert.Contains(t, view, "Ctrl+X")

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = u.(Model)
	assert.Equal(t, modeBrowse, m.mode)
	assert.True(t, m.searching)

	// g -> ? from NOR opens help and q returns to NOR
	m2 := NewModel(snips, nil, Options{StartFilter: false})
	u, _ = m2.Update(tea.WindowSizeMsg{Width: 100, Height: 28})
	m2 = u.(Model)
	u, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	m2 = u.(Model)
	assert.Contains(t, m2.View(), "? → Help")
	u, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m2 = u.(Model)
	assert.Equal(t, modeHelp, m2.mode)
	u, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m2 = u.(Model)
	assert.Equal(t, modeBrowse, m2.mode)
	assert.False(t, m2.searching)
}

func TestLoadYaziTheme(t *testing.T) {
	defer ApplyTheme(DefaultThemePalette())

	// Missing path falls back to built-in Catppuccin Mocha defaults
	def := DefaultThemePalette()
	fallback := LoadYaziTheme(filepath.Join(t.TempDir(), "does-not-exist.toml"))
	assert.Equal(t, def, fallback)

	// Custom Yazi theme.toml overrides mapped fields and preserves unspecified defaults
	themePath := filepath.Join(t.TempDir(), "theme.toml")
	raw := `
[mgr]
cwd = { fg = "#7dcfff" }
border_style = { fg = "#565f89" }
find_keyword = { fg = "#e0af68", bold = true }

[mode]
normal_main = { fg = "#1a1b26", bg = "#7aa2f7", bold = true }
normal_alt = { fg = "#7aa2f7", bg = "#1f2335" }
select_main = { fg = "#1a1b26", bg = "#9ece6a", bold = true }

[which]
desc = { fg = "#bb9af7" }
rest = { fg = "#a9b1d6" }

[notify]
title_error = { fg = "#f7768e" }
`
	require.NoError(t, os.WriteFile(themePath, []byte(raw), 0o600))
	loaded := LoadYaziTheme(themePath)
	assert.Equal(t, lipgloss.Color("#1a1b26"), loaded.Base)
	assert.Equal(t, lipgloss.Color("#1f2335"), loaded.Surface0)
	assert.Equal(t, lipgloss.Color("#565f89"), loaded.Overlay1)
	assert.Equal(t, lipgloss.Color("#a9b1d6"), loaded.Overlay2)
	assert.Equal(t, lipgloss.Color("#7aa2f7"), loaded.Blue)
	assert.Equal(t, lipgloss.Color("#7dcfff"), loaded.Teal)
	assert.Equal(t, lipgloss.Color("#9ece6a"), loaded.Green)
	assert.Equal(t, lipgloss.Color("#bb9af7"), loaded.Pink)
	assert.Equal(t, lipgloss.Color("#e0af68"), loaded.Yellow)
	assert.Equal(t, lipgloss.Color("#f7768e"), loaded.Red)
	assert.Equal(t, def.Peach, loaded.Peach)

	ApplyTheme(loaded)
	assert.Equal(t, loaded, activeTheme)
}

func TestModel_StatsDashboardTabsJumpAndBounds(t *testing.T) {
	now := time.Now().UTC()
	s1 := snippet.SnippetInfo{
		Filename:    "/home/user/.config/pet/snippet.toml",
		Description: "pio build",
		Command:     "pio run -t compiledb",
		Tag:         []string{"pio", "build"},
	}
	s2 := snippet.SnippetInfo{
		Filename:    "/tmp/repo/.pet.toml",
		Description: "docker logs",
		Command:     "docker logs -f <container>",
		Tag:         []string{"docker"},
	}
	s3 := snippet.SnippetInfo{
		Filename:    "/home/user/.config/pet/snippet.toml",
		Description: "dusty unused cmd",
		Command:     "echo never used",
		Tag:         []string{"misc"},
	}
	frec := &snippet.FrecencyStore{
		Entries: map[string]snippet.FrecencyEntry{
			snippet.SnippetKey(s1): {Count: 9, LastUsed: now.Add(-1 * time.Hour)},
			snippet.SnippetKey(s2): {Count: 3, LastUsed: now.Add(-24 * time.Hour)},
		},
	}

	// 1. F2 from FLT opens stats dashboard and Esc restores FLT
	m := NewModel([]snippet.SnippetInfo{s1, s2, s3}, frec, Options{StartFilter: true})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 28})
	m = u.(Model)
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyF2})
	m = u.(Model)
	assert.Equal(t, modeStats, m.mode)
	assert.Equal(t, statsTabOverview, m.statsTab)
	view := m.View()
	assert.Contains(t, view, "STS")
	assert.Contains(t, view, "SNIPPETS")
	assert.Contains(t, view, "TOP USED")
	assert.Contains(t, view, "TAGS")
	assert.Contains(t, view, "HYGIENE")

	// Verify strict width/height bounds across all 4 tabs and common terminal sizes
	for _, sz := range [][2]int{{80, 24}, {100, 28}, {120, 30}} {
		u, _ = m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		m = u.(Model)
		for tab := statsTabOverview; tab < statsTabCount; tab++ {
			m.statsTab = tab
			out := m.View()
			lines := strings.Split(out, "\n")
			assert.LessOrEqual(t, len(lines), sz[1], "stats height overflow at %dx%d tab=%d", sz[0], sz[1], tab)
			for li, line := range lines {
				assert.LessOrEqual(t, lipgloss.Width(line), sz[0], "stats width overflow at %dx%d tab=%d line=%d", sz[0], sz[1], tab, li)
			}
		}
	}

	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = u.(Model)
	assert.Equal(t, modeBrowse, m.mode)
	assert.True(t, m.searching)

	// 2. g -> i from NOR opens stats; Tab to Tags -> Enter jumps directly to tag category
	m2 := NewModel([]snippet.SnippetInfo{s1, s2, s3}, frec, Options{StartFilter: false})
	u, _ = m2.Update(tea.WindowSizeMsg{Width: 100, Height: 28})
	m2 = u.(Model)
	u, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	m2 = u.(Model)
	assert.Contains(t, m2.View(), "i → Stats")
	u, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	m2 = u.(Model)
	assert.Equal(t, modeStats, m2.mode)

	// Switch to Tags tab ('3') and press Enter -> jumps to first tag category
	u, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m2 = u.(Model)
	assert.Equal(t, statsTabTags, m2.statsTab)
	firstTag := m2.statsReport.TagStats[0].Name
	u, _ = m2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m2 = u.(Model)
	assert.Equal(t, modeBrowse, m2.mode)
	assert.Equal(t, CategoryTag, m2.activeCategory().Kind)
	assert.Equal(t, firstTag, m2.activeCategory().Name)

	// 3. Re-open stats -> Unused tab ('4') -> Enter jumps directly to "dusty unused cmd"
	u, _ = m2.Update(tea.KeyMsg{Type: tea.KeyF2})
	m2 = u.(Model)
	u, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'4'}})
	m2 = u.(Model)
	assert.Equal(t, statsTabUnused, m2.statsTab)
	require.Len(t, m2.statsReport.UnusedList, 1)
	u, _ = m2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m2 = u.(Model)
	assert.Equal(t, modeBrowse, m2.mode)
	assert.Equal(t, CategoryAll, m2.activeCategory().Kind)
	assert.Equal(t, "dusty unused cmd", m2.filtered[m2.cursor].Description)
}

func TestShellSyntaxClassify(t *testing.T) {
	cmd := `sudo docker logs --tail=50 "<container>" | grep -i "err"`
	kinds := classifyShellBytes(cmd, nil)
	require.Equal(t, len(cmd), len(kinds))

	// sudo and docker are commands
	assert.Equal(t, tokCommand, kinds[0])
	assert.Equal(t, tokCommand, kinds[strings.Index(cmd, "docker")])
	// --tail is flag
	assert.Equal(t, tokFlag, kinds[strings.Index(cmd, "--tail")])
	// <container> is param (overrides string)
	assert.Equal(t, tokParam, kinds[strings.Index(cmd, "<container>")])
	// | is operator, grep is command, -i is flag, "err" is string
	assert.Equal(t, tokOperator, kinds[strings.Index(cmd, "|")])
	assert.Equal(t, tokCommand, kinds[strings.Index(cmd, "grep")])
	assert.Equal(t, tokFlag, kinds[strings.Index(cmd, "-i")])
	assert.Equal(t, tokString, kinds[strings.Index(cmd, `"err"`)])
}

func TestView_FloatingPanelsAndFullCardHighlight(t *testing.T) {
	snips := []snippet.SnippetInfo{
		{
			Filename:    "/home/user/.config/pet/snippet.toml",
			Description: "pio build",
			Command:     "pio run -t compiledb",
			Tag:         []string{"pio", "build"},
		},
		{
			Filename:    "/home/user/.config/pet/snippet.toml",
			Description: "docker logs",
			Command:     "docker logs -f --tail=100 <container>",
			Tag:         []string{"docker"},
		},
		{
			Filename:    "/tmp/repo/.pet.toml",
			Description: "long deploy",
			Command:     "docker build -t registry.example.com/org/app:<tag=latest> . && docker push registry.example.com/org/app:<tag=latest>",
			Tag:         []string{"docker", "deploy"},
		},
	}

	m := NewModel(snips, nil, Options{StartFilter: true, SortBy: "description"})
	u, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	m = u.(Model)

	view := m.View()
	lines := strings.Split(view, "\n")
	require.Equal(t, 24, len(lines), "floating panel view should fill exact terminal height")
	for i, line := range lines {
		assert.LessOrEqual(t, lipgloss.Width(line), 100, "line %d overflowed width", i)
	}
	assert.Contains(t, view, "Filter")
	assert.Contains(t, view, "Tags")
	assert.Contains(t, view, "Snippets")

	// Selected card must show continuous two-line '▌' indicator (Line 1 description + Line 2 command)
	// and next card must start immediately on Line 3 with no blank separator line.
	_, mainW := m.computeFloatingPanelWidths(98)
	mainLines := m.renderMainColLines(mainW, 14)
	require.GreaterOrEqual(t, len(mainLines), 4)
	assert.Contains(t, mainLines[0], "▌")
	assert.Contains(t, mainLines[1], "▌")
	assert.Contains(t, mainLines[1], "╰")
	assert.Contains(t, mainLines[2], "long deploy")
	assert.Contains(t, mainLines[3], "╰")

	// Narrow screen (< 76 cols) auto-collapses Tags panel when focused on Snippets
	u, _ = m.Update(tea.WindowSizeMsg{Width: 72, Height: 22})
	m = u.(Model)
	narrowLeftW, narrowMainW := m.computeFloatingPanelWidths(70)
	assert.Equal(t, 0, narrowLeftW)
	assert.Equal(t, 70, narrowMainW)
	narrowLines := strings.Split(m.View(), "\n")
	assert.LessOrEqual(t, len(narrowLines), 22)
	for i, line := range narrowLines {
		assert.LessOrEqual(t, lipgloss.Width(line), 72, "narrow line %d overflowed width", i)
	}
}

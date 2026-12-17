package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/snippet"
)

type uiMode int

const (
	modeBrowse uiMode = iota
	modeParams
	modeNew
	modeConfirmDelete
)

type focusPane int

const (
	focusList focusPane = iota
	focusCategories
	focusPreview
)

type whichKeyKind int

const (
	whichKeyNone whichKeyKind = iota
	whichKeyGoto // triggered by 'g'
	whichKeySort // triggered by 's'
)

// Options configures the initial state of the three-column TUI.
type Options struct {
	InitialTag string
	Query      string
}

type paramField struct {
	spec       dialog.ParamSpec
	input      textinput.Model
	candidates []string
	candIdx    int
}

// Model is the root Bubble Tea model for the Yazi-style pet TUI.
type Model struct {
	opts      Options
	mode      uiMode
	focus     focusPane
	whichKey  whichKeyKind
	width     int
	height    int
	statusMsg string
	statusErr bool

	allSnippets    []snippet.SnippetInfo
	allCategories  []Category
	categories     []Category
	catCursor      int
	catScroll      int
	catSearchInput textinput.Model
	catSearching   bool

	filtered []snippet.SnippetInfo
	frecency *snippet.FrecencyStore
	sortMode SortMode
	cursor   int
	scroll   int

	// Multi-select map keyed by snippet.SnippetKey
	selected map[string]snippet.SnippetInfo

	searchInput textinput.Model
	searching   bool

	// Yazi-style find ('/' forward, '?' backward, 'n'/'N' jump) without hiding rows
	findInput    textinput.Model
	finding      bool
	findPane     focusPane
	findBackward bool
	findQuery    string
	findOrigin   int

	// Parameter form state
	paramTarget snippet.SnippetInfo
	paramAction Action
	paramFields []paramField
	paramFocus  int

	// New snippet form state (0: Command, 1: Description, 2: Tags)
	newInputs [3]textinput.Model
	newFocus  int

	// Right-pane Vim-style inline editor state
	editor previewEditor

	// Delete confirmation targets (single or batch)
	deleteTargets []snippet.SnippetInfo

	result Result
}

// NewModel builds an initialized three-column Yazi-style TUI Model.
func NewModel(snippets []snippet.SnippetInfo, frec *snippet.FrecencyStore, opts Options) Model {
	si := textinput.New()
	si.Placeholder = "filter..."
	si.SetValue(opts.Query)
	si.CharLimit = 256

	csi := textinput.New()
	csi.Placeholder = "tag..."
	csi.CharLimit = 128

	fi := textinput.New()
	fi.Placeholder = "find..."
	fi.CharLimit = 128

	cats := BuildCategories(snippets, frec)
	catIdx := 0
	if opts.InitialTag != "" {
		for i, c := range cats {
			if c.Kind == CategoryTag && strings.EqualFold(c.Name, opts.InitialTag) {
				catIdx = i
				break
			}
		}
	}

	m := Model{
		opts:        opts,
		mode:        modeBrowse,
		focus:       focusList,
		width:       114,
		height:      30,
		allSnippets:    snippets,
		allCategories:  cats,
		categories:     cats,
		catCursor:      catIdx,
		catSearchInput: csi,
		frecency:    frec,
		sortMode:    SortFrecency,
		selected:    make(map[string]snippet.SnippetInfo),
		searchInput: si,
		findInput:   fi,
	}
	m.initNewInputs()
	m.refreshFiltered()
	return m
}

func (m *Model) initNewInputs() {
	cmdIn := textinput.New()
	cmdIn.Placeholder = "e.g. git checkout <branch=$(git branch --format='%(refname:short)')>"
	cmdIn.CharLimit = 1024

	descIn := textinput.New()
	descIn.Placeholder = "Short description (required)"
	descIn.CharLimit = 256

	tagIn := textinput.New()
	tagIn.Placeholder = "Tags (space or comma separated, optional)"
	tagIn.CharLimit = 256

	m.newInputs = [3]textinput.Model{cmdIn, descIn, tagIn}
	m.newFocus = 0
}

// Result returns the action chosen by the user when the TUI exited.
func (m Model) Result() Result {
	return m.result
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) activeCategory() Category {
	if len(m.categories) == 0 {
		return Category{Kind: CategoryAll, Name: "All"}
	}
	if m.catCursor < 0 || m.catCursor >= len(m.categories) {
		return m.categories[0]
	}
	return m.categories[m.catCursor]
}

func (m *Model) listViewportHeight() int {
	h := m.height - 6
	if m.searching || m.searchInput.Value() != "" {
		h -= 2
	}
	if m.finding && m.findPane == focusList {
		h -= 2
	}
	if h < 4 {
		h = 4
	}
	return h
}

func (m *Model) catViewportHeight() int {
	h := m.height - 6
	if m.catSearching || m.catSearchInput.Value() != "" {
		h -= 2
	}
	if m.finding && m.findPane == focusCategories {
		h -= 2
	}
	if h < 4 {
		h = 4
	}
	return h
}

func (m *Model) ensureCursorVisible() {
	vh := m.listViewportHeight()
	if m.cursor < m.scroll {
		m.scroll = m.cursor
	} else if m.cursor >= m.scroll+vh {
		m.scroll = m.cursor - vh + 1
	}
	if m.scroll < 0 {
		m.scroll = 0
	}

	ch := m.catViewportHeight()
	if m.catCursor < m.catScroll {
		m.catScroll = m.catCursor
	} else if m.catCursor >= m.catScroll+ch {
		m.catScroll = m.catCursor - ch + 1
	}
	if m.catScroll < 0 {
		m.catScroll = 0
	}
}

func (m *Model) refreshCategories() {
	prev := m.activeCategory()
	hadPrev := len(m.categories) > 0
	m.categories = FilterCategories(m.allCategories, m.catSearchInput.Value())
	if len(m.categories) == 0 {
		m.catCursor = 0
		m.catScroll = 0
		m.filtered = nil
		m.cursor = 0
		m.scroll = 0
		return
	}
	found := false
	if hadPrev {
		for i, c := range m.categories {
			if c.Kind == prev.Kind && c.Name == prev.Name {
				m.catCursor = i
				found = true
				break
			}
		}
	}
	if !found {
		m.catCursor = 0
		m.catScroll = 0
	}
	m.cursor = 0
	m.scroll = 0
	m.refreshFiltered()
}

func (m *Model) refreshFiltered() {
	if len(m.categories) == 0 && strings.TrimSpace(m.catSearchInput.Value()) != "" {
		m.filtered = nil
		m.cursor = 0
		m.scroll = 0
		return
	}
	m.filtered = FilterAndSort(
		m.allSnippets,
		m.activeCategory(),
		m.searchInput.Value(),
		m.sortMode,
		m.frecency,
	)
	if len(m.filtered) == 0 {
		m.cursor = 0
		m.scroll = 0
		return
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	m.ensureCursorVisible()
}

func (m *Model) reloadSnippetsFromDisk() {
	var s snippet.Snippets
	if err := s.Load(true); err != nil {
		m.statusMsg = fmt.Sprintf("Reload failed: %v", err)
		m.statusErr = true
		return
	}
	prevCat := m.activeCategory()
	m.allSnippets = s.Snippets
	if f, err := snippet.LoadFrecency(); err == nil {
		m.frecency = f
	}
	m.allCategories = BuildCategories(m.allSnippets, m.frecency)
	m.categories = FilterCategories(m.allCategories, m.catSearchInput.Value())
	m.catCursor = 0
	for i, c := range m.categories {
		if c.Kind == prevCat.Kind && c.Name == prevCat.Name {
			m.catCursor = i
			break
		}
	}
	// Clear stale selections
	m.selected = make(map[string]snippet.SnippetInfo)
	m.refreshFiltered()
}

func (m Model) selectedListOrdered() []snippet.SnippetInfo {
	if len(m.selected) == 0 {
		return nil
	}
	var out []snippet.SnippetInfo
	seen := make(map[string]struct{}, len(m.selected))
	for _, s := range m.filtered {
		k := snippet.SnippetKey(s)
		if _, ok := m.selected[k]; ok {
			out = append(out, s)
			seen[k] = struct{}{}
		}
	}
	for k, s := range m.selected {
		if _, ok := seen[k]; !ok {
			out = append(out, s)
		}
	}
	return out
}

func (m *Model) triggerAction(act Action) tea.Cmd {
	// If multiple items are selected via Space, run/copy them in batch
	if len(m.selected) > 0 {
		items := m.selectedListOrdered()
		if len(items) == 1 {
			return m.beginParamsOrFinish(items[0], act)
		}
		cmds := make([]string, 0, len(items))
		for _, item := range items {
			cmds = append(cmds, dialog.UnescapeParams(item.Command))
		}
		m.result = Result{
			Action:   act,
			Snippet:  items[0],
			Snippets: items,
			Command:  strings.Join(cmds, "; "),
		}
		return tea.Quit
	}

	if len(m.filtered) == 0 {
		return nil
	}
	return m.beginParamsOrFinish(m.filtered[m.cursor], act)
}

func (m *Model) beginParamsOrFinish(target snippet.SnippetInfo, act Action) tea.Cmd {
	specs := dialog.ParseParams(target.Command)
	if len(specs) == 0 {
		m.result = Result{
			Action:   act,
			Snippet:  target,
			Snippets: []snippet.SnippetInfo{target},
			Command:  dialog.UnescapeParams(target.Command),
		}
		return tea.Quit
	}

	fields := make([]paramField, len(specs))
	for i, sp := range specs {
		defVal, cands := dialog.ResolveSpecCandidates(sp)
		ti := textinput.New()
		ti.SetValue(defVal)
		ti.CharLimit = 1024
		if sp.Optional {
			ti.Placeholder = "(optional)"
		}
		if i == 0 {
			ti.Focus()
		}
		fields[i] = paramField{
			spec:       sp,
			input:      ti,
			candidates: cands,
			candIdx:    0,
		}
	}

	m.paramTarget = target
	m.paramAction = act
	m.paramFields = fields
	m.paramFocus = 0
	m.mode = modeParams
	m.whichKey = whichKeyNone
	m.statusMsg = ""
	m.statusErr = false
	return textinput.Blink
}

func (m Model) currentParamMap() map[string]string {
	vals := make(map[string]string, len(m.paramFields))
	for _, f := range m.paramFields {
		vals[f.spec.Name] = strings.TrimSpace(f.input.Value())
	}
	return vals
}

func (m *Model) selectCategoryByKind(kind CategoryKind) {
	if m.catSearchInput.Value() != "" {
		m.catSearchInput.SetValue("")
		m.categories = m.allCategories
	}
	m.searchInput.SetValue("")
	for i, c := range m.categories {
		if c.Kind == kind {
			m.catCursor = i
			m.cursor = 0
			m.scroll = 0
			m.refreshFiltered()
			return
		}
	}
}

func (m Model) findMatches(pane focusPane, query string) []int {
	if strings.TrimSpace(query) == "" {
		return nil
	}
	var out []int
	if pane == focusCategories {
		for i, c := range m.categories {
			if CategoryMatchesQuery(c, query) {
				out = append(out, i)
			}
		}
		return out
	}
	for i, s := range m.filtered {
		if SnippetMatchesQuery(s, query) {
			out = append(out, i)
		}
	}
	return out
}

func (m *Model) jumpFindFrom(startIdx int, forward bool, inclusive bool) {
	q := strings.TrimSpace(m.findQuery)
	if q == "" {
		return
	}
	matches := m.findMatches(m.findPane, q)
	if len(matches) == 0 {
		m.statusMsg = fmt.Sprintf("No match: %s", q)
		m.statusErr = true
		return
	}

	matchPos := -1
	if forward {
		for pos, idx := range matches {
			if (inclusive && idx >= startIdx) || (!inclusive && idx > startIdx) {
				matchPos = pos
				break
			}
		}
		if matchPos < 0 {
			matchPos = 0
		}
	} else {
		for pos := len(matches) - 1; pos >= 0; pos-- {
			idx := matches[pos]
			if (inclusive && idx <= startIdx) || (!inclusive && idx < startIdx) {
				matchPos = pos
				break
			}
		}
		if matchPos < 0 {
			matchPos = len(matches) - 1
		}
	}

	target := matches[matchPos]
	if m.findPane == focusCategories {
		m.catCursor = target
		m.cursor = 0
		m.scroll = 0
		m.refreshFiltered()
	} else {
		m.cursor = target
		m.ensureCursorVisible()
	}

	prefix := "/"
	if m.findBackward {
		prefix = "?"
	}
	m.statusMsg = fmt.Sprintf("%s%s [%d/%d]", prefix, q, matchPos+1, len(matches))
	m.statusErr = false
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ensureCursorVisible()
		return m, nil
	case tea.KeyMsg:
		switch m.mode {
		case modeBrowse:
			return m.updateBrowse(msg)
		case modeParams:
			return m.updateParams(msg)
		case modeNew:
			return m.updateNew(msg)
		case modeConfirmDelete:
			return m.updateConfirmDelete(msg)
		}
	}
	return m, nil
}

func (m Model) updateBrowse(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.focus == focusPreview {
		return m.updatePreviewVim(msg)
	}
	key := msg.String()

	// Yazi-style incremental find ('/' or '?') active
	if m.finding {
		switch key {
		case "ctrl+c":
			m.result = Result{Action: ActionNone}
			return m, tea.Quit
		case "esc":
			m.finding = false
			m.findInput.Blur()
			return m, nil
		case "enter":
			m.finding = false
			m.findInput.Blur()
			m.findQuery = m.findInput.Value()
			return m, nil
		case "down", "ctrl+n":
			cur := m.cursor
			if m.findPane == focusCategories {
				cur = m.catCursor
			}
			m.jumpFindFrom(cur, !m.findBackward, false)
			return m, nil
		case "up", "ctrl+p":
			cur := m.cursor
			if m.findPane == focusCategories {
				cur = m.catCursor
			}
			m.jumpFindFrom(cur, m.findBackward, false)
			return m, nil
		}
		var cmd tea.Cmd
		m.findInput, cmd = m.findInput.Update(msg)
		m.findQuery = m.findInput.Value()
		if strings.TrimSpace(m.findQuery) == "" {
			m.statusMsg = ""
			m.statusErr = false
		} else {
			m.jumpFindFrom(m.findOrigin, !m.findBackward, true)
		}
		return m, cmd
	}

	// Left-column tag filter input active ('f') — transient like Yazi
	if m.catSearching {
		switch key {
		case "ctrl+c":
			m.result = Result{Action: ActionNone}
			return m, tea.Quit
		case "esc":
			m.catSearching = false
			m.catSearchInput.Blur()
			m.catSearchInput.SetValue("")
			m.refreshCategories()
			return m, nil
		case "enter":
			hadMatch := len(m.categories) > 0
			chosen := m.activeCategory()
			m.catSearching = false
			m.catSearchInput.Blur()
			m.catSearchInput.SetValue("")
			m.categories = m.allCategories
			if hadMatch {
				for i, c := range m.categories {
					if c.Kind == chosen.Kind && c.Name == chosen.Name {
						m.catCursor = i
						break
					}
				}
				m.searchInput.SetValue("")
				m.cursor = 0
				m.scroll = 0
				m.refreshFiltered()
				m.focus = focusList
			} else {
				m.refreshCategories()
			}
			return m, nil
		case "down", "ctrl+n":
			if len(m.categories) > 0 {
				m.catCursor = (m.catCursor + 1) % len(m.categories)
				m.cursor = 0
				m.scroll = 0
				m.refreshFiltered()
			}
			return m, nil
		case "up", "ctrl+p":
			if len(m.categories) > 0 {
				m.catCursor = (m.catCursor - 1 + len(m.categories)) % len(m.categories)
				m.cursor = 0
				m.scroll = 0
				m.refreshFiltered()
			}
			return m, nil
		}
		var cmd tea.Cmd
		m.catSearchInput, cmd = m.catSearchInput.Update(msg)
		m.refreshCategories()
		return m, cmd
	}

	// Middle-column filter input active ('f') — transient like Yazi
	if m.searching {
		switch key {
		case "ctrl+c":
			m.result = Result{Action: ActionNone}
			return m, tea.Quit
		case "esc":
			m.searching = false
			m.searchInput.Blur()
			m.searchInput.SetValue("")
			m.refreshFiltered()
			return m, nil
		case "enter":
			m.searching = false
			m.searchInput.Blur()
			return m, nil
		case "down", "ctrl+n":
			if len(m.filtered) > 0 {
				m.cursor = (m.cursor + 1) % len(m.filtered)
				m.ensureCursorVisible()
			}
			return m, nil
		case "up", "ctrl+p":
			if len(m.filtered) > 0 {
				m.cursor = (m.cursor - 1 + len(m.filtered)) % len(m.filtered)
				m.ensureCursorVisible()
			}
			return m, nil
		}
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		m.refreshFiltered()
		return m, cmd
	}

	// Which-key prefix handling ('g' or 's')
	if m.whichKey != whichKeyNone {
		kind := m.whichKey
		m.whichKey = whichKeyNone
		switch kind {
		case whichKeyGoto:
			switch key {
			case "g":
				if m.focus == focusCategories {
					m.catCursor = 0
					m.refreshFiltered()
				} else {
					m.cursor = 0
				}
				m.ensureCursorVisible()
			case "a":
				m.selectCategoryByKind(CategoryAll)
				m.focus = focusList
			case "p":
				m.selectCategoryByKind(CategoryProject)
				m.focus = focusList
			case "r":
				m.selectCategoryByKind(CategoryRecent)
				m.focus = focusList
			case "t":
				m.focus = focusCategories
				for i, c := range m.categories {
					if c.Kind == CategoryTag {
						m.catCursor = i
						m.refreshFiltered()
						break
					}
				}
			}
			return m, nil
		case whichKeySort:
			switch key {
			case "f":
				m.sortMode = SortFrecency
				m.statusMsg = "Sort: frecency"
				m.statusErr = false
				m.refreshFiltered()
			case "d":
				m.sortMode = SortDescription
				m.statusMsg = "Sort: description"
				m.statusErr = false
				m.refreshFiltered()
			case "c":
				m.sortMode = SortCommand
				m.statusMsg = "Sort: command"
				m.statusErr = false
				m.refreshFiltered()
			case "r":
				m.sortMode = SortRecency
				m.statusMsg = "Sort: recency"
				m.statusErr = false
				m.refreshFiltered()
			}
			return m, nil
		}
	}

	switch key {
	case "q", "ctrl+c":
		m.result = Result{Action: ActionNone}
		return m, tea.Quit
	case "esc":
		if len(m.selected) > 0 {
			m.selected = make(map[string]snippet.SnippetInfo)
			m.statusMsg = "Cleared selection"
			m.statusErr = false
			return m, nil
		}
		if m.focus == focusCategories && m.catSearchInput.Value() != "" {
			m.catSearchInput.SetValue("")
			m.refreshCategories()
			return m, nil
		}
		if m.focus == focusList && m.searchInput.Value() != "" {
			m.searchInput.SetValue("")
			m.refreshFiltered()
			return m, nil
		}
		if m.searchInput.Value() != "" {
			m.searchInput.SetValue("")
			m.refreshFiltered()
			return m, nil
		}
		if m.findQuery != "" {
			m.findQuery = ""
			m.findInput.SetValue("")
			m.statusMsg = ""
			m.statusErr = false
			return m, nil
		}
		if m.catSearchInput.Value() != "" {
			m.catSearchInput.SetValue("")
			m.refreshCategories()
			return m, nil
		}
		m.result = Result{Action: ActionNone}
		return m, tea.Quit
	case "h", "left":
		m.focus = focusCategories
	case "l", "right":
		if m.focus == focusCategories {
			m.focus = focusList
		} else if m.focus == focusList && len(m.filtered) > 0 {
			m.enterPreviewEditor()
		}
	case "j", "down":
		if m.focus == focusCategories {
			if len(m.categories) > 0 {
				m.catCursor = (m.catCursor + 1) % len(m.categories)
				m.searchInput.SetValue("")
				m.cursor = 0
				m.scroll = 0
				m.refreshFiltered()
			}
		} else if len(m.filtered) > 0 {
			m.cursor = (m.cursor + 1) % len(m.filtered)
			m.ensureCursorVisible()
		}
	case "k", "up":
		if m.focus == focusCategories {
			if len(m.categories) > 0 {
				m.catCursor = (m.catCursor - 1 + len(m.categories)) % len(m.categories)
				m.searchInput.SetValue("")
				m.cursor = 0
				m.scroll = 0
				m.refreshFiltered()
			}
		} else if len(m.filtered) > 0 {
			m.cursor = (m.cursor - 1 + len(m.filtered)) % len(m.filtered)
			m.ensureCursorVisible()
		}
	case "G":
		if m.focus == focusCategories {
			if len(m.categories) > 0 {
				m.catCursor = len(m.categories) - 1
				m.refreshFiltered()
			}
		} else if len(m.filtered) > 0 {
			m.cursor = len(m.filtered) - 1
			m.ensureCursorVisible()
		}
	case "g":
		m.whichKey = whichKeyGoto
	case "s":
		m.whichKey = whichKeySort
	case "f":
		if m.focus == focusCategories {
			m.catSearchInput.SetValue("")
			m.refreshCategories()
			m.catSearching = true
			m.catSearchInput.Focus()
			m.statusMsg = ""
			return m, textinput.Blink
		}
		m.focus = focusList
		m.searchInput.SetValue("")
		m.refreshFiltered()
		m.searching = true
		m.searchInput.Focus()
		m.statusMsg = ""
		return m, textinput.Blink
	case "/", "?":
		m.finding = true
		m.findPane = m.focus
		m.findBackward = (key == "?")
		if m.focus == focusCategories {
			m.findOrigin = m.catCursor
		} else {
			m.findOrigin = m.cursor
		}
		m.findInput.SetValue("")
		m.findQuery = ""
		m.findInput.Focus()
		m.statusMsg = ""
		m.statusErr = false
		return m, textinput.Blink
	case "n":
		if strings.TrimSpace(m.findQuery) != "" {
			cur := m.cursor
			if m.findPane == focusCategories {
				cur = m.catCursor
			}
			m.jumpFindFrom(cur, !m.findBackward, false)
		}
	case "N":
		if strings.TrimSpace(m.findQuery) != "" {
			cur := m.cursor
			if m.findPane == focusCategories {
				cur = m.catCursor
			}
			m.jumpFindFrom(cur, m.findBackward, false)
		}
	case " ", "v":
		if m.focus == focusList && len(m.filtered) > 0 {
			cur := m.filtered[m.cursor]
			k := snippet.SnippetKey(cur)
			if _, ok := m.selected[k]; ok {
				delete(m.selected, k)
			} else {
				m.selected[k] = cur
			}
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
				m.ensureCursorVisible()
			}
		}
	case "enter":
		if m.focus == focusCategories {
			m.focus = focusList
			return m, nil
		}
		return m, m.triggerAction(ActionInsert)
	case "x":
		if m.focus == focusCategories {
			return m, nil
		}
		return m, m.triggerAction(ActionExec)
	case "y", "c":
		return m, m.triggerAction(ActionClip)
	case "e":
		if len(m.filtered) > 0 {
			m.result = Result{
				Action:  ActionEdit,
				Snippet: m.filtered[m.cursor],
			}
			return m, tea.Quit
		}
	case "p":
		m.result = Result{Action: ActionPrev}
		return m, tea.Quit
	case "d":
		if len(m.selected) > 0 {
			m.deleteTargets = m.selectedListOrdered()
			m.mode = modeConfirmDelete
			m.statusMsg = ""
		} else if len(m.filtered) > 0 {
			m.deleteTargets = []snippet.SnippetInfo{m.filtered[m.cursor]}
			m.mode = modeConfirmDelete
			m.statusMsg = ""
		}
	case "a":
		m.initNewInputs()
		m.newInputs[0].Focus()
		m.mode = modeNew
		m.statusMsg = ""
		return m, textinput.Blink
	}
	return m, nil
}

func (m Model) updateParams(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "ctrl+c":
		m.result = Result{Action: ActionNone}
		return m, tea.Quit
	case "esc":
		m.mode = modeBrowse
		return m, nil
	case "tab":
		if len(m.paramFields) > 0 {
			m.paramFields[m.paramFocus].input.Blur()
			m.paramFocus = (m.paramFocus + 1) % len(m.paramFields)
			m.paramFields[m.paramFocus].input.Focus()
		}
		return m, nil
	case "shift+tab":
		if len(m.paramFields) > 0 {
			m.paramFields[m.paramFocus].input.Blur()
			m.paramFocus = (m.paramFocus - 1 + len(m.paramFields)) % len(m.paramFields)
			m.paramFields[m.paramFocus].input.Focus()
		}
		return m, nil
	case "down":
		f := &m.paramFields[m.paramFocus]
		if len(f.candidates) > 1 {
			f.candIdx = (f.candIdx + 1) % len(f.candidates)
			f.input.SetValue(f.candidates[f.candIdx])
			f.input.CursorEnd()
		}
		return m, nil
	case "up":
		f := &m.paramFields[m.paramFocus]
		if len(f.candidates) > 1 {
			f.candIdx = (f.candIdx - 1 + len(f.candidates)) % len(f.candidates)
			f.input.SetValue(f.candidates[f.candIdx])
			f.input.CursorEnd()
		}
		return m, nil
	case "ctrl+u":
		m.paramFields[m.paramFocus].input.SetValue("")
		return m, nil
	case "enter":
		params := m.currentParamMap()
		expanded := dialog.ApplyParams(m.paramTarget.Command, params)
		m.result = Result{
			Action:   m.paramAction,
			Snippet:  m.paramTarget,
			Snippets: []snippet.SnippetInfo{m.paramTarget},
			Command:  expanded,
			Params:   params,
		}
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.paramFields[m.paramFocus].input, cmd = m.paramFields[m.paramFocus].input.Update(msg)
	return m, cmd
}

func (m Model) updateNew(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "ctrl+c":
		m.result = Result{Action: ActionNone}
		return m, tea.Quit
	case "esc":
		m.mode = modeBrowse
		return m, nil
	case "tab", "down":
		m.newInputs[m.newFocus].Blur()
		m.newFocus = (m.newFocus + 1) % len(m.newInputs)
		m.newInputs[m.newFocus].Focus()
		return m, nil
	case "shift+tab", "up":
		m.newInputs[m.newFocus].Blur()
		m.newFocus = (m.newFocus - 1 + len(m.newInputs)) % len(m.newInputs)
		m.newInputs[m.newFocus].Focus()
		return m, nil
	case "enter":
		if m.newFocus < len(m.newInputs)-1 {
			m.newInputs[m.newFocus].Blur()
			m.newFocus++
			m.newInputs[m.newFocus].Focus()
			return m, nil
		}
		cmdVal := strings.TrimSpace(m.newInputs[0].Value())
		descVal := strings.TrimSpace(m.newInputs[1].Value())
		tagRaw := strings.TrimSpace(m.newInputs[2].Value())
		if cmdVal == "" || descVal == "" {
			m.statusMsg = "Command and Description are required"
			m.statusErr = true
			return m, nil
		}
		var tags []string
		if tagRaw != "" {
			for _, f := range strings.FieldsFunc(tagRaw, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
				if f = strings.TrimSpace(f); f != "" {
					tags = append(tags, f)
				}
			}
		}
		var existing snippet.Snippets
		if err := existing.Load(false); err != nil {
			m.statusMsg = fmt.Sprintf("Save failed: %v", err)
			m.statusErr = true
			return m, nil
		}
		for _, s := range existing.Snippets {
			if s.Description == descVal {
				m.statusMsg = fmt.Sprintf("Snippet [%s] already exists", descVal)
				m.statusErr = true
				return m, nil
			}
		}
		existing.Snippets = append(existing.Snippets, snippet.SnippetInfo{
			Filename:    config.Conf.General.SnippetFile,
			Description: descVal,
			Command:     cmdVal,
			Tag:         tags,
		})
		if err := existing.Save(); err != nil {
			m.statusMsg = fmt.Sprintf("Save failed: %v", err)
			m.statusErr = true
			return m, nil
		}
		m.mode = modeBrowse
		m.statusMsg = fmt.Sprintf("Added [%s]", descVal)
		m.statusErr = false
		m.reloadSnippetsFromDisk()
		return m, nil
	}

	var cmd tea.Cmd
	m.newInputs[m.newFocus], cmd = m.newInputs[m.newFocus].Update(msg)
	return m, cmd
}

func (m Model) updateConfirmDelete(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y", "enter":
		deleted := 0
		for _, target := range m.deleteTargets {
			if err := snippet.DeleteFromFile(target); err != nil {
				m.statusMsg = fmt.Sprintf("Delete failed: %v", err)
				m.statusErr = true
				m.mode = modeBrowse
				m.reloadSnippetsFromDisk()
				return m, nil
			}
			deleted++
		}
		m.statusMsg = fmt.Sprintf("Deleted %d snippet(s)", deleted)
		m.statusErr = false
		m.mode = modeBrowse
		m.reloadSnippetsFromDisk()
	case "n", "N", "esc", "q":
		m.mode = modeBrowse
		m.statusMsg = "Canceled"
		m.statusErr = false
	case "ctrl+c":
		m.result = Result{Action: ActionNone}
		return m, tea.Quit
	}
	return m, nil
}

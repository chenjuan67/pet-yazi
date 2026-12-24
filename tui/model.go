package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/path"
	"github.com/knqyf263/pet/snippet"
)

type uiMode int

const (
	modeBrowse uiMode = iota
	modeParams
	modeConfirmDelete
	modeEditError
	modeHelp
	modeStats
)

type focusPane int

const (
	focusList focusPane = iota
	focusCategories
)

type whichKeyKind int

const (
	whichKeyNone whichKeyKind = iota
	whichKeyGoto // triggered by 'g'
	whichKeySort // triggered by 's'
)

// Options configures the initial state of the three-column TUI.
type Options struct {
	InitialTag  string
	Query       string
	SortBy      string
	StartFilter bool
	SyncFunc    func() error
}

type paramField struct {
	spec             dialog.ParamSpec
	input            textinput.Model
	candidates       []string
	candIdx          int
	loading          bool
	userEdited       bool
	untrustedSkipped bool
}

type dynamicParamLoadedMsg struct {
	session    int
	fieldIdx   int
	candidates []string
	err        error
}

type syncDoneMsg struct {
	err error
}

// Model is the root Bubble Tea model for the Yazi-style pet TUI.
type Model struct {
	opts      Options
	mode      uiMode
	focus     focusPane
	whichKey  whichKeyKind
	width     int
	height    int
	shortCwd  string
	statusMsg string
	statusErr bool

	allSnippets    []snippet.SnippetInfo
	allCategories  []Category
	categories     []Category
	catCursor      int
	catScroll      int
	catSearchInput textinput.Model
	catSearching   bool

	filtered      []snippet.SnippetInfo
	frecency      *snippet.FrecencyStore
	sortMode      SortMode
	cursor        int
	scroll        int
	previewScroll int
	showDetail    bool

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
	paramTargets []snippet.SnippetInfo
	paramTarget  snippet.SnippetInfo
	paramAction  Action
	paramFields  []paramField
	paramFocus   int
	paramSession int

	// Pending external single-snippet edit/new retry state (when edited TOML fails validation)
	editRetry *pendingEditRetry

	// Remember whether filter input was active before opening help overlay
	helpPrevSearching bool

	// Interactive statistics dashboard overlay state
	statsReport        snippet.StatsReport
	statsTab           statsTab
	statsCursor        int
	statsScroll        int
	statsPrevSearching bool

	// Delete confirmation targets (single or batch)
	deleteTargets []snippet.SnippetInfo

	result Result
}

func computeShortCwd() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && strings.HasPrefix(cwd, home) {
		return "~" + strings.TrimPrefix(cwd, home)
	}
	return cwd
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
		opts:           opts,
		mode:           modeBrowse,
		focus:          focusList,
		width:          114,
		height:         30,
		shortCwd:       computeShortCwd(),
		allSnippets:    snippets,
		allCategories:  cats,
		categories:     cats,
		catCursor:      catIdx,
		catSearchInput: csi,
		frecency:       frec,
		sortMode:       SortModeFromConfig(opts.SortBy),
		selected:       make(map[string]snippet.SnippetInfo),
		searchInput:    si,
		findInput:      fi,
	}
	if opts.StartFilter {
		m.searching = true
		m.searchInput.Focus()
		m.searchInput.CursorEnd()
	}
	m.refreshFiltered()
	return m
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

func snippetVisibleTags(s snippet.SnippetInfo) []string {
	var out []string
	for _, t := range s.Tag {
		t = strings.TrimSpace(t)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

// snippetRowHeight returns the vertical line budget per snippet card in the main list
// (Line 1: description + tags, Line 2: single-line command preview, plus 1 blank separator line).
func snippetRowHeight(_ snippet.SnippetInfo) int {
	return 3
}

func (m Model) bodyHeight() int {
	h := m.height
	if h < 16 {
		h = 16
	}
	// Layout: searchPanel(3) + middlePanels(bodyH) + previewPanel(0 or previewH) + statusBar(1)
	// bodyHeight returns the available height for middlePanels + optional previewPanel.
	bodyH := h - 4
	if bodyH < 6 {
		bodyH = 6
	}
	return bodyH
}

func (m Model) mainListLineBudget() int {
	w := m.width
	if w < 72 {
		w = 72
	}
	innerW := w - 2
	_, mainW := m.computeFloatingPanelWidths(innerW)
	totalBodyH := m.bodyHeight()
	previewH := m.computeDetailHeight(mainW, totalBodyH)
	panelsH := totalBodyH - previewH
	if panelsH < 5 {
		panelsH = 5
	}
	innerH := panelsH - 2 // top & bottom borders of Snippets panel
	if m.whichKey != whichKeyNone {
		wkBox := m.renderWhichKeyBox(maxInt(20, mainW-4))
		wkH := len(strings.Split(wkBox, "\n"))
		innerH -= wkH
	}
	if innerH < 2 {
		innerH = 2
	}
	return innerH
}

func (m *Model) listViewportHeight() int {
	return m.mainListLineBudget()
}

func (m *Model) catHasVisibleSeparator(vh int) bool {
	end := m.catScroll + vh
	if end > len(m.categories) {
		end = len(m.categories)
	}
	for i := m.catScroll + 1; i < end; i++ {
		if m.categories[i].Kind == CategoryTag && m.categories[i-1].Kind != CategoryTag {
			return true
		}
	}
	return false
}

func (m *Model) catViewportHeight() int {
	w := m.width
	if w < 72 {
		w = 72
	}
	innerW := w - 2
	_, mainW := m.computeFloatingPanelWidths(innerW)
	totalBodyH := m.bodyHeight()
	previewH := m.computeDetailHeight(mainW, totalBodyH)
	panelsH := totalBodyH - previewH
	h := panelsH - 2 // top & bottom borders of Tags panel
	if h > 4 && m.catHasVisibleSeparator(h) {
		h--
	}
	if h < 3 {
		h = 3
	}
	return h
}

func (m *Model) ensureCursorVisible() {
	vh := m.listViewportHeight()
	if len(m.filtered) == 0 {
		m.scroll = 0
	} else {
		if m.scroll < 0 {
			m.scroll = 0
		}
		if m.scroll >= len(m.filtered) {
			m.scroll = len(m.filtered) - 1
		}
		if m.cursor < m.scroll {
			m.scroll = m.cursor
		} else {
			// Each item takes 2 lines + 1 blank line after it (last visible item does not need trailing blank).
			calcLines := func(from, to int) int {
				count := to - from + 1
				if count <= 0 {
					return 0
				}
				return count*3 - 1
			}
			for calcLines(m.scroll, m.cursor) > vh && m.scroll < m.cursor {
				m.scroll++
			}
		}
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
	m.previewScroll = 0
	m.ensureCursorVisible()
}

func (m *Model) maybeSyncMainFile(modifiedFile string) tea.Cmd {
	if m.opts.SyncFunc == nil {
		return nil
	}
	if modifiedFile != "" {
		mainAbs, err1 := path.NewAbsolutePath(config.Conf.General.SnippetFile)
		modAbs, err2 := path.NewAbsolutePath(modifiedFile)
		if err1 == nil && err2 == nil && filepath.Clean(mainAbs.Get()) != filepath.Clean(modAbs.Get()) {
			return nil
		}
	}
	fn := m.opts.SyncFunc
	return func() tea.Msg {
		return syncDoneMsg{err: fn()}
	}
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
		return m.beginParamsOrFinishMany(items, act)
	}

	if len(m.filtered) == 0 {
		return nil
	}
	return m.beginParamsOrFinishMany([]snippet.SnippetInfo{m.filtered[m.cursor]}, act)
}

func (m *Model) beginParamsOrFinishMany(targets []snippet.SnippetInfo, act Action) tea.Cmd {
	if len(targets) == 0 {
		return nil
	}
	rawCmds := make([]string, len(targets))
	allTrusted := true
	for i, t := range targets {
		rawCmds[i] = t.Command
		if !snippet.IsSnippetTrusted(t) {
			allTrusted = false
		}
	}
	specs := dialog.MergeParamSpecs(rawCmds)
	if len(specs) == 0 {
		unescaped := make([]string, len(targets))
		for i, t := range targets {
			unescaped[i] = dialog.UnescapeParams(t.Command)
		}
		m.result = Result{
			Action:   act,
			Snippet:  targets[0],
			Snippets: targets,
			Command:  strings.Join(unescaped, "; "),
		}
		return tea.Quit
	}

	m.paramSession++
	session := m.paramSession
	fields := make([]paramField, len(specs))
	var asyncCmds []tea.Cmd
	asyncCmds = append(asyncCmds, textinput.Blink)
	skippedUntrusted := false

	for i, sp := range specs {
		defVal, cands := dialog.ResolveSpecStatic(sp)
		ti := textinput.New()
		ti.SetValue(defVal)
		ti.CharLimit = 1024
		ti.Width = maxInt(20, m.width-10)
		if sp.Optional {
			ti.Placeholder = "(optional)"
		}
		loading := false
		untrustedSkip := false
		if sp.DynamicCmd != "" {
			if allTrusted {
				loading = true
				ti.Placeholder = "loading candidates..."
				idx := i
				dynCmd := sp.DynamicCmd
				asyncCmds = append(asyncCmds, func() tea.Msg {
					resolved, err := dialog.ResolveDynamicCandidates(dynCmd)
					return dynamicParamLoadedMsg{
						session:    session,
						fieldIdx:   idx,
						candidates: resolved,
						err:        err,
					}
				})
			} else {
				untrustedSkip = true
				skippedUntrusted = true
				ti.Placeholder = "(untrusted .pet.toml: dynamic command skipped)"
			}
		}
		if i == 0 {
			ti.Focus()
		}
		fields[i] = paramField{
			spec:             sp,
			input:            ti,
			candidates:       cands,
			candIdx:          0,
			loading:          loading,
			untrustedSkipped: untrustedSkip,
		}
	}

	m.paramTargets = targets
	m.paramTarget = targets[0]
	m.paramAction = act
	m.paramFields = fields
	m.paramFocus = 0
	m.mode = modeParams
	m.whichKey = whichKeyNone
	if skippedUntrusted {
		m.statusMsg = "Untrusted .pet.toml: dynamic $(cmd) skipped · press 't' in browse to trust"
		m.statusErr = true
	} else {
		m.statusMsg = ""
		m.statusErr = false
	}
	return tea.Batch(asyncCmds...)
}

func (m Model) previewParamCommand() string {
	params := m.currentParamMap()
	if len(m.paramTargets) <= 1 {
		return dialog.ApplyParams(m.paramTarget.Command, params)
	}
	parts := make([]string, len(m.paramTargets))
	for i, t := range m.paramTargets {
		parts[i] = dialog.ApplyParams(t.Command, params)
	}
	return strings.Join(parts, "; ")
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
		m.searchInput.Width = maxInt(20, m.width-26)
		m.catSearchInput.Width = maxInt(20, m.width-30)
		m.findInput.Width = maxInt(20, m.width-28)
		m.ensureCursorVisible()
		inW := maxInt(20, m.width-10)
		for i := range m.paramFields {
			m.paramFields[i].input.Width = inW
		}
		return m, nil
	case singleEditDoneMsg:
		return m, m.handleSingleEditDone(msg)
	case fullFileEditDoneMsg:
		return m, m.handleFullFileEditDone(msg)
	case dynamicParamLoadedMsg:
		if m.mode == modeParams && msg.session == m.paramSession && msg.fieldIdx >= 0 && msg.fieldIdx < len(m.paramFields) {
			f := &m.paramFields[msg.fieldIdx]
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
	case syncDoneMsg:
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Sync failed: %v", msg.err)
			m.statusErr = true
		} else if m.statusMsg == "Saved" || m.statusMsg == "Reloaded" || strings.HasPrefix(m.statusMsg, "Added ") || strings.HasPrefix(m.statusMsg, "Deleted ") {
			m.statusMsg += " · synced"
			m.statusErr = false
		}
		return m, nil
	case tea.KeyMsg:
		switch m.mode {
		case modeBrowse:
			return m.updateBrowse(msg)
		case modeParams:
			return m.updateParams(msg)
		case modeConfirmDelete:
			return m.updateConfirmDelete(msg)
		case modeEditError:
			return m.updateEditError(msg)
		case modeHelp:
			return m.updateHelp(msg)
		case modeStats:
			return m.updateStats(msg)
		}
	default:
		// Forward non-key messages (e.g. cursor blink ticks) to active text inputs.
		switch m.mode {
		case modeBrowse:
			if m.finding {
				var cmd tea.Cmd
				m.findInput, cmd = m.findInput.Update(msg)
				return m, cmd
			} else if m.catSearching {
				var cmd tea.Cmd
				m.catSearchInput, cmd = m.catSearchInput.Update(msg)
				return m, cmd
			} else if m.searching {
				var cmd tea.Cmd
				m.searchInput, cmd = m.searchInput.Update(msg)
				return m, cmd
			}
		case modeParams:
			if len(m.paramFields) > 0 {
				var cmd tea.Cmd
				m.paramFields[m.paramFocus].input, cmd = m.paramFields[m.paramFocus].input.Update(msg)
				return m, cmd
			}
		}
	}
	return m, nil
}

func (m Model) updateBrowse(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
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

	// Middle-column filter input active ('f')
	if m.searching {
		switch key {
		case "ctrl+c":
			m.result = Result{Action: ActionNone}
			return m, tea.Quit
		case "f1", "ctrl+/":
			m.helpPrevSearching = true
			m.searching = false
			m.searchInput.Blur()
			m.mode = modeHelp
			return m, nil
		case "f2":
			m.openStats(true)
			return m, nil
		case "esc":
			// First Esc leaves filter input into NOR browse mode while preserving filtered results
			// (a second Esc in NOR clears the filter query; a third exits).
			m.searching = false
			m.searchInput.Blur()
			return m, nil
		case "enter":
			// One-step Enter directly inserts the highlighted snippet into the shell prompt
			m.searching = false
			m.searchInput.Blur()
			if len(m.filtered) == 0 {
				return m, nil
			}
			return m, m.triggerAction(ActionInsert)
		case "ctrl+x":
			m.searching = false
			m.searchInput.Blur()
			if len(m.filtered) == 0 {
				return m, nil
			}
			return m, m.triggerAction(ActionExec)
		case "ctrl+y":
			m.searching = false
			m.searchInput.Blur()
			if len(m.filtered) == 0 {
				return m, nil
			}
			return m, m.triggerAction(ActionClip)
		case "down", "ctrl+n", "ctrl+j":
			if len(m.filtered) > 0 {
				m.cursor = (m.cursor + 1) % len(m.filtered)
				m.previewScroll = 0
				m.ensureCursorVisible()
			}
			return m, nil
		case "up", "ctrl+p", "ctrl+k":
			if len(m.filtered) > 0 {
				m.cursor = (m.cursor - 1 + len(m.filtered)) % len(m.filtered)
				m.previewScroll = 0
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
			case "i":
				m.openStats(false)
			case "?":
				m.helpPrevSearching = false
				m.mode = modeHelp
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
	case "f1", "ctrl+/":
		m.helpPrevSearching = false
		m.mode = modeHelp
		return m, nil
	case "f2":
		m.openStats(false)
		return m, nil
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
			return m, m.launchSingleSnippetEdit(m.filtered[m.cursor])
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
			m.previewScroll = 0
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
			m.previewScroll = 0
			m.ensureCursorVisible()
		}
	case "J", "ctrl+d":
		m.previewScroll += 2
	case "K", "ctrl+u":
		m.previewScroll -= 2
		if m.previewScroll < 0 {
			m.previewScroll = 0
		}
	case "ctrl+p":
		m.showDetail = !m.showDetail
		m.previewScroll = 0
		m.ensureCursorVisible()
	case "G":
		if m.focus == focusCategories {
			if len(m.categories) > 0 {
				m.catCursor = len(m.categories) - 1
				m.refreshFiltered()
			}
		} else if len(m.filtered) > 0 {
			m.cursor = len(m.filtered) - 1
			m.previewScroll = 0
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
		if m.focus == focusCategories {
			return m, nil
		}
		return m, m.triggerAction(ActionClip)
	case "e":
		if m.focus == focusCategories {
			return m, nil
		}
		if len(m.filtered) > 0 {
			return m, m.launchFullFileEdit(m.filtered[m.cursor])
		}
	case "t":
		if m.focus == focusList && len(m.filtered) > 0 {
			cur := m.filtered[m.cursor]
			if IsProjectSnippet(cur) && !snippet.IsSnippetTrusted(cur) {
				if err := snippet.TrustProjectFile(cur.Filename); err != nil {
					m.statusMsg = fmt.Sprintf("Trust failed: %v", err)
					m.statusErr = true
				} else {
					m.statusMsg = fmt.Sprintf("Trusted %s", filepath.Base(cur.Filename))
					m.statusErr = false
				}
			}
		}
	case "p":
		m.result = Result{Action: ActionPrev}
		return m, tea.Quit
	case "d":
		if m.focus == focusCategories {
			return m, nil
		}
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
		return m, m.launchNewSnippetEdit()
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
		if len(m.paramFields) > 0 {
			f := &m.paramFields[m.paramFocus]
			if len(f.candidates) > 1 {
				f.candIdx = (f.candIdx + 1) % len(f.candidates)
				f.input.SetValue(f.candidates[f.candIdx])
				f.input.CursorEnd()
				f.userEdited = true
			}
		}
		return m, nil
	case "up":
		if len(m.paramFields) > 0 {
			f := &m.paramFields[m.paramFocus]
			if len(f.candidates) > 1 {
				f.candIdx = (f.candIdx - 1 + len(f.candidates)) % len(f.candidates)
				f.input.SetValue(f.candidates[f.candIdx])
				f.input.CursorEnd()
				f.userEdited = true
			}
		}
		return m, nil
	case "ctrl+u":
		if len(m.paramFields) > 0 {
			m.paramFields[m.paramFocus].input.SetValue("")
			m.paramFields[m.paramFocus].userEdited = true
		}
		return m, nil
	case "enter":
		params := m.currentParamMap()
		expanded := m.previewParamCommand()
		targets := m.paramTargets
		if len(targets) == 0 {
			targets = []snippet.SnippetInfo{m.paramTarget}
		}
		m.result = Result{
			Action:   m.paramAction,
			Snippet:  m.paramTarget,
			Snippets: targets,
			Command:  expanded,
			Params:   params,
		}
		return m, tea.Quit
	}

	if len(m.paramFields) == 0 {
		return m, nil
	}
	before := m.paramFields[m.paramFocus].input.Value()
	var cmd tea.Cmd
	m.paramFields[m.paramFocus].input, cmd = m.paramFields[m.paramFocus].input.Update(msg)
	if m.paramFields[m.paramFocus].input.Value() != before {
		m.paramFields[m.paramFocus].userEdited = true
	}
	return m, cmd
}

func (m Model) updateConfirmDelete(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y", "enter":
		deleted := 0
		var syncCmd tea.Cmd
		for _, target := range m.deleteTargets {
			if err := snippet.DeleteFromFile(target); err != nil {
				m.statusMsg = fmt.Sprintf("Delete failed: %v", err)
				m.statusErr = true
				m.mode = modeBrowse
				m.reloadSnippetsFromDisk()
				return m, syncCmd
			}
			if syncCmd == nil {
				syncCmd = m.maybeSyncMainFile(target.Filename)
			}
			deleted++
		}
		m.statusMsg = fmt.Sprintf("Deleted %d snippet(s)", deleted)
		m.statusErr = false
		m.mode = modeBrowse
		m.reloadSnippetsFromDisk()
		return m, syncCmd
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

func (m Model) updateEditError(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "e", "l", "enter", "y", "Y":
		if m.editRetry != nil {
			return m, m.reopenSingleSnippetEdit(m.editRetry)
		}
		m.mode = modeBrowse
	case "esc", "q", "n", "N":
		if m.editRetry != nil {
			_ = os.Remove(m.editRetry.tmpPath)
			m.editRetry = nil
		}
		m.mode = modeBrowse
		m.statusMsg = "Discarded edit"
		m.statusErr = false
	case "ctrl+c":
		if m.editRetry != nil {
			_ = os.Remove(m.editRetry.tmpPath)
			m.editRetry = nil
		}
		m.result = Result{Action: ActionNone}
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) updateHelp(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.result = Result{Action: ActionNone}
		return m, tea.Quit
	case "esc", "q", "f1", "ctrl+/", "enter":
		m.mode = modeBrowse
		if m.helpPrevSearching {
			m.helpPrevSearching = false
			m.searching = true
			m.searchInput.Focus()
			return m, textinput.Blink
		}
	}
	return m, nil
}

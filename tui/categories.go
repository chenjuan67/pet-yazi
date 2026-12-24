package tui

import (
	"sort"
	"strings"
	"time"

	"github.com/knqyf263/pet/snippet"
)

// Action describes what the CLI runner should perform after the TUI exits.
type Action int

const (
	ActionNone Action = iota
	ActionInsert
	ActionExec
	ActionClip
	ActionPrev
)

// Result is returned when the Bubble Tea TUI exits.
type Result struct {
	Action   Action
	Snippet  snippet.SnippetInfo
	Snippets []snippet.SnippetInfo
	Command  string
	Params   map[string]string
}

// CategoryKind identifies the type of left-column navigation entry.
type CategoryKind int

const (
	CategoryAll CategoryKind = iota
	CategoryRecent
	CategoryProject
	CategoryTag
)

// Category represents one row in the left Miller column.
type Category struct {
	Kind  CategoryKind
	Name  string // display name (for tags, raw tag name without '#')
	Count int
}

func (c Category) Label() string {
	switch c.Kind {
	case CategoryAll:
		return "All"
	case CategoryRecent:
		return "Recent"
	case CategoryProject:
		return "Project"
	case CategoryTag:
		return c.Name
	default:
		return c.Name
	}
}

// SortMode controls ordering of snippets in the middle column.
type SortMode int

const (
	SortFrecency SortMode = iota
	SortDescription
	SortCommand
	SortRecency
)

func (s SortMode) Label() string {
	switch s {
	case SortFrecency:
		return "frecency"
	case SortDescription:
		return "description"
	case SortCommand:
		return "command"
	case SortRecency:
		return "recency"
	default:
		return "frecency"
	}
}

// SortModeFromConfig maps config.toml's sortby value to a TUI SortMode.
func SortModeFromConfig(sortBy string) SortMode {
	switch strings.ToLower(strings.TrimSpace(sortBy)) {
	case "description", "+description", "-description":
		return SortDescription
	case "command", "+command", "-command":
		return SortCommand
	case "recency", "+recency", "-recency":
		return SortRecency
	default:
		return SortFrecency
	}
}

// IsProjectSnippet returns true when the snippet comes from a project-level .pet.toml file.
func IsProjectSnippet(s snippet.SnippetInfo) bool {
	return snippet.IsProjectSnippetFile(s.Filename)
}

// BuildCategories aggregates virtual scopes and all unique #tags with counts.
func BuildCategories(all []snippet.SnippetInfo, frec *snippet.FrecencyStore) []Category {
	recentCount := 0
	projectCount := 0
	tagCounts := make(map[string]int)

	for _, s := range all {
		if frec != nil && frec.Entries[snippet.SnippetKey(s)].Count > 0 {
			recentCount++
		}
		if IsProjectSnippet(s) {
			projectCount++
		}
		seenTag := make(map[string]struct{}, len(s.Tag))
		for _, t := range s.Tag {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			if _, ok := seenTag[t]; ok {
				continue
			}
			seenTag[t] = struct{}{}
			tagCounts[t]++
		}
	}

	cats := []Category{
		{Kind: CategoryAll, Name: "All", Count: len(all)},
		{Kind: CategoryRecent, Name: "Recent", Count: recentCount},
		{Kind: CategoryProject, Name: "Project", Count: projectCount},
	}

	tagList := make([]Category, 0, len(tagCounts))
	for name, cnt := range tagCounts {
		tagList = append(tagList, Category{Kind: CategoryTag, Name: name, Count: cnt})
	}
	sort.Slice(tagList, func(i, j int) bool {
		if tagList[i].Count != tagList[j].Count {
			return tagList[i].Count > tagList[j].Count
		}
		return strings.ToLower(tagList[i].Name) < strings.ToLower(tagList[j].Name)
	})

	return append(cats, tagList...)
}

func parseSearchQuery(query string) (tagTokens []string, textTokens []string) {
	for _, tok := range strings.Fields(strings.ToLower(strings.TrimSpace(query))) {
		if strings.HasPrefix(tok, "#") && len(tok) > 1 {
			tagTokens = append(tagTokens, tok[1:])
		} else {
			textTokens = append(textTokens, tok)
		}
	}
	return tagTokens, textTokens
}

// ExtractHighlightTokens returns the non-#tag lowercase search terms for UI match highlighting.
func ExtractHighlightTokens(query string) []string {
	_, textTokens := parseSearchQuery(query)
	return textTokens
}

// scoreSnippetMatch matches query tokens against Description, Tag, and Command,
// supporting #tag tokens for explicit tag filtering and returning a relevance score.
func scoreSnippetMatch(s snippet.SnippetInfo, tagTokens, textTokens []string) (int, bool) {
	if len(tagTokens) == 0 && len(textTokens) == 0 {
		return 0, true
	}

	lowerTags := make([]string, 0, len(s.Tag))
	for _, t := range s.Tag {
		t = strings.ToLower(strings.TrimSpace(t))
		if t != "" {
			lowerTags = append(lowerTags, t)
		}
	}

	score := 0
	// Explicit #tag tokens must each match at least one tag
	for _, tt := range tagTokens {
		best := 0
		for _, lt := range lowerTags {
			if lt == tt {
				best = 50
				break
			}
			if strings.Contains(lt, tt) && best < 35 {
				best = 35
			} else if fuzzySubsequence(lt, tt) && best < 15 {
				best = 15
			}
		}
		if best == 0 {
			return 0, false
		}
		score += best
	}

	descLower := strings.ToLower(s.Description)
	tagsJoined := strings.Join(lowerTags, " ")
	cmdLower := strings.ToLower(s.Command)

	for _, tok := range textTokens {
		tokScore := 0
		switch {
		case strings.HasPrefix(descLower, tok):
			tokScore = 60
		case strings.Contains(descLower, tok):
			tokScore = 40
		case strings.Contains(tagsJoined, tok):
			tokScore = 30
		case strings.Contains(cmdLower, tok):
			tokScore = 15
		case fuzzySubsequence(descLower, tok):
			tokScore = 10
		case fuzzySubsequence(tagsJoined, tok):
			tokScore = 8
		case fuzzySubsequence(cmdLower, tok):
			tokScore = 4
		default:
			return 0, false
		}
		score += tokScore
	}

	return score, true
}

// SnippetMatchesQuery checks if a snippet matches query against Description, Tag, or Command (with #tag support).
func SnippetMatchesQuery(s snippet.SnippetInfo, query string) bool {
	tagTokens, textTokens := parseSearchQuery(query)
	if len(tagTokens) == 0 && len(textTokens) == 0 {
		return false
	}
	_, ok := scoreSnippetMatch(s, tagTokens, textTokens)
	return ok
}

// CategoryMatchesQuery checks if a left-column Tag category matches query.
func CategoryMatchesQuery(c Category, query string) bool {
	if c.Kind != CategoryTag {
		return false
	}
	qTokens := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(qTokens) == 0 {
		return false
	}
	name := strings.ToLower(c.Name)
	for _, tok := range qTokens {
		if !strings.Contains(name, tok) && !fuzzySubsequence(name, tok) {
			return false
		}
	}
	return true
}

// FilterCategories filters the left-column categories by query, matching only Tag entries.
func FilterCategories(all []Category, query string) []Category {
	if strings.TrimSpace(query) == "" {
		return all
	}
	var out []Category
	for _, c := range all {
		if CategoryMatchesQuery(c, query) {
			out = append(out, c)
		}
	}
	return out
}

// FilterAndSort filters snippets by selected category and fuzzy query (Description, Tag, Command, #tag),
// then sorts by SortMode (with relevance ranking when a query is active under SortFrecency).
func FilterAndSort(
	all []snippet.SnippetInfo,
	cat Category,
	query string,
	sortMode SortMode,
	frec *snippet.FrecencyStore,
) []snippet.SnippetInfo {
	now := time.Now().UTC()
	tagTokens, textTokens := parseSearchQuery(query)
	hasQuery := len(tagTokens) > 0 || len(textTokens) > 0

	type scoredItem struct {
		info       snippet.SnippetInfo
		matchScore int
	}

	var matched []scoredItem
	for _, s := range all {
		switch cat.Kind {
		case CategoryRecent:
			if frec == nil || frec.Entries[snippet.SnippetKey(s)].Count == 0 {
				continue
			}
		case CategoryProject:
			if !IsProjectSnippet(s) {
				continue
			}
		case CategoryTag:
			found := false
			for _, t := range s.Tag {
				if strings.EqualFold(t, cat.Name) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		mScore := 0
		if hasQuery {
			var ok bool
			mScore, ok = scoreSnippetMatch(s, tagTokens, textTokens)
			if !ok {
				continue
			}
		}

		matched = append(matched, scoredItem{info: s, matchScore: mScore})
	}

	switch sortMode {
	case SortFrecency:
		sort.SliceStable(matched, func(i, j int) bool {
			si, sj := 0.0, 0.0
			if frec != nil {
				si = frec.Entries[snippet.SnippetKey(matched[i].info)].Score(now)
				sj = frec.Entries[snippet.SnippetKey(matched[j].info)].Score(now)
			}
			if IsProjectSnippet(matched[i].info) {
				si += 1.5
			}
			if IsProjectSnippet(matched[j].info) {
				sj += 1.5
			}
			if hasQuery {
				si = float64(matched[i].matchScore) + si*3.0
				sj = float64(matched[j].matchScore) + sj*3.0
			}
			return si > sj
		})
	case SortDescription:
		sort.SliceStable(matched, func(i, j int) bool {
			return strings.ToLower(matched[i].info.Description) < strings.ToLower(matched[j].info.Description)
		})
	case SortCommand:
		sort.SliceStable(matched, func(i, j int) bool {
			return strings.ToLower(matched[i].info.Command) < strings.ToLower(matched[j].info.Command)
		})
	case SortRecency:
		hasLoadIdx := false
		for _, s := range matched {
			if s.info.LoadIndex != 0 {
				hasLoadIdx = true
				break
			}
		}
		if hasLoadIdx {
			sort.SliceStable(matched, func(i, j int) bool {
				return matched[i].info.LoadIndex > matched[j].info.LoadIndex
			})
		} else {
			for i, j := 0, len(matched)-1; i < j; i, j = i+1, j-1 {
				matched[i], matched[j] = matched[j], matched[i]
			}
		}
	}

	out := make([]snippet.SnippetInfo, len(matched))
	for i, item := range matched {
		out[i] = item.info
	}
	return out
}

func fuzzySubsequence(haystack, needle string) bool {
	if needle == "" {
		return true
	}
	hRunes := []rune(haystack)
	nRunes := []rune(needle)
	ni := 0
	for hi := 0; hi < len(hRunes) && ni < len(nRunes); hi++ {
		if hRunes[hi] == nRunes[ni] {
			ni++
		}
	}
	return ni == len(nRunes)
}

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
	ActionEdit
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

// SnippetMatchesQuery checks if a snippet matches query against Description + Tag only.
func SnippetMatchesQuery(s snippet.SnippetInfo, query string) bool {
	qTokens := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(qTokens) == 0 {
		return false
	}
	haystack := strings.ToLower(s.Description + " " + strings.Join(s.Tag, " "))
	for _, tok := range qTokens {
		if !strings.Contains(haystack, tok) && !fuzzySubsequence(haystack, tok) {
			return false
		}
	}
	return true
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

// FilterAndSort filters snippets by selected category and fuzzy query (Description + Tag only), then sorts by SortMode.
func FilterAndSort(
	all []snippet.SnippetInfo,
	cat Category,
	query string,
	sortMode SortMode,
	frec *snippet.FrecencyStore,
) []snippet.SnippetInfo {
	now := time.Now().UTC()
	qTokens := strings.Fields(strings.ToLower(strings.TrimSpace(query)))

	var matched []snippet.SnippetInfo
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

		if len(qTokens) > 0 {
			haystack := strings.ToLower(s.Description + " " + strings.Join(s.Tag, " "))
			ok := true
			for _, tok := range qTokens {
				if !strings.Contains(haystack, tok) && !fuzzySubsequence(haystack, tok) {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
		}

		matched = append(matched, s)
	}

	switch sortMode {
	case SortFrecency:
		sort.SliceStable(matched, func(i, j int) bool {
			si, sj := 0.0, 0.0
			if frec != nil {
				si = frec.Entries[snippet.SnippetKey(matched[i])].Score(now)
				sj = frec.Entries[snippet.SnippetKey(matched[j])].Score(now)
			}
			if IsProjectSnippet(matched[i]) {
				si += 1.5
			}
			if IsProjectSnippet(matched[j]) {
				sj += 1.5
			}
			return si > sj
		})
	case SortDescription:
		sort.SliceStable(matched, func(i, j int) bool {
			return strings.ToLower(matched[i].Description) < strings.ToLower(matched[j].Description)
		})
	case SortCommand:
		sort.SliceStable(matched, func(i, j int) bool {
			return strings.ToLower(matched[i].Command) < strings.ToLower(matched[j].Command)
		})
	case SortRecency:
		// Sort by original load order descending (newest appended last -> first).
		// If LoadIndex was not populated (e.g. in-memory test fixtures), reverse slice order.
		hasLoadIdx := false
		for _, s := range matched {
			if s.LoadIndex != 0 {
				hasLoadIdx = true
				break
			}
		}
		if hasLoadIdx {
			sort.SliceStable(matched, func(i, j int) bool {
				return matched[i].LoadIndex > matched[j].LoadIndex
			})
		} else {
			for i, j := 0, len(matched)-1; i < j; i, j = i+1, j-1 {
				matched[i], matched[j] = matched[j], matched[i]
			}
		}
	}

	return matched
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

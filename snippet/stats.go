package snippet

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/knqyf263/pet/dialog"
)

const staleUsageThreshold = 30 * 24 * time.Hour

// SnippetUsageStat pairs a snippet with its usage frequency and last-used timestamp.
type SnippetUsageStat struct {
	Snippet  SnippetInfo `json:"snippet" yaml:"snippet"`
	Count    int         `json:"count" yaml:"count"`
	LastUsed time.Time   `json:"last_used" yaml:"last_used"`
	Score    float64     `json:"score" yaml:"score"`
}

// TagStat summarizes how many snippets carry a tag and their combined usage count.
type TagStat struct {
	Name      string `json:"name" yaml:"name"`
	Count     int    `json:"count" yaml:"count"`
	TotalUses int    `json:"total_uses" yaml:"total_uses"`
}

// SourceFileStat summarizes how many snippets originate from each TOML file.
type SourceFileStat struct {
	Filename  string `json:"filename" yaml:"filename"`
	Count     int    `json:"count" yaml:"count"`
	IsProject bool   `json:"is_project" yaml:"is_project"`
}

// DuplicateCmdGroup lists snippets that share the exact same trimmed command text.
type DuplicateCmdGroup struct {
	Command      string   `json:"command" yaml:"command"`
	Descriptions []string `json:"descriptions" yaml:"descriptions"`
}

// StatsReport holds aggregated library and usage analytics.
type StatsReport struct {
	GeneratedAt       time.Time           `json:"generated_at" yaml:"generated_at"`
	TotalSnippets     int                 `json:"total_snippets" yaml:"total_snippets"`
	GlobalSnippets    int                 `json:"global_snippets" yaml:"global_snippets"`
	ProjectSnippets   int                 `json:"project_snippets" yaml:"project_snippets"`
	SourceFiles       []SourceFileStat    `json:"source_files" yaml:"source_files"`
	TotalUses         int                 `json:"total_uses" yaml:"total_uses"`
	UsedSnippets      int                 `json:"used_snippets" yaml:"used_snippets"`
	UnusedSnippets    int                 `json:"unused_snippets" yaml:"unused_snippets"`
	StaleUsedSnippets int                 `json:"stale_used_snippets" yaml:"stale_used_snippets"`
	UntaggedCount     int                 `json:"untagged_count" yaml:"untagged_count"`
	ParamCount        int                 `json:"param_count" yaml:"param_count"`
	UniqueTags        int                 `json:"unique_tags" yaml:"unique_tags"`
	DuplicateCmds     int                 `json:"duplicate_commands" yaml:"duplicate_commands"`
	DuplicateGroups   []DuplicateCmdGroup `json:"duplicate_groups,omitempty" yaml:"duplicate_groups,omitempty"`
	TopUsed           []SnippetUsageStat  `json:"top_used" yaml:"top_used"`
	TagStats          []TagStat           `json:"tag_stats" yaml:"tag_stats"`
	UnusedList        []SnippetInfo       `json:"unused_list,omitempty" yaml:"unused_list,omitempty"`
}

// ComputeStats aggregates usage, tag distribution, source file counts, and library hygiene metrics.
func ComputeStats(snippets []SnippetInfo, frec *FrecencyStore, now time.Time) StatsReport {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	report := StatsReport{
		GeneratedAt:   now.UTC(),
		TotalSnippets: len(snippets),
	}

	tagMap := make(map[string]*TagStat)
	fileMap := make(map[string]*SourceFileStat)
	cmdMap := make(map[string][]string)

	for _, s := range snippets {
		isProj := filepath.Base(s.Filename) == ProjectSnippetFileName
		if isProj {
			report.ProjectSnippets++
		} else {
			report.GlobalSnippets++
		}

		srcKey := s.Filename
		if strings.TrimSpace(srcKey) == "" {
			srcKey = "snippet.toml"
		}
		if fs, ok := fileMap[srcKey]; ok {
			fs.Count++
		} else {
			fileMap[srcKey] = &SourceFileStat{
				Filename:  srcKey,
				Count:     1,
				IsProject: isProj,
			}
		}

		if len(dialog.ParseParams(s.Command)) > 0 {
			report.ParamCount++
		}

		normCmd := strings.TrimSpace(s.Command)
		if normCmd != "" {
			cmdMap[normCmd] = append(cmdMap[normCmd], s.Description)
		}

		var entry FrecencyEntry
		if frec != nil && frec.Entries != nil {
			entry = frec.Entries[SnippetKey(s)]
		}
		if entry.Count > 0 {
			report.UsedSnippets++
			report.TotalUses += entry.Count
			if !entry.LastUsed.IsZero() && now.Sub(entry.LastUsed) > staleUsageThreshold {
				report.StaleUsedSnippets++
			}
			report.TopUsed = append(report.TopUsed, SnippetUsageStat{
				Snippet:  s,
				Count:    entry.Count,
				LastUsed: entry.LastUsed,
				Score:    entry.Score(now),
			})
		} else {
			report.UnusedSnippets++
			report.UnusedList = append(report.UnusedList, s)
		}

		seenTags := make(map[string]struct{})
		for _, rawTag := range s.Tag {
			t := strings.TrimSpace(rawTag)
			if t == "" {
				continue
			}
			if _, dup := seenTags[t]; dup {
				continue
			}
			seenTags[t] = struct{}{}
			ts, ok := tagMap[t]
			if !ok {
				ts = &TagStat{Name: t}
				tagMap[t] = ts
			}
			ts.Count++
			ts.TotalUses += entry.Count
		}
		if len(seenTags) == 0 {
			report.UntaggedCount++
		}
	}

	report.UniqueTags = len(tagMap)

	// Sort TopUsed by Count desc, LastUsed desc, Description asc
	sort.Slice(report.TopUsed, func(i, j int) bool {
		if report.TopUsed[i].Count != report.TopUsed[j].Count {
			return report.TopUsed[i].Count > report.TopUsed[j].Count
		}
		if !report.TopUsed[i].LastUsed.Equal(report.TopUsed[j].LastUsed) {
			return report.TopUsed[i].LastUsed.After(report.TopUsed[j].LastUsed)
		}
		return strings.ToLower(report.TopUsed[i].Snippet.Description) < strings.ToLower(report.TopUsed[j].Snippet.Description)
	})

	// Sort TagStats by Count desc, TotalUses desc, Name asc
	report.TagStats = make([]TagStat, 0, len(tagMap))
	for _, ts := range tagMap {
		report.TagStats = append(report.TagStats, *ts)
	}
	sort.Slice(report.TagStats, func(i, j int) bool {
		if report.TagStats[i].Count != report.TagStats[j].Count {
			return report.TagStats[i].Count > report.TagStats[j].Count
		}
		if report.TagStats[i].TotalUses != report.TagStats[j].TotalUses {
			return report.TagStats[i].TotalUses > report.TagStats[j].TotalUses
		}
		return strings.ToLower(report.TagStats[i].Name) < strings.ToLower(report.TagStats[j].Name)
	})

	// Sort UnusedList alphabetically by description
	sort.Slice(report.UnusedList, func(i, j int) bool {
		di := strings.ToLower(report.UnusedList[i].Description)
		dj := strings.ToLower(report.UnusedList[j].Description)
		if di != dj {
			return di < dj
		}
		return report.UnusedList[i].Command < report.UnusedList[j].Command
	})

	// Sort SourceFiles by Count desc, Filename asc
	report.SourceFiles = make([]SourceFileStat, 0, len(fileMap))
	for _, fs := range fileMap {
		report.SourceFiles = append(report.SourceFiles, *fs)
	}
	sort.Slice(report.SourceFiles, func(i, j int) bool {
		if report.SourceFiles[i].Count != report.SourceFiles[j].Count {
			return report.SourceFiles[i].Count > report.SourceFiles[j].Count
		}
		return report.SourceFiles[i].Filename < report.SourceFiles[j].Filename
	})

	// Collect duplicate commands
	for cmd, descs := range cmdMap {
		if len(descs) > 1 {
			sort.Strings(descs)
			report.DuplicateGroups = append(report.DuplicateGroups, DuplicateCmdGroup{
				Command:      cmd,
				Descriptions: descs,
			})
		}
	}
	sort.Slice(report.DuplicateGroups, func(i, j int) bool {
		if len(report.DuplicateGroups[i].Descriptions) != len(report.DuplicateGroups[j].Descriptions) {
			return len(report.DuplicateGroups[i].Descriptions) > len(report.DuplicateGroups[j].Descriptions)
		}
		return report.DuplicateGroups[i].Command < report.DuplicateGroups[j].Command
	})
	report.DuplicateCmds = len(report.DuplicateGroups)

	return report
}

// FormatRelativeTime renders a compact human-readable relative time such as "2h ago" or "5d ago".
func FormatRelativeTime(t, now time.Time) string {
	if t.IsZero() {
		return "never"
	}
	d := now.Sub(t)
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%dmo ago", int(d.Hours()/(24*30)))
	default:
		return fmt.Sprintf("%dy ago", int(d.Hours()/(24*365)))
	}
}

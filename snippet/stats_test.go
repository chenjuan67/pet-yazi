package snippet

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestComputeStats(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

	s1 := SnippetInfo{
		Filename:    "/home/user/.config/pet/snippet.toml",
		Description: "pio build",
		Command:     "pio run -t compiledb",
		Tag:         []string{"pio", "build", "pio"}, // intentional duplicate tag on same snippet
	}
	s2 := SnippetInfo{
		Filename:    "/tmp/repo/.pet.toml",
		Description: "docker logs",
		Command:     "docker logs -f <container>",
		Tag:         []string{"docker", "build"},
	}
	s3 := SnippetInfo{
		Filename:    "/home/user/.config/pet/snippet.toml",
		Description: "stale helper",
		Command:     "echo stale",
	}
	s4 := SnippetInfo{
		Filename:    "/home/user/.config/pet/snippet.toml",
		Description: "duplicate pio",
		Command:     "pio run -t compiledb",
		Tag:         []string{"pio"},
	}

	frec := &FrecencyStore{
		Entries: map[string]FrecencyEntry{
			SnippetKey(s1): {Count: 12, LastUsed: now.Add(-2 * time.Hour)},
			SnippetKey(s2): {Count: 4, LastUsed: now.Add(-3 * 24 * time.Hour)},
			SnippetKey(s3): {Count: 1, LastUsed: now.Add(-45 * 24 * time.Hour)},
		},
	}

	rep := ComputeStats([]SnippetInfo{s1, s2, s3, s4}, frec, now)

	assert.Equal(t, 4, rep.TotalSnippets)
	assert.Equal(t, 3, rep.GlobalSnippets)
	assert.Equal(t, 1, rep.ProjectSnippets)
	assert.Equal(t, 17, rep.TotalUses)
	assert.Equal(t, 3, rep.UsedSnippets)
	assert.Equal(t, 1, rep.UnusedSnippets)
	assert.Equal(t, 1, rep.StaleUsedSnippets)
	assert.Equal(t, 1, rep.UntaggedCount)
	assert.Equal(t, 1, rep.ParamCount)
	assert.Equal(t, 3, rep.UniqueTags)
	assert.Equal(t, 1, rep.DuplicateCmds)

	require.Len(t, rep.TopUsed, 3)
	assert.Equal(t, "pio build", rep.TopUsed[0].Snippet.Description)
	assert.Equal(t, 12, rep.TopUsed[0].Count)
	assert.Equal(t, "docker logs", rep.TopUsed[1].Snippet.Description)
	assert.Equal(t, "stale helper", rep.TopUsed[2].Snippet.Description)

	// Tag ordering: build (count 2, uses 16) > pio (count 2, uses 12) > docker (count 1, uses 4)
	require.Len(t, rep.TagStats, 3)
	assert.Equal(t, "build", rep.TagStats[0].Name)
	assert.Equal(t, 2, rep.TagStats[0].Count)
	assert.Equal(t, 16, rep.TagStats[0].TotalUses)
	assert.Equal(t, "pio", rep.TagStats[1].Name)
	assert.Equal(t, 2, rep.TagStats[1].Count)
	assert.Equal(t, 12, rep.TagStats[1].TotalUses)

	require.Len(t, rep.UnusedList, 1)
	assert.Equal(t, "duplicate pio", rep.UnusedList[0].Description)

	require.Len(t, rep.DuplicateGroups, 1)
	assert.Equal(t, []string{"duplicate pio", "pio build"}, rep.DuplicateGroups[0].Descriptions)

	require.Len(t, rep.SourceFiles, 2)
	assert.Equal(t, 3, rep.SourceFiles[0].Count)
	assert.False(t, rep.SourceFiles[0].IsProject)
	assert.Equal(t, 1, rep.SourceFiles[1].Count)
	assert.True(t, rep.SourceFiles[1].IsProject)
}

func TestFormatRelativeTime(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	assert.Equal(t, "never", FormatRelativeTime(time.Time{}, now))
	assert.Equal(t, "just now", FormatRelativeTime(now.Add(-20*time.Second), now))
	assert.Equal(t, "15m ago", FormatRelativeTime(now.Add(-15*time.Minute), now))
	assert.Equal(t, "5h ago", FormatRelativeTime(now.Add(-5*time.Hour), now))
	assert.Equal(t, "12d ago", FormatRelativeTime(now.Add(-12*24*time.Hour), now))
	assert.Equal(t, "3mo ago", FormatRelativeTime(now.Add(-95*24*time.Hour), now))
	assert.Equal(t, "2y ago", FormatRelativeTime(now.Add(-750*24*time.Hour), now))
}

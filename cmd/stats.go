package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/snippet"
	"github.com/knqyf263/pet/tui"
	"github.com/mattn/go-runewidth"
	"github.com/spf13/cobra"
)

var (
	statsTopN          int
	statsShowAllUnused bool
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show snippet usage statistics and library health dashboard",
	Long: `Display a summary dashboard of your snippet library: total snippets, usage counts,
Top Used bar chart, Tag distribution, source files, and library hygiene (never-used,
untagged, stale, and duplicate commands).

Supports --json / --yaml / -o for machine-readable output.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return _stats(os.Stdout, statsTopN, statsShowAllUnused)
	},
}

func _stats(out io.Writer, topN int, showAllUnused bool) error {
	format, err := resolveOutputFormat()
	if err != nil {
		return err
	}

	var snippets snippet.Snippets
	if err := snippets.Load(true); err != nil {
		return err
	}
	frec, _ := snippet.LoadFrecency()

	rep := snippet.ComputeStats(snippets.Snippets, frec, time.Now().UTC())
	if format != "text" {
		return writeStructuredOutput(out, format, rep)
	}

	if topN <= 0 {
		topN = 10
	}
	theme := tui.LoadYaziTheme("")
	renderStatsText(out, rep, topN, showAllUnused, theme)
	return nil
}

func renderStatsText(out io.Writer, rep snippet.StatsReport, topN int, showAllUnused bool, theme tui.ThemePalette) {
	now := rep.GeneratedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}

	titleSt := lipgloss.NewStyle().Bold(true).Foreground(theme.Teal)
	sectionSt := lipgloss.NewStyle().Bold(true).Foreground(theme.Blue)
	dimSt := lipgloss.NewStyle().Foreground(theme.Overlay2)
	textSt := lipgloss.NewStyle().Foreground(theme.Text)
	tagSt := lipgloss.NewStyle().Italic(true).Foreground(theme.Pink)
	okSt := lipgloss.NewStyle().Bold(true).Foreground(theme.Green)
	warnSt := lipgloss.NewStyle().Bold(true).Foreground(theme.Yellow)
	errSt := lipgloss.NewStyle().Bold(true).Foreground(theme.Red)
	ruleSt := lipgloss.NewStyle().Foreground(theme.Surface2)

	activePct := 0
	if rep.TotalSnippets > 0 {
		activePct = rep.UsedSnippets * 100 / rep.TotalSnippets
	}

	fmt.Fprintln(out, titleSt.Render("pet-yazi Statistics Dashboard"))
	fmt.Fprintln(out, ruleSt.Render(strings.Repeat("─", 68)))

	fmt.Fprintf(out, "  %s %s (%s global, %s project)   %s %s   %s %s (%d%%)\n",
		dimSt.Render("Snippets:"), titleSt.Render(fmt.Sprintf("%d", rep.TotalSnippets)),
		sectionSt.Render(fmt.Sprintf("%d", rep.GlobalSnippets)),
		tagSt.Render(fmt.Sprintf("%d", rep.ProjectSnippets)),
		dimSt.Render("Total Uses:"), okSt.Render(fmt.Sprintf("%d", rep.TotalUses)),
		dimSt.Render("Active:"), sectionSt.Render(fmt.Sprintf("%d/%d", rep.UsedSnippets, rep.TotalSnippets)), activePct,
	)
	fmt.Fprintf(out, "  %s %s   %s %s   %s %s   %s %s\n\n",
		dimSt.Render("Unique Tags:"), tagSt.Render(fmt.Sprintf("%d", rep.UniqueTags)),
		dimSt.Render("Parameterized:"), warnSt.Render(fmt.Sprintf("%d", rep.ParamCount)),
		dimSt.Render("Source Files:"), titleSt.Render(fmt.Sprintf("%d", len(rep.SourceFiles))),
		dimSt.Render("Never Used:"), warnSt.Render(fmt.Sprintf("%d", rep.UnusedSnippets)),
	)

	// Top Used Snippets
	fmt.Fprintln(out, sectionSt.Render(fmt.Sprintf("Top Used Snippets (top %d)", topN)))
	if len(rep.TopUsed) == 0 {
		fmt.Fprintln(out, "  "+dimSt.Render("No usage recorded yet."))
	} else {
		limit := topN
		if limit > len(rep.TopUsed) {
			limit = len(rep.TopUsed)
		}
		maxCount := rep.TopUsed[0].Count
		for i := 0; i < limit; i++ {
			u := rep.TopUsed[i]
			desc := runewidth.FillRight(truncateTextWidth(u.Snippet.Description, 28), 28)
			bar := tui.RenderProgressBar(u.Count, maxCount, 18, theme.Blue, theme.Surface1)
			ago := runewidth.FillLeft(snippet.FormatRelativeTime(u.LastUsed, now), 8)
			fmt.Fprintf(out, "  %s %s  %s %s %s\n",
				dimSt.Render(fmt.Sprintf("%2d.", i+1)),
				textSt.Render(desc),
				bar,
				okSt.Render(fmt.Sprintf("%4dx", u.Count)),
				dimSt.Render(ago),
			)
		}
	}
	fmt.Fprintln(out)

	// Tag Distribution
	fmt.Fprintln(out, sectionSt.Render(fmt.Sprintf("Tag Distribution (top %d)", topN)))
	if len(rep.TagStats) == 0 {
		fmt.Fprintln(out, "  "+dimSt.Render("No tags defined yet."))
	} else {
		limit := topN
		if limit > len(rep.TagStats) {
			limit = len(rep.TagStats)
		}
		maxTag := rep.TagStats[0].Count
		for i := 0; i < limit; i++ {
			ts := rep.TagStats[i]
			pct := 0
			if rep.TotalSnippets > 0 {
				pct = ts.Count * 100 / rep.TotalSnippets
			}
			name := runewidth.FillRight(truncateTextWidth(ts.Name, 20), 20)
			bar := tui.RenderProgressBar(ts.Count, maxTag, 18, theme.Pink, theme.Surface1)
			fmt.Fprintf(out, "  %s  %s  %s %s\n",
				tagSt.Render(name),
				bar,
				textSt.Render(fmt.Sprintf("%3d", ts.Count)),
				dimSt.Render(fmt.Sprintf("(%2d%% · %d uses)", pct, ts.TotalUses)),
			)
		}
	}
	fmt.Fprintln(out)

	// Library Hygiene
	fmt.Fprintln(out, sectionSt.Render("Library Hygiene"))
	fmt.Fprintf(out, "  %s %s   %s %s   %s %s   %s %s\n",
		dimSt.Render("Never used:"), warnSt.Render(fmt.Sprintf("%d", rep.UnusedSnippets)),
		dimSt.Render("Untagged:"), warnSt.Render(fmt.Sprintf("%d", rep.UntaggedCount)),
		dimSt.Render("Duplicate cmds:"), warnSt.Render(fmt.Sprintf("%d", rep.DuplicateCmds)),
		dimSt.Render("Stale (>30d):"), warnSt.Render(fmt.Sprintf("%d", rep.StaleUsedSnippets)),
	)
	for i, dup := range rep.DuplicateGroups {
		if i >= 3 {
			fmt.Fprintf(out, "  %s\n", dimSt.Render(fmt.Sprintf("... and %d more duplicate command groups", len(rep.DuplicateGroups)-i)))
			break
		}
		fmt.Fprintf(out, "  %s %s  %s\n",
			errSt.Render("dup:"),
			textSt.Render(strings.Join(dup.Descriptions, " = ")),
			dimSt.Render("("+truncateTextWidth(strings.Join(strings.Fields(dup.Command), " "), 36)+")"),
		)
	}

	if len(rep.UnusedList) > 0 {
		fmt.Fprintln(out)
		limit := topN
		header := fmt.Sprintf("Never-Used Snippets (showing up to %d of %d; pass --unused for all)", limit, len(rep.UnusedList))
		if showAllUnused || len(rep.UnusedList) <= topN {
			limit = len(rep.UnusedList)
			header = fmt.Sprintf("Never-Used Snippets (%d)", len(rep.UnusedList))
		}
		fmt.Fprintln(out, sectionSt.Render(header))
		for i := 0; i < limit; i++ {
			s := rep.UnusedList[i]
			desc := runewidth.FillRight(truncateTextWidth(s.Description, 26), 26)
			cmdLine := truncateTextWidth(strings.Join(strings.Fields(s.Command), " "), 36)
			fmt.Fprintf(out, "  • %s  %s\n", textSt.Render(desc), dimSt.Render(cmdLine))
		}
	}

	if len(rep.SourceFiles) > 0 {
		fmt.Fprintln(out)
		fmt.Fprintln(out, sectionSt.Render("Source Files"))
		for _, sf := range rep.SourceFiles {
			badge := ""
			if sf.IsProject {
				badge = " " + warnSt.Render("[project]")
			}
			fmt.Fprintf(out, "  • %s  %s%s\n",
				textSt.Render(filepath.Base(sf.Filename)),
				dimSt.Render(fmt.Sprintf("%d snippets (%s)", sf.Count, sf.Filename)),
				badge,
			)
		}
	}
}

func truncateTextWidth(s string, maxW int) string {
	if maxW <= 0 || runewidth.StringWidth(s) <= maxW {
		return s
	}
	if maxW == 1 {
		return "…"
	}
	return runewidth.Truncate(s, maxW, "…")
}

func init() {
	RootCmd.AddCommand(statsCmd)
	statsCmd.Flags().IntVar(&statsTopN, "top", 10, "Maximum number of items to display in Top Used / Tags / Unused sections")
	statsCmd.Flags().BoolVar(&statsShowAllUnused, "unused", false, "Show all never-used snippets")
	statsCmd.Flags().BoolVar(&config.Flag.JSON, "json", false, "Output statistics as JSON")
	statsCmd.Flags().BoolVar(&config.Flag.YAML, "yaml", false, "Output statistics as YAML")
	statsCmd.Flags().StringVarP(&config.Flag.OutputFormat, "output", "o", "", "Output format: text, json, or yaml")
}

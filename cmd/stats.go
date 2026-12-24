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

	titleSt := lipgloss.NewStyle().Bold(true).Foreground(theme.Text)
	secSt := lipgloss.NewStyle().Bold(true).Foreground(theme.Overlay1)
	dimSt := lipgloss.NewStyle().Foreground(theme.Overlay2)
	textSt := lipgloss.NewStyle().Foreground(theme.Text)
	numSt := lipgloss.NewStyle().Bold(true).Foreground(theme.Text)
	tagSt := lipgloss.NewStyle().Italic(true).Foreground(theme.Pink)
	warnSt := lipgloss.NewStyle().Bold(true).Foreground(theme.Yellow)
	errSt := lipgloss.NewStyle().Bold(true).Foreground(theme.Red)
	ruleSt := lipgloss.NewStyle().Foreground(theme.Surface1)

	activePct := 0
	if rep.TotalSnippets > 0 {
		activePct = rep.UsedSnippets * 100 / rep.TotalSnippets
	}

	hygieneVal := "Clean"
	hygieneColor := theme.Green
	if rep.UnusedSnippets > 0 {
		hygieneVal = fmt.Sprintf("%d unused", rep.UnusedSnippets)
		hygieneColor = theme.Yellow
	} else if rep.DuplicateCmds > 0 {
		hygieneVal = fmt.Sprintf("%d dup", rep.DuplicateCmds)
		hygieneColor = theme.Red
	}

	const totalW = 86
	const cardW = 20 // 4*20 + 3*2 = 86

	fmt.Fprintln(out)
	fmt.Fprintln(out, "  "+titleSt.Render("pet-yazi")+"  "+dimSt.Render("Library Statistics"))
	fmt.Fprintln(out, "  "+ruleSt.Render(strings.Repeat("─", totalW)))

	c1 := tui.RenderKPICard(cardW, "SNIPPETS",
		fmt.Sprintf("%d", rep.TotalSnippets),
		fmt.Sprintf("%dg · %d proj", rep.GlobalSnippets, rep.ProjectSnippets),
		theme.Text, theme)
	c2 := tui.RenderKPICard(cardW, "TOTAL USES",
		fmt.Sprintf("%d", rep.TotalUses),
		fmt.Sprintf("%d tags · %d prm", rep.UniqueTags, rep.ParamCount),
		theme.Blue, theme)
	pctStyled := lipgloss.NewStyle().Bold(true).Foreground(theme.Teal).Render(fmt.Sprintf("%d%%", activePct))
	c3 := tui.RenderKPICardRawValue(cardW, "ACTIVE RATE",
		pctStyled+" "+tui.RenderProgressBar(rep.UsedSnippets, rep.TotalSnippets, 9, theme.Teal, theme.Surface1),
		fmt.Sprintf("%d / %d used", rep.UsedSnippets, rep.TotalSnippets),
		theme)
	c4 := tui.RenderKPICard(cardW, "HYGIENE",
		hygieneVal,
		fmt.Sprintf("%d dup · %d untag", rep.DuplicateCmds, rep.UntaggedCount),
		hygieneColor, theme)

	kpiRow := lipgloss.JoinHorizontal(lipgloss.Top, c1, "  ", c2, "  ", c3, "  ", c4)
	for _, line := range strings.Split(kpiRow, "\n") {
		fmt.Fprintln(out, "  "+line)
	}
	fmt.Fprintln(out)

	// Top Used Snippets
	fmt.Fprintln(out, "  "+secSt.Render(fmt.Sprintf("TOP USED (top %d)", topN)))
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
			desc := runewidth.FillRight(truncateTextWidth(u.Snippet.Description, 32), 32)
			bar := tui.RenderProgressBar(u.Count, maxCount, 20, theme.Blue, theme.Surface1)
			ago := runewidth.FillLeft(snippet.FormatRelativeTime(u.LastUsed, now), 8)
			fmt.Fprintf(out, "  %s %s  %s  %s  %s\n",
				dimSt.Render(fmt.Sprintf("%2d.", i+1)),
				textSt.Render(desc),
				bar,
				numSt.Render(fmt.Sprintf("%4dx", u.Count)),
				dimSt.Render(ago),
			)
		}
	}
	fmt.Fprintln(out)

	// Tag Distribution
	fmt.Fprintln(out, "  "+secSt.Render(fmt.Sprintf("TAG DISTRIBUTION (top %d)", topN)))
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
			name := runewidth.FillRight(truncateTextWidth(ts.Name, 22), 22)
			bar := tui.RenderProgressBar(ts.Count, maxTag, 20, theme.Pink, theme.Surface1)
			fmt.Fprintf(out, "  %s  %s  %s  %s\n",
				tagSt.Render(name),
				bar,
				numSt.Render(fmt.Sprintf("%3d", ts.Count)),
				dimSt.Render(fmt.Sprintf("(%2d%% · %d uses)", pct, ts.TotalUses)),
			)
		}
	}

	if len(rep.DuplicateGroups) > 0 {
		fmt.Fprintln(out)
		fmt.Fprintln(out, "  "+secSt.Render("DUPLICATE COMMANDS"))
		for i, dup := range rep.DuplicateGroups {
			if i >= 5 {
				fmt.Fprintf(out, "  %s\n", dimSt.Render(fmt.Sprintf("... and %d more duplicate groups", len(rep.DuplicateGroups)-i)))
				break
			}
			fmt.Fprintf(out, "  %s %s  %s\n",
				errSt.Render("·"),
				textSt.Render(strings.Join(dup.Descriptions, " = ")),
				dimSt.Render("("+truncateTextWidth(strings.Join(strings.Fields(dup.Command), " "), 38)+")"),
			)
		}
	}

	if len(rep.UnusedList) > 0 {
		fmt.Fprintln(out)
		limit := topN
		header := fmt.Sprintf("NEVER USED (%d shown of %d · pass --unused for all)", limit, len(rep.UnusedList))
		if showAllUnused || len(rep.UnusedList) <= topN {
			limit = len(rep.UnusedList)
			header = fmt.Sprintf("NEVER USED (%d)", len(rep.UnusedList))
		}
		fmt.Fprintln(out, "  "+secSt.Render(header))
		for i := 0; i < limit; i++ {
			s := rep.UnusedList[i]
			desc := runewidth.FillRight(truncateTextWidth(s.Description, 28), 28)
			cmdLine := truncateTextWidth(strings.Join(strings.Fields(s.Command), " "), 44)
			fmt.Fprintf(out, "  %s %s  %s\n", warnSt.Render("·"), textSt.Render(desc), dimSt.Render(cmdLine))
		}
	}

	if len(rep.SourceFiles) > 0 {
		fmt.Fprintln(out)
		fmt.Fprintln(out, "  "+secSt.Render("SOURCES"))
		for _, sf := range rep.SourceFiles {
			badge := ""
			if sf.IsProject {
				badge = " " + warnSt.Render("[project]")
			}
			fmt.Fprintf(out, "  %s %s  %s%s\n",
				dimSt.Render("·"),
				textSt.Render(filepath.Base(sf.Filename)),
				dimSt.Render(fmt.Sprintf("%d snippets  %s", sf.Count, sf.Filename)),
				badge,
			)
		}
	}
	fmt.Fprintln(out)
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

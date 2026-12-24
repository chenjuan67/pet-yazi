package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/knqyf263/pet/snippet"
	"github.com/mattn/go-runewidth"
)

type statsTab int

const (
	statsTabOverview statsTab = iota
	statsTabTopUsed
	statsTabTags
	statsTabUnused
	statsTabCount
)

func (m *Model) openStats(prevSearching bool) {
	m.statsReport = snippet.ComputeStats(m.allSnippets, m.frecency, time.Now().UTC())
	m.statsTab = statsTabOverview
	m.statsCursor = 0
	m.statsScroll = 0
	m.statsPrevSearching = prevSearching
	m.whichKey = whichKeyNone
	if prevSearching {
		m.searching = false
		m.searchInput.Blur()
	}
	m.mode = modeStats
}

func (m Model) statsTabItemCount() int {
	switch m.statsTab {
	case statsTabTopUsed:
		return len(m.statsReport.TopUsed)
	case statsTabTags:
		return len(m.statsReport.TagStats)
	case statsTabUnused:
		return len(m.statsReport.UnusedList)
	default:
		return 0
	}
}

func (m Model) statsBodyHeight() int {
	h := m.height
	if h < 16 {
		h = 16
	}
	// Outer chrome: header(1) + status(1) = 2; modal border(2) + padding(2) = 4;
	// inside modal: tabs(1) + rule(1) + footerRule(1) + footer(1) = 4
	bh := h - 10
	if bh < 4 {
		bh = 4
	}
	return bh
}

func (m *Model) ensureStatsCursorVisible() {
	bh := m.statsBodyHeight()
	if m.statsCursor < m.statsScroll {
		m.statsScroll = m.statsCursor
	} else if m.statsCursor >= m.statsScroll+bh {
		m.statsScroll = m.statsCursor - bh + 1
	}
	if m.statsScroll < 0 {
		m.statsScroll = 0
	}
}

func (m *Model) jumpToSnippetInBrowse(target snippet.SnippetInfo) {
	m.mode = modeBrowse
	m.statsPrevSearching = false
	m.searching = false
	m.searchInput.Blur()
	m.searchInput.SetValue("")
	m.catSearching = false
	m.catSearchInput.Blur()
	m.catSearchInput.SetValue("")
	m.refreshCategories()
	m.selectCategoryByKind(CategoryAll)
	m.focus = focusList
	m.refreshFiltered()

	targetKey := snippet.SnippetKey(target)
	for i, s := range m.filtered {
		if snippet.SnippetKey(s) == targetKey {
			m.cursor = i
			m.previewScroll = 0
			m.ensureCursorVisible()
			break
		}
	}
	m.statusMsg = fmt.Sprintf("Jumped to [%s]", target.Description)
	m.statusErr = false
}

func (m *Model) jumpToTagInBrowse(tagName string) {
	m.mode = modeBrowse
	m.statsPrevSearching = false
	m.searching = false
	m.searchInput.Blur()
	m.searchInput.SetValue("")
	m.catSearching = false
	m.catSearchInput.Blur()
	m.catSearchInput.SetValue("")
	m.refreshCategories()
	for i, c := range m.categories {
		if c.Kind == CategoryTag && strings.EqualFold(c.Name, tagName) {
			m.catCursor = i
			break
		}
	}
	m.focus = focusList
	m.cursor = 0
	m.scroll = 0
	m.previewScroll = 0
	m.refreshFiltered()
	m.statusMsg = fmt.Sprintf("Tag: %s", tagName)
	m.statusErr = false
}

func (m Model) updateStats(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "ctrl+c":
		m.result = Result{Action: ActionNone}
		return m, tea.Quit
	case "esc", "q", "f2":
		m.mode = modeBrowse
		if m.statsPrevSearching {
			m.statsPrevSearching = false
			m.searching = true
			m.searchInput.Focus()
			return m, textinput.Blink
		}
		return m, nil
	case "tab", "l", "right":
		m.statsTab = (m.statsTab + 1) % statsTabCount
		m.statsCursor = 0
		m.statsScroll = 0
		return m, nil
	case "shift+tab", "h", "left":
		m.statsTab = (m.statsTab - 1 + statsTabCount) % statsTabCount
		m.statsCursor = 0
		m.statsScroll = 0
		return m, nil
	case "1":
		m.statsTab = statsTabOverview
		m.statsCursor = 0
		m.statsScroll = 0
		return m, nil
	case "2":
		m.statsTab = statsTabTopUsed
		m.statsCursor = 0
		m.statsScroll = 0
		return m, nil
	case "3":
		m.statsTab = statsTabTags
		m.statsCursor = 0
		m.statsScroll = 0
		return m, nil
	case "4":
		m.statsTab = statsTabUnused
		m.statsCursor = 0
		m.statsScroll = 0
		return m, nil
	case "j", "down":
		if m.statsTab == statsTabOverview {
			m.statsScroll++
		} else if n := m.statsTabItemCount(); n > 0 {
			m.statsCursor = (m.statsCursor + 1) % n
			m.ensureStatsCursorVisible()
		}
		return m, nil
	case "k", "up":
		if m.statsTab == statsTabOverview {
			if m.statsScroll > 0 {
				m.statsScroll--
			}
		} else if n := m.statsTabItemCount(); n > 0 {
			m.statsCursor = (m.statsCursor - 1 + n) % n
			m.ensureStatsCursorVisible()
		}
		return m, nil
	case "ctrl+d":
		if m.statsTab == statsTabOverview {
			m.statsScroll += 3
		} else if n := m.statsTabItemCount(); n > 0 {
			m.statsCursor = minInt(n-1, m.statsCursor+5)
			m.ensureStatsCursorVisible()
		}
		return m, nil
	case "ctrl+u":
		if m.statsTab == statsTabOverview {
			m.statsScroll = maxInt(0, m.statsScroll-3)
		} else if n := m.statsTabItemCount(); n > 0 {
			m.statsCursor = maxInt(0, m.statsCursor-5)
			m.ensureStatsCursorVisible()
		}
		return m, nil
	case "g":
		m.statsCursor = 0
		m.statsScroll = 0
		return m, nil
	case "G":
		if n := m.statsTabItemCount(); n > 0 {
			m.statsCursor = n - 1
			m.ensureStatsCursorVisible()
		}
		return m, nil
	case "enter":
		switch m.statsTab {
		case statsTabTopUsed:
			if m.statsCursor >= 0 && m.statsCursor < len(m.statsReport.TopUsed) {
				m.jumpToSnippetInBrowse(m.statsReport.TopUsed[m.statsCursor].Snippet)
			}
		case statsTabTags:
			if m.statsCursor >= 0 && m.statsCursor < len(m.statsReport.TagStats) {
				m.jumpToTagInBrowse(m.statsReport.TagStats[m.statsCursor].Name)
			}
		case statsTabUnused:
			if m.statsCursor >= 0 && m.statsCursor < len(m.statsReport.UnusedList) {
				m.jumpToSnippetInBrowse(m.statsReport.UnusedList[m.statsCursor])
			}
		}
		return m, nil
	}
	return m, nil
}

// RenderProgressBar builds a fixed-width Unicode bar chart segment using theme colors.
func RenderProgressBar(val, maxVal, barW int, fillColor, trackColor lipgloss.Color) string {
	if barW <= 0 {
		return ""
	}
	filled := 0
	if maxVal > 0 && val > 0 {
		filled = (val*barW + maxVal/2) / maxVal
		if filled < 1 {
			filled = 1
		}
		if filled > barW {
			filled = barW
		}
	}
	empty := barW - filled
	fillSt := lipgloss.NewStyle().Foreground(fillColor)
	trackSt := lipgloss.NewStyle().Foreground(trackColor)
	return fillSt.Render(strings.Repeat("█", filled)) + trackSt.Render(strings.Repeat("░", empty))
}

func (m Model) renderStatsView(width, height int) string {
	innerW := maxInt(30, width-8)
	bodyH := maxInt(4, height-8)

	// Tab header bar
	tabs := []struct {
		tab   statsTab
		label string
	}{
		{statsTabOverview, "1 Overview"},
		{statsTabTopUsed, fmt.Sprintf("2 Top Used (%d)", len(m.statsReport.TopUsed))},
		{statsTabTags, fmt.Sprintf("3 Tags (%d)", len(m.statsReport.TagStats))},
		{statsTabUnused, fmt.Sprintf("4 Unused (%d)", len(m.statsReport.UnusedList))},
	}

	var tabParts []string
	for _, t := range tabs {
		if t.tab == m.statsTab {
			st := lipgloss.NewStyle().
				Foreground(activeTheme.Base).
				Background(activeTheme.Pink).
				Bold(true).
				Padding(0, 1)
			tabParts = append(tabParts, st.Render(t.label))
		} else {
			st := lipgloss.NewStyle().
				Foreground(activeTheme.Subtext0).
				Background(activeTheme.Surface0).
				Padding(0, 1)
			tabParts = append(tabParts, st.Render(t.label))
		}
	}
	headerLine := lipgloss.NewStyle().MaxWidth(innerW).Render(strings.Join(tabParts, " "))
	ruleLine := styleDivider.Render(strings.Repeat("─", innerW))

	var contentLines []string
	switch m.statsTab {
	case statsTabOverview:
		contentLines = m.renderStatsOverviewLines(innerW)
	case statsTabTopUsed:
		contentLines = m.renderStatsTopUsedLines(innerW, bodyH)
	case statsTabTags:
		contentLines = m.renderStatsTagLines(innerW, bodyH)
	case statsTabUnused:
		contentLines = m.renderStatsUnusedLines(innerW, bodyH)
	}

	// For Overview, apply vertical scrolling; list tabs handle cursor windowing directly
	if m.statsTab == statsTabOverview {
		maxScr := len(contentLines) - bodyH
		if maxScr < 0 {
			maxScr = 0
		}
		scr := m.statsScroll
		if scr > maxScr {
			scr = maxScr
		}
		if scr < 0 {
			scr = 0
		}
		end := minInt(len(contentLines), scr+bodyH)
		contentLines = contentLines[scr:end]
	}

	// Clamp every line to innerW and pad to exact bodyH
	clamped := make([]string, 0, bodyH)
	for i := 0; i < len(contentLines) && i < bodyH; i++ {
		clamped = append(clamped, lipgloss.NewStyle().MaxWidth(innerW).Render(contentLines[i]))
	}
	for len(clamped) < bodyH {
		clamped = append(clamped, "")
	}

	footerHint := "Tab/1-4: switch view · j/k: scroll · Esc/q: close"
	if m.statsTab != statsTabOverview {
		footerHint = "Tab/1-4: switch view · j/k: move · Enter: jump to item · Esc/q: close"
	}
	footerLine := lipgloss.NewStyle().MaxWidth(innerW).Render(styleDim.Render(truncateWidth(footerHint, innerW)))

	allLines := make([]string, 0, bodyH+4)
	allLines = append(allLines, headerLine, ruleLine)
	allLines = append(allLines, clamped...)
	allLines = append(allLines, ruleLine, footerLine)

	return styleModal.Width(width - 2).Height(height - 2).Render(strings.Join(allLines, "\n"))
}

func (m Model) renderStatsOverviewLines(innerW int) []string {
	rep := m.statsReport
	now := rep.GeneratedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}

	activePct := 0
	if rep.TotalSnippets > 0 {
		activePct = rep.UsedSnippets * 100 / rep.TotalSnippets
	}

	numSt := lipgloss.NewStyle().Bold(true).Foreground(activeTheme.Teal)
	accentSt := lipgloss.NewStyle().Bold(true).Foreground(activeTheme.Blue)
	pinkSt := lipgloss.NewStyle().Bold(true).Foreground(activeTheme.Pink)
	warnSt := lipgloss.NewStyle().Bold(true).Foreground(activeTheme.Yellow)
	okSt := lipgloss.NewStyle().Bold(true).Foreground(activeTheme.Green)

	var lines []string
	// Summary metrics (2 crisp lines)
	summary1 := fmt.Sprintf("  %s %s  (%s global, %s project)   %s %s   %s %s (%d%%)",
		styleDim.Render("Snippets:"), numSt.Render(fmt.Sprintf("%d", rep.TotalSnippets)),
		accentSt.Render(fmt.Sprintf("%d", rep.GlobalSnippets)),
		pinkSt.Render(fmt.Sprintf("%d", rep.ProjectSnippets)),
		styleDim.Render("Total Uses:"), okSt.Render(fmt.Sprintf("%d", rep.TotalUses)),
		styleDim.Render("Active:"), accentSt.Render(fmt.Sprintf("%d/%d", rep.UsedSnippets, rep.TotalSnippets)), activePct,
	)
	summary2 := fmt.Sprintf("  %s %s   %s %s   %s %s   %s %s",
		styleDim.Render("Tags:"), pinkSt.Render(fmt.Sprintf("%d", rep.UniqueTags)),
		styleDim.Render("Parameterized:"), warnSt.Render(fmt.Sprintf("%d", rep.ParamCount)),
		styleDim.Render("Files:"), numSt.Render(fmt.Sprintf("%d", len(rep.SourceFiles))),
		styleDim.Render("Never Used:"), warnSt.Render(fmt.Sprintf("%d", rep.UnusedSnippets)),
	)
	lines = append(lines, summary1, summary2, "")

	// Top Used section (up to 5)
	lines = append(lines, styleLabel.Render("Top Used Snippets"))
	if len(rep.TopUsed) == 0 {
		lines = append(lines, "  "+styleDim.Render("No usage recorded yet. Select snippets with Enter / x / y to build stats."))
	} else {
		maxCount := rep.TopUsed[0].Count
		limit := minInt(5, len(rep.TopUsed))
		barW := clampBarWidth(innerW)
		descW := maxInt(14, innerW-barW-24)
		for i := 0; i < limit; i++ {
			u := rep.TopUsed[i]
			rank := styleDim.Render(fmt.Sprintf("%2d.", i+1))
			desc := styleDescNormal.Render(runewidth.FillRight(truncateWidth(u.Snippet.Description, descW), descW))
			bar := RenderProgressBar(u.Count, maxCount, barW, activeTheme.Blue, activeTheme.Surface1)
			cnt := okSt.Render(fmt.Sprintf("%4dx", u.Count))
			ago := styleDim.Render(runewidth.FillLeft(snippet.FormatRelativeTime(u.LastUsed, now), 8))
			lines = append(lines, fmt.Sprintf("  %s %s  %s %s %s", rank, desc, bar, cnt, ago))
		}
	}
	lines = append(lines, "")

	// Top Tags section (up to 5)
	lines = append(lines, styleLabel.Render("Tag Distribution"))
	if len(rep.TagStats) == 0 {
		lines = append(lines, "  "+styleDim.Render("No tags defined yet."))
	} else {
		maxTag := rep.TagStats[0].Count
		limit := minInt(5, len(rep.TagStats))
		barW := clampBarWidth(innerW)
		nameW := maxInt(14, innerW-barW-28)
		for i := 0; i < limit; i++ {
			ts := rep.TagStats[i]
			pct := 0
			if rep.TotalSnippets > 0 {
				pct = ts.Count * 100 / rep.TotalSnippets
			}
			name := styleTag.Render(runewidth.FillRight(truncateWidth(ts.Name, nameW), nameW))
			bar := RenderProgressBar(ts.Count, maxTag, barW, activeTheme.Pink, activeTheme.Surface1)
			meta := styleDescNormal.Render(fmt.Sprintf("%3d", ts.Count)) +
				styleDim.Render(fmt.Sprintf(" (%2d%% · %d uses)", pct, ts.TotalUses))
			lines = append(lines, fmt.Sprintf("  %s  %s  %s", name, bar, meta))
		}
	}
	lines = append(lines, "")

	// Library Hygiene section
	lines = append(lines, styleLabel.Render("Library Hygiene"))
	hygieneParts := []string{
		fmt.Sprintf("%s %s", styleDim.Render("Never used:"), warnSt.Render(fmt.Sprintf("%d", rep.UnusedSnippets))),
		fmt.Sprintf("%s %s", styleDim.Render("Untagged:"), warnSt.Render(fmt.Sprintf("%d", rep.UntaggedCount))),
		fmt.Sprintf("%s %s", styleDim.Render("Duplicate cmds:"), warnSt.Render(fmt.Sprintf("%d", rep.DuplicateCmds))),
		fmt.Sprintf("%s %s", styleDim.Render("Stale (>30d):"), warnSt.Render(fmt.Sprintf("%d", rep.StaleUsedSnippets))),
	}
	lines = append(lines, "  "+strings.Join(hygieneParts, "   "))

	if len(rep.DuplicateGroups) > 0 {
		d := rep.DuplicateGroups[0]
		lines = append(lines, "  "+styleDim.Render("Dup sample: ")+
			styleErr.Render(truncateWidth(strings.Join(d.Descriptions, " = "), maxInt(16, innerW-16))))
	}
	return lines
}

func (m Model) renderStatsTopUsedLines(innerW, bodyH int) []string {
	rep := m.statsReport
	if len(rep.TopUsed) == 0 {
		return []string{
			"",
			"  " + styleDim.Render("No usage history yet."),
			"  " + styleMuted.Render("Run, insert, or copy snippets to populate Top Used."),
		}
	}

	now := rep.GeneratedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	maxCount := rep.TopUsed[0].Count
	barW := clampBarWidth(innerW)
	descW := maxInt(14, innerW-barW-26)
	okSt := lipgloss.NewStyle().Bold(true).Foreground(activeTheme.Green)

	start := m.statsScroll
	if start < 0 {
		start = 0
	}
	end := minInt(len(rep.TopUsed), start+bodyH)

	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		u := rep.TopUsed[i]
		isCur := i == m.statsCursor
		lead := "  "
		descSt := styleDescNormal
		if isCur {
			lead = styleCursorBarActive.Render("▌") + " "
			descSt = styleCursorDescActive
		}
		rank := styleDim.Render(fmt.Sprintf("%2d.", i+1))
		desc := descSt.Render(runewidth.FillRight(truncateWidth(u.Snippet.Description, descW), descW))
		bar := RenderProgressBar(u.Count, maxCount, barW, activeTheme.Blue, activeTheme.Surface1)
		cnt := okSt.Render(fmt.Sprintf("%4dx", u.Count))
		ago := styleDim.Render(runewidth.FillLeft(snippet.FormatRelativeTime(u.LastUsed, now), 8))
		lines = append(lines, fmt.Sprintf("%s%s %s  %s %s %s", lead, rank, desc, bar, cnt, ago))
	}
	return lines
}

func (m Model) renderStatsTagLines(innerW, bodyH int) []string {
	rep := m.statsReport
	if len(rep.TagStats) == 0 {
		return []string{
			"",
			"  " + styleDim.Render("No tags found in your snippets."),
		}
	}

	maxCount := rep.TagStats[0].Count
	barW := clampBarWidth(innerW)
	nameW := maxInt(14, innerW-barW-28)

	start := m.statsScroll
	if start < 0 {
		start = 0
	}
	end := minInt(len(rep.TagStats), start+bodyH)

	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		ts := rep.TagStats[i]
		isCur := i == m.statsCursor
		lead := "  "
		nameSt := styleTag
		if isCur {
			lead = styleCatActiveTagBar.Render("▌") + " "
			nameSt = styleCatActiveTagText
		}
		pct := 0
		if rep.TotalSnippets > 0 {
			pct = ts.Count * 100 / rep.TotalSnippets
		}
		name := nameSt.Render(runewidth.FillRight(truncateWidth(ts.Name, nameW), nameW))
		bar := RenderProgressBar(ts.Count, maxCount, barW, activeTheme.Pink, activeTheme.Surface1)
		meta := styleDescNormal.Render(fmt.Sprintf("%3d", ts.Count)) +
			styleDim.Render(fmt.Sprintf(" (%2d%% · %d uses)", pct, ts.TotalUses))
		lines = append(lines, fmt.Sprintf("%s%s  %s  %s", lead, name, bar, meta))
	}
	return lines
}

func (m Model) renderStatsUnusedLines(innerW, bodyH int) []string {
	rep := m.statsReport
	if len(rep.UnusedList) == 0 {
		return []string{
			"",
			"  " + styleOk.Render("Every snippet has been used at least once!"),
		}
	}

	start := m.statsScroll
	if start < 0 {
		start = 0
	}
	end := minInt(len(rep.UnusedList), start+bodyH)

	descW := maxInt(16, innerW*34/100)
	fileW := 14
	cmdW := maxInt(12, innerW-descW-fileW-8)

	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		s := rep.UnusedList[i]
		isCur := i == m.statsCursor
		lead := "  "
		descSt := styleDescNormal
		if isCur {
			lead = styleCursorBarActive.Render("▌") + " "
			descSt = styleCursorDescActive
		}
		desc := descSt.Render(runewidth.FillRight(truncateWidth(s.Description, descW), descW))
		oneLine := strings.Join(strings.Fields(s.Command), " ")
		cmd := styleCmdDim.Render(runewidth.FillRight(truncateWidth(oneLine, cmdW), cmdW))
		fname := filepath.Base(s.Filename)
		if fname == "." || fname == "" {
			fname = "snippet.toml"
		}
		src := styleMuted.Render(runewidth.FillLeft(truncateWidth(fname, fileW), fileW))
		lines = append(lines, fmt.Sprintf("%s%s  %s  %s", lead, desc, cmd, src))
	}
	return lines
}

func clampBarWidth(innerW int) int {
	bw := innerW / 4
	if bw < 8 {
		bw = 8
	}
	if bw > 22 {
		bw = 22
	}
	return bw
}

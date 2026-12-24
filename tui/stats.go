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
	// Outer chrome: header(1) + status(1) = 2
	// Inside borderless stats view: tabs(1) + underline(1) + blank(1) + tableHeader(2) + footer(2) = 7
	bh := h - 9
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

// RenderProgressBar renders a sleek thin Unicode line bar (`━━━───`) with exact width barW.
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
	return fillSt.Render(strings.Repeat("━", filled)) + trackSt.Render(strings.Repeat("─", empty))
}

// RenderKPICard builds a subtle, dark-bordered metric card used by both TUI and CLI dashboards.
func RenderKPICard(cardW int, label, value, sub string, valueColor lipgloss.Color, theme ThemePalette) string {
	innerW := maxInt(8, cardW-4) // border(2) + padding(2)
	cardSt := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Surface1).
		Padding(0, 1).
		Width(cardW - 2)

	lblSt := lipgloss.NewStyle().Foreground(theme.Overlay1).Bold(true)
	valSt := lipgloss.NewStyle().Foreground(valueColor).Bold(true)
	subSt := lipgloss.NewStyle().Foreground(theme.Overlay2)

	line1 := lblSt.Render(truncateWidth(label, innerW))
	line2 := valSt.Render(truncateWidth(value, innerW))
	line3 := subSt.Render(truncateWidth(sub, innerW))
	return cardSt.Render(line1 + "\n" + line2 + "\n" + line3)
}

// RenderKPICardRawValue is like RenderKPICard but accepts a pre-styled value line (e.g. value + mini bar).
func RenderKPICardRawValue(cardW int, label, renderedValue, sub string, theme ThemePalette) string {
	innerW := maxInt(8, cardW-4)
	cardSt := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Surface1).
		Padding(0, 1).
		Width(cardW - 2)

	lblSt := lipgloss.NewStyle().Foreground(theme.Overlay1).Bold(true)
	subSt := lipgloss.NewStyle().Foreground(theme.Overlay2)

	line1 := lblSt.Render(truncateWidth(label, innerW))
	line2 := lipgloss.NewStyle().MaxWidth(innerW).Render(renderedValue)
	line3 := subSt.Render(truncateWidth(sub, innerW))
	return cardSt.Render(line1 + "\n" + line2 + "\n" + line3)
}

// renderStatsView draws a borderless, full-bleed Yazi-style analytics dashboard
// with underline tabs, subtle KPI cards, two-column overview, and interactive jump lists.
func (m Model) renderStatsView(width, height int) string {
	const marginX = 2
	innerW := maxInt(36, width-marginX*2)
	padL := strings.Repeat(" ", marginX)

	// 1. Minimalist underline tab bar (2 lines)
	tabs := []struct {
		tab   statsTab
		title string
		count string
	}{
		{statsTabOverview, "1 Overview", ""},
		{statsTabTopUsed, "2 Top Used", fmt.Sprintf("%d", len(m.statsReport.TopUsed))},
		{statsTabTags, "3 Tags", fmt.Sprintf("%d", len(m.statsReport.TagStats))},
		{statsTabUnused, "4 Unused", fmt.Sprintf("%d", len(m.statsReport.UnusedList))},
	}

	activeTitleSt := lipgloss.NewStyle().Foreground(activeTheme.Text).Bold(true)
	inactiveTitleSt := lipgloss.NewStyle().Foreground(activeTheme.Overlay1)
	activeCntSt := lipgloss.NewStyle().Foreground(activeTheme.Blue).Bold(true)
	inactiveCntSt := lipgloss.NewStyle().Foreground(activeTheme.Surface2)
	accentBarSt := lipgloss.NewStyle().Foreground(activeTheme.Blue)
	trackBarSt := lipgloss.NewStyle().Foreground(activeTheme.Surface1)

	var tabText strings.Builder
	var underline strings.Builder
	tabText.WriteString(padL)
	underline.WriteString(padL)

	usedCols := 0
	for i, t := range tabs {
		if i > 0 {
			tabText.WriteString("    ")
			underline.WriteString(trackBarSt.Render("────"))
			usedCols += 4
		}
		plain := t.title
		if t.count != "" {
			plain += " · " + t.count
		}
		pw := runewidth.StringWidth(plain)
		if t.tab == m.statsTab {
			tabText.WriteString(activeTitleSt.Render(t.title))
			if t.count != "" {
				tabText.WriteString(inactiveCntSt.Render(" · "))
				tabText.WriteString(activeCntSt.Render(t.count))
			}
			underline.WriteString(accentBarSt.Render(strings.Repeat("━", pw)))
		} else {
			tabText.WriteString(inactiveTitleSt.Render(t.title))
			if t.count != "" {
				tabText.WriteString(inactiveCntSt.Render(" · " + t.count))
			}
			underline.WriteString(trackBarSt.Render(strings.Repeat("─", pw)))
		}
		usedCols += pw
	}
	if rem := innerW - usedCols; rem > 0 {
		underline.WriteString(trackBarSt.Render(strings.Repeat("─", rem)))
	}

	tabLine := lipgloss.NewStyle().MaxWidth(width).Render(tabText.String())
	ruleLine := lipgloss.NewStyle().MaxWidth(width).Render(underline.String())

	// Content budget: height - tabs(1) - underline(1) - topBlank(1) - footer(1) = height - 4
	contentH := maxInt(4, height-4)

	var bodyLines []string
	switch m.statsTab {
	case statsTabOverview:
		bodyLines = m.renderStatsOverviewLines(innerW, contentH)
		maxScr := len(bodyLines) - contentH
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
		end := minInt(len(bodyLines), scr+contentH)
		bodyLines = bodyLines[scr:end]
	case statsTabTopUsed:
		bodyLines = m.renderStatsTopUsedLines(innerW, contentH)
	case statsTabTags:
		bodyLines = m.renderStatsTagLines(innerW, contentH)
	case statsTabUnused:
		bodyLines = m.renderStatsUnusedLines(innerW, contentH)
	}

	out := make([]string, 0, height)
	out = append(out, tabLine, ruleLine, "")
	for i := 0; i < len(bodyLines) && i < contentH; i++ {
		out = append(out, lipgloss.NewStyle().MaxWidth(width).Render(padL+bodyLines[i]))
	}
	for len(out) < height-1 {
		out = append(out, "")
	}

	footerHint := "Tab / 1-4 switch view · j/k scroll · Esc close"
	if m.statsTab != statsTabOverview {
		footerHint = "Tab / 1-4 switch view · j/k move · Enter jump to item · Esc close"
	}
	footerLine := lipgloss.NewStyle().MaxWidth(width).Render(padL + styleMuted.Render(truncateWidth(footerHint, innerW)))
	out = append(out, footerLine)

	return strings.Join(out, "\n")
}

func renderOverviewKPIRow(rep snippet.StatsReport, innerW int, theme ThemePalette) []string {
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

	if innerW < 68 {
		// Compact 2-line strip for very narrow terminals
		valSt := lipgloss.NewStyle().Bold(true).Foreground(theme.Text)
		dimSt := lipgloss.NewStyle().Foreground(theme.Overlay2)
		line1 := fmt.Sprintf("%s %s (%dg/%dp)  ·  %s %s  ·  %s %s",
			dimSt.Render("Snippets"), valSt.Render(fmt.Sprintf("%d", rep.TotalSnippets)),
			rep.GlobalSnippets, rep.ProjectSnippets,
			dimSt.Render("Uses"), valSt.Render(fmt.Sprintf("%d", rep.TotalUses)),
			dimSt.Render("Active"), valSt.Render(fmt.Sprintf("%d%%", activePct)),
		)
		line2 := fmt.Sprintf("%s %s  ·  %s %s  ·  %s %s",
			dimSt.Render("Tags"), valSt.Render(fmt.Sprintf("%d", rep.UniqueTags)),
			dimSt.Render("Params"), valSt.Render(fmt.Sprintf("%d", rep.ParamCount)),
			dimSt.Render("Hygiene"), lipgloss.NewStyle().Bold(true).Foreground(hygieneColor).Render(hygieneVal),
		)
		return []string{line1, line2}
	}

	const gap = 2
	cardW := (innerW - gap*3) / 4
	if cardW < 15 {
		cardW = 15
	}

	c1Sub := fmt.Sprintf("%d global · %d proj", rep.GlobalSnippets, rep.ProjectSnippets)
	c2Sub := fmt.Sprintf("%d tags · %d params", rep.UniqueTags, rep.ParamCount)
	c4Sub := fmt.Sprintf("%d dup · %d untagged", rep.DuplicateCmds, rep.UntaggedCount)
	if cardW < 22 {
		c1Sub = fmt.Sprintf("%dg · %d proj", rep.GlobalSnippets, rep.ProjectSnippets)
		c2Sub = fmt.Sprintf("%d tag · %d prm", rep.UniqueTags, rep.ParamCount)
		c4Sub = fmt.Sprintf("%d dup · %d no#", rep.DuplicateCmds, rep.UntaggedCount)
	}

	c1 := RenderKPICard(cardW, "SNIPPETS",
		fmt.Sprintf("%d", rep.TotalSnippets),
		c1Sub,
		theme.Text, theme)

	c2 := RenderKPICard(cardW, "TOTAL USES",
		fmt.Sprintf("%d", rep.TotalUses),
		c2Sub,
		theme.Blue, theme)

	pctStr := lipgloss.NewStyle().Bold(true).Foreground(theme.Teal).Render(fmt.Sprintf("%d%%", activePct))
	miniBarW := maxInt(4, cardW-4-runewidth.StringWidth(fmt.Sprintf("%d%%", activePct))-2)
	if miniBarW > 10 {
		miniBarW = 10
	}
	activeVal := pctStr + "  " + RenderProgressBar(rep.UsedSnippets, rep.TotalSnippets, miniBarW, theme.Teal, theme.Surface1)
	c3 := RenderKPICardRawValue(cardW, "ACTIVE RATE",
		activeVal,
		fmt.Sprintf("%d / %d used", rep.UsedSnippets, rep.TotalSnippets),
		theme)

	c4 := RenderKPICard(cardW, "HYGIENE",
		hygieneVal,
		c4Sub,
		hygieneColor, theme)

	spacer := strings.Repeat(" ", gap)
	joined := lipgloss.JoinHorizontal(lipgloss.Top, c1, spacer, c2, spacer, c3, spacer, c4)
	return strings.Split(joined, "\n")
}

func (m Model) renderStatsOverviewLines(innerW, contentH int) []string {
	rep := m.statsReport
	now := rep.GeneratedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}

	var lines []string
	lines = append(lines, renderOverviewKPIRow(rep, innerW, activeTheme)...)
	lines = append(lines, "")

	// Determine how many rows fit cleanly per section
	rowLimit := 5
	if contentH >= 18 {
		rowLimit = 7
	}
	if contentH <= 13 {
		rowLimit = 4
	}

	secTitleSt := lipgloss.NewStyle().Foreground(activeTheme.Overlay1).Bold(true)
	rankSt := lipgloss.NewStyle().Foreground(activeTheme.Overlay1)
	cntSt := lipgloss.NewStyle().Foreground(activeTheme.Text).Bold(true)

	buildTopUsedCol := func(colW int) []string {
		col := []string{secTitleSt.Render("TOP USED")}
		if len(rep.TopUsed) == 0 {
			col = append(col, styleDim.Render("No usage recorded yet."))
			return col
		}
		maxCount := rep.TopUsed[0].Count
		limit := minInt(rowLimit, len(rep.TopUsed))
		barW := clampBarWidth(colW)
		showAgo := colW >= 44
		fixed := 3 + 2 + barW + 1 + 4 // rank(3) + gap(2) + bar + gap(1) + count(4)
		if showAgo {
			fixed += 8
		}
		descW := maxInt(10, colW-fixed)
		for i := 0; i < limit; i++ {
			u := rep.TopUsed[i]
			rank := rankSt.Render(fmt.Sprintf("%2d ", i+1))
			desc := styleDescNormal.Render(runewidth.FillRight(truncateWidth(u.Snippet.Description, descW), descW))
			bar := RenderProgressBar(u.Count, maxCount, barW, activeTheme.Blue, activeTheme.Surface1)
			cnt := cntSt.Render(fmt.Sprintf("%3dx", u.Count))
			row := fmt.Sprintf("%s%s  %s %s", rank, desc, bar, cnt)
			if showAgo {
				row += " " + styleDim.Render(runewidth.FillLeft(snippet.FormatRelativeTime(u.LastUsed, now), 7))
			}
			col = append(col, row)
		}
		return col
	}

	buildTagsCol := func(colW int) []string {
		col := []string{secTitleSt.Render("TAGS")}
		if len(rep.TagStats) == 0 {
			col = append(col, styleDim.Render("No tags defined yet."))
			return col
		}
		maxTag := rep.TagStats[0].Count
		limit := minInt(rowLimit, len(rep.TagStats))
		barW := clampBarWidth(colW)
		fixed := 2 + barW + 2 + 3 + 5 // gap(2) + bar + gap(2) + count(3) + " 100%"(5)
		nameW := maxInt(10, colW-fixed)
		for i := 0; i < limit; i++ {
			ts := rep.TagStats[i]
			pct := 0
			if rep.TotalSnippets > 0 {
				pct = ts.Count * 100 / rep.TotalSnippets
			}
			name := styleTag.Render(runewidth.FillRight(truncateWidth(ts.Name, nameW), nameW))
			bar := RenderProgressBar(ts.Count, maxTag, barW, activeTheme.Pink, activeTheme.Surface1)
			cnt := cntSt.Render(fmt.Sprintf("%3d", ts.Count))
			pctStr := styleDim.Render(fmt.Sprintf(" %3d%%", pct))
			col = append(col, fmt.Sprintf("%s  %s  %s%s", name, bar, cnt, pctStr))
		}
		return col
	}

	if innerW >= 82 {
		const colGap = 4
		leftW := (innerW - colGap) * 54 / 100
		rightW := innerW - colGap - leftW
		leftCol := buildTopUsedCol(leftW)
		rightCol := buildTagsCol(rightW)
		maxRows := maxInt(len(leftCol), len(rightCol))
		spacer := strings.Repeat(" ", colGap)
		for i := 0; i < maxRows; i++ {
			lStr := ""
			if i < len(leftCol) {
				lStr = leftCol[i]
			}
			rStr := ""
			if i < len(rightCol) {
				rStr = rightCol[i]
			}
			lines = append(lines, padOrTrimLine(lStr, leftW)+spacer+lipgloss.NewStyle().MaxWidth(rightW).Render(rStr))
		}
	} else {
		lines = append(lines, buildTopUsedCol(innerW)...)
		lines = append(lines, "")
		lines = append(lines, buildTagsCol(innerW)...)
	}

	// Subtle metadata footer strip (source files + duplicate alert if present)
	if len(rep.SourceFiles) > 0 || len(rep.DuplicateGroups) > 0 {
		lines = append(lines, "")
		var fileParts []string
		for i, sf := range rep.SourceFiles {
			if i >= 3 {
				fileParts = append(fileParts, fmt.Sprintf("+%d more", len(rep.SourceFiles)-i))
				break
			}
			fileParts = append(fileParts, fmt.Sprintf("%s (%d)", filepath.Base(sf.Filename), sf.Count))
		}
		if len(fileParts) > 0 {
			lines = append(lines, styleDim.Render("Sources: "+strings.Join(fileParts, " · ")))
		}
		if len(rep.DuplicateGroups) > 0 {
			d := rep.DuplicateGroups[0]
			lines = append(lines, styleErr.Render("Duplicate: ")+
				styleDim.Render(truncateWidth(strings.Join(d.Descriptions, " = "), maxInt(16, innerW-12))))
		}
	}

	return lines
}

func (m Model) renderStatsTopUsedLines(innerW, contentH int) []string {
	rep := m.statsReport
	if len(rep.TopUsed) == 0 {
		return []string{
			styleDim.Render("No usage history yet."),
			styleMuted.Render("Select snippets with Enter, x, or y to build usage statistics."),
		}
	}

	now := rep.GeneratedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	maxCount := rep.TopUsed[0].Count
	barW := clampBarWidth(innerW)
	descW := maxInt(16, innerW-barW-26)

	hdrSt := lipgloss.NewStyle().Foreground(activeTheme.Overlay1).Bold(true)
	ruleSt := lipgloss.NewStyle().Foreground(activeTheme.Surface1)
	cntSt := lipgloss.NewStyle().Foreground(activeTheme.Text).Bold(true)

	hdr := fmt.Sprintf("  %s %s  %s %s %s",
		hdrSt.Render(" # "),
		hdrSt.Render(runewidth.FillRight("SNIPPET", descW)),
		hdrSt.Render(runewidth.FillRight("USAGE", barW)),
		hdrSt.Render("USES"),
		hdrSt.Render(runewidth.FillLeft("RECENT", 8)),
	)
	lines := []string{hdr, ruleSt.Render(strings.Repeat("─", innerW))}

	listH := maxInt(2, contentH-2)
	start := m.statsScroll
	if start < 0 {
		start = 0
	}
	end := minInt(len(rep.TopUsed), start+listH)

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
		cnt := cntSt.Render(fmt.Sprintf("%3dx", u.Count))
		ago := styleDim.Render(runewidth.FillLeft(snippet.FormatRelativeTime(u.LastUsed, now), 8))
		lines = append(lines, fmt.Sprintf("%s%s %s  %s %s %s", lead, rank, desc, bar, cnt, ago))
	}
	return lines
}

func (m Model) renderStatsTagLines(innerW, contentH int) []string {
	rep := m.statsReport
	if len(rep.TagStats) == 0 {
		return []string{styleDim.Render("No tags found in your snippets.")}
	}

	maxCount := rep.TagStats[0].Count
	barW := clampBarWidth(innerW)
	nameW := maxInt(14, innerW-barW-28)

	hdrSt := lipgloss.NewStyle().Foreground(activeTheme.Overlay1).Bold(true)
	ruleSt := lipgloss.NewStyle().Foreground(activeTheme.Surface1)
	cntSt := lipgloss.NewStyle().Foreground(activeTheme.Text).Bold(true)

	hdr := fmt.Sprintf("  %s  %s  %s",
		hdrSt.Render(runewidth.FillRight("TAG", nameW)),
		hdrSt.Render(runewidth.FillRight("DISTRIBUTION", barW)),
		hdrSt.Render("SNIPPETS / USES"),
	)
	lines := []string{hdr, ruleSt.Render(strings.Repeat("─", innerW))}

	listH := maxInt(2, contentH-2)
	start := m.statsScroll
	if start < 0 {
		start = 0
	}
	end := minInt(len(rep.TagStats), start+listH)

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
		meta := cntSt.Render(fmt.Sprintf("%3d", ts.Count)) +
			styleDim.Render(fmt.Sprintf(" (%2d%% · %d uses)", pct, ts.TotalUses))
		lines = append(lines, fmt.Sprintf("%s%s  %s  %s", lead, name, bar, meta))
	}
	return lines
}

func (m Model) renderStatsUnusedLines(innerW, contentH int) []string {
	rep := m.statsReport
	if len(rep.UnusedList) == 0 {
		return []string{styleOk.Render("Every snippet has been used at least once.")}
	}

	descW := maxInt(16, innerW*34/100)
	fileW := 14
	cmdW := maxInt(12, innerW-descW-fileW-8)

	hdrSt := lipgloss.NewStyle().Foreground(activeTheme.Overlay1).Bold(true)
	ruleSt := lipgloss.NewStyle().Foreground(activeTheme.Surface1)

	hdr := fmt.Sprintf("  %s  %s  %s",
		hdrSt.Render(runewidth.FillRight("SNIPPET", descW)),
		hdrSt.Render(runewidth.FillRight("COMMAND", cmdW)),
		hdrSt.Render(runewidth.FillLeft("SOURCE", fileW)),
	)
	lines := []string{hdr, ruleSt.Render(strings.Repeat("─", innerW))}

	listH := maxInt(2, contentH-2)
	start := m.statsScroll
	if start < 0 {
		start = 0
	}
	end := minInt(len(rep.UnusedList), start+listH)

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

func clampBarWidth(colW int) int {
	bw := colW / 4
	if bw < 8 {
		bw = 8
	}
	if bw > 20 {
		bw = 20
	}
	return bw
}

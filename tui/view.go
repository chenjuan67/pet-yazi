package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/snippet"
	"github.com/mattn/go-runewidth"
)

var (
	styleTopPath            lipgloss.Style
	styleTopMeta            lipgloss.Style
	styleDivider            lipgloss.Style
	styleModal              lipgloss.Style
	styleCursorBarActive    lipgloss.Style
	styleCursorBarInactive  lipgloss.Style
	styleCursorDescActive   lipgloss.Style
	styleCursorDescInactive lipgloss.Style
	styleCursorTagOnRow     lipgloss.Style
	styleCursorSpaceOnRow   lipgloss.Style
	styleCatNormal          lipgloss.Style
	styleCatCount           lipgloss.Style
	styleCatActiveBar       lipgloss.Style
	styleCatActiveTagBar    lipgloss.Style
	styleCatActiveText      lipgloss.Style
	styleCatActiveTagText   lipgloss.Style
	styleCatActiveCount     lipgloss.Style
	styleDescNormal         lipgloss.Style
	styleCmdDim             lipgloss.Style
	styleCmdActive          lipgloss.Style
	styleSelectMark         lipgloss.Style
	styleTag                lipgloss.Style
	styleFindMatch          lipgloss.Style
	styleMatchHL            lipgloss.Style
	styleMatchHLOnCur       lipgloss.Style
	styleParamToken         lipgloss.Style
	styleProjectBadge       lipgloss.Style
	styleDim                lipgloss.Style
	styleMuted              lipgloss.Style
	styleLabel              lipgloss.Style
	stylePromptActive       lipgloss.Style
	stylePromptTag          lipgloss.Style
	stylePromptFind         lipgloss.Style
	styleCommandBox         lipgloss.Style
	styleWhichKey           lipgloss.Style
	styleWhichCand          lipgloss.Style
	styleWhichSep           lipgloss.Style
	styleWhichDesc          lipgloss.Style
	styleWhichBg            lipgloss.Style
	styleHelpKey            lipgloss.Style
	styleHelpRun            lipgloss.Style
	styleHelpDesc           lipgloss.Style
	styleErr                lipgloss.Style
	styleOk                 lipgloss.Style
)

func renderPill(text string, fg, bg lipgloss.Color, bold bool) string {
	capSt := lipgloss.NewStyle().Foreground(bg)
	bodySt := lipgloss.NewStyle().Foreground(fg).Background(bg)
	if bold {
		bodySt = bodySt.Bold(true)
	}
	return capSt.Render("") + bodySt.Render(text) + capSt.Render("")
}

func (m Model) View() string {
	w := m.width
	if w < 72 {
		w = 72
	}
	h := m.height
	if h < 16 {
		h = 16
	}

	if m.mode != modeBrowse {
		topBar := m.renderHeaderBar(w)
		statusBar := m.renderStatusBar(w)
		bodyH := h - 2
		if bodyH < 10 {
			bodyH = 10
		}
		var body string
		switch m.mode {
		case modeParams:
			body = m.renderParamsView(w, bodyH)
		case modeConfirmDelete:
			body = m.renderDeleteView(w, bodyH)
		case modeEditError:
			body = m.renderEditErrorView(w, bodyH)
		case modeHelp:
			body = m.renderHelpView(w, bodyH)
		case modeStats:
			body = m.renderStatsView(w, bodyH)
		}
		return lipgloss.JoinVertical(lipgloss.Left, topBar, body, statusBar)
	}

	innerW := w - 2
	searchPanel := m.renderSearchPanel(innerW)

	leftW, mainW := m.computeFloatingPanelWidths(innerW)
	totalBodyH := m.bodyHeight()
	previewH := m.computeDetailHeight(mainW, totalBodyH)
	panelsH := totalBodyH - previewH
	if panelsH < 5 {
		panelsH = 5
		previewH = maxInt(0, totalBodyH-panelsH)
	}

	middleRow := m.renderFloatingPanels(leftW, mainW, panelsH)

	var sections []string
	sections = append(sections, padBlockHorizontal(searchPanel, 1))
	sections = append(sections, padBlockHorizontal(middleRow, 1))
	if previewH > 0 && len(m.filtered) > 0 && m.cursor >= 0 && m.cursor < len(m.filtered) {
		previewPanel := m.renderPreviewPanel(innerW, previewH)
		sections = append(sections, padBlockHorizontal(previewPanel, 1))
	}
	sections = append(sections, m.renderStatusBar(w))

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func padBlockHorizontal(block string, margin int) string {
	if margin <= 0 {
		return block
	}
	pad := strings.Repeat(" ", margin)
	lines := strings.Split(block, "\n")
	for i, l := range lines {
		lines[i] = pad + l + pad
	}
	return strings.Join(lines, "\n")
}

// renderTitledPanel renders a crisp Telescope/Lazygit-style rounded panel with an embedded
// left title and optional right title directly on the top border, strictly clamped to (width, height).
func renderTitledPanel(width, height int, title, rightTitle string, borderColor, titleColor lipgloss.Color, lines []string) string {
	if width < 10 {
		width = 10
	}
	if height < 3 {
		height = 3
	}
	bSt := lipgloss.NewStyle().Foreground(borderColor)
	tSt := lipgloss.NewStyle().Foreground(titleColor).Bold(true)
	rtSt := lipgloss.NewStyle().Foreground(activeTheme.Overlay2)

	// Build top border: ╭─ <title> ───────── <rightTitle> ─╮
	innerTopW := width - 2
	var top strings.Builder
	top.WriteString(bSt.Render("╭"))

	leftSeg := ""
	leftW := 0
	if title != "" {
		maxT := innerTopW - 4
		if rightTitle != "" {
			maxT = innerTopW - runewidth.StringWidth(rightTitle) - 7
		}
		if maxT < 4 {
			maxT = 4
		}
		tStr := truncateWidth(title, maxT)
		leftSeg = bSt.Render("─") + " " + tSt.Render(tStr) + " "
		leftW = 1 + 1 + runewidth.StringWidth(tStr) + 1
	}

	rightSeg := ""
	rightW := 0
	if rightTitle != "" {
		maxRT := innerTopW - leftW - 4
		if maxRT >= 4 {
			rtStr := truncateWidth(rightTitle, maxRT)
			rightSeg = " " + rtSt.Render(rtStr) + " " + bSt.Render("─")
			rightW = 1 + runewidth.StringWidth(rtStr) + 1 + 1
		}
	}

	fillW := innerTopW - leftW - rightW
	if fillW < 0 {
		fillW = 0
	}
	top.WriteString(leftSeg)
	if fillW > 0 {
		top.WriteString(bSt.Render(strings.Repeat("─", fillW)))
	}
	top.WriteString(rightSeg)
	top.WriteString(bSt.Render("╮"))

	// Build body rows: │ <content padded to contentW> │
	innerH := height - 2
	contentW := maxInt(2, width-4)
	bodyRows := make([]string, 0, height)
	bodyRows = append(bodyRows, top.String())
	vBar := bSt.Render("│")
	for i := 0; i < innerH; i++ {
		raw := ""
		if i < len(lines) {
			raw = lines[i]
		}
		cell := padOrTrimLine(raw, contentW)
		bodyRows = append(bodyRows, vBar+" "+cell+" "+vBar)
	}
	bodyRows = append(bodyRows, bSt.Render("╰"+strings.Repeat("─", innerTopW)+"╯"))
	return strings.Join(bodyRows, "\n")
}

func (m Model) computeFloatingPanelWidths(innerW int) (leftW, mainW int) {
	// Auto-collapse Tags panel on very narrow splits when focused on Snippets
	if innerW < 74 && m.focus == focusList && !m.catSearching {
		return 0, innerW
	}
	leftW = innerW * 22 / 100
	if leftW < 19 {
		leftW = 19
	}
	if leftW > 26 {
		leftW = 26
	}
	mainW = innerW - leftW - 1 // 1-column gutter between floating panels
	if mainW < 42 {
		mainW = 42
		leftW = maxInt(16, innerW-mainW-1)
	}
	return leftW, mainW
}

func computeTwoColumnWidths(width int) (leftW, mainW int) {
	// Compatibility helper: returns panel widths inside outer 1-col margins
	innerW := maxInt(60, width-2)
	leftW = innerW * 22 / 100
	if leftW < 19 {
		leftW = 19
	}
	if leftW > 26 {
		leftW = 26
	}
	mainW = innerW - leftW - 1
	if mainW < 42 {
		mainW = 42
		leftW = maxInt(16, innerW-mainW-1)
	}
	return leftW, mainW
}

func (m Model) renderSearchPanel(innerW int) string {
	borderColor := activeTheme.Surface1
	titleColor := activeTheme.Overlay1
	title := "Search"
	rightTitle := fmt.Sprintf("%d / %d", len(m.filtered), len(m.allSnippets))

	var content string
	switch {
	case m.finding:
		borderColor = activeTheme.Yellow
		titleColor = activeTheme.Yellow
		title = "Find"
		p := "/ "
		if m.findBackward {
			p = "? "
		}
		content = stylePromptFind.Render(p) + m.findInput.View()
		rightTitle = "Enter jump · Esc done"
	case m.catSearching:
		borderColor = activeTheme.Pink
		titleColor = activeTheme.Pink
		title = "Filter Tags"
		content = stylePromptTag.Render("❯ ") + m.catSearchInput.View()
		rightTitle = fmt.Sprintf("%d tags", len(m.categories))
	case m.searching:
		borderColor = activeTheme.Teal
		titleColor = activeTheme.Teal
		title = "Filter"
		content = stylePromptActive.Render("❯ ") + m.searchInput.View()
	case m.searchInput.Value() != "":
		borderColor = activeTheme.Surface2
		titleColor = activeTheme.Subtext0
		title = "Filtered"
		content = stylePromptActive.Render("❯ ") + styleDescNormal.Render(truncateWidth(m.searchInput.Value(), maxInt(12, innerW-12)))
	default:
		content = styleMuted.Render("❯ press f to filter · #tag · / find")
	}

	return renderTitledPanel(innerW, 3, title, rightTitle, borderColor, titleColor, []string{content})
}

func (m Model) renderFloatingPanels(leftW, mainW, panelsH int) string {
	innerH := maxInt(2, panelsH-2)

	// Snippets panel border & titles
	snipBorder := activeTheme.Surface1
	snipTitleColor := activeTheme.Overlay2
	if m.focus == focusList && !m.searching && !m.finding && !m.catSearching {
		snipBorder = activeTheme.Blue
		snipTitleColor = activeTheme.Blue
	} else if m.searching {
		snipBorder = activeTheme.Surface2
		snipTitleColor = activeTheme.Subtext0
	}

	snipTitle := "Snippets"
	if cat := m.activeCategory(); cat.Kind != CategoryAll {
		snipTitle = "Snippets · " + cat.Label()
	}
	snipRight := "sort: " + m.sortMode.Label()
	if m.findQuery != "" && !m.finding {
		prefix := "/"
		if m.findBackward {
			prefix = "?"
		}
		snipRight = prefix + truncateWidth(m.findQuery, 14) + " · " + snipRight
	}

	mainLines := m.renderMainColLines(mainW, innerH)
	mainPanel := renderTitledPanel(mainW, panelsH, snipTitle, snipRight, snipBorder, snipTitleColor, mainLines)

	if leftW == 0 {
		return mainPanel
	}

	// Tags panel border & titles
	tagBorder := activeTheme.Surface1
	tagTitleColor := activeTheme.Overlay2
	if m.focus == focusCategories {
		tagBorder = activeTheme.Blue
		tagTitleColor = activeTheme.Blue
		if m.catSearching {
			tagBorder = activeTheme.Pink
			tagTitleColor = activeTheme.Pink
		}
	}
	leftLines := m.renderCategoriesLines(leftW, innerH)
	leftPanel := renderTitledPanel(leftW, panelsH, "Tags", "", tagBorder, tagTitleColor, leftLines)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, " ", mainPanel)
}

func (m Model) renderPreviewPanel(innerW, previewH int) string {
	s := m.filtered[m.cursor]
	contentW := maxInt(16, innerW-4)
	allDetail := m.buildDetailLines(s, contentW)

	innerH := maxInt(1, previewH-2)
	scroll := m.previewScroll
	maxScroll := len(allDetail) - innerH
	if maxScroll < 0 {
		maxScroll = 0
	}
	if scroll > maxScroll {
		scroll = maxScroll
	}
	if scroll < 0 {
		scroll = 0
	}
	visible := append([]string{}, allDetail[scroll:minInt(len(allDetail), scroll+innerH)]...)
	if scroll+innerH < len(allDetail) && len(visible) > 0 {
		visible[len(visible)-1] = "  " + styleDim.Render("… (J/K scroll · Ctrl+P expand)")
	}

	borderColor := activeTheme.Surface2
	titleColor := activeTheme.Subtext0
	if m.showDetail {
		borderColor = activeTheme.Blue
		titleColor = activeTheme.Blue
	}
	fname := "snippet.toml"
	if s.Filename != "" {
		fname = filepath.Base(s.Filename)
	}
	return renderTitledPanel(innerW, previewH, "Preview", fname, borderColor, titleColor, visible)
}

func (m Model) renderHeaderBar(width int) string {
	cat := m.activeCategory()
	catStyled := styleDescNormal.Bold(true).Render(cat.Label())
	if cat.Kind == CategoryTag {
		catStyled = styleTag.Bold(true).Render(cat.Label())
	}

	rightText := "sort:" + m.sortMode.Label()
	right := styleTopMeta.Render(rightText)
	if m.findQuery != "" && !m.finding {
		prefix := "/"
		if m.findBackward {
			prefix = "?"
		}
		right = lipgloss.NewStyle().Foreground(activeTheme.Pink).Italic(true).Render(prefix+truncateWidth(m.findQuery, 18)) +
			styleMuted.Render("  ·  ") + styleTopMeta.Render(rightText)
	}

	cwdPrefix := " " + m.shortCwd
	sep := styleMuted.Render("  ›  ")
	maxCwd := width - lipgloss.Width(sep) - lipgloss.Width(catStyled) - lipgloss.Width(right) - 4
	if maxCwd < 8 {
		maxCwd = 8
	}
	left := styleTopPath.Render(truncateWidth(cwdPrefix, maxCwd)) + sep + catStyled
	gap := width - lipgloss.Width(left) - lipgloss.Width(right) - 1
	if gap < 1 {
		gap = 1
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(left + strings.Repeat(" ", gap) + right + " ")
}

func padOrTrimLine(line string, w int) string {
	lw := lipgloss.Width(line)
	if lw > w {
		return lipgloss.NewStyle().MaxWidth(w).Render(line)
	}
	if lw < w {
		return line + strings.Repeat(" ", w-lw)
	}
	return line
}

func (m Model) renderCategoriesLines(colW, bodyH int) []string {
	contentW := colW - 4 // panel border(2) + padding(2)
	if contentW < 10 {
		contentW = 10
	}

	if len(m.categories) == 0 {
		return []string{styleDim.Render(truncateWidth("No matching tags", contentW))}
	}

	ch := m.catViewportHeight()
	end := m.catScroll + ch
	if end > len(m.categories) {
		end = len(m.categories)
	}

	var lines []string
	for i := m.catScroll; i < end; i++ {
		c := m.categories[i]
		if i > m.catScroll && c.Kind == CategoryTag && m.categories[i-1].Kind != CategoryTag {
			lines = append(lines, styleDivider.Render(strings.Repeat("─", contentW)))
		}

		lbl := c.Label()
		switch c.Kind {
		case CategoryAll:
			lbl = "◈ " + lbl
		case CategoryRecent:
			lbl = "◷ " + lbl
		case CategoryProject:
			lbl = "◆ " + lbl
		}
		cnt := fmt.Sprintf("%d", c.Count)
		// Reserve 2 cols for left indicator ("▌ " or "  ")
		maxLbl := contentW - 2 - len(cnt) - 1
		if maxLbl < 4 {
			maxLbl = 4
		}
		lbl = truncateWidth(lbl, maxLbl)
		pad := contentW - 2 - runewidth.StringWidth(lbl) - len(cnt)
		if pad < 1 {
			pad = 1
		}

		if i == m.catCursor {
			bar := styleCursorBarInactive.Render("▎ ")
			txtSt := styleCursorDescInactive
			cntSt := styleCatActiveCount
			if m.focus == focusCategories {
				if c.Kind == CategoryTag {
					bar = styleCatActiveTagBar.Render("▌ ")
					txtSt = styleCatActiveTagText
				} else {
					bar = styleCatActiveBar.Render("▌ ")
					txtSt = styleCatActiveText
				}
			} else if c.Kind == CategoryTag {
				txtSt = styleCursorTagOnRow
			}
			row := bar + txtSt.Render(lbl) + styleCursorSpaceOnRow.Render(strings.Repeat(" ", pad)) + cntSt.Render(cnt)
			lines = append(lines, row)
		} else if c.Kind == CategoryTag {
			lblStr := styleTag.Render(lbl)
			if m.findQuery != "" && m.findPane == focusCategories && CategoryMatchesQuery(c, m.findQuery) {
				lblStr = styleFindMatch.Render(lbl)
			}
			lines = append(lines, "  "+lblStr+strings.Repeat(" ", pad)+styleCatCount.Render(cnt))
		} else {
			lines = append(lines, "  "+styleCatNormal.Render(lbl)+strings.Repeat(" ", pad)+styleCatCount.Render(cnt))
		}
	}
	if len(lines) > bodyH {
		lines = lines[:bodyH]
	}
	return lines
}

// renderHighlightedText renders text with baseSt, highlighting any case-insensitive
// substring matches of tokens using hlSt.
func renderHighlightedText(text string, tokens []string, baseSt, hlSt lipgloss.Style) string {
	if len(tokens) == 0 || text == "" {
		return baseSt.Render(text)
	}
	runes := []rune(text)
	lowerRunes := []rune(strings.ToLower(text))
	if len(lowerRunes) != len(runes) {
		return baseSt.Render(text)
	}
	hl := make([]bool, len(runes))
	for _, tok := range tokens {
		tRunes := []rune(tok)
		if len(tRunes) == 0 || len(tRunes) > len(lowerRunes) {
			continue
		}
		for i := 0; i <= len(lowerRunes)-len(tRunes); i++ {
			match := true
			for j := range tRunes {
				if lowerRunes[i+j] != tRunes[j] {
					match = false
					break
				}
			}
			if match {
				for j := range tRunes {
					hl[i+j] = true
				}
			}
		}
	}

	var out strings.Builder
	var seg strings.Builder
	curHL := false
	flush := func() {
		if seg.Len() == 0 {
			return
		}
		if curHL {
			out.WriteString(hlSt.Render(seg.String()))
		} else {
			out.WriteString(baseSt.Render(seg.String()))
		}
		seg.Reset()
	}
	for i, r := range runes {
		if seg.Len() > 0 && hl[i] != curHL {
			flush()
		}
		curHL = hl[i]
		seg.WriteRune(r)
	}
	flush()
	return out.String()
}

// singleLineCommandPreview collapses newlines to " ↵ " and truncates to maxW columns
// with lightweight shell syntax highlighting plus <param> and query match highlights.
func singleLineCommandPreview(cmd string, maxW int, active bool, hlTokens []string) string {
	normalized := strings.ReplaceAll(cmd, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")
	var flat strings.Builder
	for i, rl := range rawLines {
		if i > 0 {
			flat.WriteString(" ↵ ")
		}
		flat.WriteString(strings.TrimSpace(rl))
	}
	return renderShellSingleLine(flat.String(), maxW, active, hlTokens)
}

func (m Model) needsAutoDetail(s snippet.SnippetInfo, mainW int) bool {
	if m.showDetail {
		return true
	}
	if strings.Contains(s.Command, "\n") {
		return true
	}
	contentW := maxInt(16, mainW-4)
	cmdMaxW := maxInt(10, contentW-3)
	if runewidth.StringWidth(s.Command) > cmdMaxW {
		return true
	}
	if IsProjectSnippet(s) && !snippet.IsSnippetTrusted(s) {
		return true
	}
	if s.WorkDir != "" || len(s.Shell) > 0 || s.Output != "" {
		return true
	}
	return false
}

func (m Model) buildDetailLines(s snippet.SnippetInfo, contentW int) []string {
	if contentW < 16 {
		contentW = 16
	}
	var lines []string

	// Wrapped full command with "$ " prefix
	cmdTextW := maxInt(8, contentW-2)
	wrapped := hardWrapHighlightedCommand(s.Command, cmdTextW)
	cmdLines := strings.Split(wrapped, "\n")
	for i, cl := range cmdLines {
		if i == 0 {
			lines = append(lines, styleOk.Render("$")+" "+cl)
		} else {
			lines = append(lines, "  "+cl)
		}
	}

	// Compact metadata line
	var meta []string
	if IsProjectSnippet(s) {
		meta = append(meta, styleProjectBadge.Render("[.pet.toml]"))
		if !snippet.IsSnippetTrusted(s) {
			meta = append(meta, styleErr.Render("[untrusted · t]"))
		}
	}
	if s.WorkDir != "" {
		meta = append(meta, styleDim.Render("dir:"+truncateWidth(s.WorkDir, maxInt(10, contentW/3))))
	}
	if len(s.Shell) > 0 {
		meta = append(meta, styleDim.Render("shell:"+strings.Join(s.Shell, " ")))
	}
	if m.frecency != nil {
		if e := m.frecency.Entries[snippet.SnippetKey(s)]; e.Count > 0 {
			meta = append(meta, styleDim.Render(fmt.Sprintf("used %dx", e.Count)))
		}
	}
	if len(meta) > 0 {
		lines = append(lines, "  "+lipgloss.NewStyle().MaxWidth(contentW-2).Render(strings.Join(meta, "  ")))
	}

	// Parameters summary (compact single-line per param when showDetail)
	if m.showDetail {
		specs := dialog.ParseParams(s.Command)
		for _, sp := range specs {
			val := sp.DefaultValue
			if sp.DynamicCmd != "" {
				val = "$(" + sp.DynamicCmd + ")"
			} else if len(sp.MultiValues) > 0 {
				val = strings.Join(sp.MultiValues, " | ")
			}
			opt := ""
			if sp.Optional {
				opt = "?"
			}
			pLine := fmt.Sprintf("  · %s%s", sp.Name, opt)
			if val != "" {
				pLine += " = " + styleParamToken.Render(truncateWidth(val, maxInt(8, contentW-runewidth.StringWidth(pLine)-4)))
			}
			lines = append(lines, pLine)
		}
	}

	if s.Output != "" {
		outWrapped := hardWrapPlain(s.Output, maxInt(10, contentW-4))
		for i, ol := range strings.Split(outWrapped, "\n") {
			if i >= 2 && !m.showDetail {
				lines = append(lines, "  "+styleMuted.Render("… (Ctrl+P for full output)"))
				break
			}
			lines = append(lines, "  "+styleDim.Render(ol))
		}
	}

	return lines
}

// computeDetailHeight returns the total height (including top & bottom borders)
// reserved for the floating bottom Preview panel when auto-triggered or manually toggled.
func (m Model) computeDetailHeight(mainW, totalBodyH int) int {
	if len(m.filtered) == 0 || m.cursor < 0 || m.cursor >= len(m.filtered) {
		return 0
	}
	s := m.filtered[m.cursor]
	if !m.needsAutoDetail(s, mainW) {
		return 0
	}
	// Preview panel spans full inner width
	w := m.width
	if w < 72 {
		w = 72
	}
	lines := m.buildDetailLines(s, maxInt(20, w-6))
	maxContent := maxInt(2, (totalBodyH-6)/3)
	if maxContent > 4 && !m.showDetail {
		maxContent = 4
	}
	if m.showDetail {
		maxContent = maxInt(4, (totalBodyH-6)/2)
	}
	contentH := len(lines)
	if contentH > maxContent {
		contentH = maxContent
	}
	if contentH+2 >= totalBodyH-5 {
		contentH = maxInt(1, totalBodyH-7)
	}
	return contentH + 2 // +2 for top & bottom rounded border
}

func (m Model) renderMainColLines(mainW, innerH int) []string {
	contentW := mainW - 4 // panel border(2) + padding(2)
	if contentW < 16 {
		contentW = 16
	}

	wkH := 0
	var wkLines []string
	if m.whichKey != whichKeyNone {
		wkBox := m.renderWhichKeyBox(maxInt(20, contentW))
		wkLines = strings.Split(wkBox, "\n")
		wkH = len(wkLines)
	}

	listAvail := innerH - wkH
	if listAvail < 2 {
		listAvail = 2
	}

	var listLines []string
	hlTokens := ExtractHighlightTokens(m.searchInput.Value())
	if len(hlTokens) == 0 && m.findQuery != "" && m.findPane == focusList {
		hlTokens = ExtractHighlightTokens(m.findQuery)
	}
	if len(m.filtered) == 0 {
		listLines = append(listLines,
			" "+styleDim.Render("No snippets in this view."),
			" "+styleMuted.Render("Press 'a' to add one or Esc to clear filter."),
		)
	} else {
		usedLines := 0
		for i := m.scroll; i < len(m.filtered); i++ {
			// Add 1 blank breathing line between cards
			if i > m.scroll {
				if usedLines+3 > listAvail {
					break
				}
				listLines = append(listLines, "")
				usedLines++
			} else if usedLines+2 > listAvail {
				break
			}

			s := m.filtered[i]
			_, isSel := m.selected[snippet.SnippetKey(s)]
			isCur := i == m.cursor

			// Build right-aligned compact tags string
			tags := snippetVisibleTags(s)
			maxTagsW := contentW * 36 / 100
			if maxTagsW < 10 {
				maxTagsW = 10
			}
			var tagPlainParts []string
			tagsW := 0
			for ti, t := range tags {
				sepW := 0
				if len(tagPlainParts) > 0 {
					sepW = 2
				}
				moreReserve := 0
				if ti < len(tags)-1 {
					moreReserve = len(fmt.Sprintf(" +%d", len(tags)-ti-1))
				}
				tw := runewidth.StringWidth(t)
				if tagsW+sepW+tw+moreReserve <= maxTagsW {
					tagPlainParts = append(tagPlainParts, t)
					tagsW += sepW + tw
				} else {
					break
				}
			}
			extraTags := len(tags) - len(tagPlainParts)
			moreStr := ""
			if extraTags > 0 && len(tagPlainParts) > 0 {
				moreStr = fmt.Sprintf(" +%d", extraTags)
				tagsW += runewidth.StringWidth(moreStr)
			}

			// Line 1: [bar][proj][space] Description ....... tags [1 right pad]
			descBudget := contentW - 4
			if tagsW > 0 {
				descBudget -= tagsW + 2
			}
			if descBudget < 8 {
				descBudget = 8
				tagPlainParts = nil
				moreStr = ""
				tagsW = 0
			}
			descStr := truncateWidth(s.Description, descBudget)
			descW := runewidth.StringWidth(descStr)

			projChar := " "
			if IsProjectSnippet(s) {
				projChar = "*"
			}

			if isCur {
				barSt := styleCursorBarInactive
				descSt := styleCursorDescInactive
				if m.focus == focusList {
					barSt = styleCursorBarActive
					descSt = styleCursorDescActive
				}
				leadChar := "▌"
				if isSel {
					leadChar = "▎"
					barSt = lipgloss.NewStyle().Foreground(activeTheme.Green).Background(activeTheme.Surface0).Bold(true)
				}
				projStyled := styleCursorSpaceOnRow.Render(projChar)
				if IsProjectSnippet(s) {
					projStyled = lipgloss.NewStyle().Foreground(activeTheme.Peach).Background(activeTheme.Surface0).Bold(true).Render("*")
				}
				pad := contentW - 4 - descW - tagsW
				if pad < 0 {
					pad = 0
				}
				var line1 strings.Builder
				line1.WriteString(barSt.Render(leadChar))
				line1.WriteString(projStyled)
				line1.WriteString(styleCursorSpaceOnRow.Render(" "))
				line1.WriteString(renderHighlightedText(descStr, hlTokens, descSt, styleMatchHLOnCur))
				if pad > 0 {
					line1.WriteString(styleCursorSpaceOnRow.Render(strings.Repeat(" ", pad)))
				}
				for pi, tp := range tagPlainParts {
					if pi > 0 {
						line1.WriteString(styleCursorSpaceOnRow.Render("  "))
					}
					line1.WriteString(styleCursorTagOnRow.Render(tp))
				}
				if moreStr != "" {
					line1.WriteString(styleCatActiveCount.Render(moreStr))
				}
				line1.WriteString(styleCursorSpaceOnRow.Render(" "))
				listLines = append(listLines, line1.String())
				usedLines++

				// Line 2 (FULL-CARD HIGHLIGHT): continuous left bar + syntax-highlighted command on Surface0!
				cmdBudget := maxInt(8, contentW-4)
				flatCmd := flattenSingleLineCmd(s.Command)
				cmdRendered, cmdW := renderShellSingleLineWithBg(flatCmd, cmdBudget, true, hlTokens, activeTheme.Surface0)
				cmdPad := contentW - 3 - cmdW
				if cmdPad < 0 {
					cmdPad = 0
				}
				var line2 strings.Builder
				line2.WriteString(barSt.Render(leadChar))
				line2.WriteString(styleCursorSpaceOnRow.Render("  "))
				line2.WriteString(cmdRendered)
				if cmdPad > 0 {
					line2.WriteString(styleCursorSpaceOnRow.Render(strings.Repeat(" ", cmdPad)))
				}
				listLines = append(listLines, line2.String())
				usedLines++
			} else {
				lead := " "
				if isSel {
					lead = styleSelectMark.Render("▎")
				}
				projStyled := projChar
				if IsProjectSnippet(s) {
					projStyled = styleProjectBadge.Render("*")
				}
				var descRendered string
				if m.findQuery != "" && m.findPane == focusList && SnippetMatchesQuery(s, m.findQuery) {
					descRendered = styleFindMatch.Render(descStr)
				} else {
					descRendered = renderHighlightedText(descStr, hlTokens, styleDescNormal, styleMatchHL)
				}
				pad := contentW - 4 - descW - tagsW
				if pad < 1 {
					pad = 1
				}
				var line1 strings.Builder
				line1.WriteString(lead + projStyled + " " + descRendered)
				if len(tagPlainParts) > 0 {
					line1.WriteString(strings.Repeat(" ", pad))
					for pi, tp := range tagPlainParts {
						if pi > 0 {
							line1.WriteString("  ")
						}
						line1.WriteString(styleTag.Render(tp))
					}
					if moreStr != "" {
						line1.WriteString(styleMuted.Render(moreStr))
					}
				}
				listLines = append(listLines, line1.String())
				usedLines++

				cmdPrefix := "   "
				if isSel {
					cmdPrefix = styleSelectMark.Render("▎") + "  "
				}
				cmdPreview := singleLineCommandPreview(s.Command, maxInt(8, contentW-4), false, hlTokens)
				listLines = append(listLines, cmdPrefix+cmdPreview)
				usedLines++
			}
		}
	}

	// Pad list area up to listAvail so Which-key sits anchored neatly at the bottom
	for len(listLines) < listAvail {
		listLines = append(listLines, "")
	}
	if len(listLines) > listAvail {
		listLines = listLines[:listAvail]
	}

	if wkH > 0 {
		listLines = append(listLines, wkLines...)
	}
	return listLines
}

func flattenSingleLineCmd(cmd string) string {
	normalized := strings.ReplaceAll(cmd, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")
	var flat strings.Builder
	for i, rl := range rawLines {
		if i > 0 {
			flat.WriteString(" ↵ ")
		}
		flat.WriteString(strings.TrimSpace(rl))
	}
	return flat.String()
}

func (m Model) renderWhichKeyBox(maxW int) string {
	item := func(k, d string) string {
		return styleWhichCand.Render(k) + styleWhichSep.Render(" → ") + styleWhichDesc.Render(d)
	}
	var lines []string
	if m.whichKey == whichKeyGoto {
		lines = []string{
			styleWhichCand.Render("Goto (g)"),
			item("g", "top") + styleWhichBg.Render("     ") + item("a", "All snippets"),
			item("p", "Project") + styleWhichBg.Render("  ") + item("r", "Recent"),
			item("t", "Tags") + styleWhichBg.Render("     ") + item("i", "Stats"),
			item("?", "Help"),
		}
	} else if m.whichKey == whichKeySort {
		lines = []string{
			styleWhichCand.Render("Sort by (s)"),
			item("f", "Frecency") + styleWhichBg.Render("   ") + item("d", "Description"),
			item("c", "Command") + styleWhichBg.Render("    ") + item("r", "Recency"),
		}
	}
	wkW := minInt(maxInt(28, maxW-4), 46)
	return styleWhichKey.Width(wkW).MaxWidth(maxW).Render(strings.Join(lines, "\n"))
}

func (m Model) renderParamsView(width, height int) string {
	cardW := minInt(width-4, 84)
	if cardW < 40 {
		cardW = maxInt(28, width-2)
	}
	innerW := maxInt(24, cardW-6)
	var b strings.Builder

	actLabel := "Insert to Prompt"
	switch m.paramAction {
	case ActionExec:
		actLabel = "Execute"
	case ActionClip:
		actLabel = "Yank to Clipboard"
	}
	titleDesc := m.paramTarget.Description
	if len(m.paramTargets) > 1 {
		titleDesc = fmt.Sprintf("%d selected snippets", len(m.paramTargets))
	}
	b.WriteString(styleLabel.Render(fmt.Sprintf("Parameters (%s) — %s", actLabel, truncateWidth(titleDesc, maxInt(12, innerW-26)))) + "\n\n")

	preview := m.previewParamCommand()
	b.WriteString(styleDim.Render("Live Command Preview") + "\n")
	b.WriteString(styleCommandBox.Width(innerW).MaxWidth(innerW).Render(hardWrapPlain(preview, maxInt(10, innerW-2))) + "\n\n")

	for i, f := range m.paramFields {
		label := f.spec.Name
		if f.spec.Optional {
			label += " (optional)"
		}
		if f.loading {
			label += "  [loading...]"
		} else if f.untrustedSkipped {
			label += "  [untrusted: skipped]"
		} else if len(f.candidates) > 1 {
			label += fmt.Sprintf("  [↑/↓ %d/%d]", f.candIdx+1, len(f.candidates))
		}
		if i == m.paramFocus {
			b.WriteString(styleLabel.Render("▸ "+label) + "\n")
		} else {
			b.WriteString(styleDim.Render("  "+label) + "\n")
		}
		b.WriteString("  " + f.input.View() + "\n\n")
	}
	b.WriteString(styleMuted.Render("Tab: next · ↑/↓: candidate · Enter: confirm · Esc: cancel"))

	card := styleModal.Width(cardW - 2).MaxWidth(width).MaxHeight(height).Render(b.String())
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, card)
}

func (m Model) renderDeleteView(width, height int) string {
	cardW := minInt(width-6, 62)
	if cardW < 36 {
		cardW = maxInt(28, width-2)
	}
	innerW := maxInt(20, cardW-6)
	var b strings.Builder
	b.WriteString(styleErr.Render(fmt.Sprintf("Confirm Delete (%d snippet(s))", len(m.deleteTargets))) + "\n\n")
	for i, s := range m.deleteTargets {
		if i >= 6 {
			b.WriteString(styleDim.Render(fmt.Sprintf("  … and %d more\n", len(m.deleteTargets)-i)))
			break
		}
		fname := "(" + filepath.Base(s.Filename) + ")"
		descMax := maxInt(10, innerW-len(fname)-6)
		b.WriteString(fmt.Sprintf("  · %s  %s\n", styleDescNormal.Render(truncateWidth(s.Description, descMax)), styleDim.Render(fname)))
	}
	b.WriteString("\n" + styleDim.Render("Press [y/Enter] to delete, or [n/Esc] to cancel."))
	card := styleModal.Width(cardW - 2).MaxWidth(width).MaxHeight(height).Render(b.String())
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, card)
}

func (m Model) renderEditErrorView(width, height int) string {
	cardW := minInt(width-4, 78)
	if cardW < 38 {
		cardW = maxInt(28, width-2)
	}
	innerW := maxInt(22, cardW-6)
	var b strings.Builder
	title := "Invalid Edited TOML"
	if m.editRetry != nil && m.editRetry.isNew {
		title = "Invalid New Snippet TOML"
	}
	b.WriteString(styleErr.Render(title) + "\n\n")
	if m.editRetry != nil {
		if !m.editRetry.isNew && m.editRetry.orig.Description != "" {
			b.WriteString(styleDim.Render("Snippet: ") + styleLabel.Render(truncateWidth(m.editRetry.orig.Description, maxInt(10, innerW-10))) + "\n")
		}
		b.WriteString(styleDim.Render("Temp file: ") + styleDim.Render(truncateWidth(m.editRetry.tmpPath, maxInt(10, innerW-12))) + "\n\n")
		b.WriteString(styleErr.Render(hardWrapPlain(m.editRetry.errMsg, innerW)) + "\n\n")
	}
	b.WriteString(styleDescNormal.Render("Original snippet file was NOT modified.") + "\n")
	b.WriteString(styleDim.Render("Press [e/Enter] to reopen in editor and fix, or [Esc/q] to discard."))
	card := styleModal.Width(cardW - 2).MaxWidth(width).MaxHeight(height).Render(b.String())
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, card)
}

func (m Model) renderHelpView(width, height int) string {
	type helpRow struct {
		key  string
		act  string
		desc string
	}
	rows := []helpRow{
		{"Enter", "Insert", "Put command on prompt (works in Filter mode)"},
		{"x / Ctrl+X", "Execute", "Run in parent shell & record history"},
		{"y / Ctrl+Y", "Copy", "Copy expanded command to clipboard"},
		{"f / #tag", "Filter", "Search desc, tag, cmd (#tag limits tag)"},
		{"/  ?  n  N", "Find", "Jump forward/backward without hiding rows"},
		{"h / l", "Pane / Edit", "Switch pane; l in main edits snippet in Vim"},
		{"a / e / d", "New/File/Del", "a: new in Vim · e: full file · d: delete"},
		{"Space / v", "Multi-select", "Batch insert, execute, copy, or delete"},
		{"Ctrl+P", "Detail", "Toggle bottom detail strip"},
		{"J / K", "Scroll", "Scroll bottom detail strip down / up"},
		{"g / s", "Goto / Sort", "Open Which-key Goto or Sort menu"},
		{"g i / F2", "Stats", "Open usage & library statistics dashboard"},
		{"t / p", "Trust / Prev", "t: trust .pet.toml · p: re-run last command"},
		{"Esc / q", "Back / Quit", "FLT -> NOR -> clear filter -> clear find -> quit"},
	}

	const marginX = 2
	innerW := maxInt(36, width-marginX*2)
	padL := strings.Repeat(" ", marginX)

	titlePlain := "Keybindings Help"
	titleLine := padL + lipgloss.NewStyle().Foreground(activeTheme.Text).Bold(true).Render(titlePlain) +
		"   " + styleDim.Render("Esc / q / F1 to close")
	tw := runewidth.StringWidth(titlePlain)
	ruleLine := padL + lipgloss.NewStyle().Foreground(activeTheme.Blue).Render(strings.Repeat("━", tw)) +
		lipgloss.NewStyle().Foreground(activeTheme.Surface1).Render(strings.Repeat("─", maxInt(0, innerW-tw)))

	contentH := maxInt(4, height-4)
	var bodyLines []string

	if innerW >= 96 {
		// Two-column crisp cheat sheet on wide terminals
		const colGap = 4
		colW := (innerW - colGap) / 2
		half := (len(rows) + 1) / 2
		spacer := strings.Repeat(" ", colGap)
		renderItem := func(r helpRow, w int) string {
			kCol := styleHelpKey.Render(runewidth.FillRight(r.key, 11))
			aCol := styleHelpRun.Render(runewidth.FillRight(r.act, 12))
			dMax := maxInt(10, w-26)
			dCol := styleHelpDesc.Render(truncateWidth(r.desc, dMax))
			return kCol + " " + aCol + " " + dCol
		}
		for i := 0; i < half && len(bodyLines) < contentH; i++ {
			left := renderItem(rows[i], colW)
			right := ""
			if i+half < len(rows) {
				right = renderItem(rows[i+half], colW)
			}
			bodyLines = append(bodyLines, padOrTrimLine(left, colW)+spacer+lipgloss.NewStyle().MaxWidth(colW).Render(right))
		}
	} else {
		for i, r := range rows {
			if i >= contentH {
				break
			}
			kCol := styleHelpKey.Render(runewidth.FillRight(r.key, 11))
			aCol := styleHelpRun.Render(runewidth.FillRight(r.act, 13))
			dMax := maxInt(12, innerW-27)
			dCol := styleHelpDesc.Render(truncateWidth(r.desc, dMax))
			bodyLines = append(bodyLines, kCol+"  "+aCol+"  "+dCol)
		}
	}

	out := make([]string, 0, height)
	out = append(out, lipgloss.NewStyle().MaxWidth(width).Render(titleLine))
	out = append(out, lipgloss.NewStyle().MaxWidth(width).Render(ruleLine))
	out = append(out, "")
	for i := 0; i < len(bodyLines) && i < contentH; i++ {
		out = append(out, lipgloss.NewStyle().MaxWidth(width).Render(padL+bodyLines[i]))
	}
	for len(out) < height-1 {
		out = append(out, "")
	}
	tip := padL + styleMuted.Render(truncateWidth("Tip: Run `p <query>` to filter on launch, `p save` for last command, or `p stats` for dashboard.", innerW))
	out = append(out, lipgloss.NewStyle().MaxWidth(width).Render(tip))
	return strings.Join(out, "\n")
}

func (m Model) renderStatusBar(width int) string {
	var modePill string
	switch {
	case m.mode == modeParams:
		modePill = renderPill("PRM", activeTheme.Base, activeTheme.Teal, true)
	case m.mode == modeConfirmDelete:
		modePill = renderPill("DEL", activeTheme.Base, activeTheme.Red, true)
	case m.mode == modeEditError:
		modePill = renderPill("ERR", activeTheme.Base, activeTheme.Red, true)
	case m.mode == modeHelp:
		modePill = renderPill("HLP", activeTheme.Base, activeTheme.Blue, true)
	case m.mode == modeStats:
		modePill = renderPill("STS", activeTheme.Base, activeTheme.Pink, true)
	case m.finding:
		modePill = renderPill("FND", activeTheme.Base, activeTheme.Yellow, true)
	case m.searching || m.catSearching:
		modePill = renderPill("FLT", activeTheme.Base, activeTheme.Teal, true)
	case len(m.selected) > 0:
		modePill = renderPill(fmt.Sprintf("SEL %d", len(m.selected)), activeTheme.Base, activeTheme.Green, true)
	default:
		modePill = renderPill("NOR", activeTheme.Base, activeTheme.Blue, true)
	}

	posStr := "0/0"
	if len(m.filtered) > 0 {
		posStr = fmt.Sprintf("%d/%d", m.cursor+1, len(m.filtered))
	}

	var midInfo string
	if m.statusMsg != "" {
		if m.statusErr {
			midInfo = styleErr.Render(m.statusMsg)
		} else {
			midInfo = styleOk.Render(m.statusMsg)
		}
	} else if len(m.filtered) > 0 && m.filtered[m.cursor].Filename != "" {
		midInfo = styleDim.Render(filepath.Base(m.filtered[m.cursor].Filename))
	} else {
		midInfo = styleDim.Render("snippet.toml")
	}

	hintStr := "Enter put · x run · l edit · a new · F1 help"
	if m.searching {
		hintStr = "Enter put · ^X run · ^Y copy · Esc NOR · F1 help"
	} else if m.mode == modeStats {
		hintStr = "Tab view · j/k move · Enter jump · Esc close"
	} else if m.mode == modeHelp {
		hintStr = "Esc / F1 close"
	}

	left := " " + modePill + "  " + midInfo
	posStyled := styleDim.Render(posStr)
	right := styleMuted.Render(hintStr) + "  " + posStyled + " "

	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 2 {
		right = styleMuted.Render("Enter put · F1 help") + "  " + posStyled + " "
		gap = width - lipgloss.Width(left) - lipgloss.Width(right)
	}
	if gap < 1 {
		right = posStyled + " "
		availMid := width - lipgloss.Width(" "+modePill+"  ") - lipgloss.Width(right) - 2
		if availMid < 4 {
			availMid = 4
		}
		if m.statusMsg != "" {
			if m.statusErr {
				midInfo = styleErr.Render(truncateWidth(m.statusMsg, availMid))
			} else {
				midInfo = styleOk.Render(truncateWidth(m.statusMsg, availMid))
			}
		} else {
			midInfo = ""
		}
		left = " " + modePill + "  " + midInfo
		gap = maxInt(1, width-lipgloss.Width(left)-lipgloss.Width(right))
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(left + strings.Repeat(" ", gap) + right)
}

type cmdSpan struct {
	text string
	kind shellTokKind
}

// hardWrapHighlightedCommand wraps a command string to maxW terminal columns,
// preserving shell syntax + <param> highlighting and hard-breaking arbitrarily long
// unbroken tokens (URLs, paths, flags, CJK) so detail views never overflow.
func hardWrapHighlightedCommand(cmd string, maxW int) string {
	if maxW < 4 {
		maxW = 4
	}
	cmd = strings.ReplaceAll(cmd, "\r\n", "\n")
	rawLines := strings.Split(cmd, "\n")
	var outLines []string

	for _, rawLine := range rawLines {
		if rawLine == "" {
			outLines = append(outLines, "")
			continue
		}
		kinds := classifyShellBytes(rawLine, nil)
		// Group consecutive bytes of identical kind, splitting spaces as separate tokens for word wrapping.
		var tokens []cmdSpan
		i := 0
		for i < len(rawLine) {
			if rawLine[i] == ' ' {
				tokens = append(tokens, cmdSpan{text: " ", kind: tokPlain})
				i++
				continue
			}
			k := kinds[i]
			start := i
			for i < len(rawLine) && rawLine[i] != ' ' && kinds[i] == k {
				i++
			}
			tokens = append(tokens, cmdSpan{text: rawLine[start:i], kind: k})
		}

		var curLine strings.Builder
		col := 0
		flushLine := func() {
			outLines = append(outLines, curLine.String())
			curLine.Reset()
			col = 0
		}

		renderTok := func(s string, k shellTokKind) string {
			if k == tokPlain {
				return s
			}
			return styleForShellTok(k, true, true).Render(s)
		}

		for _, tok := range tokens {
			tokW := runewidth.StringWidth(tok.text)
			if col == 0 && tok.text == " " {
				continue
			}
			if col > 0 && col+tokW > maxW && tokW <= maxW {
				flushLine()
				if tok.text == " " {
					continue
				}
			}
			if col+tokW <= maxW {
				curLine.WriteString(renderTok(tok.text, tok.kind))
				col += tokW
				continue
			}

			var chunk strings.Builder
			flushChunk := func() {
				if chunk.Len() == 0 {
					return
				}
				curLine.WriteString(renderTok(chunk.String(), tok.kind))
				chunk.Reset()
			}
			for _, r := range tok.text {
				rw := runewidth.RuneWidth(r)
				if rw == 0 {
					rw = 1
				}
				if col+rw > maxW && col > 0 {
					flushChunk()
					flushLine()
				}
				chunk.WriteRune(r)
				col += rw
			}
			flushChunk()
		}
		if curLine.Len() > 0 || len(tokens) == 0 {
			flushLine()
		}
	}
	return strings.Join(outLines, "\n")
}

// hardWrapPlain wraps plain text to maxW display columns, breaking long
// unbroken tokens (URLs, paths, CJK) so lines never exceed maxW.
func hardWrapPlain(s string, maxW int) string {
	if maxW < 4 {
		maxW = 4
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	rawLines := strings.Split(s, "\n")
	var outLines []string

	for _, rawLine := range rawLines {
		if runewidth.StringWidth(rawLine) <= maxW {
			outLines = append(outLines, rawLine)
			continue
		}
		var cur strings.Builder
		col := 0
		words := strings.Split(rawLine, " ")
		for wi, w := range words {
			wW := runewidth.StringWidth(w)
			if wi > 0 {
				if col+1+wW <= maxW {
					cur.WriteByte(' ')
					col++
				} else if col > 0 {
					outLines = append(outLines, cur.String())
					cur.Reset()
					col = 0
				}
			}
			if col+wW <= maxW {
				cur.WriteString(w)
				col += wW
				continue
			}
			for _, r := range w {
				rw := runewidth.RuneWidth(r)
				if rw == 0 {
					rw = 1
				}
				if col+rw > maxW && col > 0 {
					outLines = append(outLines, cur.String())
					cur.Reset()
					col = 0
				}
				cur.WriteRune(r)
				col += rw
			}
		}
		outLines = append(outLines, cur.String())
	}
	return strings.Join(outLines, "\n")
}

func truncateWidth(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if runewidth.StringWidth(s) <= maxW {
		return s
	}
	if maxW == 1 {
		return "…"
	}
	return runewidth.Truncate(s, maxW, "…")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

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

// Catppuccin Mocha palette synced directly with ~/.config/yazi/theme.toml
// Transparent overall background (no fill on empty areas) matching [app] overall = { bg = "reset" }.
const (
	colBase     = lipgloss.Color("#1e1e2e")
	colSurface0 = lipgloss.Color("#313244")
	colSurface1 = lipgloss.Color("#45475a")
	colSurface2 = lipgloss.Color("#585b70")
	colOverlay1 = lipgloss.Color("#7f849c")
	colOverlay2 = lipgloss.Color("#9399b2")
	colSubtext0 = lipgloss.Color("#a6adc8")
	colText     = lipgloss.Color("#cdd6f4")

	colBlue     = lipgloss.Color("#89b4fa") // [mode] normal_main, [indicator] current, [input] border
	colTeal     = lipgloss.Color("#94e2d5") // [mgr] cwd, [which] cand, [notify] title_info
	colGreen    = lipgloss.Color("#a6e3a1") // [mode] select_main, [mgr] marker_copied, exec
	colPink     = lipgloss.Color("#f5c2e7") // [mgr] find_position, [pick] active, [which] desc
	colYellow   = lipgloss.Color("#f9e2af") // [mgr] find_keyword, [notify] title_warn
	colPeach    = lipgloss.Color("#fab387") // project accent
	colRed      = lipgloss.Color("#f38ba8") // [notify] title_error, [mgr] marker_cut
)

var (
	styleTopPath = lipgloss.NewStyle().
			Bold(true).
			Foreground(colTeal)

	styleTopMeta = lipgloss.NewStyle().
			Foreground(colOverlay2)

	styleDivider = lipgloss.NewStyle().
			Foreground(colSurface2)

	styleModal = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBlue).
			Padding(1, 2)

	// Cursor row styles: subtle Surface0 highlight + left accent bar (no glaring neon solid block)
	styleCursorBarActive = lipgloss.NewStyle().
				Foreground(colBlue).
				Background(colSurface0).
				Bold(true)

	styleCursorBarInactive = lipgloss.NewStyle().
				Foreground(colSurface2).
				Background(colSurface0)

	styleCursorDescActive = lipgloss.NewStyle().
				Bold(true).
				Foreground(colText).
				Background(colSurface0)

	styleCursorDescInactive = lipgloss.NewStyle().
				Foreground(colSubtext0).
				Background(colSurface0)

	styleCursorTagOnRow = lipgloss.NewStyle().
				Italic(true).
				Foreground(colPink).
				Background(colSurface0)

	styleCursorSpaceOnRow = lipgloss.NewStyle().
				Background(colSurface0)

	// Left-column category styles
	styleCatNormal = lipgloss.NewStyle().
			Foreground(colText)

	styleCatCount = lipgloss.NewStyle().
			Foreground(colOverlay1)

	styleCatActiveBar = lipgloss.NewStyle().
				Foreground(colBlue).
				Background(colSurface0).
				Bold(true)

	styleCatActiveTagBar = lipgloss.NewStyle().
				Foreground(colPink).
				Background(colSurface0).
				Bold(true)

	styleCatActiveText = lipgloss.NewStyle().
				Bold(true).
				Foreground(colText).
				Background(colSurface0)

	styleCatActiveTagText = lipgloss.NewStyle().
				Bold(true).
				Italic(true).
				Foreground(colPink).
				Background(colSurface0)

	styleCatActiveCount = lipgloss.NewStyle().
				Foreground(colSubtext0).
				Background(colSurface0)

	// Non-cursor row styles
	styleDescNormal = lipgloss.NewStyle().
			Foreground(colText)

	styleCmdDim = lipgloss.NewStyle().
			Foreground(colOverlay1)

	styleCmdActive = lipgloss.NewStyle().
			Foreground(colSubtext0)

	styleSelectMark = lipgloss.NewStyle().
			Bold(true).
			Foreground(colGreen)

	styleTag = lipgloss.NewStyle().
			Foreground(colPink).
			Italic(true)

	styleFindMatch = lipgloss.NewStyle().
			Foreground(colYellow).
			Italic(true).
			Underline(true)

	styleParamToken = lipgloss.NewStyle().
			Bold(true).
			Foreground(colYellow)

	styleProjectBadge = lipgloss.NewStyle().
				Foreground(colPeach).
				Bold(true)

	styleDim = lipgloss.NewStyle().
			Foreground(colOverlay2)

	styleMuted = lipgloss.NewStyle().
			Foreground(colSurface2)

	styleLabel = lipgloss.NewStyle().
			Bold(true).
			Foreground(colBlue)

	stylePromptActive = lipgloss.NewStyle().
				Bold(true).
				Foreground(colBlue)

	stylePromptTag = lipgloss.NewStyle().
			Bold(true).
			Foreground(colPink)

	stylePromptFind = lipgloss.NewStyle().
			Bold(true).
			Italic(true).
			Foreground(colYellow)

	styleCommandBox = lipgloss.NewStyle().
			Foreground(colText).
			Background(colSurface0).
			Padding(0, 1)

	// Yazi-style rounded pill status bar ([status] sep_left/sep_right =  / )
	styleModeNor = lipgloss.NewStyle().Bold(true).Foreground(colBase).Background(colBlue)
	styleModeFlt = lipgloss.NewStyle().Bold(true).Foreground(colBase).Background(colTeal)
	styleModeSel = lipgloss.NewStyle().Bold(true).Foreground(colBase).Background(colGreen)
	styleModeFnd = lipgloss.NewStyle().Bold(true).Foreground(colBase).Background(colYellow)
	styleModeErr = lipgloss.NewStyle().Bold(true).Foreground(colBase).Background(colRed)

	styleStatusAlt = lipgloss.NewStyle().
			Foreground(colText).
			Background(colSurface0)

	styleWhichKey = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBlue).
			Background(colSurface0).
			Padding(0, 1)

	styleWhichCand = lipgloss.NewStyle().
			Bold(true).
			Foreground(colTeal).
			Background(colSurface0)

	styleWhichSep = lipgloss.NewStyle().
			Foreground(colSurface2).
			Background(colSurface0)

	styleWhichDesc = lipgloss.NewStyle().
			Foreground(colPink).
			Background(colSurface0)

	styleWhichBg = lipgloss.NewStyle().
			Background(colSurface0)

	styleErr = lipgloss.NewStyle().
			Foreground(colRed).
			Bold(true)

	styleOk = lipgloss.NewStyle().
		Foreground(colGreen).
		Bold(true)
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
		}
		return lipgloss.JoinVertical(lipgloss.Left, topBar, body, statusBar)
	}

	header := m.renderHeaderBar(w)
	inputBar := m.renderTopInputBar(w)
	leftW, mainW := computeTwoColumnWidths(w)
	topRule := styleDivider.Render(strings.Repeat("─", leftW) + "┬" + strings.Repeat("─", mainW))
	bodyH := m.bodyHeight()
	body := m.renderTwoColumns(leftW, mainW, bodyH)
	botRule := styleDivider.Render(strings.Repeat("─", leftW) + "┴" + strings.Repeat("─", mainW))
	statusBar := m.renderStatusBar(w)

	return lipgloss.JoinVertical(lipgloss.Left, header, inputBar, topRule, body, botRule, statusBar)
}

func computeTwoColumnWidths(width int) (leftW, mainW int) {
	// Borderless 2-column split: leftW + 1 (vertical '│') + mainW == width
	leftW = width * 21 / 100
	if leftW < 18 {
		leftW = 18
	}
	if leftW > 28 {
		leftW = 28
	}
	mainW = width - leftW - 1
	if mainW < 40 {
		mainW = 40
		leftW = maxInt(14, width-mainW-1)
	}
	return leftW, mainW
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
		right = lipgloss.NewStyle().Foreground(colPink).Italic(true).Render(prefix+truncateWidth(m.findQuery, 18)) +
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

func (m Model) renderTopInputBar(width int) string {
	var left string
	var right string

	switch {
	case m.finding:
		p := " / "
		if m.findBackward {
			p = " ? "
		}
		left = stylePromptFind.Render(p) + m.findInput.View()
		right = styleTopMeta.Render("Enter:jump  Esc:done ")
	case m.catSearching:
		left = stylePromptTag.Render(" ❯ tag: ") + m.catSearchInput.View()
		right = styleTopMeta.Render(fmt.Sprintf("%d tags  Esc:clear ", len(m.categories)))
	case m.searching:
		left = stylePromptActive.Render(" ❯ ") + m.searchInput.View()
		right = styleTopMeta.Render(fmt.Sprintf("%d/%d ", len(m.filtered), len(m.allSnippets)))
	case m.searchInput.Value() != "":
		left = stylePromptActive.Render(" ❯ ") + styleDescNormal.Render(truncateWidth(m.searchInput.Value(), maxInt(10, width-28)))
		right = styleTopMeta.Render(fmt.Sprintf("%d/%d  Esc:clear ", len(m.filtered), len(m.allSnippets)))
	default:
		left = styleMuted.Render(" ❯ press f to filter, / to find")
		right = styleTopMeta.Render(fmt.Sprintf("%d snippets ", len(m.filtered)))
	}

	maxLeft := width - lipgloss.Width(right) - 1
	if maxLeft < 10 {
		maxLeft = 10
	}
	left = lipgloss.NewStyle().MaxWidth(maxLeft).Render(left)
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(left + strings.Repeat(" ", gap) + right)
}

func (m Model) renderTwoColumns(leftW, mainW, bodyH int) string {
	leftLines := m.renderCategoriesLines(leftW, bodyH)
	mainLines := m.renderMainColLines(mainW, bodyH)

	// Pad both sides to exact bodyH lines
	for len(leftLines) < bodyH {
		leftLines = append(leftLines, strings.Repeat(" ", leftW))
	}
	for len(mainLines) < bodyH {
		mainLines = append(mainLines, "")
	}

	divChar := styleDivider.Render("│")
	joined := make([]string, bodyH)
	for i := 0; i < bodyH; i++ {
		lCell := padOrTrimLine(leftLines[i], leftW)
		mCell := lipgloss.NewStyle().MaxWidth(mainW).Render(mainLines[i])
		// Connect horizontal detail divider cleanly with a '├' tee when detail strip starts
		sep := divChar
		if strings.HasPrefix(mainLines[i], detailTeeMarker) {
			sep = styleDivider.Render("├")
			mCell = lipgloss.NewStyle().MaxWidth(mainW).Render(strings.TrimPrefix(mainLines[i], detailTeeMarker))
		}
		joined[i] = lCell + sep + mCell
	}
	return strings.Join(joined, "\n")
}

const detailTeeMarker = "\x00TEE\x00"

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
	contentW := colW - 2 // 1 space left + 1 space right
	if contentW < 10 {
		contentW = 10
	}

	if len(m.categories) == 0 {
		return []string{" " + styleDim.Render(truncateWidth("No matching tags", contentW)) + " "}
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
			lines = append(lines, " "+styleMuted.Render(strings.Repeat("─", contentW))+" ")
		}

		lbl := c.Label()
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
			lines = append(lines, " "+row+" ")
		} else if c.Kind == CategoryTag {
			lblStr := styleTag.Render(lbl)
			if m.findQuery != "" && m.findPane == focusCategories && CategoryMatchesQuery(c, m.findQuery) {
				lblStr = styleFindMatch.Render(lbl)
			}
			lines = append(lines, "   "+lblStr+strings.Repeat(" ", pad)+styleCatCount.Render(cnt)+" ")
		} else {
			lines = append(lines, "   "+styleCatNormal.Render(lbl)+strings.Repeat(" ", pad)+styleCatCount.Render(cnt)+" ")
		}
	}
	if len(lines) > bodyH {
		lines = lines[:bodyH]
	}
	return lines
}

// singleLineCommandPreview collapses newlines to " ↵ " and truncates to maxW columns
// while highlighting parsed <param> tokens in Catppuccin Yellow.
func singleLineCommandPreview(cmd string, maxW int, active bool) string {
	if maxW < 6 {
		maxW = 6
	}
	baseSt := styleCmdDim
	if active {
		baseSt = styleCmdActive
	}

	normalized := strings.ReplaceAll(cmd, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")
	// Build a single-line string joining multiline scripts with " ↵ "
	var flat strings.Builder
	for i, rl := range rawLines {
		if i > 0 {
			flat.WriteString(" ↵ ")
		}
		flat.WriteString(strings.TrimSpace(rl))
	}
	flatStr := flat.String()

	// Find param ranges on flatStr and emit truncated highlighted runes up to maxW
	ranges := dialog.ScanParamRanges(flatStr)
	inParam := make([]bool, len(flatStr))
	for _, r := range ranges {
		for idx := r[0]; idx < r[1] && idx < len(inParam); idx++ {
			inParam[idx] = true
		}
	}

	truncated := runewidth.StringWidth(flatStr) > maxW
	limitW := maxW
	if truncated {
		limitW = maxW - 1 // leave 1 col for "…"
	}

	var out strings.Builder
	var seg strings.Builder
	segIsParam := false
	usedW := 0

	flushSeg := func() {
		if seg.Len() == 0 {
			return
		}
		if segIsParam {
			out.WriteString(styleParamToken.Render(seg.String()))
		} else {
			out.WriteString(baseSt.Render(seg.String()))
		}
		seg.Reset()
	}

	for byteIdx, r := range flatStr {
		rw := runewidth.RuneWidth(r)
		if rw == 0 {
			rw = 1
		}
		if usedW+rw > limitW {
			break
		}
		isP := byteIdx < len(inParam) && inParam[byteIdx]
		if seg.Len() > 0 && isP != segIsParam {
			flushSeg()
		}
		segIsParam = isP
		seg.WriteRune(r)
		usedW += rw
	}
	flushSeg()
	if truncated {
		out.WriteString(styleMuted.Render("…"))
	}
	return out.String()
}

func (m Model) needsAutoDetail(s snippet.SnippetInfo, mainW int) bool {
	if m.showDetail {
		return true
	}
	if strings.Contains(s.Command, "\n") {
		return true
	}
	contentW := maxInt(16, mainW-2)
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

func (m Model) buildDetailLines(s snippet.SnippetInfo, mainW int) []string {
	contentW := maxInt(16, mainW-2)
	var lines []string

	// Wrapped full command with "$ " prefix
	cmdTextW := maxInt(8, contentW-2)
	wrapped := hardWrapHighlightedCommand(s.Command, cmdTextW)
	cmdLines := strings.Split(wrapped, "\n")
	for i, cl := range cmdLines {
		if i == 0 {
			lines = append(lines, " "+styleOk.Render("$")+" "+cl)
		} else {
			lines = append(lines, "   "+cl)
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
		lines = append(lines, "   "+lipgloss.NewStyle().MaxWidth(contentW-2).Render(strings.Join(meta, "  ")))
	}

	// Parameters summary (compact single-line per param when showDetail or dynamic/multi)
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
			pLine := fmt.Sprintf("   • %s%s", sp.Name, opt)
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
				lines = append(lines, "   "+styleMuted.Render("… (Ctrl+P for full output)"))
				break
			}
			lines = append(lines, "   "+styleDim.Render(ol))
		}
	}

	return lines
}

// computeDetailHeight returns the total lines reserved at the bottom of the main column
// (including 1 divider line) when the adaptive detail strip or Which-key popup is shown.
func (m Model) computeDetailHeight(mainW, bodyH int) int {
	if m.whichKey != whichKeyNone {
		wkBox := m.renderWhichKeyBox(maxInt(20, mainW-2))
		wkH := len(strings.Split(wkBox, "\n"))
		if wkH >= bodyH-2 {
			return maxInt(0, bodyH-2)
		}
		return wkH
	}
	if len(m.filtered) == 0 || m.cursor < 0 || m.cursor >= len(m.filtered) {
		return 0
	}
	s := m.filtered[m.cursor]
	if !m.needsAutoDetail(s, mainW) {
		return 0
	}
	lines := m.buildDetailLines(s, mainW)
	maxContent := maxInt(2, bodyH/3)
	if m.showDetail {
		maxContent = maxInt(4, bodyH/2)
	}
	contentH := len(lines)
	if contentH > maxContent {
		contentH = maxContent
	}
	if contentH+1 >= bodyH-2 {
		contentH = maxInt(1, bodyH-3)
	}
	return contentH + 1 // +1 for horizontal divider
}

func (m Model) renderMainColLines(mainW, bodyH int) []string {
	contentW := mainW - 2 // 1 space left + 1 space right
	if contentW < 16 {
		contentW = 16
	}

	detailH := m.computeDetailHeight(mainW, bodyH)
	listAvail := bodyH - detailH
	if listAvail < 2 {
		listAvail = 2
	}

	var listLines []string
	if len(m.filtered) == 0 {
		listLines = append(listLines,
			"  "+styleDim.Render("No snippets in this view."),
			"  "+styleMuted.Render("Press 'a' to add one or Esc to clear filter."),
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

			// Build right-aligned compact tags string (plain text width + rendered)
			tags := snippetVisibleTags(s)
			maxTagsW := contentW * 38 / 100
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

			// Line 1: [indicator][proj][space] Description ....... tags
			descBudget := contentW - 3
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
					barSt = lipgloss.NewStyle().Foreground(colGreen).Background(colSurface0).Bold(true)
				}
				projStyled := styleCursorSpaceOnRow.Render(projChar)
				if IsProjectSnippet(s) {
					projStyled = lipgloss.NewStyle().Foreground(colPeach).Background(colSurface0).Bold(true).Render("*")
				}
				pad := contentW - 3 - descW - tagsW
				if pad < 0 {
					pad = 0
				}
				var line1 strings.Builder
				line1.WriteString(" ")
				line1.WriteString(barSt.Render(leadChar))
				line1.WriteString(projStyled)
				line1.WriteString(styleCursorSpaceOnRow.Render(" "))
				line1.WriteString(descSt.Render(descStr))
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
				listLines = append(listLines, line1.String())
			} else {
				lead := " "
				if isSel {
					lead = styleSelectMark.Render("▎")
				}
				projStyled := projChar
				if IsProjectSnippet(s) {
					projStyled = styleProjectBadge.Render("*")
				}
				descRendered := styleDescNormal.Render(descStr)
				if m.findQuery != "" && m.findPane == focusList && SnippetMatchesQuery(s, m.findQuery) {
					descRendered = styleFindMatch.Render(descStr)
				}
				pad := contentW - 3 - descW - tagsW
				if pad < 1 {
					pad = 1
				}
				var line1 strings.Builder
				line1.WriteString(" " + lead + projStyled + " " + descRendered)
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
			}
			usedLines++

			// Line 2: Single-line command preview (strictly 1 line, never wraps)
			cmdPrefix := "    "
			if isSel {
				cmdPrefix = " " + styleSelectMark.Render("▎") + "  "
			}
			cmdPreview := singleLineCommandPreview(s.Command, maxInt(8, contentW-3), isCur)
			listLines = append(listLines, cmdPrefix+cmdPreview)
			usedLines++
		}
	}

	// Pad list area up to listAvail so the bottom detail strip or Which-key sits anchored at the bottom
	for len(listLines) < listAvail {
		listLines = append(listLines, "")
	}
	if len(listLines) > listAvail {
		listLines = listLines[:listAvail]
	}

	if detailH == 0 {
		return listLines
	}

	// Which-key popup takes priority at bottom of main column
	if m.whichKey != whichKeyNone {
		wkBox := m.renderWhichKeyBox(maxInt(20, mainW-2))
		wkLines := strings.Split(wkBox, "\n")
		for _, wl := range wkLines {
			listLines = append(listLines, " "+wl)
		}
		return listLines
	}

	// Adaptive bottom detail strip
	s := m.filtered[m.cursor]
	allDetail := m.buildDetailLines(s, mainW)
	contentH := detailH - 1
	scroll := m.previewScroll
	maxScroll := len(allDetail) - contentH
	if maxScroll < 0 {
		maxScroll = 0
	}
	if scroll > maxScroll {
		scroll = maxScroll
	}
	if scroll < 0 {
		scroll = 0
	}
	visible := append([]string{}, allDetail[scroll:minInt(len(allDetail), scroll+contentH)]...)
	if scroll+contentH < len(allDetail) && len(visible) > 0 {
		visible[len(visible)-1] = "   " + styleDim.Render("… (J/K scroll · Ctrl+P expand)")
	}

	listLines = append(listLines, detailTeeMarker+styleDivider.Render(strings.Repeat("─", mainW)))
	listLines = append(listLines, visible...)
	return listLines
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
			item("t", "Tags"),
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
	innerW := maxInt(24, width-8)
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
	b.WriteString(styleLabel.Render(fmt.Sprintf("Parameters (%s) — %s", actLabel, titleDesc)) + "\n\n")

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

	return styleModal.Width(width - 2).Height(height - 2).Render(b.String())
}

func (m Model) renderDeleteView(width, height int) string {
	var b strings.Builder
	b.WriteString(styleErr.Render(fmt.Sprintf("Confirm Delete (%d snippet(s))", len(m.deleteTargets))) + "\n\n")
	for i, s := range m.deleteTargets {
		if i >= 6 {
			b.WriteString(styleDim.Render(fmt.Sprintf("  ... and %d more\n", len(m.deleteTargets)-i)))
			break
		}
		b.WriteString(fmt.Sprintf("  • %s  %s\n", styleDescNormal.Render(s.Description), styleDim.Render("("+filepath.Base(s.Filename)+")")))
	}
	b.WriteString("\n" + styleDim.Render("Press [y/Enter] to delete, or [n/Esc] to cancel."))
	return styleModal.Width(width - 2).Height(height - 2).Render(b.String())
}

func (m Model) renderEditErrorView(width, height int) string {
	innerW := maxInt(24, width-8)
	var b strings.Builder
	title := "Invalid Edited TOML"
	if m.editRetry != nil && m.editRetry.isNew {
		title = "Invalid New Snippet TOML"
	}
	b.WriteString(styleErr.Render(title) + "\n\n")
	if m.editRetry != nil {
		if !m.editRetry.isNew && m.editRetry.orig.Description != "" {
			b.WriteString(styleDim.Render("Snippet: ") + styleLabel.Render(m.editRetry.orig.Description) + "\n")
		}
		b.WriteString(styleDim.Render("Temp file: ") + styleDim.Render(m.editRetry.tmpPath) + "\n\n")
		b.WriteString(styleErr.Render(hardWrapPlain(m.editRetry.errMsg, innerW)) + "\n\n")
	}
	b.WriteString(styleDescNormal.Render("Original snippet file was NOT modified.") + "\n")
	b.WriteString(styleDim.Render("Press [e/Enter] to reopen in editor and fix, or [Esc/q] to discard."))
	return styleModal.Width(width - 2).Height(height - 2).Render(b.String())
}

func (m Model) renderStatusBar(width int) string {
	var modePill string
	switch {
	case m.mode == modeParams:
		modePill = renderPill("PRM", colBase, colTeal, true)
	case m.mode == modeConfirmDelete:
		modePill = renderPill("DEL", colBase, colRed, true)
	case m.mode == modeEditError:
		modePill = renderPill("ERR", colBase, colRed, true)
	case m.finding:
		modePill = renderPill("FND", colBase, colYellow, true)
	case m.searching || m.catSearching:
		modePill = renderPill("FLT", colBase, colTeal, true)
	case len(m.selected) > 0:
		modePill = renderPill(fmt.Sprintf("SEL %d", len(m.selected)), colBase, colGreen, true)
	default:
		modePill = renderPill("NOR", colBase, colBlue, true)
	}

	posStr := "0/0"
	if len(m.filtered) > 0 {
		posStr = fmt.Sprintf("%d/%d", m.cursor+1, len(m.filtered))
	}
	rightPill := renderPill(posStr, colBase, colBlue, true)

	var midInfo string
	if m.statusMsg != "" {
		if m.statusErr {
			midInfo = styleErr.Render(m.statusMsg)
		} else {
			midInfo = styleOk.Render(m.statusMsg)
		}
	} else {
		fname := "snippet.toml"
		if len(m.filtered) > 0 && m.filtered[m.cursor].Filename != "" {
			fname = filepath.Base(m.filtered[m.cursor].Filename)
		}
		midInfo = renderPill(fname, colSubtext0, colSurface0, false)
	}

	hints := styleDim.Render("Enter:put · x:run · l:edit · a:new · d:del · Ctrl+P:detail")
	left := " " + modePill + " " + midInfo
	right := rightPill + " "

	availForHints := width - lipgloss.Width(left) - lipgloss.Width(right) - 4
	if availForHints >= lipgloss.Width(hints) {
		leftPad := (availForHints - lipgloss.Width(hints)) / 2
		rightPad := availForHints - lipgloss.Width(hints) - leftPad
		line := left + strings.Repeat(" ", leftPad+2) + hints + strings.Repeat(" ", rightPad+2) + right
		return lipgloss.NewStyle().MaxWidth(width).Render(line)
	}

	shortHints := styleDim.Render("Enter:put · x:run · l:edit · a:new")
	if availForHints >= lipgloss.Width(shortHints) {
		leftPad := (availForHints - lipgloss.Width(shortHints)) / 2
		rightPad := availForHints - lipgloss.Width(shortHints) - leftPad
		line := left + strings.Repeat(" ", leftPad+2) + shortHints + strings.Repeat(" ", rightPad+2) + right
		return lipgloss.NewStyle().MaxWidth(width).Render(line)
	}

	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		availMid := width - lipgloss.Width(" "+modePill+" ") - lipgloss.Width(right) - 2
		if availMid < 6 {
			availMid = 6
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
		left = " " + modePill + " " + midInfo
		gap = maxInt(1, width-lipgloss.Width(left)-lipgloss.Width(right))
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(left + strings.Repeat(" ", gap) + right)
}

type cmdSpan struct {
	text    string
	isParam bool
}

// hardWrapHighlightedCommand wraps a command string to maxW terminal columns,
// preserving <param> highlighting and hard-breaking arbitrarily long unbroken
// tokens (URLs, paths, flags, CJK) so detail views never overflow.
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
		var tokens []cmdSpan
		matches := dialog.ScanParamRanges(rawLine)
		pos := 0
		addPlain := func(seg string) {
			for len(seg) > 0 {
				idx := strings.IndexByte(seg, ' ')
				if idx < 0 {
					tokens = append(tokens, cmdSpan{text: seg})
					break
				}
				if idx > 0 {
					tokens = append(tokens, cmdSpan{text: seg[:idx]})
				}
				tokens = append(tokens, cmdSpan{text: " "})
				seg = seg[idx+1:]
			}
		}
		for _, m := range matches {
			if m[0] > pos {
				addPlain(rawLine[pos:m[0]])
			}
			tokens = append(tokens, cmdSpan{text: rawLine[m[0]:m[1]], isParam: true})
			pos = m[1]
		}
		if pos < len(rawLine) {
			addPlain(rawLine[pos:])
		}

		var curLine strings.Builder
		col := 0
		flushLine := func() {
			outLines = append(outLines, curLine.String())
			curLine.Reset()
			col = 0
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
				if tok.isParam {
					curLine.WriteString(styleParamToken.Render(tok.text))
				} else {
					curLine.WriteString(tok.text)
				}
				col += tokW
				continue
			}

			var chunk strings.Builder
			flushChunk := func() {
				if chunk.Len() == 0 {
					return
				}
				if tok.isParam {
					curLine.WriteString(styleParamToken.Render(chunk.String()))
				} else {
					curLine.WriteString(chunk.String())
				}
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

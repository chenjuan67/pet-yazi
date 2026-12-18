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
	// Yazi-inspired Catppuccin palette (256-color safe)
	styleTopPath = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("81"))

	styleTopMeta = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244"))

	stylePane = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("239")).
			Padding(0, 1)

	stylePaneFocused = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("81")).
				Padding(0, 1)

	styleCursorActive = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("0")).
				Background(lipgloss.Color("81"))

	styleCursorInactive = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("81")).
				Background(lipgloss.Color("236"))

	// Left-column selected tag row (focused / unfocused)
	styleCursorActiveCatTag = lipgloss.NewStyle().
				Bold(true).
				Italic(true).
				Foreground(lipgloss.Color("0")).
				Background(lipgloss.Color("213"))

	styleCursorInactiveCatTag = lipgloss.NewStyle().
				Bold(true).
				Italic(true).
				Foreground(lipgloss.Color("213")).
				Background(lipgloss.Color("236"))

	styleSelectMark = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("214"))

	// Bright magenta/violet italic for left-column tags
	styleTag = lipgloss.NewStyle().
			Foreground(lipgloss.Color("213")).
			Italic(true)

	// Dark-gray pill badge + bright magenta/violet italic for middle & preview tags
	styleTagPill = lipgloss.NewStyle().
			Foreground(lipgloss.Color("213")).
			Background(lipgloss.Color("237")).
			Italic(true)

	styleFindMatch = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Underline(true)

	styleParamToken = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("214"))

	styleProjectBadge = lipgloss.NewStyle().
				Foreground(lipgloss.Color("214")).
				Bold(true)

	styleDim = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))

	styleLabel = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("114"))

	styleCommandBox = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Background(lipgloss.Color("235")).
			Padding(0, 1)

	// Yazi-style bottom status bar pills
	styleModeNor = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("81")).
			Padding(0, 1)

	styleModeSel = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("214")).
			Padding(0, 1)

	styleModeSrc = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("114")).
			Padding(0, 1)

	styleStatusMid = lipgloss.NewStyle().
			Foreground(lipgloss.Color("250")).
			Background(lipgloss.Color("236")).
			Padding(0, 1)

	styleStatusRight = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("0")).
				Background(lipgloss.Color("114")).
				Padding(0, 1)

	styleStatusBar = lipgloss.NewStyle().
			Background(lipgloss.Color("235")).
			Foreground(lipgloss.Color("248"))

	styleWhichKey = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("114")).
			Background(lipgloss.Color("235")).
			Padding(0, 1)

	styleErr = lipgloss.NewStyle().
			Foreground(lipgloss.Color("203")).
			Bold(true)

	styleOk = lipgloss.NewStyle().
		Foreground(lipgloss.Color("114")).
		Bold(true)
)

func (m Model) View() string {
	w := m.width
	if w < 72 {
		w = 72
	}
	h := m.height
	if h < 16 {
		h = 16
	}

	topBar := m.renderTopBar(w)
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
	default:
		body = m.renderMillerColumns(w, bodyH)
	}

	return lipgloss.JoinVertical(lipgloss.Left, topBar, body, statusBar)
}

func (m Model) renderTopBar(width int) string {
	shortCwd := m.shortCwd

	right := styleTopMeta.Render("Enter:put  x:run  l:edit  f:filter  /:find  g:goto  s:sort  a:new  y:copy  d:del")
	metaText := "  " + shortCwd + "  ›  " + m.activeCategory().Label()
	left := styleTopPath.Render("pet") + styleTopMeta.Render(metaText)
	space := width - lipgloss.Width(left) - lipgloss.Width(right)
	if space < 1 {
		right = styleTopMeta.Render("f:filter  /:find  g:goto  s:sort")
		maxMeta := width - lipgloss.Width(styleTopPath.Render("pet")) - lipgloss.Width(right) - 2
		if maxMeta < 8 {
			maxMeta = 8
		}
		left = styleTopPath.Render("pet") + styleTopMeta.Render(truncateWidth(metaText, maxMeta))
		space = maxInt(1, width-lipgloss.Width(left)-lipgloss.Width(right))
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(left + strings.Repeat(" ", space) + right)
}

func computeColumnWidths(width int) (leftW, midW, rightW int) {
	// 3 columns: Left 21%, Middle 41%, Right 38% (sum strictly equals width)
	leftW = width * 21 / 100
	midW = width * 41 / 100
	if leftW < 18 {
		leftW = 18
	}
	if midW < 28 {
		midW = 28
	}
	rightW = width - leftW - midW
	if rightW < 22 {
		rightW = 22
		midW = maxInt(20, width-leftW-rightW)
		leftW = maxInt(14, width-midW-rightW)
	}
	return leftW, midW, rightW
}

func (m Model) renderMillerColumns(width, height int) string {
	leftW, midW, rightW := computeColumnWidths(width)

	leftBox := m.renderCategoriesCol(leftW-2, height-2)
	midBox := m.renderSnippetsCol(midW-2, height-2)
	rightBox := m.renderPreviewCol(rightW-2, height-2)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, midBox, rightBox)
}

func (m Model) renderCategoriesCol(innerW, innerH int) string {
	var b strings.Builder
	contentW := innerW - 2
	if contentW < 10 {
		contentW = 10
	}

	if m.catSearching || m.catSearchInput.Value() != "" {
		prefix := styleDim.Render("f ")
		if m.catSearching {
			prefix = styleLabel.Render("f ")
		}
		b.WriteString(lipgloss.NewStyle().MaxWidth(contentW).Render(prefix+m.catSearchInput.View()) + "\n")
		b.WriteString(styleDim.Render(strings.Repeat("─", contentW)) + "\n")
	}
	if m.finding && m.findPane == focusCategories {
		prompt := "/ "
		if m.findBackward {
			prompt = "? "
		}
		b.WriteString(lipgloss.NewStyle().MaxWidth(contentW).Render(styleParamToken.Render(prompt)+m.findInput.View()) + "\n")
		b.WriteString(styleDim.Render(strings.Repeat("─", contentW)) + "\n")
	}

	ch := m.catViewportHeight()
	if len(m.categories) == 0 {
		b.WriteString(styleDim.Render("No matching tags."))
	} else {
		end := m.catScroll + ch
		if end > len(m.categories) {
			end = len(m.categories)
		}

		for i := m.catScroll; i < end; i++ {
			c := m.categories[i]
			// Visual separator before first tag
			if i > m.catScroll && c.Kind == CategoryTag && m.categories[i-1].Kind != CategoryTag {
				b.WriteString(styleDim.Render(strings.Repeat("─", contentW)) + "\n")
			}
			lbl := c.Label()
			cnt := fmt.Sprintf("%d", c.Count)
			maxLbl := contentW - len(cnt) - 1
			if maxLbl < 4 {
				maxLbl = 4
			}
			lbl = truncateWidth(lbl, maxLbl)
			pad := contentW - runewidth.StringWidth(lbl) - len(cnt)
			if pad < 1 {
				pad = 1
			}
			line := lbl + strings.Repeat(" ", pad) + cnt

			if i == m.catCursor {
				if m.focus == focusCategories {
					if c.Kind == CategoryTag {
						b.WriteString(styleCursorActiveCatTag.Width(contentW).Render(line))
					} else {
						b.WriteString(styleCursorActive.Width(contentW).Render(line))
					}
				} else {
					if c.Kind == CategoryTag {
						b.WriteString(styleCursorInactiveCatTag.Width(contentW).Render(line))
					} else {
						b.WriteString(styleCursorInactive.Width(contentW).Render(line))
					}
				}
			} else if c.Kind == CategoryTag {
				if m.findQuery != "" && m.findPane == focusCategories && CategoryMatchesQuery(c, m.findQuery) {
					b.WriteString(styleFindMatch.Italic(true).Render(lbl) + strings.Repeat(" ", pad) + styleDim.Render(cnt))
				} else {
					b.WriteString(styleTag.Render(lbl) + strings.Repeat(" ", pad) + styleDim.Render(cnt))
				}
			} else {
				b.WriteString(lbl + strings.Repeat(" ", pad) + styleDim.Render(cnt))
			}
			if i < end-1 {
				b.WriteString("\n")
			}
		}
	}

	st := stylePane
	if m.focus == focusCategories {
		st = stylePaneFocused
	}
	return st.Width(innerW).MaxWidth(innerW + 2).Height(innerH).MaxHeight(innerH + 2).Render(b.String())
}

func (m Model) renderSnippetsCol(innerW, innerH int) string {
	var b strings.Builder
	contentW := innerW - 2
	if contentW < 16 {
		contentW = 16
	}

	availLines := innerH
	if m.searching || m.searchInput.Value() != "" {
		prefix := styleDim.Render("f ")
		if m.searching {
			prefix = styleLabel.Render("f ")
		}
		b.WriteString(lipgloss.NewStyle().MaxWidth(contentW).Render(prefix+m.searchInput.View()) + "\n")
		b.WriteString(styleDim.Render(strings.Repeat("─", contentW)) + "\n")
		availLines -= 2
	}
	if m.finding && m.findPane == focusList {
		prompt := "/ "
		if m.findBackward {
			prompt = "? "
		}
		b.WriteString(lipgloss.NewStyle().MaxWidth(contentW).Render(styleParamToken.Render(prompt)+m.findInput.View()) + "\n")
		b.WriteString(styleDim.Render(strings.Repeat("─", contentW)) + "\n")
		availLines -= 2
	}
	if availLines < 1 {
		availLines = 1
	}

	if len(m.filtered) == 0 {
		b.WriteString(styleDim.Render("No snippets in this view.\nPress 'a' to add one."))
	} else {
		var rows []string
		usedLines := 0
		for i := m.scroll; i < len(m.filtered); i++ {
			s := m.filtered[i]
			tags := snippetVisibleTags(s)
			rowH := 1
			if len(tags) > 0 {
				rowH = 2
			}
			if usedLines > 0 && usedLines+rowH > availLines {
				break
			}

			_, isSel := m.selected[snippet.SnippetKey(s)]
			mark := " "
			if isSel {
				mark = "▎"
			}
			proj := " "
			if IsProjectSnippet(s) {
				proj = "*"
			}

			avail := contentW - 3
			descStr := truncateWidth(s.Description, avail)

			// Line 1: Description (cursor highlight applies ONLY to this line)
			if i == m.cursor {
				baseSt := styleCursorInactive
				if m.focus == focusList {
					baseSt = styleCursorActive
				}
				rows = append(rows, baseSt.Width(contentW).Render(mark+proj+" "+descStr))
			} else {
				mStr := mark
				if isSel {
					mStr = styleSelectMark.Render(mark)
				}
				pStr := proj
				if IsProjectSnippet(s) {
					pStr = styleProjectBadge.Render(proj)
				}
				descRendered := styleLabel.Render(descStr)
				if m.findQuery != "" && m.findPane == focusList && SnippetMatchesQuery(s, m.findQuery) {
					descRendered = styleFindMatch.Bold(true).Render(descStr)
				}
				rows = append(rows, mStr+pStr+" "+descRendered)
			}
			usedLines++

			// Line 2: Tags on their own indented line (never highlighted by cursor bar)
			if len(tags) > 0 && usedLines < availLines {
				tagPrefix := "   "
				if isSel {
					tagPrefix = styleSelectMark.Render("▎") + "  "
				}
				tagAvail := contentW - 3
				var renderedPills strings.Builder
				rem := tagAvail
				shown := 0
				for ti, t := range tags {
					sepW := 0
					if shown > 0 {
						sepW = 1
					}
					moreReserve := 0
					if ti < len(tags)-1 {
						moreReserve = len(fmt.Sprintf(" +%d", len(tags)-ti-1))
					}
					pillText := " " + t + " "
					pillW := runewidth.StringWidth(pillText)
					if sepW+pillW+moreReserve <= rem {
						if shown > 0 {
							renderedPills.WriteByte(' ')
						}
						renderedPills.WriteString(styleTagPill.Render(pillText))
						rem -= sepW + pillW
						shown++
					} else if shown == 0 && rem >= 4 {
						maxT := rem - moreReserve - 2
						if maxT < 2 {
							maxT = rem - 2
						}
						shortPill := " " + truncateWidth(t, maxT) + " "
						renderedPills.WriteString(styleTagPill.Render(shortPill))
						rem -= runewidth.StringWidth(shortPill)
						shown++
						break
					} else {
						break
					}
				}
				if shown < len(tags) {
					more := fmt.Sprintf(" +%d", len(tags)-shown)
					if runewidth.StringWidth(more) <= rem {
						renderedPills.WriteString(styleDim.Render(more))
					}
				}
				rows = append(rows, tagPrefix+renderedPills.String())
				usedLines++
			}
		}
		b.WriteString(strings.Join(rows, "\n"))
	}

	st := stylePane
	if m.focus == focusList {
		st = stylePaneFocused
	}
	return st.Width(innerW).MaxWidth(innerW + 2).Height(innerH).MaxHeight(innerH + 2).Render(b.String())
}

func (m Model) renderPreviewCol(innerW, innerH int) string {
	contentW := innerW - 2
	if contentW < 16 {
		contentW = 16
	}

	var b strings.Builder
	if len(m.filtered) == 0 {
		b.WriteString(styleDim.Render("Select a snippet to preview."))
	} else {
		s := m.filtered[m.cursor]
		b.WriteString(styleLabel.Render(hardWrapPlain(s.Description, contentW)) + "\n")
		var metaParts []string
		if IsProjectSnippet(s) {
			metaParts = append(metaParts, styleProjectBadge.Render("[.pet.toml]"))
			if !snippet.IsSnippetTrusted(s) {
				metaParts = append(metaParts, styleErr.Render("[untrusted · t]"))
			}
		}
		if s.Filename != "" {
			metaParts = append(metaParts, styleDim.Render(truncateWidth(filepath.Base(s.Filename), maxInt(8, contentW-14))))
		}
		if m.frecency != nil {
			if e := m.frecency.Entries[snippet.SnippetKey(s)]; e.Count > 0 {
				metaParts = append(metaParts, styleDim.Render(fmt.Sprintf("· used %dx", e.Count)))
			}
		}
		if len(metaParts) > 0 {
			b.WriteString(strings.Join(metaParts, " "))
		}
		b.WriteString("\n\n")

		b.WriteString(styleDim.Render("Command") + "\n")
		// styleCommandBox has horizontal padding (0, 1) -> text width is contentW - 2
		cmdTextW := maxInt(8, contentW-2)
		wrappedCmd := hardWrapHighlightedCommand(s.Command, cmdTextW)
		b.WriteString(styleCommandBox.Width(contentW).MaxWidth(contentW).Render(wrappedCmd) + "\n\n")

		if len(s.Tag) > 0 {
			var tagLine strings.Builder
			tagLine.WriteString(styleDim.Render("Tags: "))
			col := 6
			for ti, t := range s.Tag {
				t = strings.TrimSpace(t)
				if t == "" {
					continue
				}
				pill := " " + truncateWidth(t, maxInt(4, contentW-8)) + " "
				pw := runewidth.StringWidth(pill)
				if ti > 0 && col+1+pw > contentW {
					tagLine.WriteString("\n      ")
					col = 6
				} else if ti > 0 {
					tagLine.WriteByte(' ')
					col++
				}
				tagLine.WriteString(styleTagPill.Render(pill))
				col += pw
			}
			b.WriteString(tagLine.String() + "\n")
		}
		if len(s.Shell) > 0 {
			shellText := hardWrapPlain(strings.Join(s.Shell, " "), maxInt(8, contentW-7))
			b.WriteString(styleDim.Render("Shell: ") + shellText + "\n")
		}
		if s.WorkDir != "" {
			wdText := hardWrapPlain(s.WorkDir, maxInt(8, contentW-9))
			b.WriteString(styleDim.Render("WorkDir: ") + wdText + "\n")
		}

		specs := dialog.ParseParams(s.Command)
		if len(specs) > 0 {
			b.WriteString("\n" + styleDim.Render("Parameters") + "\n")
			for _, sp := range specs {
				opt := ""
				if sp.Optional {
					opt = " (opt)"
				}
				meta := ""
				if sp.DynamicCmd != "" {
					meta = "$(" + sp.DynamicCmd + ")"
				} else if len(sp.MultiValues) > 0 {
					meta = strings.Join(sp.MultiValues, " | ")
				} else if sp.DefaultValue != "" {
					meta = sp.DefaultValue
				}
				prefix := fmt.Sprintf("  • %s%s", sp.Name, opt)
				if meta != "" {
					avail := contentW - runewidth.StringWidth(prefix) - 3
					if avail < 6 {
						avail = 6
					}
					b.WriteString(fmt.Sprintf("%s = %s\n", truncateWidth(prefix, contentW-avail-3), styleParamToken.Render(truncateWidth(meta, avail))))
				} else {
					b.WriteString(truncateWidth(prefix, contentW) + "\n")
				}
			}
		}

		if s.Output != "" {
			b.WriteString("\n" + styleDim.Render("Example Output") + "\n")
			b.WriteString(styleDim.Render(hardWrapPlain(s.Output, contentW)) + "\n")
		}
	}

	// Fit body strictly inside innerH, reserving space for Which-key when active
	bodyStr := strings.TrimRight(b.String(), "\n")
	bodyLines := strings.Split(bodyStr, "\n")
	if m.whichKey != whichKeyNone {
		wkBox := m.renderWhichKeyBox(contentW)
		wkLines := strings.Split(wkBox, "\n")
		maxBody := innerH - len(wkLines) - 1
		if maxBody < 1 {
			maxBody = 1
		}
		if len(bodyLines) > maxBody {
			bodyLines = bodyLines[:maxBody]
			bodyLines[maxBody-1] = styleDim.Render("…")
		}
		bodyStr = strings.Join(bodyLines, "\n") + "\n" + wkBox
	} else if len(bodyLines) > innerH && innerH > 0 {
		scroll := m.previewScroll
		maxScroll := len(bodyLines) - innerH
		if scroll > maxScroll {
			scroll = maxScroll
		}
		if scroll < 0 {
			scroll = 0
		}
		visible := append([]string{}, bodyLines[scroll:scroll+innerH]...)
		if scroll+innerH < len(bodyLines) {
			visible[innerH-1] = styleDim.Render(truncateWidth("… (more · J/K scroll)", contentW))
		}
		bodyStr = strings.Join(visible, "\n")
	}

	return stylePane.Width(innerW).MaxWidth(innerW + 2).Height(innerH).MaxHeight(innerH + 2).Render(bodyStr)
}

func (m Model) renderWhichKeyBox(maxW int) string {
	var lines []string
	if m.whichKey == whichKeyGoto {
		lines = []string{
			styleLabel.Render("Goto (g)"),
			"g  top of list    a  All snippets",
			"p  Project        r  Recent",
			"t  focus Tags",
		}
	} else if m.whichKey == whichKeySort {
		lines = []string{
			styleLabel.Render("Sort by (s)"),
			"f  Frecency         d  Description",
			"c  Command          r  Recency",
		}
	}
	wkW := maxInt(20, maxW-2)
	return styleWhichKey.Width(wkW).MaxWidth(maxW).Render(strings.Join(lines, "\n"))
}

func (m Model) renderParamsView(width, height int) string {
	innerW := width - 6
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
	boxW := maxInt(20, innerW)
	b.WriteString(styleCommandBox.Width(boxW).MaxWidth(boxW).Render(hardWrapPlain(preview, maxInt(10, boxW-2))) + "\n\n")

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

	return stylePaneFocused.Width(width - 2).Height(height - 2).Render(b.String())
}

func (m Model) renderDeleteView(width, height int) string {
	var b strings.Builder
	b.WriteString(styleErr.Render(fmt.Sprintf("Confirm Delete (%d snippet(s))", len(m.deleteTargets))) + "\n\n")
	for i, s := range m.deleteTargets {
		if i >= 6 {
			b.WriteString(styleDim.Render(fmt.Sprintf("  ... and %d more\n", len(m.deleteTargets)-i)))
			break
		}
		b.WriteString(fmt.Sprintf("  • %s  %s\n", s.Description, styleDim.Render("("+filepath.Base(s.Filename)+")")))
	}
	b.WriteString("\nPress [y/Enter] to delete, or [n/Esc] to cancel.")
	return stylePaneFocused.Width(width - 2).Height(height - 2).Render(b.String())
}

func (m Model) renderEditErrorView(width, height int) string {
	innerW := maxInt(24, width-6)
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
	b.WriteString("Original snippet file was NOT modified.\n")
	b.WriteString("Press [e/Enter] to reopen in editor and fix, or [Esc/q] to discard.")
	return stylePaneFocused.Width(width - 2).Height(height - 2).Render(b.String())
}

func (m Model) renderStatusBar(width int) string {
	var modePill string
	switch {
	case m.mode == modeParams:
		modePill = styleModeSrc.Render("PRM")
	case m.mode == modeConfirmDelete:
		modePill = styleModeSel.Render("DEL")
	case m.mode == modeEditError:
		modePill = styleModeSel.Render("ERR")
	case m.finding:
		modePill = styleModeSel.Render("FND")
	case m.searching || m.catSearching:
		modePill = styleModeSrc.Render("FLT")
	case len(m.selected) > 0:
		modePill = styleModeSel.Render(fmt.Sprintf("SEL %d", len(m.selected)))
	default:
		modePill = styleModeNor.Render("NOR")
	}

	midInfo := "snippet.toml"
	if len(m.filtered) > 0 && m.filtered[m.cursor].Filename != "" {
		midInfo = filepath.Base(m.filtered[m.cursor].Filename)
	}
	if m.statusMsg != "" {
		if m.statusErr {
			midInfo = styleErr.Render(m.statusMsg)
		} else {
			midInfo = styleOk.Render(m.statusMsg)
		}
	}
	midPill := styleStatusMid.Render(midInfo)

	posStr := "0/0"
	if len(m.filtered) > 0 {
		posStr = fmt.Sprintf("%d/%d", m.cursor+1, len(m.filtered))
	}
	sortPill := styleStatusMid.Render("sort:" + m.sortMode.Label())
	rightPill := styleStatusRight.Render(posStr)

	left := lipgloss.JoinHorizontal(lipgloss.Center, modePill, midPill)
	right := lipgloss.JoinHorizontal(lipgloss.Center, sortPill, rightPill)

	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		avail := width - lipgloss.Width(modePill) - lipgloss.Width(right) - 3
		if avail < 6 {
			avail = 6
		}
		midPill = styleStatusMid.Render(truncateWidth(midInfo, avail))
		left = lipgloss.JoinHorizontal(lipgloss.Center, modePill, midPill)
		gap = maxInt(1, width-lipgloss.Width(left)-lipgloss.Width(right))
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(left + styleStatusBar.Render(strings.Repeat(" ", gap)) + right)
}

type cmdSpan struct {
	text    string
	isParam bool
}

// hardWrapHighlightedCommand wraps a command string to maxW terminal columns,
// preserving <param> highlighting and hard-breaking arbitrarily long unbroken
// tokens (URLs, paths, flags, CJK) so the preview pane never overflows.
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
		// Split rawLine into (plain / param) spans using the real parameter token scanner
		// so escaped \<...\> is never highlighted and nested $(...) stays intact.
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
			// Drop leading space right after a wrap
			if col == 0 && tok.text == " " {
				continue
			}
			// Word-boundary wrap if token fits on a fresh line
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

			// Token itself is wider than maxW: hard-break rune by rune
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

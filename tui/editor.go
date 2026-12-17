package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/knqyf263/pet/snippet"
)

type previewVimMode int

const (
	vimNormal previewVimMode = iota
	vimInsert
	vimCommand
)

const (
	edFieldDesc = iota
	edFieldCmd
	edFieldTags
	edFieldShell
	edFieldWorkDir
	edFieldOutput
	edFieldCount
)

const jkEscapeWindow = 300 * time.Millisecond

type previewEditor struct {
	orig      snippet.SnippetInfo
	mode      previewVimMode
	field     int
	pending   string // pending two-key normal operator: "g" (gg) or "d" (dd)
	dirty     bool
	lastJ     time.Time
	descIn    textinput.Model
	cmdIn     textarea.Model
	tagsIn    textinput.Model
	shellIn   textinput.Model
	workDirIn textinput.Model
	outputIn  textinput.Model
	exIn      textinput.Model
}

func newPreviewEditor(s snippet.SnippetInfo) previewEditor {
	makeTI := func(val, ph string, limit int) textinput.Model {
		ti := textinput.New()
		ti.SetValue(val)
		ti.Placeholder = ph
		ti.CharLimit = limit
		ti.Prompt = ""
		return ti
	}

	ta := textarea.New()
	ta.SetValue(s.Command)
	ta.Placeholder = "command..."
	ta.ShowLineNumbers = false
	ta.CharLimit = 4096
	ta.Prompt = ""
	ta.SetHeight(4)

	ex := textinput.New()
	ex.Prompt = ":"
	ex.Placeholder = "w | wq | q | q!"
	ex.CharLimit = 64

	return previewEditor{
		orig:      s,
		mode:      vimNormal,
		field:     edFieldDesc,
		descIn:    makeTI(s.Description, "description (required)", 512),
		cmdIn:     ta,
		tagsIn:    makeTI(strings.Join(s.Tag, " "), "tag1 tag2", 512),
		shellIn:   makeTI(strings.Join(s.Shell, " "), "e.g. bash -c (optional)", 256),
		workDirIn: makeTI(s.WorkDir, "working directory (optional)", 512),
		outputIn:  makeTI(s.Output, "example output (optional)", 1024),
		exIn:      ex,
	}
}

func (e *previewEditor) blurAll() {
	e.descIn.Blur()
	e.cmdIn.Blur()
	e.tagsIn.Blur()
	e.shellIn.Blur()
	e.workDirIn.Blur()
	e.outputIn.Blur()
	e.exIn.Blur()
}

func (e *previewEditor) focusCurrentField(atStart bool) tea.Cmd {
	e.blurAll()
	switch e.field {
	case edFieldDesc:
		if atStart {
			e.descIn.CursorStart()
		} else {
			e.descIn.CursorEnd()
		}
		return e.descIn.Focus()
	case edFieldCmd:
		if atStart {
			e.cmdIn.CursorStart()
		} else {
			e.cmdIn.CursorEnd()
		}
		return e.cmdIn.Focus()
	case edFieldTags:
		if atStart {
			e.tagsIn.CursorStart()
		} else {
			e.tagsIn.CursorEnd()
		}
		return e.tagsIn.Focus()
	case edFieldShell:
		if atStart {
			e.shellIn.CursorStart()
		} else {
			e.shellIn.CursorEnd()
		}
		return e.shellIn.Focus()
	case edFieldWorkDir:
		if atStart {
			e.workDirIn.CursorStart()
		} else {
			e.workDirIn.CursorEnd()
		}
		return e.workDirIn.Focus()
	case edFieldOutput:
		if atStart {
			e.outputIn.CursorStart()
		} else {
			e.outputIn.CursorEnd()
		}
		return e.outputIn.Focus()
	}
	return nil
}

func (e *previewEditor) clearCurrentField() {
	switch e.field {
	case edFieldDesc:
		e.descIn.SetValue("")
	case edFieldCmd:
		e.cmdIn.SetValue("")
	case edFieldTags:
		e.tagsIn.SetValue("")
	case edFieldShell:
		e.shellIn.SetValue("")
	case edFieldWorkDir:
		e.workDirIn.SetValue("")
	case edFieldOutput:
		e.outputIn.SetValue("")
	}
	e.dirty = e.isModified()
}

func (e *previewEditor) resetToOrig() {
	e.descIn.SetValue(e.orig.Description)
	e.cmdIn.SetValue(e.orig.Command)
	e.tagsIn.SetValue(strings.Join(e.orig.Tag, " "))
	e.shellIn.SetValue(strings.Join(e.orig.Shell, " "))
	e.workDirIn.SetValue(e.orig.WorkDir)
	e.outputIn.SetValue(e.orig.Output)
	e.dirty = false
}

func (e *previewEditor) buildSnippet() snippet.SnippetInfo {
	updated := e.orig
	updated.Description = strings.TrimSpace(e.descIn.Value())
	updated.Command = strings.TrimSpace(e.cmdIn.Value())
	rawTags := strings.ReplaceAll(e.tagsIn.Value(), ",", " ")
	updated.Tag = strings.Fields(rawTags)
	updated.Shell = strings.Fields(strings.TrimSpace(e.shellIn.Value()))
	updated.WorkDir = strings.TrimSpace(e.workDirIn.Value())
	updated.Output = strings.TrimSpace(e.outputIn.Value())
	return updated
}

func (e *previewEditor) isModified() bool {
	u := e.buildSnippet()
	if u.Description != e.orig.Description ||
		u.Command != e.orig.Command ||
		u.WorkDir != e.orig.WorkDir ||
		u.Output != e.orig.Output ||
		strings.Join(u.Tag, "\x00") != strings.Join(e.orig.Tag, "\x00") ||
		strings.Join(u.Shell, "\x00") != strings.Join(e.orig.Shell, "\x00") {
		return true
	}
	return false
}

func (e *previewEditor) updateActiveInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch e.field {
	case edFieldDesc:
		e.descIn, cmd = e.descIn.Update(msg)
	case edFieldCmd:
		e.cmdIn, cmd = e.cmdIn.Update(msg)
	case edFieldTags:
		e.tagsIn, cmd = e.tagsIn.Update(msg)
	case edFieldShell:
		e.shellIn, cmd = e.shellIn.Update(msg)
	case edFieldWorkDir:
		e.workDirIn, cmd = e.workDirIn.Update(msg)
	case edFieldOutput:
		e.outputIn, cmd = e.outputIn.Update(msg)
	}
	e.dirty = e.isModified()
	return cmd
}

func (m *Model) enterPreviewEditor() {
	if len(m.filtered) == 0 {
		return
	}
	m.editor = newPreviewEditor(m.filtered[m.cursor])
	m.focus = focusPreview
	m.whichKey = whichKeyNone
	m.statusMsg = "Vim edit: j/k field · i/a edit · jk/Esc normal · :wq save"
	m.statusErr = false
}

func (m *Model) savePreviewEditor() bool {
	updated := m.editor.buildSnippet()
	if updated.Description == "" {
		m.statusMsg = "Description cannot be empty"
		m.statusErr = true
		return false
	}
	if updated.Command == "" {
		m.statusMsg = "Command cannot be empty"
		m.statusErr = true
		return false
	}
	if err := snippet.UpdateInFile(m.editor.orig, updated); err != nil {
		m.statusMsg = fmt.Sprintf("Save failed: %v", err)
		m.statusErr = true
		return false
	}
	m.editor.orig = updated
	m.editor.dirty = false
	m.reloadSnippetsFromDisk()
	// Keep cursor positioned on the updated snippet if visible
	targetKey := snippet.SnippetKey(updated)
	for i, s := range m.filtered {
		if snippet.SnippetKey(s) == targetKey {
			m.cursor = i
			m.ensureCursorVisible()
			break
		}
	}
	m.statusMsg = "Saved"
	m.statusErr = false
	return true
}

func (m Model) updatePreviewVim(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if key == "ctrl+c" {
		m.result = Result{Action: ActionNone}
		return m, tea.Quit
	}

	switch m.editor.mode {
	case vimCommand:
		switch key {
		case "esc":
			m.editor.mode = vimNormal
			m.editor.exIn.Blur()
			m.editor.exIn.SetValue("")
			return m, nil
		case "enter":
			exCmd := strings.TrimSpace(m.editor.exIn.Value())
			m.editor.exIn.Blur()
			m.editor.exIn.SetValue("")
			m.editor.mode = vimNormal
			switch exCmd {
			case "w":
				m.savePreviewEditor()
			case "wq", "x":
				if m.savePreviewEditor() {
					m.focus = focusList
				}
			case "q":
				if m.editor.dirty {
					m.statusMsg = "Unsaved changes — :w to save, :q! to discard"
					m.statusErr = true
				} else {
					m.focus = focusList
					m.statusMsg = ""
					m.statusErr = false
				}
			case "q!":
				m.editor.resetToOrig()
				m.focus = focusList
				m.statusMsg = "Discarded changes"
				m.statusErr = false
			default:
				if exCmd != "" {
					m.statusMsg = fmt.Sprintf("Unknown command :%s", exCmd)
					m.statusErr = true
				}
			}
			return m, nil
		}
		var cmd tea.Cmd
		m.editor.exIn, cmd = m.editor.exIn.Update(msg)
		return m, cmd

	case vimInsert:
		switch key {
		case "esc":
			m.editor.mode = vimNormal
			m.editor.lastJ = time.Time{}
			m.editor.blurAll()
			return m, nil
		case "ctrl+s":
			m.editor.mode = vimNormal
			m.editor.lastJ = time.Time{}
			m.editor.blurAll()
			m.savePreviewEditor()
			return m, nil
		case "enter":
			// Single-line fields confirm & return to Normal; Command textarea inserts newline
			if m.editor.field != edFieldCmd {
				m.editor.mode = vimNormal
				m.editor.lastJ = time.Time{}
				m.editor.blurAll()
				return m, nil
			}
		}

		// Fast "jk" chord exits Insert mode back to Normal mode without blocking normal 'j'
		if key == "k" && !m.editor.lastJ.IsZero() && time.Since(m.editor.lastJ) <= jkEscapeWindow {
			m.editor.lastJ = time.Time{}
			m.editor.updateActiveInput(tea.KeyMsg{Type: tea.KeyBackspace})
			m.editor.mode = vimNormal
			m.editor.blurAll()
			return m, nil
		}
		if key == "j" {
			m.editor.lastJ = time.Now()
		} else {
			m.editor.lastJ = time.Time{}
		}

		cmd := m.editor.updateActiveInput(msg)
		return m, cmd

	default: // vimNormal
		if m.editor.pending != "" {
			pend := m.editor.pending
			m.editor.pending = ""
			if pend == "g" && key == "g" {
				m.editor.field = edFieldDesc
				return m, nil
			}
			if pend == "d" && key == "d" {
				m.editor.clearCurrentField()
				m.statusMsg = "Cleared field"
				m.statusErr = false
				return m, nil
			}
			// Unknown second key cancels pending operator
			return m, nil
		}

		switch key {
		case "h", "left", "esc":
			if m.editor.dirty {
				m.statusMsg = "Unsaved changes — :w / Ctrl+S to save, :q! to discard"
				m.statusErr = true
				return m, nil
			}
			m.focus = focusList
			m.statusMsg = ""
			m.statusErr = false
			return m, nil
		case "j", "down":
			m.editor.field = (m.editor.field + 1) % edFieldCount
		case "k", "up":
			m.editor.field = (m.editor.field - 1 + edFieldCount) % edFieldCount
		case "g":
			m.editor.pending = "g"
		case "G":
			m.editor.field = edFieldCount - 1
		case "d":
			m.editor.pending = "d"
		case "i", "I":
			m.editor.mode = vimInsert
			m.editor.lastJ = time.Time{}
			cmd := m.editor.focusCurrentField(true)
			return m, cmd
		case "a", "A", "enter":
			m.editor.mode = vimInsert
			m.editor.lastJ = time.Time{}
			cmd := m.editor.focusCurrentField(false)
			return m, cmd
		case "c", "C":
			m.editor.clearCurrentField()
			m.editor.mode = vimInsert
			m.editor.lastJ = time.Time{}
			cmd := m.editor.focusCurrentField(false)
			return m, cmd
		case "u":
			m.editor.resetToOrig()
			m.statusMsg = "Reverted changes"
			m.statusErr = false
		case "ctrl+s":
			m.savePreviewEditor()
		case ":":
			m.editor.mode = vimCommand
			m.editor.exIn.SetValue("")
			cmd := m.editor.exIn.Focus()
			return m, cmd
		}
		return m, nil
	}
}

func (m Model) renderPreviewEditor(innerW, innerH int) string {
	contentW := innerW - 2
	if contentW < 16 {
		contentW = 16
	}

	// Keep inputs sized cleanly inside the right column
	ed := m.editor
	inW := maxInt(10, contentW-4)
	ed.descIn.Width = inW
	ed.tagsIn.Width = inW
	ed.shellIn.Width = inW
	ed.workDirIn.Width = inW
	ed.outputIn.Width = inW
	ed.exIn.Width = maxInt(10, contentW-3)
	ed.cmdIn.SetWidth(maxInt(10, contentW-2))
	cmdH := 4
	if innerH < 20 {
		cmdH = 3
	}
	ed.cmdIn.SetHeight(cmdH)

	var b strings.Builder
	title := "Edit Snippet"
	if ed.orig.Filename != "" {
		title += " · " + truncateWidth(filepath.Base(ed.orig.Filename), maxInt(8, contentW-18))
	}
	if ed.dirty {
		b.WriteString(styleLabel.Render(title) + " " + styleParamToken.Render("[+]") + "\n")
	} else {
		b.WriteString(styleLabel.Render(title) + "\n")
	}
	b.WriteString(styleDim.Render(strings.Repeat("─", contentW)) + "\n")

	renderLabel := func(idx int, name string) string {
		if ed.field == idx {
			if ed.mode == vimInsert {
				return styleParamToken.Render("▸ " + name + " [INS]")
			}
			return styleLabel.Render("▸ " + name)
		}
		return styleDim.Render("  " + name)
	}

	renderSingleField := func(idx int, name string, ti textinput.Model, styleVal lipgloss.Style) {
		b.WriteString(renderLabel(idx, name) + "\n")
		if ed.field == idx && ed.mode == vimInsert {
			b.WriteString("  " + lipgloss.NewStyle().MaxWidth(contentW-2).Render(ti.View()) + "\n")
		} else {
			val := strings.TrimSpace(ti.Value())
			if val == "" {
				b.WriteString("  " + styleDim.Render("(empty)") + "\n")
			} else {
				b.WriteString("  " + styleVal.Render(truncateWidth(val, contentW-2)) + "\n")
			}
		}
	}

	renderSingleField(edFieldDesc, "Description", ed.descIn, styleLabel)

	// Command multiline field
	b.WriteString(renderLabel(edFieldCmd, "Command") + "\n")
	if ed.field == edFieldCmd && ed.mode == vimInsert {
		b.WriteString(styleCommandBox.Width(contentW).MaxWidth(contentW).Render(ed.cmdIn.View()) + "\n")
	} else {
		cmdVal := ed.cmdIn.Value()
		if strings.TrimSpace(cmdVal) == "" {
			b.WriteString(styleCommandBox.Width(contentW).MaxWidth(contentW).Render(styleDim.Render("(empty)")) + "\n")
		} else {
			wrapped := hardWrapHighlightedCommand(cmdVal, maxInt(8, contentW-2))
			wLines := strings.Split(wrapped, "\n")
			if len(wLines) > cmdH {
				wLines = append(wLines[:cmdH-1], styleDim.Render("…"))
				wrapped = strings.Join(wLines, "\n")
			}
			b.WriteString(styleCommandBox.Width(contentW).MaxWidth(contentW).Render(wrapped) + "\n")
		}
	}

	// Tags field (show magenta pills in Normal mode, textinput in Insert mode)
	b.WriteString(renderLabel(edFieldTags, "Tags") + "\n")
	if ed.field == edFieldTags && ed.mode == vimInsert {
		b.WriteString("  " + lipgloss.NewStyle().MaxWidth(contentW-2).Render(ed.tagsIn.View()) + "\n")
	} else {
		tags := strings.Fields(strings.ReplaceAll(ed.tagsIn.Value(), ",", " "))
		if len(tags) == 0 {
			b.WriteString("  " + styleDim.Render("(none)") + "\n")
		} else {
			var tline strings.Builder
			tline.WriteString("  ")
			col := 2
			for ti, t := range tags {
				pill := " " + truncateWidth(t, maxInt(4, contentW-6)) + " "
				pw := lipgloss.Width(pill)
				if ti > 0 && col+1+pw > contentW {
					break
				}
				if ti > 0 {
					tline.WriteByte(' ')
					col++
				}
				tline.WriteString(styleTagPill.Render(pill))
				col += pw
			}
			b.WriteString(tline.String() + "\n")
		}
	}

	renderSingleField(edFieldShell, "Shell", ed.shellIn, lipgloss.NewStyle())
	renderSingleField(edFieldWorkDir, "WorkDir", ed.workDirIn, lipgloss.NewStyle())
	renderSingleField(edFieldOutput, "Output", ed.outputIn, styleDim)

	// Footer: Vim ex-command prompt or compact key hint
	var footer string
	if ed.mode == vimCommand {
		footer = styleParamToken.Render(lipgloss.NewStyle().MaxWidth(contentW).Render(ed.exIn.View()))
	} else if ed.mode == vimInsert {
		footer = styleDim.Render(truncateWidth("jk/Esc:normal  Ctrl+S:save", contentW))
	} else {
		footer = styleDim.Render(truncateWidth("j/k:nav  i/a:edit  c/dd:clr  u:undo  :wq/Ctrl+S  h:back", contentW))
	}

	bodyStr := strings.TrimRight(b.String(), "\n")
	bodyLines := strings.Split(bodyStr, "\n")
	maxBody := innerH - 2
	if maxBody < 1 {
		maxBody = 1
	}
	if len(bodyLines) > maxBody {
		bodyLines = bodyLines[:maxBody]
	}
	for len(bodyLines) < maxBody {
		bodyLines = append(bodyLines, "")
	}
	bodyLines = append(bodyLines, styleDim.Render(strings.Repeat("─", contentW)), footer)

	return stylePaneFocused.Width(innerW).MaxWidth(innerW + 2).Height(innerH).MaxHeight(innerH + 2).Render(strings.Join(bodyLines, "\n"))
}

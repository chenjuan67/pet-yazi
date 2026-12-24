package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/path"
	"github.com/knqyf263/pet/snippet"
	"github.com/pelletier/go-toml"
)

type pendingEditRetry struct {
	isNew    bool
	orig     snippet.SnippetInfo
	origText string
	tmpPath  string
	errMsg   string
}

type singleEditDoneMsg struct {
	isNew    bool
	orig     snippet.SnippetInfo
	origText string
	tmpPath  string
	execErr  error
}

type fullFileEditDoneMsg struct {
	filePath string
	before   string
	execErr  error
}

// --- TOML formatting & strict validation ---

func escapeTOMLBasicString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\b':
			b.WriteString(`\b`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\f':
			b.WriteString(`\f`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func formatTOMLValueString(s string, allowMultiline bool) string {
	if !allowMultiline || !strings.Contains(s, "\n") {
		return escapeTOMLBasicString(s)
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	var b strings.Builder
	b.WriteString("\"\"\"\n")
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '\r':
			b.WriteString(`\r`)
		case '"':
			if i+2 < len(runes) && runes[i+1] == '"' && runes[i+2] == '"' {
				b.WriteString(`\"\"\"`)
				i += 2
			} else if i == len(runes)-1 {
				b.WriteString(`\"`)
			} else {
				b.WriteRune('"')
			}
		default:
			if r < 0x20 && r != '\n' && r != '\t' {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteString(`"""`)
	return b.String()
}

func formatTOMLStringArray(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	parts := make([]string, len(items))
	for i, it := range items {
		parts[i] = escapeTOMLBasicString(it)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// formatSnippetTOML renders a single SnippetInfo in the canonical [[snippets]] TOML format.
func formatSnippetTOML(s snippet.SnippetInfo) string {
	var b strings.Builder
	b.WriteString("[[snippets]]\n")
	b.WriteString("  description = " + formatTOMLValueString(s.Description, false) + "\n")
	b.WriteString("  command = " + formatTOMLValueString(s.Command, true) + "\n")
	b.WriteString("  tag = " + formatTOMLStringArray(s.Tag) + "\n")
	if len(s.Shell) > 0 {
		b.WriteString("  shell = " + formatTOMLStringArray(s.Shell) + "\n")
	}
	if s.WorkDir != "" {
		b.WriteString("  workdir = " + formatTOMLValueString(s.WorkDir, false) + "\n")
	}
	if s.Output != "" {
		b.WriteString("  output = " + formatTOMLValueString(s.Output, true) + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// ParseSnippetTOML strictly validates raw TOML text and returns a single SnippetInfo.
// Accepts both [[snippets]] / [[Snippets]] table-array form and bare top-level keys,
// rejecting syntax errors, unknown keys, wrong types, multiple entries, or empty required fields.
func ParseSnippetTOML(raw string, orig snippet.SnippetInfo) (snippet.SnippetInfo, error) {
	return parseSnippetTOML(raw, orig)
}

// parseSnippetTOML strictly validates raw TOML text and returns a single SnippetInfo.
// Accepts both [[snippets]] / [[Snippets]] table-array form and bare top-level keys,
// rejecting syntax errors, unknown keys, wrong types, multiple entries, or empty required fields.
func parseSnippetTOML(raw string, orig snippet.SnippetInfo) (snippet.SnippetInfo, error) {
	if strings.TrimSpace(raw) == "" {
		return snippet.SnippetInfo{}, fmt.Errorf("TOML content cannot be empty")
	}

	tree, err := toml.Load(raw)
	if err != nil {
		return snippet.SnippetInfo{}, fmt.Errorf("invalid TOML: %v", err)
	}

	root := tree.ToMap()
	if len(root) == 0 {
		return snippet.SnippetInfo{}, fmt.Errorf("TOML contains no snippet fields")
	}

	var fields map[string]interface{}
	var snippetsKey string
	for k := range root {
		if strings.EqualFold(k, "snippets") {
			if snippetsKey != "" {
				return snippet.SnippetInfo{}, fmt.Errorf("duplicate snippets table (%q and %q)", snippetsKey, k)
			}
			snippetsKey = k
		}
	}

	if snippetsKey != "" {
		if len(root) > 1 {
			for k := range root {
				if k != snippetsKey {
					return snippet.SnippetInfo{}, fmt.Errorf("unexpected top-level key %q outside [[%s]]", k, snippetsKey)
				}
			}
		}
		arr, ok := root[snippetsKey].([]interface{})
		if !ok {
			return snippet.SnippetInfo{}, fmt.Errorf("[[%s]] must be an array of tables", snippetsKey)
		}
		if len(arr) != 1 {
			return snippet.SnippetInfo{}, fmt.Errorf("expected exactly 1 [[%s]] entry, got %d", snippetsKey, len(arr))
		}
		m, ok := arr[0].(map[string]interface{})
		if !ok {
			return snippet.SnippetInfo{}, fmt.Errorf("invalid [[%s]] table entry", snippetsKey)
		}
		fields = m
	} else {
		fields = root
	}

	updated := snippet.SnippetInfo{
		Filename: orig.Filename,
	}

	asString := func(key string, v interface{}) (string, error) {
		s, ok := v.(string)
		if !ok {
			return "", fmt.Errorf("field %q must be a string", key)
		}
		return s, nil
	}
	asStringSlice := func(key string, v interface{}) ([]string, error) {
		arr, ok := v.([]interface{})
		if !ok {
			return nil, fmt.Errorf("field %q must be an array of strings", key)
		}
		out := make([]string, 0, len(arr))
		for _, item := range arr {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("field %q elements must be strings", key)
			}
			s = strings.TrimSpace(s)
			if s != "" {
				out = append(out, s)
			}
		}
		return out, nil
	}

	seenCanonical := make(map[string]string, len(fields))
	for k, v := range fields {
		canon := strings.ToLower(k)
		if prev, dup := seenCanonical[canon]; dup {
			return snippet.SnippetInfo{}, fmt.Errorf("duplicate field %q and %q", prev, k)
		}
		seenCanonical[canon] = k

		switch canon {
		case "description":
			s, err := asString(k, v)
			if err != nil {
				return snippet.SnippetInfo{}, err
			}
			updated.Description = strings.TrimSpace(s)
		case "command":
			s, err := asString(k, v)
			if err != nil {
				return snippet.SnippetInfo{}, err
			}
			updated.Command = strings.TrimSpace(s)
		case "tag":
			sl, err := asStringSlice(k, v)
			if err != nil {
				return snippet.SnippetInfo{}, err
			}
			updated.Tag = sl
		case "shell":
			sl, err := asStringSlice(k, v)
			if err != nil {
				return snippet.SnippetInfo{}, err
			}
			updated.Shell = sl
		case "workdir":
			s, err := asString(k, v)
			if err != nil {
				return snippet.SnippetInfo{}, err
			}
			updated.WorkDir = strings.TrimSpace(s)
		case "output":
			s, err := asString(k, v)
			if err != nil {
				return snippet.SnippetInfo{}, err
			}
			updated.Output = strings.TrimSpace(s)
		default:
			return snippet.SnippetInfo{}, fmt.Errorf("unknown field %q (allowed: description, command, tag, output, shell, workdir)", k)
		}
	}

	if updated.Description == "" {
		return snippet.SnippetInfo{}, fmt.Errorf("description cannot be empty")
	}
	if updated.Command == "" {
		return snippet.SnippetInfo{}, fmt.Errorf("command cannot be empty")
	}

	return updated, nil
}

// --- External editor launching via tea.ExecProcess (Yazi-style) ---

func resolveEditorCommand() string {
	if ed := strings.TrimSpace(config.Conf.General.Editor); ed != "" {
		return ed
	}
	if ed := strings.TrimSpace(os.Getenv("EDITOR")); ed != "" {
		return ed
	}
	return "vim"
}

func buildEditorExecCmd(filePath string) (*exec.Cmd, error) {
	parts := strings.Fields(resolveEditorCommand())
	if len(parts) == 0 {
		return nil, fmt.Errorf("editor command is empty")
	}
	args := append([]string{}, parts[1:]...)
	args = append(args, filePath)
	return exec.Command(parts[0], args...), nil
}

// FormatNewSnippetTemplate builds the starter TOML template opened in Vim when creating a new snippet.
// If initialCmd is non-empty (e.g. from `p save`), it is pre-filled into the command field.
func FormatNewSnippetTemplate(defaultTags []string, initialCmd string) string {
	var b strings.Builder
	b.WriteString("[[snippets]]\n")
	b.WriteString("  description = \"\"\n")
	b.WriteString("  command = " + formatTOMLValueString(initialCmd, true) + "\n")
	b.WriteString("  tag = " + formatTOMLStringArray(defaultTags) + "\n")
	b.WriteString("  # Optional fields:\n")
	b.WriteString("  # output = \"\"\n")
	b.WriteString("  # shell = [\"bash\", \"-c\"]\n")
	b.WriteString("  # workdir = \"\"\n")
	return b.String()
}

// formatNewSnippetTemplate builds the starter TOML template opened in Vim when pressing 'a'.
func formatNewSnippetTemplate(defaultTags []string) string {
	return FormatNewSnippetTemplate(defaultTags, "")
}

func (m *Model) launchNewSnippetEdit() tea.Cmd {
	var defaultTags []string
	if cat := m.activeCategory(); cat.Kind == CategoryTag && cat.Name != "" {
		defaultTags = []string{cat.Name}
	}
	origText := formatNewSnippetTemplate(defaultTags)
	target := snippet.SnippetInfo{
		Filename: config.Conf.General.SnippetFile,
	}
	return m.openTempTOMLEditor(true, target, origText)
}

func (m *Model) launchSingleSnippetEdit(target snippet.SnippetInfo) tea.Cmd {
	origText := formatSnippetTOML(target) + "\n"
	return m.openTempTOMLEditor(false, target, origText)
}

func (m *Model) openTempTOMLEditor(isNew bool, target snippet.SnippetInfo, origText string) tea.Cmd {
	prefix := "pet-edit-*.toml"
	if isNew {
		prefix = "pet-new-*.toml"
	}
	tmp, err := os.CreateTemp("", prefix)
	if err != nil {
		m.statusMsg = fmt.Sprintf("Failed to create temp file: %v", err)
		m.statusErr = true
		return nil
	}
	tmpPath := tmp.Name()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		m.statusMsg = fmt.Sprintf("Failed to set temp file permissions: %v", err)
		m.statusErr = true
		return nil
	}
	if _, err := tmp.WriteString(origText); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		m.statusMsg = fmt.Sprintf("Failed to write temp file: %v", err)
		m.statusErr = true
		return nil
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		m.statusMsg = fmt.Sprintf("Failed to close temp file: %v", err)
		m.statusErr = true
		return nil
	}

	cmd, err := buildEditorExecCmd(tmpPath)
	if err != nil {
		_ = os.Remove(tmpPath)
		m.statusMsg = fmt.Sprintf("Editor error: %v", err)
		m.statusErr = true
		return nil
	}

	return tea.ExecProcess(cmd, func(execErr error) tea.Msg {
		return singleEditDoneMsg{
			isNew:    isNew,
			orig:     target,
			origText: origText,
			tmpPath:  tmpPath,
			execErr:  execErr,
		}
	})
}

func (m *Model) reopenSingleSnippetEdit(retry *pendingEditRetry) tea.Cmd {
	if retry == nil {
		return nil
	}
	cmd, err := buildEditorExecCmd(retry.tmpPath)
	if err != nil {
		m.statusMsg = fmt.Sprintf("Editor error: %v", err)
		m.statusErr = true
		return nil
	}
	isNew := retry.isNew
	orig := retry.orig
	origText := retry.origText
	tmpPath := retry.tmpPath
	return tea.ExecProcess(cmd, func(execErr error) tea.Msg {
		return singleEditDoneMsg{
			isNew:    isNew,
			orig:     orig,
			origText: origText,
			tmpPath:  tmpPath,
			execErr:  execErr,
		}
	})
}

func (m *Model) handleSingleEditDone(msg singleEditDoneMsg) tea.Cmd {
	if msg.execErr != nil {
		_ = os.Remove(msg.tmpPath)
		m.editRetry = nil
		m.mode = modeBrowse
		m.statusMsg = fmt.Sprintf("Editor failed: %v", msg.execErr)
		m.statusErr = true
		return nil
	}

	data, err := os.ReadFile(msg.tmpPath)
	if err != nil {
		_ = os.Remove(msg.tmpPath)
		m.editRetry = nil
		m.mode = modeBrowse
		m.statusMsg = fmt.Sprintf("Read edited file failed: %v", err)
		m.statusErr = true
		return nil
	}

	editedRaw := string(data)
	normEdited := strings.TrimRight(strings.ReplaceAll(editedRaw, "\r\n", "\n"), "\n")
	normOrig := strings.TrimRight(strings.ReplaceAll(msg.origText, "\r\n", "\n"), "\n")
	if normEdited == normOrig {
		_ = os.Remove(msg.tmpPath)
		m.editRetry = nil
		m.mode = modeBrowse
		if msg.isNew {
			m.statusMsg = "Canceled"
		} else {
			m.statusMsg = "No changes"
		}
		m.statusErr = false
		return nil
	}

	updated, err := parseSnippetTOML(editedRaw, msg.orig)
	if err != nil {
		// Keep temp file so user can press e/Enter to fix the TOML without losing edits
		m.editRetry = &pendingEditRetry{
			isNew:    msg.isNew,
			orig:     msg.orig,
			origText: msg.origText,
			tmpPath:  msg.tmpPath,
			errMsg:   err.Error(),
		}
		m.mode = modeEditError
		m.statusMsg = "Invalid TOML — press [e/Enter] to re-edit or [Esc] to discard"
		m.statusErr = true
		return nil
	}

	if msg.isNew {
		var existing snippet.Snippets
		if err := existing.Load(false); err != nil {
			m.editRetry = &pendingEditRetry{
				isNew:    true,
				orig:     msg.orig,
				origText: msg.origText,
				tmpPath:  msg.tmpPath,
				errMsg:   err.Error(),
			}
			m.mode = modeEditError
			m.statusMsg = "Save failed — press [e/Enter] to re-edit or [Esc] to discard"
			m.statusErr = true
			return nil
		}
		for _, s := range existing.Snippets {
			if s.Description == updated.Description {
				m.editRetry = &pendingEditRetry{
					isNew:    true,
					orig:     msg.orig,
					origText: msg.origText,
					tmpPath:  msg.tmpPath,
					errMsg:   fmt.Sprintf("snippet [%s] already exists", updated.Description),
				}
				m.mode = modeEditError
				m.statusMsg = "Duplicate description — press [e/Enter] to re-edit or [Esc] to discard"
				m.statusErr = true
				return nil
			}
		}
		updated.Filename = config.Conf.General.SnippetFile
		existing.Snippets = append(existing.Snippets, updated)
		if err := existing.Save(); err != nil {
			m.editRetry = &pendingEditRetry{
				isNew:    true,
				orig:     msg.orig,
				origText: msg.origText,
				tmpPath:  msg.tmpPath,
				errMsg:   err.Error(),
			}
			m.mode = modeEditError
			m.statusMsg = "Save failed — press [e/Enter] to re-edit or [Esc] to discard"
			m.statusErr = true
			return nil
		}
	} else {
		if err := snippet.UpdateInFile(msg.orig, updated); err != nil {
			m.editRetry = &pendingEditRetry{
				isNew:    false,
				orig:     msg.orig,
				origText: msg.origText,
				tmpPath:  msg.tmpPath,
				errMsg:   err.Error(),
			}
			m.mode = modeEditError
			m.statusMsg = "Save failed — press [e/Enter] to re-edit or [Esc] to discard"
			m.statusErr = true
			return nil
		}
	}

	_ = os.Remove(msg.tmpPath)
	m.editRetry = nil
	m.mode = modeBrowse
	m.reloadSnippetsFromDisk()
	targetKey := snippet.SnippetKey(updated)
	for i, s := range m.filtered {
		if snippet.SnippetKey(s) == targetKey {
			m.cursor = i
			m.ensureCursorVisible()
			break
		}
	}
	if msg.isNew {
		m.statusMsg = fmt.Sprintf("Added [%s]", updated.Description)
	} else {
		m.statusMsg = "Saved"
	}
	m.statusErr = false
	return m.maybeSyncMainFile(updated.Filename)
}

func (m *Model) launchFullFileEdit(target snippet.SnippetInfo) tea.Cmd {
	targetFile := target.Filename
	if targetFile == "" {
		targetFile = config.Conf.General.SnippetFile
	}
	absPath, err := path.NewAbsolutePath(targetFile)
	if err != nil {
		m.statusMsg = fmt.Sprintf("Invalid file path: %v", err)
		m.statusErr = true
		return nil
	}
	beforeBytes, _ := os.ReadFile(absPath.Get())
	cmd, err := buildEditorExecCmd(absPath.Get())
	if err != nil {
		m.statusMsg = fmt.Sprintf("Editor error: %v", err)
		m.statusErr = true
		return nil
	}
	fp := absPath.Get()
	before := string(beforeBytes)
	return tea.ExecProcess(cmd, func(execErr error) tea.Msg {
		return fullFileEditDoneMsg{
			filePath: fp,
			before:   before,
			execErr:  execErr,
		}
	})
}

func (m *Model) handleFullFileEditDone(msg fullFileEditDoneMsg) tea.Cmd {
	if msg.execErr != nil {
		m.statusMsg = fmt.Sprintf("Editor failed: %v", msg.execErr)
		m.statusErr = true
		return nil
	}
	afterBytes, err := os.ReadFile(msg.filePath)
	if err != nil {
		m.statusMsg = fmt.Sprintf("Reload failed: %v", err)
		m.statusErr = true
		return nil
	}
	if string(afterBytes) == msg.before {
		m.statusMsg = "No changes"
		m.statusErr = false
		return nil
	}
	m.reloadSnippetsFromDisk()
	if !m.statusErr {
		m.statusMsg = "Reloaded"
		m.statusErr = false
	}
	return m.maybeSyncMainFile(msg.filePath)
}

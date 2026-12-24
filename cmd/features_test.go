package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func resetFlags() {
	config.Flag = config.FlagConfig{}
}

func TestNew_NonInteractiveFlagsAndStdin(t *testing.T) {
	origConf := config.Conf
	defer func() {
		config.Conf = origConf
		resetFlags()
	}()

	tmpDir := t.TempDir()
	snippetFile := filepath.Join(tmpDir, "snippet.toml")
	saveSnippetsToFile(t, snippetFile, snippet.Snippets{})

	config.Conf.General.SnippetFile = snippetFile
	config.Conf.General.DisableProjectSnippets = true

	// 1. Non-interactive with args + flags
	resetFlags()
	config.Flag.Description = "list files"
	config.Flag.Tags = "fs,linux"
	config.Flag.Shell = "sh -c"
	config.Flag.WorkDir = tmpDir

	var out bytes.Buffer
	err := _new(&MockReadCloser{strings.NewReader("")}, &out, []string{"ls", "-la"})
	require.NoError(t, err)

	// 2. Non-interactive reading command from stdin
	resetFlags()
	config.Flag.Description = "from pipe"
	config.Flag.Tags = "pipe"
	err = _new(&MockReadCloser{strings.NewReader("echo piped\n")}, &out, nil)
	require.NoError(t, err)

	var loaded snippet.Snippets
	loadSnippetsFromFile(t, snippetFile, &loaded)
	require.Len(t, loaded.Snippets, 2)

	assert.Equal(t, "list files", loaded.Snippets[0].Description)
	assert.Equal(t, "ls -la", loaded.Snippets[0].Command)
	assert.Equal(t, []string{"fs", "linux"}, loaded.Snippets[0].Tag)
	assert.Equal(t, []string{"sh", "-c"}, loaded.Snippets[0].Shell)
	assert.Equal(t, tmpDir, loaded.Snippets[0].WorkDir)

	assert.Equal(t, "from pipe", loaded.Snippets[1].Description)
	assert.Equal(t, "echo piped", loaded.Snippets[1].Command)
	assert.Equal(t, []string{"pipe"}, loaded.Snippets[1].Tag)
}

func TestDeleteSnippets(t *testing.T) {
	origConf := config.Conf
	defer func() {
		config.Conf = origConf
		resetFlags()
	}()

	tmpDir := t.TempDir()
	snippetFile := filepath.Join(tmpDir, "snippet.toml")
	saveSnippetsToFile(t, snippetFile, snippet.Snippets{
		Snippets: []snippet.SnippetInfo{
			{Description: "keep me", Command: "echo keep"},
			{Description: "delete confirm", Command: "echo del1"},
			{Description: "delete force", Command: "echo del2"},
		},
	})
	config.Conf.General.SnippetFile = snippetFile

	var out bytes.Buffer
	targets := []snippet.SnippetInfo{
		{Filename: snippetFile, Description: "keep me", Command: "echo keep"},
		{Filename: snippetFile, Description: "delete confirm", Command: "echo del1"},
	}
	// Decline first ("n"), confirm second ("y")
	err := deleteSnippets(targets, strings.NewReader("n\ny\n"), &out, false)
	require.NoError(t, err)

	// Force delete third without prompt
	err = deleteSnippets([]snippet.SnippetInfo{
		{Filename: snippetFile, Description: "delete force", Command: "echo del2"},
	}, strings.NewReader(""), &out, true)
	require.NoError(t, err)

	var loaded snippet.Snippets
	loadSnippetsFromFile(t, snippetFile, &loaded)
	require.Len(t, loaded.Snippets, 1)
	assert.Equal(t, "keep me", loaded.Snippets[0].Description)
}

func TestList_JSONAndYAML(t *testing.T) {
	origConf := config.Conf
	defer func() {
		config.Conf = origConf
		resetFlags()
	}()

	tmpDir := t.TempDir()
	snippetFile := filepath.Join(tmpDir, "snippet.toml")
	saveSnippetsToFile(t, snippetFile, snippet.Snippets{
		Snippets: []snippet.SnippetInfo{
			{Description: "hello", Command: "echo hi", Tag: []string{"demo"}},
		},
	})
	config.Conf.General.SnippetFile = snippetFile
	config.Conf.General.DisableProjectSnippets = true

	// JSON output
	resetFlags()
	config.Flag.JSON = true
	var jsonBuf bytes.Buffer
	require.NoError(t, _list(&jsonBuf))

	var parsedJSON snippet.Snippets
	require.NoError(t, json.Unmarshal(jsonBuf.Bytes(), &parsedJSON))
	require.Len(t, parsedJSON.Snippets, 1)
	assert.Equal(t, "hello", parsedJSON.Snippets[0].Description)

	// YAML output via -o yaml
	resetFlags()
	config.Flag.OutputFormat = "yaml"
	var yamlBuf bytes.Buffer
	require.NoError(t, _list(&yamlBuf))

	var parsedYAML snippet.Snippets
	require.NoError(t, yaml.Unmarshal(yamlBuf.Bytes(), &parsedYAML))
	require.Len(t, parsedYAML.Snippets, 1)
	assert.Equal(t, "echo hi", parsedYAML.Snippets[0].Command)

	// Conflicting flags
	resetFlags()
	config.Flag.JSON = true
	config.Flag.YAML = true
	assert.Error(t, _list(&bytes.Buffer{}))
}

func TestPrev_PrintAndExecuteWithWorkDirOverride(t *testing.T) {
	defer resetFlags()

	histFile := filepath.Join(t.TempDir(), "last_exec.json")
	t.Setenv("PET_HISTORY_FILE", histFile)

	workDir := t.TempDir()
	// Resolve symlinks on macOS/Linux tmpdir if any
	realWorkDir, err := filepath.EvalSymlinks(workDir)
	require.NoError(t, err)

	require.NoError(t, snippet.SaveLastExec(snippet.LastExec{
		Description: "print cwd",
		RawCommand:  "pwd",
		Command:     "pwd",
		Shell:       []string{"sh", "-c"},
		WorkDir:     realWorkDir,
	}))

	// 1. Print only
	resetFlags()
	config.Flag.PrintOnly = true
	var printBuf bytes.Buffer
	require.NoError(t, _prev(&MockReadCloser{strings.NewReader("")}, &printBuf))
	assert.Equal(t, "pwd\n", printBuf.String())

	// 2. Execute with WorkDir override
	resetFlags()
	config.Flag.Silent = true
	var execBuf bytes.Buffer
	require.NoError(t, _prev(&MockReadCloser{strings.NewReader("")}, &execBuf))
	assert.Equal(t, realWorkDir, strings.TrimSpace(execBuf.String()))

	// 3. Ensure file is intact
	_, statErr := os.Stat(histFile)
	assert.NoError(t, statErr)
}

func TestSave_ExternalEditorFlow(t *testing.T) {
	origConf := config.Conf
	defer func() {
		config.Conf = origConf
		resetFlags()
	}()

	tmpDir := t.TempDir()
	snippetFile := filepath.Join(tmpDir, "snippet.toml")
	saveSnippetsToFile(t, snippetFile, snippet.Snippets{
		Snippets: []snippet.SnippetInfo{
			{Description: "existing", Command: "echo existing"},
		},
	})
	config.Conf.General.SnippetFile = snippetFile
	config.Conf.General.DisableProjectSnippets = true

	// 1. Unchanged template -> Canceled without touching snippet.toml
	var out bytes.Buffer
	err := _save(strings.NewReader(""), &out, "docker ps -a", []string{"docker"}, func(filePath string, line int) error {
		assert.Equal(t, 2, line)
		data, readErr := os.ReadFile(filePath)
		require.NoError(t, readErr)
		assert.Contains(t, string(data), `command = "docker ps -a"`)
		assert.Contains(t, string(data), `tag = ["docker"]`)
		return nil
	})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "Canceled")

	// 2. Invalid TOML on first try -> retry ('y') -> valid TOML saved atomically
	out.Reset()
	attempt := 0
	err = _save(strings.NewReader("y\n"), &out, "pio run -t compiledb", nil, func(filePath string, line int) error {
		attempt++
		if attempt == 1 {
			return os.WriteFile(filePath, []byte("[[snippets]]\n  description = \"unclosed\n"), 0o600)
		}
		return os.WriteFile(filePath, []byte("[[snippets]]\n  description = \"pio compile\"\n  command = \"pio run -t compiledb\"\n  tag = [\"pio\", \"build\"]\n"), 0o600)
	})
	require.NoError(t, err)
	assert.Equal(t, 2, attempt)
	assert.Contains(t, out.String(), "Invalid snippet TOML")
	assert.Contains(t, out.String(), "Added [pio compile]")

	var loaded snippet.Snippets
	loadSnippetsFromFile(t, snippetFile, &loaded)
	require.Len(t, loaded.Snippets, 2)
	assert.Equal(t, "pio compile", loaded.Snippets[1].Description)
	assert.Equal(t, "pio run -t compiledb", loaded.Snippets[1].Command)
	assert.Equal(t, []string{"pio", "build"}, loaded.Snippets[1].Tag)

	// 3. Duplicate description -> declined ('n') -> Canceled
	out.Reset()
	err = _save(strings.NewReader("n\n"), &out, "echo dup", nil, func(filePath string, line int) error {
		return os.WriteFile(filePath, []byte("[[snippets]]\n  description = \"existing\"\n  command = \"echo dup\"\n"), 0o600)
	})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "already exists")
	assert.Contains(t, out.String(), "Canceled")
}

func TestStats_TextJSONAndYAML(t *testing.T) {
	origConf := config.Conf
	defer func() {
		config.Conf = origConf
		resetFlags()
	}()

	tmpDir := t.TempDir()
	snippetFile := filepath.Join(tmpDir, "snippet.toml")
	frecFile := filepath.Join(tmpDir, "frecency.json")
	t.Setenv("PET_FRECENCY_FILE", frecFile)

	s1 := snippet.SnippetInfo{Description: "pio run", Command: "pio run -t compiledb", Tag: []string{"pio"}}
	s2 := snippet.SnippetInfo{Description: "unused cmd", Command: "echo unused", Tag: []string{"misc"}}
	saveSnippetsToFile(t, snippetFile, snippet.Snippets{Snippets: []snippet.SnippetInfo{s1, s2}})
	config.Conf.General.SnippetFile = snippetFile
	config.Conf.General.DisableProjectSnippets = true

	require.NoError(t, snippet.RecordUsage(s1))
	require.NoError(t, snippet.RecordUsage(s1))

	// 1. Text mode
	resetFlags()
	var textBuf bytes.Buffer
	require.NoError(t, _stats(&textBuf, 10, true))
	textOut := textBuf.String()
	assert.Contains(t, textOut, "Library Statistics")
	assert.Contains(t, textOut, "SNIPPETS")
	assert.Contains(t, textOut, "pio run")
	assert.Contains(t, textOut, "unused cmd")
	assert.Contains(t, textOut, "TAG DISTRIBUTION")

	// 2. JSON mode
	resetFlags()
	config.Flag.JSON = true
	var jsonBuf bytes.Buffer
	require.NoError(t, _stats(&jsonBuf, 10, false))
	var rep snippet.StatsReport
	require.NoError(t, json.Unmarshal(jsonBuf.Bytes(), &rep))
	assert.Equal(t, 2, rep.TotalSnippets)
	assert.Equal(t, 2, rep.TotalUses)
	assert.Equal(t, 1, rep.UsedSnippets)
	assert.Equal(t, 1, rep.UnusedSnippets)
	require.Len(t, rep.TopUsed, 1)
	assert.Equal(t, "pio run", rep.TopUsed[0].Snippet.Description)

	// 3. YAML mode
	resetFlags()
	config.Flag.YAML = true
	var yamlBuf bytes.Buffer
	require.NoError(t, _stats(&yamlBuf, 10, false))
	var repYAML snippet.StatsReport
	require.NoError(t, yaml.Unmarshal(yamlBuf.Bytes(), &repYAML))
	assert.Equal(t, 2, repYAML.TotalSnippets)
	assert.Equal(t, 2, repYAML.TotalUses)
}

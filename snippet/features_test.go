package snippet

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/knqyf263/pet/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscoverProjectSnippetFiles(t *testing.T) {
	root := t.TempDir()
	// Outside git repo (should NOT be discovered when stopping at .git)
	require.NoError(t, os.WriteFile(filepath.Join(root, ".pet.toml"), []byte(""), 0o600))

	repoRoot := filepath.Join(root, "repo")
	subDir := filepath.Join(repoRoot, "services", "api")
	require.NoError(t, os.MkdirAll(filepath.Join(repoRoot, ".git"), 0o755))
	require.NoError(t, os.MkdirAll(subDir, 0o755))

	repoPet := filepath.Join(repoRoot, ".pet.toml")
	subPet := filepath.Join(subDir, ".pet.toml")
	require.NoError(t, os.WriteFile(repoPet, []byte(""), 0o600))
	require.NoError(t, os.WriteFile(subPet, []byte(""), 0o600))

	found := DiscoverProjectSnippetFiles(subDir)
	assert.Equal(t, []string{subPet, repoPet}, found)
}

func TestLoad_IncludesProjectPetToml(t *testing.T) {
	origCwd, err := os.Getwd()
	require.NoError(t, err)
	defer func() { _ = os.Chdir(origCwd) }()

	origConf := config.Conf
	defer func() { config.Conf = origConf }()

	tmpDir := t.TempDir()
	mainFile := filepath.Join(tmpDir, "main.toml")
	createSnippetFile(t, mainFile, &Snippets{
		Snippets: []SnippetInfo{{Description: "global", Command: "echo global"}},
	})

	projDir := filepath.Join(tmpDir, "proj")
	require.NoError(t, os.MkdirAll(filepath.Join(projDir, ".git"), 0o755))
	projFile := filepath.Join(projDir, ".pet.toml")
	createSnippetFile(t, projFile, &Snippets{
		Snippets: []SnippetInfo{{Description: "project-build", Command: "make build", WorkDir: projDir}},
	})

	config.Conf.General.SnippetFile = mainFile
	config.Conf.General.SnippetDirs = nil
	config.Conf.General.SortBy = ""
	config.Conf.General.DisableProjectSnippets = false

	require.NoError(t, os.Chdir(projDir))

	var s Snippets
	require.NoError(t, s.Load(true))
	require.Len(t, s.Snippets, 2)
	assert.Equal(t, "global", s.Snippets[0].Description)
	assert.Equal(t, "project-build", s.Snippets[1].Description)
	assert.Equal(t, projDir, s.Snippets[1].WorkDir)

	// Disabling project snippets should only load main file
	config.Conf.General.DisableProjectSnippets = true
	var s2 Snippets
	require.NoError(t, s2.Load(true))
	require.Len(t, s2.Snippets, 1)
	assert.Equal(t, "global", s2.Snippets[0].Description)
}

func TestFrecencySorting(t *testing.T) {
	origConf := config.Conf
	defer func() { config.Conf = origConf }()

	frecFile := filepath.Join(t.TempDir(), "frecency.json")
	t.Setenv("PET_FRECENCY_FILE", frecFile)

	sA := SnippetInfo{Description: "A", Command: "echo A"}
	sB := SnippetInfo{Description: "B", Command: "echo B"}
	sC := SnippetInfo{Description: "C", Command: "echo C"}

	now := time.Now().UTC()
	// B used 5 times recently -> highest score
	for i := 0; i < 5; i++ {
		require.NoError(t, RecordUsageAt(sB, now.Add(-1*time.Hour)))
	}
	// C used once 30 days ago -> low decayed score
	require.NoError(t, RecordUsageAt(sC, now.Add(-30*24*time.Hour)))
	// A never used -> 0 score

	config.Conf.General.SortBy = "frecency"
	list := &Snippets{Snippets: []SnippetInfo{sA, sC, sB}}
	list.Order()
	assert.Equal(t, []string{"B", "C", "A"}, []string{
		list.Snippets[0].Description,
		list.Snippets[1].Description,
		list.Snippets[2].Description,
	})

	config.Conf.General.SortBy = "-frecency"
	list.Order()
	assert.Equal(t, []string{"A", "C", "B"}, []string{
		list.Snippets[0].Description,
		list.Snippets[1].Description,
		list.Snippets[2].Description,
	})
}

func TestLastExecHistory(t *testing.T) {
	histFile := filepath.Join(t.TempDir(), "last_exec.json")
	t.Setenv("PET_HISTORY_FILE", histFile)

	want := LastExec{
		Description: "deploy",
		RawCommand:  "deploy --env <env=prod>",
		Command:     "deploy --env staging",
		Params:      map[string]string{"env": "staging"},
		Shell:       []string{"bash", "-c"},
		WorkDir:     "/tmp",
		ExecutedAt:  time.Now().UTC().Truncate(time.Second),
	}
	require.NoError(t, SaveLastExec(want))

	got, err := LoadLastExec()
	require.NoError(t, err)
	assert.Equal(t, want.Description, got.Description)
	assert.Equal(t, want.RawCommand, got.RawCommand)
	assert.Equal(t, want.Command, got.Command)
	assert.Equal(t, want.Params, got.Params)
	assert.Equal(t, want.Shell, got.Shell)
	assert.Equal(t, want.WorkDir, got.WorkDir)
}

func TestDeleteFromFile(t *testing.T) {
	tmpDir := t.TempDir()
	file := filepath.Join(tmpDir, "snippets.toml")
	createSnippetFile(t, file, createSnippets1(file))

	target := SnippetInfo{
		Filename:    file,
		Description: "Test snippet",
		Command:     "echo 'Hello, World!'",
	}
	require.NoError(t, DeleteFromFile(target))

	// Deleting again should fail because it no longer exists
	assert.Error(t, DeleteFromFile(target))

	// Only the second snippet should remain
	config.Conf.General.SnippetFile = file
	config.Conf.General.DisableProjectSnippets = true
	var loaded Snippets
	require.NoError(t, loaded.Load(false))
	require.Len(t, loaded.Snippets, 1)
	assert.Equal(t, "Test snippet 2", loaded.Snippets[0].Description)

	// Delete the last remaining snippet
	require.NoError(t, DeleteFromFile(loaded.Snippets[0]))
	var loaded2 Snippets
	require.NoError(t, loaded2.Load(false))
	assert.Empty(t, loaded2.Snippets)
}

func TestTrustProjectFile_HashInvalidationAndRevoke(t *testing.T) {
	trustFile := filepath.Join(t.TempDir(), "trusted.json")
	t.Setenv("PET_TRUST_FILE", trustFile)

	projDir := t.TempDir()
	projFile := filepath.Join(projDir, ProjectSnippetFileName)
	require.NoError(t, os.WriteFile(projFile, []byte("[[Snippets]]\nDescription = \"a\"\ncommand = \"echo 1\"\n"), 0o600))

	// Global file is always trusted; project .pet.toml starts untrusted
	assert.True(t, IsProjectFileTrusted(filepath.Join(projDir, "snippet.toml")))
	assert.False(t, IsProjectFileTrusted(projFile))

	// Trust project file
	require.NoError(t, TrustProjectFile(projFile))
	assert.True(t, IsProjectFileTrusted(projFile))

	// Modifying file invalidates trust (SHA-256 mismatch)
	require.NoError(t, os.WriteFile(projFile, []byte("[[Snippets]]\nDescription = \"a\"\ncommand = \"echo evil\"\n"), 0o600))
	assert.False(t, IsProjectFileTrusted(projFile))

	// Re-trust then revoke
	require.NoError(t, TrustProjectFile(projFile))
	assert.True(t, IsProjectFileTrusted(projFile))
	require.NoError(t, UntrustProjectFile(projFile))
	assert.False(t, IsProjectFileTrusted(projFile))
}

func TestUpdateInFile_DuplicateCheckAndFrecencyMigration(t *testing.T) {
	frecFile := filepath.Join(t.TempDir(), "frecency.json")
	t.Setenv("PET_FRECENCY_FILE", frecFile)

	tmpDir := t.TempDir()
	file := filepath.Join(tmpDir, "snippets.toml")
	s1 := SnippetInfo{Filename: file, Description: "first", Command: "echo 1"}
	s2 := SnippetInfo{Filename: file, Description: "second", Command: "echo 2"}
	createSnippetFile(t, file, &Snippets{Snippets: []SnippetInfo{s1, s2}})

	require.NoError(t, RecordUsage(s1))
	require.NoError(t, RecordUsage(s1))

	// Renaming s1 to duplicate description "second" must fail
	dup := s1
	dup.Description = "second"
	assert.Error(t, UpdateInFile(s1, dup))

	// Renaming s1 to unique description migrates its frecency entry
	updated := s1
	updated.Description = "first-renamed"
	updated.Command = "echo 1-new"
	require.NoError(t, UpdateInFile(s1, updated))

	store, err := LoadFrecency()
	require.NoError(t, err)
	assert.Equal(t, 0, store.Entries[SnippetKey(s1)].Count)
	assert.Equal(t, 2, store.Entries[SnippetKey(updated)].Count)

	// Deleting removes frecency entry
	require.NoError(t, DeleteFromFile(updated))
	store2, err := LoadFrecency()
	require.NoError(t, err)
	assert.Equal(t, 0, store2.Entries[SnippetKey(updated)].Count)
}

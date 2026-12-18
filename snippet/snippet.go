package snippet

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/path"
	"github.com/pelletier/go-toml"
)

type Snippets struct {
	Snippets []SnippetInfo `json:"snippets" yaml:"snippets"`
}

type SnippetInfo struct {
	Filename    string   `toml:"-" json:"filename,omitempty" yaml:"filename,omitempty"`
	LoadIndex   int      `toml:"-" json:"-" yaml:"-"`
	Description string   `json:"description" yaml:"description"`
	Command     string   `toml:"command,multiline" json:"command" yaml:"command"`
	Tag         []string `json:"tag,omitempty" yaml:"tag,omitempty"`
	Output      string   `json:"output,omitempty" yaml:"output,omitempty"`
	Shell       []string `toml:"shell,omitempty" json:"shell,omitempty" yaml:"shell,omitempty"`
	WorkDir     string   `toml:"workdir,omitempty" json:"workdir,omitempty" yaml:"workdir,omitempty"`
}

// Loads snippets from the main snippet file, snippet directories, and discovered project .pet.toml files
func (snippets *Snippets) Load(includeDirs bool) error {
	// Create a list of snippet files to load snippets from
	var snippetFiles []string
	seenAbs := make(map[string]struct{})

	addFile := func(f string) {
		abs, err := path.NewAbsolutePath(f)
		if err != nil {
			snippetFiles = append(snippetFiles, f)
			return
		}
		clean := filepath.Clean(abs.Get())
		if _, exists := seenAbs[clean]; exists {
			return
		}
		seenAbs[clean] = struct{}{}
		snippetFiles = append(snippetFiles, f)
	}

	// Load snippets from the main snippet file
	snippetFilePath := config.Conf.General.SnippetFile
	absSnippetFilePath, err := path.NewAbsolutePath(snippetFilePath)
	if err != nil {
		return err
	}

	if _, err := os.Stat(absSnippetFilePath.Get()); err == nil {
		addFile(snippetFilePath)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("failed to load snippet file. %v", err)
	} else {
		return fmt.Errorf(
			`snippet file not found. %s
Please run 'pet configure' and provide a correct file path, or remove this
if you only want to provide snippetdirs instead`,
			snippetFilePath,
		)
	}

	if includeDirs {
		// Discover project-level .pet.toml files first if enabled
		if !config.Conf.General.DisableProjectSnippets {
			if cwd, err := os.Getwd(); err == nil {
				for _, pf := range DiscoverProjectSnippetFiles(cwd) {
					addFile(pf)
				}
			}
		}

		for _, dir := range config.Conf.General.SnippetDirs {
			absDir, err := path.NewAbsolutePath(dir)
			if err != nil {
				return err
			}

			if _, err := os.Stat(absDir.Get()); err != nil {
				if os.IsNotExist(err) {
					return fmt.Errorf("snippet directory not found. %s", dir)
				}
			}
			files, err := getFiles(dir)
			if err != nil {
				return fmt.Errorf("failed to list snippet directory %s: %w", dir, err)
			}
			for _, f := range files {
				addFile(f)
			}
		}
	}

	// Read files and load snippets
	for _, file := range snippetFiles {
		absFile, err := path.NewAbsolutePath(file)
		if err != nil {
			return err
		}

		f, err := os.ReadFile(absFile.Get())
		if err != nil {
			return fmt.Errorf("failed to load snippet file. %v", err)
		}

		tmp := Snippets{}
		err = toml.Unmarshal(f, &tmp)
		if err != nil {
			return fmt.Errorf("failed to parse snippet file. %v", err)
		}

		for _, s := range tmp.Snippets {
			s.Filename = file
			s.LoadIndex = len(snippets.Snippets)
			snippets.Snippets = append(snippets.Snippets, s)
		}
	}

	snippets.Order()
	return nil
}

// Save saves the snippets to toml file.
func (snippets *Snippets) Save() error {
	snippetFiles := make(map[string][]SnippetInfo)

	// Need to construct a bunch of snippet files if we have multiple snippet files and then save them all
	for _, snippet := range snippets.Snippets {
		if snippet.Filename == "" {
			// No filename => just save to main snippet file
			snippet.Filename = config.Conf.General.SnippetFile
		}
		snippetFiles[snippet.Filename] = append(snippetFiles[snippet.Filename], snippet)
	}

	// Save all snippet files atomically
	for file, fileSnippets := range snippetFiles {
		absFilePath, err := path.NewAbsolutePath(file)
		if err != nil {
			return fmt.Errorf("failed to save snippet file: %w", err)
		}

		var buf bytes.Buffer
		if err := toml.NewEncoder(&buf).Encode(Snippets{Snippets: fileSnippets}); err != nil {
			return fmt.Errorf("failed to encode snippets while saving snippet file: %w", err)
		}
		if err := path.WriteFileAtomic(absFilePath.Get(), buf.Bytes(), 0o600); err != nil {
			return fmt.Errorf("failed to save snippet file: %w", err)
		}
	}

	return nil
}

// DeleteFromFile removes a matching snippet from its source TOML file and persists the change.
func DeleteFromFile(target SnippetInfo) error {
	file := target.Filename
	if file == "" {
		file = config.Conf.General.SnippetFile
	}
	absFilePath, err := path.NewAbsolutePath(file)
	if err != nil {
		return fmt.Errorf("failed to resolve snippet file path: %v", err)
	}

	data, err := os.ReadFile(absFilePath.Get())
	if err != nil {
		return fmt.Errorf("failed to read snippet file: %v", err)
	}

	var fileSnippets Snippets
	if err := toml.Unmarshal(data, &fileSnippets); err != nil {
		return fmt.Errorf("failed to parse snippet file: %v", err)
	}

	removed := false
	remaining := make([]SnippetInfo, 0, len(fileSnippets.Snippets))
	for _, s := range fileSnippets.Snippets {
		if !removed && s.Description == target.Description && s.Command == target.Command {
			removed = true
			continue
		}
		remaining = append(remaining, s)
	}
	if !removed {
		return fmt.Errorf("snippet [%s] not found in %s", target.Description, file)
	}

	var dataOut []byte
	if len(remaining) > 0 {
		var buf bytes.Buffer
		if err := toml.NewEncoder(&buf).Encode(Snippets{Snippets: remaining}); err != nil {
			return fmt.Errorf("failed to encode snippets: %w", err)
		}
		dataOut = buf.Bytes()
	}
	if err := path.WriteFileAtomic(absFilePath.Get(), dataOut, 0o600); err != nil {
		return fmt.Errorf("failed to write snippet file: %w", err)
	}
	_ = RemoveUsage(target)
	return nil
}

// ToString returns the contents of toml file.
func (snippets *Snippets) ToString() (string, error) {
	var buffer bytes.Buffer
	err := toml.NewEncoder(&buffer).Encode(snippets)
	if err != nil {
		return "", fmt.Errorf("failed to convert struct to TOML string: %v", err)
	}
	return buffer.String(), nil
}

// Order snippets regarding SortBy option defined in config toml
// Prefix "-" reverses the order, default is "recency", "+<expressions>" is the same as "<expression>"
func (snippets *Snippets) Order() {
	sortBy := config.Conf.General.SortBy
	switch {
	case sortBy == "command" || sortBy == "+command":
		sort.Sort(ByCommand(snippets.Snippets))
	case sortBy == "-command":
		sort.Sort(sort.Reverse(ByCommand(snippets.Snippets)))

	case sortBy == "description" || sortBy == "+description":
		sort.Sort(ByDescription(snippets.Snippets))
	case sortBy == "-description":
		sort.Sort(sort.Reverse(ByDescription(snippets.Snippets)))

	case sortBy == "output" || sortBy == "+output":
		sort.Sort(ByOutput(snippets.Snippets))
	case sortBy == "-output":
		sort.Sort(sort.Reverse(ByOutput(snippets.Snippets)))

	case sortBy == "frecency" || sortBy == "+frecency":
		snippets.orderByFrecency(false)
	case sortBy == "-frecency":
		snippets.orderByFrecency(true)

	case sortBy == "-recency":
		snippets.reverse()
	}
}

func (snippets *Snippets) orderByFrecency(reverse bool) {
	store, err := LoadFrecency()
	if err != nil || len(store.Entries) == 0 {
		return
	}
	now := time.Now().UTC()
	sort.SliceStable(snippets.Snippets, func(i, j int) bool {
		si := store.Entries[SnippetKey(snippets.Snippets[i])].Score(now)
		sj := store.Entries[SnippetKey(snippets.Snippets[j])].Score(now)
		if reverse {
			return si < sj
		}
		return si > sj
	})
}

// FilterByTags filters snippets by tags.
func (snippets *Snippets) FilterByTags(tags []string) (filteredSnippets []SnippetInfo) {
	for _, snippet := range snippets.Snippets {
		if len(snippet.Tag) == 0 {
			continue
		}

		for _, tag := range tags {
			if slices.Contains(snippet.Tag, tag) {
				filteredSnippets = append(filteredSnippets, snippet)
				break
			}
		}
	}

	return filteredSnippets
}

func (snippets *Snippets) reverse() {
	for i, j := 0, len(snippets.Snippets)-1; i < j; i, j = i+1, j-1 {
		snippets.Snippets[i], snippets.Snippets[j] = snippets.Snippets[j], snippets.Snippets[i]
	}
}

type ByCommand []SnippetInfo

func (a ByCommand) Len() int           { return len(a) }
func (a ByCommand) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByCommand) Less(i, j int) bool { return a[i].Command > a[j].Command }

type ByDescription []SnippetInfo

func (a ByDescription) Len() int           { return len(a) }
func (a ByDescription) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByDescription) Less(i, j int) bool { return a[i].Description > a[j].Description }

type ByOutput []SnippetInfo

func (a ByOutput) Len() int           { return len(a) }
func (a ByOutput) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByOutput) Less(i, j int) bool { return a[i].Output > a[j].Output }

// UpdateInFile replaces orig with updated in-place inside its source TOML file.
func UpdateInFile(orig, updated SnippetInfo) error {
	targetFile := orig.Filename
	if targetFile == "" {
		targetFile = config.Conf.General.SnippetFile
	}
	absPath, err := path.NewAbsolutePath(targetFile)
	if err != nil {
		return fmt.Errorf("failed to resolve snippet file path: %w", err)
	}

	raw, err := os.ReadFile(absPath.Get())
	if err != nil {
		return fmt.Errorf("failed to read snippet file: %w", err)
	}

	var fileSnippets Snippets
	if err := toml.Unmarshal(raw, &fileSnippets); err != nil {
		return fmt.Errorf("failed to parse snippet file: %w", err)
	}

	origKey := SnippetKey(orig)
	targetIdx := -1
	for i, s := range fileSnippets.Snippets {
		if SnippetKey(s) == origKey {
			targetIdx = i
			break
		}
	}
	if targetIdx < 0 {
		return fmt.Errorf("snippet %q not found in %s", orig.Description, targetFile)
	}

	if updated.Description != orig.Description {
		for i, s := range fileSnippets.Snippets {
			if i != targetIdx && s.Description == updated.Description {
				return fmt.Errorf("snippet [%s] already exists in %s", updated.Description, targetFile)
			}
		}
	}

	updated.Filename = targetFile
	fileSnippets.Snippets[targetIdx] = updated

	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(fileSnippets); err != nil {
		return fmt.Errorf("failed to encode updated snippets: %w", err)
	}
	if err := path.WriteFileAtomic(absPath.Get(), buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("failed to write snippet file: %w", err)
	}

	if newKey := SnippetKey(updated); newKey != origKey {
		_ = MigrateUsage(origKey, newKey)
	}
	return nil
}

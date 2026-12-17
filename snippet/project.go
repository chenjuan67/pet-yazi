package snippet

import (
	"os"
	"path/filepath"
)

const ProjectSnippetFileName = ".pet.toml"

// DiscoverProjectSnippetFiles walks upward from startDir looking for .pet.toml files.
// It stops after reaching a directory containing a .git entry or the filesystem root.
// Results are ordered from closest directory to farthest ancestor.
func DiscoverProjectSnippetFiles(startDir string) []string {
	if startDir == "" {
		return nil
	}

	dir, err := filepath.Abs(startDir)
	if err != nil {
		return nil
	}

	var found []string
	seen := make(map[string]struct{})

	for {
		candidate := filepath.Join(dir, ProjectSnippetFileName)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			if _, ok := seen[candidate]; !ok {
				seen[candidate] = struct{}{}
				found = append(found, candidate)
			}
		}

		// Stop walking once we reach a git repository root.
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			break
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return found
}

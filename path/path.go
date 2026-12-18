package path

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// AbsolutePath represents an interface for an absolute file path.
type AbsolutePath interface {
	Get() string
	Set(newPath string) error
}

// absolutePath is an unexported struct that guarantees the file path is always absolute.
// The `path` field is also unexported to prevent direct access.
type absolutePath struct {
	path string
}

// expandPath expands a relative or tilde-prefixed path string to an absolute path string.
func expandPath(p string) (string, error) {
	if strings.TrimSpace(p) == "" {
		return "", fmt.Errorf("error resolving path - empty path")
	}

	if filepath.IsAbs(p) {
		return p, nil
	}

	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		homedir, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("error resolving home path - unknown home dir: %w", err)
		}
		if p == "~" {
			return homedir, nil
		}
		return filepath.Join(homedir, p[2:]), nil
	}

	abs, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("error resolving relative path %q: %w", p, err)
	}
	return abs, nil
}

// NewAbsolutePath creates a new absolutePath instance from an absolute or relative path string.
func NewAbsolutePath(p string) (AbsolutePath, error) {
	expanded, err := expandPath(p)
	if err != nil {
		return nil, err
	}

	return &absolutePath{path: expanded}, nil
}

// Get returns the absolute file path as a string.
func (ap *absolutePath) Get() string {
	return ap.path
}

// Set updates the absolute file path after expanding and validating it.
func (ap *absolutePath) Set(newPath string) error {
	expanded, err := expandPath(newPath)
	if err != nil {
		return err
	}

	ap.path = expanded
	return nil
}

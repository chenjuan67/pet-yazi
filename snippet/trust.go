package snippet

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/path"
)

const trustFileName = "trusted.json"

// TrustStore tracks trusted project-level .pet.toml files by canonical path and SHA-256 hash.
type TrustStore struct {
	Files map[string]string `json:"files"`
}

// IsProjectSnippetFile reports whether filename refers to a project-level .pet.toml file.
func IsProjectSnippetFile(filename string) bool {
	if filename == "" {
		return false
	}
	return filepath.Base(filename) == ProjectSnippetFileName
}

func getTrustFilePath() (string, error) {
	if envPath := os.Getenv("PET_TRUST_FILE"); envPath != "" {
		return envPath, nil
	}
	dir, err := config.GetDefaultConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, trustFileName), nil
}

func canonicalFileKeyAndHash(filename string) (string, string, error) {
	abs, err := path.NewAbsolutePath(filename)
	if err != nil {
		return "", "", err
	}
	clean := filepath.Clean(abs.Get())
	if real, err := filepath.EvalSymlinks(clean); err == nil {
		clean = filepath.Clean(real)
	}
	data, err := os.ReadFile(clean)
	if err != nil {
		return "", "", err
	}
	sum := sha256.Sum256(data)
	return clean, hex.EncodeToString(sum[:]), nil
}

// LoadTrustStore reads the trusted project files store. Missing files return an empty store.
func LoadTrustStore() (*TrustStore, error) {
	store := &TrustStore{Files: make(map[string]string)}
	fp, err := getTrustFilePath()
	if err != nil {
		return store, err
	}
	data, err := os.ReadFile(fp)
	if err != nil {
		if os.IsNotExist(err) {
			return store, nil
		}
		return store, err
	}
	if len(data) == 0 {
		return store, nil
	}
	if err := json.Unmarshal(data, store); err != nil {
		return &TrustStore{Files: make(map[string]string)}, err
	}
	if store.Files == nil {
		store.Files = make(map[string]string)
	}
	return store, nil
}

// Save writes the trust store to disk atomically with 0600 permissions.
func (ts *TrustStore) Save() error {
	fp, err := getTrustFilePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(ts, "", "  ")
	if err != nil {
		return err
	}
	return path.WriteFileAtomic(fp, data, 0o600)
}

// IsProjectFileTrusted returns true for non-project files, or when a project .pet.toml
// matches its previously approved SHA-256 content hash.
func IsProjectFileTrusted(filename string) bool {
	if !IsProjectSnippetFile(filename) {
		return true
	}
	key, hash, err := canonicalFileKeyAndHash(filename)
	if err != nil {
		return false
	}
	store, err := LoadTrustStore()
	if err != nil {
		return false
	}
	saved, ok := store.Files[key]
	return ok && saved == hash
}

// IsSnippetTrusted returns true when the snippet is from a global/user file or a trusted .pet.toml.
func IsSnippetTrusted(s SnippetInfo) bool {
	return IsProjectFileTrusted(s.Filename)
}

// TrustProjectFile records the current content hash of filename as trusted.
func TrustProjectFile(filename string) error {
	if filename == "" {
		return fmt.Errorf("empty snippet file path")
	}
	key, hash, err := canonicalFileKeyAndHash(filename)
	if err != nil {
		return fmt.Errorf("read %s: %w", filename, err)
	}
	store, err := LoadTrustStore()
	if err != nil {
		store = &TrustStore{Files: make(map[string]string)}
	}
	store.Files[key] = hash
	return store.Save()
}

// UntrustProjectFile removes filename from the trusted store.
func UntrustProjectFile(filename string) error {
	abs, err := path.NewAbsolutePath(filename)
	if err != nil {
		return err
	}
	clean := filepath.Clean(abs.Get())
	if real, err := filepath.EvalSymlinks(clean); err == nil {
		clean = filepath.Clean(real)
	}
	store, err := LoadTrustStore()
	if err != nil {
		return err
	}
	delete(store.Files, clean)
	return store.Save()
}

package snippet

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/path"
)

const (
	frecencyFileName      = "frecency.json"
	frecencyHalfLifeHours = 72.0 // 3-day half-life
)

// FrecencyEntry tracks usage count and last-used timestamp for a snippet.
type FrecencyEntry struct {
	Count    int       `json:"count"`
	LastUsed time.Time `json:"last_used"`
}

// FrecencyStore holds usage records keyed by snippet identity.
type FrecencyStore struct {
	Entries map[string]FrecencyEntry `json:"entries"`
}

// SnippetKey returns a stable key identifying a snippet.
func SnippetKey(s SnippetInfo) string {
	return s.Description + "\x00" + s.Command
}

// Score computes an exponential-decay frecency score at time now.
func (e FrecencyEntry) Score(now time.Time) float64 {
	if e.Count <= 0 {
		return 0
	}
	ageHours := now.Sub(e.LastUsed).Hours()
	if ageHours < 0 {
		ageHours = 0
	}
	decay := math.Exp(-math.Ln2 * ageHours / frecencyHalfLifeHours)
	// Base frequency weighted by recency decay, with a small recency tie-breaker.
	return float64(e.Count)*decay + 0.1*decay
}

func getFrecencyFilePath() (string, error) {
	if envPath := os.Getenv("PET_FRECENCY_FILE"); envPath != "" {
		return envPath, nil
	}
	dir, err := config.GetDefaultConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, frecencyFileName), nil
}

// LoadFrecency reads the frecency store from disk. Missing files return an empty store.
func LoadFrecency() (*FrecencyStore, error) {
	store := &FrecencyStore{Entries: make(map[string]FrecencyEntry)}
	fp, err := getFrecencyFilePath()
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
		return &FrecencyStore{Entries: make(map[string]FrecencyEntry)}, err
	}
	if store.Entries == nil {
		store.Entries = make(map[string]FrecencyEntry)
	}
	return store, nil
}

// Save writes the frecency store to disk atomically.
func (fs *FrecencyStore) Save() error {
	fp, err := getFrecencyFilePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(fs, "", "  ")
	if err != nil {
		return err
	}
	return path.WriteFileAtomic(fp, data, 0o600)
}

// MigrateUsage moves an existing frecency entry from oldKey to newKey when a snippet is edited.
func MigrateUsage(oldKey, newKey string) error {
	if oldKey == "" || newKey == "" || oldKey == newKey {
		return nil
	}
	store, err := LoadFrecency()
	if err != nil {
		return err
	}
	oldEntry, ok := store.Entries[oldKey]
	if !ok {
		return nil
	}
	if existing, exists := store.Entries[newKey]; exists {
		oldEntry.Count += existing.Count
		if existing.LastUsed.After(oldEntry.LastUsed) {
			oldEntry.LastUsed = existing.LastUsed
		}
	}
	store.Entries[newKey] = oldEntry
	delete(store.Entries, oldKey)
	return store.Save()
}

// RemoveUsage removes a snippet's frecency entry when the snippet is deleted.
func RemoveUsage(s SnippetInfo) error {
	store, err := LoadFrecency()
	if err != nil {
		return err
	}
	key := SnippetKey(s)
	if _, ok := store.Entries[key]; !ok {
		return nil
	}
	delete(store.Entries, key)
	return store.Save()
}

// RecordUsage increments the usage count and updates LastUsed for a snippet.
func RecordUsage(s SnippetInfo) error {
	return RecordUsageAt(s, time.Now().UTC())
}

// RecordUsageAt records snippet usage at a specific timestamp (useful for testing).
func RecordUsageAt(s SnippetInfo, now time.Time) error {
	store, err := LoadFrecency()
	if err != nil {
		// Re-initialize on corrupt file so usage tracking self-heals.
		store = &FrecencyStore{Entries: make(map[string]FrecencyEntry)}
	}
	key := SnippetKey(s)
	entry := store.Entries[key]
	entry.Count++
	entry.LastUsed = now.UTC()
	store.Entries[key] = entry
	return store.Save()
}

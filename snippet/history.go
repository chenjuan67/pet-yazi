package snippet

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/knqyf263/pet/config"
)

const lastExecFileName = "last_exec.json"

// LastExec stores metadata about the most recently executed snippet.
type LastExec struct {
	Description string            `json:"description,omitempty"`
	RawCommand  string            `json:"raw_command"`
	Command     string            `json:"command"`
	Params      map[string]string `json:"params,omitempty"`
	Shell       []string          `json:"shell,omitempty"`
	WorkDir     string            `json:"workdir,omitempty"`
	ExecutedAt  time.Time         `json:"executed_at"`
}

func getLastExecFilePath() (string, error) {
	if envPath := os.Getenv("PET_HISTORY_FILE"); envPath != "" {
		return envPath, nil
	}
	dir, err := config.GetDefaultConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, lastExecFileName), nil
}

// SaveLastExec persists the last executed snippet record.
func SaveLastExec(rec LastExec) error {
	fp, err := getLastExecFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(fp), 0o700); err != nil {
		return err
	}
	if rec.ExecutedAt.IsZero() {
		rec.ExecutedAt = time.Now().UTC()
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(fp, data, 0o600)
}

// LoadLastExec loads the most recently executed snippet record.
func LoadLastExec() (*LastExec, error) {
	fp, err := getLastExecFilePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(fp)
	if err != nil {
		return nil, err
	}
	var rec LastExec
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

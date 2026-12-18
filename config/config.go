package config

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/knqyf263/pet/path"
	"github.com/pelletier/go-toml"
)

// Conf is global config variable
var Conf Config

// Config is a struct of config
type Config struct {
	General GeneralConfig
	Gist    GistConfig
	GitLab  GitLabConfig
	GHEGist GHEGistConfig
}

// GeneralConfig is a struct of general config
type GeneralConfig struct {
	SnippetFile            string
	SnippetDirs            []string
	Editor                 string
	Column                 int
	SelectCmd              string
	Backend                string
	SortBy                 string
	Color                  bool
	Format                 string
	Cmd                    []string
	InlineParams           bool `toml:"inline_params,omitempty"`
	DisableProjectSnippets bool `toml:"disable_project_snippets,omitempty"`
}

// GistConfig is a struct of config for Gist
type GistConfig struct {
	FileName    string `toml:"file_name"`
	AccessToken string `toml:"access_token"`
	GistID      string `toml:"gist_id"`
	Public      bool
	AutoSync    bool `toml:"auto_sync"`
}

// GitLabConfig is a struct of config for GitLabSnippet
type GitLabConfig struct {
	FileName    string `toml:"file_name"`
	AccessToken string `toml:"access_token"`
	Url         string
	ID          string
	Visibility  string
	AutoSync    bool `toml:"auto_sync"`
	SkipSsl     bool `toml:"skip_ssl"`
}

// GHEGistConfig is a struct of config for Gist of Github Enterprise
type GHEGistConfig struct {
	BaseUrl     string `toml:"base_url"`
	UploadUrl   string `toml:"upload_url"`
	FileName    string `toml:"file_name"`
	AccessToken string `toml:"access_token"`
	GistID      string `toml:"gist_id"`
	Public      bool
	AutoSync    bool `toml:"auto_sync"`
}

// Flag is global flag variable
var Flag FlagConfig

// FlagConfig is a struct of flag
type FlagConfig struct {
	Debug        bool
	Query        string
	FilterTag    string
	Command      bool
	Delimiter    string
	OneLine      bool
	Color        bool
	Tag          bool
	UseMultiLine bool
	UseEditor    bool
	Silent       bool
	Raw          bool
	Description  string
	Tags         string
	OutputFormat string
	JSON         bool
	YAML         bool
	InlineParams bool
	Force        bool
	PrintOnly    bool
	EditParams   bool
	Shell        string
	WorkDir      string
}

// IsAutoSyncEnabled returns true when AutoSync is enabled for the active backend.
func (cfg *Config) IsAutoSyncEnabled() bool {
	switch cfg.General.Backend {
	case "gitlab":
		return cfg.GitLab.AutoSync
	case "ghe":
		return cfg.GHEGist.AutoSync
	default:
		return cfg.Gist.AutoSync
	}
}

// Load loads a config toml
func (cfg *Config) Load(filePath path.AbsolutePath) error {
	_, err := os.Stat(filePath.Get())
	if err == nil {
		f, err := os.ReadFile(filePath.Get())
		if err != nil {
			return err
		}

		err = toml.Unmarshal(f, cfg)
		if err != nil {
			return err
		}

		var snippetdirs []string
		snippetdirs = append(snippetdirs, cfg.General.SnippetDirs...)
		cfg.General.SnippetDirs = snippetdirs
		return nil
	}

	if !os.IsNotExist(err) {
		return err
	}

	dir, err := GetDefaultConfigDir()
	if err != nil {
		return fmt.Errorf("failed to get the default config directory: %w", err)
	}

	cfg.General.SnippetFile = filepath.Join(dir, "snippet.toml")
	if _, statErr := os.Stat(cfg.General.SnippetFile); os.IsNotExist(statErr) {
		if err := path.WriteFileAtomic(cfg.General.SnippetFile, nil, 0o600); err != nil {
			return fmt.Errorf("failed to create a snippet file: %w", err)
		}
	}

	cfg.General.Editor = os.Getenv("EDITOR")
	if cfg.General.Editor == "" && runtime.GOOS != "windows" {
		if isCommandAvailable("sensible-editor") {
			cfg.General.Editor = "sensible-editor"
		} else {
			cfg.General.Editor = "vim"
		}
	}

	cfg.General.Column = 40
	cfg.General.SelectCmd = "fzf --ansi --layout=reverse --border --height=90% --pointer=* --cycle --prompt=Snippets:"
	cfg.General.Backend = "gist"
	cfg.General.Color = false
	cfg.General.Format = "[$description]: $command $tags"

	cfg.Gist.FileName = "pet-snippet.toml"

	cfg.GitLab.FileName = "pet-snippet.toml"
	cfg.GitLab.Visibility = "private"

	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(cfg); err != nil {
		return err
	}
	return path.WriteFileAtomic(filePath.Get(), buf.Bytes(), 0o600)
}

// GetDefaultConfigDir returns the default config directory *in absolute format*.
func GetDefaultConfigDir() (dir string, err error) {
	if env, ok := os.LookupEnv("PET_CONFIG_DIR"); ok {
		dir = env
	} else if runtime.GOOS == "windows" {
		dir = os.Getenv("APPDATA")
		if dir == "" {
			dir = filepath.Join(os.Getenv("USERPROFILE"), "Application Data", "pet")
		}
		dir = filepath.Join(dir, "pet")
	} else {
		dir = filepath.Join(os.Getenv("HOME"), ".config", "pet")
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("cannot create directory: %v", err)
	}

	// Expand the path to its absolute form
	fullPath, err := path.NewAbsolutePath(dir)
	if err != nil {
		return "", err
	}

	return fullPath.Get(), nil
}

func isCommandAvailable(name string) bool {
	cmd := exec.Command("/bin/sh", "-c", "command -v "+name)
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

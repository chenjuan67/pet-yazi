package tui

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/pelletier/go-toml"
)

// ThemePalette holds semantic colors for the TUI, defaulting to Catppuccin Mocha
// and automatically overridden by ~/.config/yazi/theme.toml when present.
type ThemePalette struct {
	Base     lipgloss.Color
	Surface0 lipgloss.Color
	Surface1 lipgloss.Color
	Surface2 lipgloss.Color
	Overlay1 lipgloss.Color
	Overlay2 lipgloss.Color
	Subtext0 lipgloss.Color
	Text     lipgloss.Color

	Blue   lipgloss.Color
	Teal   lipgloss.Color
	Green  lipgloss.Color
	Pink   lipgloss.Color
	Yellow lipgloss.Color
	Peach  lipgloss.Color
	Red    lipgloss.Color
}

// DefaultThemePalette returns the built-in Catppuccin Mocha palette.
func DefaultThemePalette() ThemePalette {
	return ThemePalette{
		Base:     lipgloss.Color("#1e1e2e"),
		Surface0: lipgloss.Color("#313244"),
		Surface1: lipgloss.Color("#45475a"),
		Surface2: lipgloss.Color("#585b70"),
		Overlay1: lipgloss.Color("#7f849c"),
		Overlay2: lipgloss.Color("#9399b2"),
		Subtext0: lipgloss.Color("#a6adc8"),
		Text:     lipgloss.Color("#cdd6f4"),

		Blue:   lipgloss.Color("#89b4fa"),
		Teal:   lipgloss.Color("#94e2d5"),
		Green:  lipgloss.Color("#a6e3a1"),
		Pink:   lipgloss.Color("#f5c2e7"),
		Yellow: lipgloss.Color("#f9e2af"),
		Peach:  lipgloss.Color("#fab387"),
		Red:    lipgloss.Color("#f38ba8"),
	}
}

func resolveYaziThemePath(customPath string) string {
	if p := strings.TrimSpace(customPath); p != "" {
		return p
	}
	if dir := strings.TrimSpace(os.Getenv("YAZI_CONFIG_HOME")); dir != "" {
		return filepath.Join(dir, "theme.toml")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".config", "yazi", "theme.toml")
	}
	return ""
}

func readThemeColor(tree *toml.Tree, key string) (lipgloss.Color, bool) {
	v := tree.Get(key)
	s, ok := v.(string)
	if !ok {
		return "", false
	}
	s = strings.TrimSpace(s)
	if s == "" || strings.EqualFold(s, "reset") {
		return "", false
	}
	return lipgloss.Color(s), true
}

// LoadYaziTheme reads color tokens from Yazi's theme.toml (falling back to DefaultThemePalette
// for any missing or unreadable entries).
func LoadYaziTheme(customPath string) ThemePalette {
	p := DefaultThemePalette()
	fp := resolveYaziThemePath(customPath)
	if fp == "" {
		return p
	}
	tree, err := toml.LoadFile(fp)
	if err != nil {
		return p
	}

	pick := func(target *lipgloss.Color, keys ...string) {
		for _, k := range keys {
			if c, ok := readThemeColor(tree, k); ok {
				*target = c
				return
			}
		}
	}

	pick(&p.Base, "mode.normal_main.fg", "tabs.active.fg")
	pick(&p.Surface0, "mode.normal_alt.bg", "which.mask.bg")
	pick(&p.Surface1, "tabs.inactive.bg", "status.progress_normal.bg")
	pick(&p.Surface2, "which.separator_style.fg", "help.hovered.bg")
	pick(&p.Overlay1, "mgr.border_style.fg", "status.perm_sep.fg")
	pick(&p.Overlay2, "which.rest.fg", "help.desc.fg")
	pick(&p.Text, "tabs.active.bg", "tabs.inactive.fg", "help.footer.fg")

	pick(&p.Blue, "mode.normal_main.bg", "indicator.current.bg", "input.border.fg", "mgr.marker_selected.fg")
	pick(&p.Teal, "mgr.cwd.fg", "which.cand.fg", "help.on.fg", "notify.title_info.fg")
	pick(&p.Green, "mode.select_main.bg", "mgr.marker_copied.fg", "status.perm_exec.fg")
	pick(&p.Pink, "which.desc.fg", "help.run.fg", "pick.active.fg", "mgr.find_position.fg")
	pick(&p.Yellow, "mgr.find_keyword.fg", "notify.title_warn.fg", "status.perm_read.fg")
	pick(&p.Red, "notify.title_error.fg", "mgr.marker_cut.fg", "status.perm_write.fg")

	return p
}

var activeTheme ThemePalette

func init() {
	ApplyTheme(DefaultThemePalette())
}

// ApplyTheme updates all lipgloss styles used by the TUI from p.
func ApplyTheme(p ThemePalette) {
	activeTheme = p

	styleTopPath = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Teal)

	styleTopMeta = lipgloss.NewStyle().
		Foreground(p.Overlay2)

	styleDivider = lipgloss.NewStyle().
		Foreground(p.Surface1)

	styleModal = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.Surface2).
		Padding(1, 2)

	styleCursorBarActive = lipgloss.NewStyle().
		Foreground(p.Blue).
		Background(p.Surface0).
		Bold(true)

	styleCursorBarInactive = lipgloss.NewStyle().
		Foreground(p.Surface2).
		Background(p.Surface0)

	styleCursorDescActive = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Text).
		Background(p.Surface0)

	styleCursorDescInactive = lipgloss.NewStyle().
		Foreground(p.Subtext0).
		Background(p.Surface0)

	styleCursorTagOnRow = lipgloss.NewStyle().
		Italic(true).
		Foreground(p.Pink).
		Background(p.Surface0)

	styleCursorSpaceOnRow = lipgloss.NewStyle().
		Background(p.Surface0)

	styleCatNormal = lipgloss.NewStyle().
		Foreground(p.Text)

	styleCatCount = lipgloss.NewStyle().
		Foreground(p.Overlay1)

	styleCatActiveBar = lipgloss.NewStyle().
		Foreground(p.Blue).
		Background(p.Surface0).
		Bold(true)

	styleCatActiveTagBar = lipgloss.NewStyle().
		Foreground(p.Pink).
		Background(p.Surface0).
		Bold(true)

	styleCatActiveText = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Text).
		Background(p.Surface0)

	styleCatActiveTagText = lipgloss.NewStyle().
		Bold(true).
		Italic(true).
		Foreground(p.Pink).
		Background(p.Surface0)

	styleCatActiveCount = lipgloss.NewStyle().
		Foreground(p.Subtext0).
		Background(p.Surface0)

	styleDescNormal = lipgloss.NewStyle().
		Foreground(p.Text)

	styleCmdDim = lipgloss.NewStyle().
		Foreground(p.Overlay1)

	styleCmdActive = lipgloss.NewStyle().
		Foreground(p.Subtext0)

	styleSelectMark = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Green)

	styleTag = lipgloss.NewStyle().
		Foreground(p.Pink).
		Italic(true)

	styleFindMatch = lipgloss.NewStyle().
		Foreground(p.Yellow).
		Italic(true).
		Underline(true)

	styleMatchHL = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Yellow)

	styleMatchHLOnCur = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Yellow).
		Background(p.Surface0)

	styleParamToken = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Yellow)

	styleProjectBadge = lipgloss.NewStyle().
		Foreground(p.Peach).
		Bold(true)

	styleDim = lipgloss.NewStyle().
		Foreground(p.Overlay2)

	styleMuted = lipgloss.NewStyle().
		Foreground(p.Surface2)

	styleLabel = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Blue)

	stylePromptActive = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Blue)

	stylePromptTag = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Pink)

	stylePromptFind = lipgloss.NewStyle().
		Bold(true).
		Italic(true).
		Foreground(p.Yellow)

	styleCommandBox = lipgloss.NewStyle().
		Foreground(p.Text).
		Background(p.Surface0).
		Padding(0, 1)

	styleWhichKey = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.Surface2).
		Background(p.Surface0).
		Padding(0, 1)

	styleWhichCand = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Teal).
		Background(p.Surface0)

	styleWhichSep = lipgloss.NewStyle().
		Foreground(p.Surface2).
		Background(p.Surface0)

	styleWhichDesc = lipgloss.NewStyle().
		Foreground(p.Pink).
		Background(p.Surface0)

	styleWhichBg = lipgloss.NewStyle().
		Background(p.Surface0)

	styleHelpKey = lipgloss.NewStyle().
		Bold(true).
		Foreground(p.Teal)

	styleHelpRun = lipgloss.NewStyle().
		Foreground(p.Pink)

	styleHelpDesc = lipgloss.NewStyle().
		Foreground(p.Overlay2)

	styleErr = lipgloss.NewStyle().
		Foreground(p.Red).
		Bold(true)

	styleOk = lipgloss.NewStyle().
		Foreground(p.Green).
		Bold(true)
}

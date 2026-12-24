package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

var (
	initFuncName string
	initBinName  string
	funcNameRe   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)
)

var initCmd = &cobra.Command{
	Use:   "init <zsh|bash|fish|pwsh>",
	Short: "Print shell wrapper function `p` for seamless TUI launch",
	Long: `Print a shell wrapper function (default name: p) modeled after Yazi's 'y' wrapper.
In pet's TUI:
  - Press Enter to place the command onto your shell prompt without executing (Zsh print -z / Fish commandline -r).
  - Press x (or Ctrl+X in Filter mode) to execute immediately in your current shell (cd/export take effect & saved to history).
  - Run 'p <query>' to open the TUI pre-filtered.
  - Run 'p save' to save your previous shell command as a snippet via $EDITOR/vim.

Example:
  eval "$(pet init zsh)"   # add to ~/.zshrc
  eval "$(pet init bash)"  # add to ~/.bashrc`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		bin := resolveInitBinName(initBinName)
		return writeInitScriptWithBin(os.Stdout, args[0], initFuncName, bin)
	},
}

func resolveInitBinName(explicit string) string {
	if s := strings.TrimSpace(explicit); s != "" {
		return s
	}
	if exe, err := os.Executable(); err == nil && exe != "" {
		base := filepath.Base(exe)
		if base != "" && !strings.HasSuffix(base, ".test") && !strings.HasSuffix(base, ".test.exe") {
			return base
		}
	}
	if runtime.GOOS == "windows" {
		return "pet.exe"
	}
	return "pet"
}

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func pwshSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func writeInitScript(w io.Writer, shellName, funcName string) error {
	return writeInitScriptWithBin(w, shellName, funcName, "")
}

func writeInitScriptWithBin(w io.Writer, shellName, funcName, binName string) error {
	funcName = strings.TrimSpace(funcName)
	if funcName == "" {
		funcName = "p"
	}
	if !funcNameRe.MatchString(funcName) {
		return fmt.Errorf("invalid wrapper function name %q", funcName)
	}
	binName = strings.TrimSpace(binName)
	if binName == "" {
		binName = "pet"
	}

	binQuoted := shellSingleQuote(binName)
	// When binName is a bare command name (no path separators), use `command <bin>` so it
	// bypasses any shell alias/function with the same name.
	invokePosix := "command " + binQuoted
	if strings.ContainsAny(binName, `/\`) {
		invokePosix = binQuoted
	}

	switch strings.ToLower(strings.TrimSpace(shellName)) {
	case "zsh":
		fmt.Fprintf(w, `function %s() {
  if [ "$#" -eq 1 ] && [ "$1" = "save" ]; then
    local last="$(fc -ln -1 -1 2>/dev/null)"
    if [ -n "$last" ]; then
      %s save -- "$last"
    else
      %s save
    fi
    return $?
  fi
  local tmp="$(mktemp -t "pet-cmd.XXXXXX")" || return 1
  trap 'rm -f -- "$tmp"' EXIT INT TERM
  %s --cmd-file="$tmp" "$@"
  local ret=$?
  if [ -s "$tmp" ]; then
    local mode=""
    IFS= read -r mode < "$tmp"
    local cmd="$(tail -n +2 "$tmp")"
    rm -f -- "$tmp"
    trap - EXIT INT TERM
    if [ "$mode" = "EXEC" ]; then
      print -s -- "$cmd"
      eval "$cmd"
      return $?
    else
      print -z -- "$cmd"
      return 0
    fi
  fi
  rm -f -- "$tmp"
  trap - EXIT INT TERM
  return $ret
}
`, funcName, invokePosix, invokePosix, invokePosix)
	case "bash":
		fmt.Fprintf(w, `function %s() {
  if [ "$#" -eq 1 ] && [ "$1" = "save" ]; then
    local last="$(fc -ln -1 -1 2>/dev/null)"
    if [ -n "$last" ]; then
      %s save -- "$last"
    else
      %s save
    fi
    return $?
  fi
  local tmp="$(mktemp -t "pet-cmd.XXXXXX")" || return 1
  %s --cmd-file="$tmp" "$@"
  local ret=$?
  if [ -s "$tmp" ]; then
    local mode=""
    IFS= read -r mode < "$tmp"
    local cmd="$(tail -n +2 "$tmp")"
    rm -f -- "$tmp"
    if [ "$mode" = "EXEC" ]; then
      history -s -- "$cmd"
      eval "$cmd"
      return $?
    else
      case "$cmd" in
        *$'\n'*)
          printf '%%s\n' "$cmd"
          return 0
          ;;
        *)
          local edited=""
          read -e -i "$cmd" -p "$ " edited || return 0
          if [ -n "$edited" ]; then
            history -s -- "$edited"
            eval "$edited"
            return $?
          fi
          return 0
          ;;
      esac
    fi
  fi
  rm -f -- "$tmp"
  return $ret
}
`, funcName, invokePosix, invokePosix, invokePosix)
	case "fish":
		fishSaveSelf := shellSingleQuote(funcName + " save")
		fmt.Fprintf(w, `function %s
  if test (count $argv) -eq 1; and test "$argv[1]" = "save"
    set -l last "$history[1]"
    if test "$last" = %s; and test (count $history) -ge 2
      set last "$history[2]"
    end
    if test -n "$last"
      %s save -- "$last"
    else
      %s save
    end
    return $status
  end
  set -l tmp (mktemp -t "pet-cmd.XXXXXX"); or return 1
  %s --cmd-file="$tmp" $argv
  set -l ret $status
  if test -s "$tmp"
    set -l mode (head -n 1 "$tmp")
    set -l cmd (tail -n +2 "$tmp" | string collect)
    rm -f -- "$tmp"
    if test "$mode" = "EXEC"
      builtin history append -- "$cmd"
      eval "$cmd"
      return $status
    else
      commandline -r -- "$cmd"
      return 0
    end
  end
  rm -f -- "$tmp"
  return $ret
end
`, funcName, fishSaveSelf, invokePosix, invokePosix, invokePosix)
	case "pwsh", "powershell":
		pwshBin := pwshSingleQuote(binName)
		pwshSaveSelf := pwshSingleQuote(funcName + " save")
		fmt.Fprintf(w, `function %s {
  if ($args.Count -eq 1 -and $args[0] -eq 'save') {
    $hist = @(Get-History -Count 2 -ErrorAction SilentlyContinue)
    $last = ''
    if ($hist.Count -gt 0) {
      $last = $hist[$hist.Count - 1].CommandLine
      if ($last.Trim() -eq %s -and $hist.Count -ge 2) {
        $last = $hist[$hist.Count - 2].CommandLine
      }
    }
    if ($last) {
      & %s save -- $last
    } else {
      & %s save
    }
    return
  }
  $tmp = [System.IO.Path]::GetTempFileName()
  try {
    & %s --cmd-file="$tmp" @args
    $ret = $LASTEXITCODE
    if ((Test-Path $tmp) -and ((Get-Item $tmp).Length -gt 0)) {
      $raw = Get-Content -Raw $tmp
      $lines = @($raw -split "\r?\n")
      $mode = $lines[0]
      $cmd = (($lines | Select-Object -Skip 1) -join "` + "`n" + `").TrimEnd("` + "`r" + `", "` + "`n" + `")
      if ($mode -eq "EXEC") {
        [Microsoft.PowerShell.PSConsoleReadLine]::AddToHistory($cmd)
        Invoke-Expression $cmd
        return
      } else {
        Set-Clipboard -Value $cmd
        Write-Host $cmd
        return
      }
    }
    $global:LASTEXITCODE = $ret
  } finally {
    Remove-Item -Force -ErrorAction SilentlyContinue $tmp
  }
}
`, funcName, pwshSaveSelf, pwshBin, pwshBin, pwshBin)
	default:
		return fmt.Errorf("unsupported shell %q (expected zsh, bash, fish, or pwsh)", shellName)
	}
	return nil
}

func init() {
	RootCmd.AddCommand(initCmd)
	initCmd.Flags().StringVar(&initFuncName, "name", "p", "Shell wrapper function name")
	initCmd.Flags().StringVar(&initBinName, "bin", "", "Binary name or path invoked by the wrapper (defaults to current executable name)")
}

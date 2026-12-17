package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init <zsh|bash|fish|pwsh>",
	Short: "Print shell wrapper function `p` for seamless TUI launch",
	Long: `Print a shell wrapper function (default name: p) modeled after Yazi's 'y' wrapper.
In pet's TUI:
  - Press Enter to place the command onto your shell prompt without executing (Zsh print -z / Fish commandline -r).
  - Press x to execute the command immediately in your current shell (cd/export take effect & saved to history).

Example:
  eval "$(pet init zsh)"   # add to ~/.zshrc
  eval "$(pet init bash)"  # add to ~/.bashrc`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return writeInitScript(os.Stdout, args[0], initFuncName)
	},
}

var initFuncName string

func writeInitScript(w io.Writer, shellName, funcName string) error {
	if strings.TrimSpace(funcName) == "" {
		funcName = "p"
	}
	switch strings.ToLower(strings.TrimSpace(shellName)) {
	case "zsh":
		fmt.Fprintf(w, `function %s() {
  local tmp="$(mktemp -t "pet-cmd.XXXXXX")"
  command pet --cmd-file="$tmp" "$@"
  local ret=$?
  if [ -s "$tmp" ]; then
    local mode=""
    IFS= read -r mode < "$tmp"
    local cmd="$(tail -n +2 "$tmp")"
    rm -f "$tmp"
    if [ "$mode" = "EXEC" ]; then
      print -s -- "$cmd"
      eval "$cmd"
      return $?
    else
      print -z -- "$cmd"
      return 0
    fi
  fi
  rm -f "$tmp"
  return $ret
}
`, funcName)
	case "bash":
		fmt.Fprintf(w, `function %s() {
  local tmp="$(mktemp -t "pet-cmd.XXXXXX")"
  command pet --cmd-file="$tmp" "$@"
  local ret=$?
  if [ -s "$tmp" ]; then
    local mode=""
    IFS= read -r mode < "$tmp"
    local cmd="$(tail -n +2 "$tmp")"
    rm -f "$tmp"
    if [ "$mode" = "EXEC" ]; then
      history -s -- "$cmd"
      eval "$cmd"
      return $?
    else
      local edited=""
      read -e -i "$cmd" -p "$ " edited || return 0
      if [ -n "$edited" ]; then
        history -s -- "$edited"
        eval "$edited"
        return $?
      fi
      return 0
    fi
  fi
  rm -f "$tmp"
  return $ret
}
`, funcName)
	case "fish":
		fmt.Fprintf(w, `function %s
  set -l tmp (mktemp -t "pet-cmd.XXXXXX")
  command pet --cmd-file="$tmp" $argv
  set -l ret $status
  if test -s "$tmp"
    set -l mode (head -n 1 "$tmp")
    set -l cmd (tail -n +2 "$tmp" | string collect)
    rm -f "$tmp"
    if test "$mode" = "EXEC"
      builtin history append -- "$cmd"
      eval "$cmd"
      return $status
    else
      commandline -r -- "$cmd"
      return 0
    end
  end
  rm -f "$tmp"
  return $ret
end
`, funcName)
	case "pwsh", "powershell":
		fmt.Fprintf(w, `function %s {
  $tmp = [System.IO.Path]::GetTempFileName()
  & pet.exe --cmd-file="$tmp" @args
  $ret = $LASTEXITCODE
  if ((Test-Path $tmp) -and ((Get-Item $tmp).Length -gt 0)) {
    $lines = Get-Content $tmp
    Remove-Item -Force $tmp
    $mode = $lines[0]
    $cmd = ($lines | Select-Object -Skip 1) -join "` + "`n" + `"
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
  Remove-Item -Force -ErrorAction SilentlyContinue $tmp
  $global:LASTEXITCODE = $ret
}
`, funcName)
	default:
		return fmt.Errorf("unsupported shell %q (expected zsh, bash, fish, or pwsh)", shellName)
	}
	return nil
}

func init() {
	RootCmd.AddCommand(initCmd)
	initCmd.Flags().StringVar(&initFuncName, "name", "p", "Shell wrapper function name")
}

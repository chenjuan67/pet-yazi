//go:build !windows

package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/path"
)

func run(command string, r io.Reader, w io.Writer) error {
	return runWithOptions(command, r, w, nil, "")
}

func runWithOptions(command string, r io.Reader, w io.Writer, shellOverride []string, workDir string) error {
	var cmd *exec.Cmd
	shellCmd := shellOverride
	if len(shellCmd) == 0 {
		shellCmd = config.Conf.General.Cmd
	}
	if len(shellCmd) > 0 {
		line := append(append([]string{}, shellCmd...), command)
		cmd = exec.Command(line[0], line[1:]...)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}
	if workDir != "" {
		if absDir, err := path.NewAbsolutePath(workDir); err == nil {
			cmd.Dir = absDir.Get()
		} else {
			cmd.Dir = workDir
		}
	}
	cmd.Stderr = os.Stderr
	cmd.Stdout = w
	cmd.Stdin = r
	return cmd.Run()
}

func supportsPlusLineArg(editorBin string) bool {
	base := strings.ToLower(filepath.Base(editorBin))
	switch base {
	case "vi", "vim", "nvim", "nano", "emacs", "emacsclient", "micro", "joe", "less", "kak", "hx", "helix":
		return true
	default:
		return false
	}
}

func editFile(command string, filePath path.AbsolutePath, startingLine int) error {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return fmt.Errorf("editor command is empty")
	}
	args := append([]string{}, parts[1:]...)
	if startingLine > 0 && supportsPlusLineArg(parts[0]) {
		args = append(args, "+"+strconv.Itoa(startingLine))
	}
	args = append(args, filePath.Get())

	cmd := exec.Command(parts[0], args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

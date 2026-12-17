//go:build !windows

package cmd

import (
	"io"
	"os"
	"os/exec"
	"strconv"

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

func editFile(command string, filePath path.AbsolutePath, startingLine int) error {
	command += " +" + strconv.Itoa(startingLine) + " " + filePath.Get()
	return run(command, os.Stdin, os.Stdout)
}

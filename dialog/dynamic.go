package dialog

import (
	"bytes"
	"context"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// DynamicCommandTimeout bounds how long a dynamic parameter command may run.
var DynamicCommandTimeout = 5 * time.Second

// ResolveDynamicCandidates runs a shell command and returns its non-empty output lines
// as parameter candidates.
func ResolveDynamicCandidates(cmdStr string) ([]string, error) {
	cmdStr = strings.TrimSpace(cmdStr)
	if cmdStr == "" {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), DynamicCommandTimeout)
	defer cancel()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd.exe", "/c", cmdStr)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", cmdStr)
	}

	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(stdout.String(), "\n")
	candidates := make([]string, 0, len(rawLines))
	seen := make(map[string]struct{}, len(rawLines))
	for _, line := range rawLines {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" {
			continue
		}
		if _, ok := seen[line]; ok {
			continue
		}
		seen[line] = struct{}{}
		candidates = append(candidates, line)
	}
	return candidates, nil
}

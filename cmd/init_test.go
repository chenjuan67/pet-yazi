package cmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteInitScript(t *testing.T) {
	for _, sh := range []string{"zsh", "bash", "fish", "pwsh"} {
		var buf bytes.Buffer
		require.NoError(t, writeInitScript(&buf, sh, "p"))
		out := buf.String()
		assert.Contains(t, out, "function p")
		assert.Contains(t, out, "--cmd-file=")
		assert.Contains(t, out, "save")
	}

	var custom bytes.Buffer
	require.NoError(t, writeInitScript(&custom, "zsh", "pt"))
	assert.Contains(t, custom.String(), "function pt()")
	assert.Contains(t, custom.String(), "print -z --")
	assert.Contains(t, custom.String(), "fc -ln -1 -1")
	assert.Contains(t, custom.String(), `if [ "$mode" = "EXEC" ]`)

	assert.Error(t, writeInitScript(&bytes.Buffer{}, "unknown-shell", "p"))
	assert.Error(t, writeInitScript(&bytes.Buffer{}, "zsh", "bad;name"))

	// Custom binary name (e.g. pet-yazi side-by-side install)
	var customBin bytes.Buffer
	require.NoError(t, writeInitScriptWithBin(&customBin, "zsh", "p", "pet-yazi"))
	assert.Contains(t, customBin.String(), "command 'pet-yazi' --cmd-file=\"$tmp\"")
	assert.Contains(t, customBin.String(), "command 'pet-yazi' save -- \"$last\"")

	var pwshBuf bytes.Buffer
	require.NoError(t, writeInitScriptWithBin(&pwshBuf, "pwsh", "p", "pet-yazi"))
	assert.Contains(t, pwshBuf.String(), "& 'pet-yazi' --cmd-file=\"$tmp\"")
	assert.Contains(t, pwshBuf.String(), "& 'pet-yazi' save -- $last")
	assert.Contains(t, pwshBuf.String(), "@($raw -split")

	// --cmd-file must be a persistent flag so `p list` / `p new` do not fail with unknown flag
	assert.NotNil(t, RootCmd.PersistentFlags().Lookup("cmd-file"))
}

func TestShouldSkipInitConfigAndPositionalArgs(t *testing.T) {
	assert.True(t, shouldSkipInitConfig(versionCmd))
	assert.True(t, shouldSkipInitConfig(initCmd))
	assert.False(t, shouldSkipInitConfig(RootCmd))
	assert.False(t, shouldSkipInitConfig(listCmd))
	assert.False(t, shouldSkipInitConfig(saveCmd))
	assert.False(t, shouldSkipInitConfig(tuiCmd))

	// Positional query arguments are accepted by both RootCmd and tuiCmd
	assert.NoError(t, RootCmd.Args(RootCmd, []string{"pio", "run"}))
	assert.NoError(t, tuiCmd.Args(tuiCmd, []string{"#docker", "ps"}))
}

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
	}

	var custom bytes.Buffer
	require.NoError(t, writeInitScript(&custom, "zsh", "pt"))
	assert.Contains(t, custom.String(), "function pt()")
	assert.Contains(t, custom.String(), "print -z --")
	assert.Contains(t, custom.String(), `if [ "$mode" = "EXEC" ]`)

	assert.Error(t, writeInitScript(&bytes.Buffer{}, "unknown-shell", "p"))
	assert.Error(t, writeInitScript(&bytes.Buffer{}, "zsh", "bad;name"))

	// Custom binary name (e.g. pet-yazi side-by-side install)
	var customBin bytes.Buffer
	require.NoError(t, writeInitScriptWithBin(&customBin, "zsh", "p", "pet-yazi"))
	assert.Contains(t, customBin.String(), "command 'pet-yazi' --cmd-file=\"$tmp\"")

	var pwshBuf bytes.Buffer
	require.NoError(t, writeInitScriptWithBin(&pwshBuf, "pwsh", "p", "pet-yazi"))
	assert.Contains(t, pwshBuf.String(), "& 'pet-yazi' --cmd-file=\"$tmp\"")
	assert.Contains(t, pwshBuf.String(), "@($raw -split")

	// --cmd-file must be a persistent flag so `p list` / `p new` do not fail with unknown flag
	assert.NotNil(t, RootCmd.PersistentFlags().Lookup("cmd-file"))
}

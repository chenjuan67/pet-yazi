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
}

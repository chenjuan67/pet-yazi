package dialog

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockReadCloser struct {
	*strings.Reader
}

func (m *mockReadCloser) Close() error { return nil }

func TestParseParams_EscapedBrackets(t *testing.T) {
	cmd := `echo \<literal\> <name=world>`
	specs := ParseParams(cmd)
	require.Len(t, specs, 1)
	assert.Equal(t, "name", specs[0].Name)
	assert.Equal(t, "world", specs[0].DefaultValue)

	got := ApplyParams(cmd, map[string]string{"name": "pet"})
	assert.Equal(t, `echo <literal> pet`, got)

	// Command with only escaped brackets and no params should still unescape
	onlyEscaped := `echo \<tag\>content\</tag\>`
	assert.Nil(t, ParseParams(onlyEscaped))
	assert.Equal(t, `echo <tag>content</tag>`, ApplyParams(onlyEscaped, nil))
}

func TestParseParams_OptionalParams(t *testing.T) {
	cmd := `ls <flag?=-la> <dir=.>`
	specs := ParseParams(cmd)
	require.Len(t, specs, 2)
	assert.Equal(t, "flag", specs[0].Name)
	assert.Equal(t, "-la", specs[0].DefaultValue)
	assert.True(t, specs[0].Optional)
	assert.False(t, specs[1].Optional)

	// Empty optional param collapses redundant space cleanly
	gotEmpty := ApplyParams(cmd, map[string]string{"flag": "", "dir": "/tmp"})
	assert.Equal(t, "ls /tmp", gotEmpty)

	// Non-empty optional param preserves spacing
	gotFilled := ApplyParams(cmd, map[string]string{"flag": "-lah", "dir": "/tmp"})
	assert.Equal(t, "ls -lah /tmp", gotFilled)
}

func TestParseParams_DynamicCommand(t *testing.T) {
	cmd := `git checkout <branch=$(printf 'main\ndev\nmain\n')>`
	specs := ParseParams(cmd)
	require.Len(t, specs, 1)
	assert.Equal(t, "branch", specs[0].Name)
	assert.Equal(t, `printf 'main\ndev\nmain\n'`, specs[0].DynamicCmd)

	candidates, err := ResolveDynamicCandidates(specs[0].DynamicCmd)
	require.NoError(t, err)
	assert.Equal(t, []string{"main", "dev"}, candidates)
}

func TestPromptParamsInline(t *testing.T) {
	cmd := `greet <user=$(printf 'alice\nbob\n')> <flag?>`
	specs := ParseParams(cmd)
	require.Len(t, specs, 2)

	// First prompt: press Enter to accept dynamic default ("alice")
	// Second prompt: press Enter to leave optional flag empty
	in := io.NopCloser(strings.NewReader("\n\n"))
	var out bytes.Buffer

	finalCmd, params, err := PromptParamsInline(specs, cmd, in, &out)
	require.NoError(t, err)
	assert.Equal(t, "alice", params["user"])
	assert.Equal(t, "", params["flag"])
	assert.Equal(t, "greet alice ", finalCmd)

	// Custom values for both
	in2 := &mockReadCloser{strings.NewReader("charlie\n--loud\n")}
	var out2 bytes.Buffer
	finalCmd2, params2, err := PromptParamsInline(specs, cmd, in2, &out2)
	require.NoError(t, err)
	assert.Equal(t, "charlie", params2["user"])
	assert.Equal(t, "--loud", params2["flag"])
	assert.Equal(t, "greet charlie --loud", finalCmd2)
}

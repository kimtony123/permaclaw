package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExpandHome(t *testing.T) {
	result := ExpandHome("~/.permaclaw/config.json")
	if result == "" || result[0] == '~' {
		t.Error("ExpandHome should expand tilde")
	}
}

func TestResolveWorkspace(t *testing.T) {
	result := ResolveWorkspace("/home/user/.permaclaw")
	assert.Equal(t, "/home/user/.permaclaw/workspace", result)
}

func TestResolveTargetHome(t *testing.T) {
	result, err := ResolveTargetHome("")
	require.NoError(t, err)
	if result == "" {
		t.Error("ResolveTargetHome should return a non-empty path")
	}
}

func TestRelPath(t *testing.T) {
	result := RelPath("/home/user/.permaclaw/config.json", "/home/user/.permaclaw")
	assert.Equal(t, "config.json", result)
}

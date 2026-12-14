package filesystem

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "webcontent")

	require.NoError(t, CreateDirectory(dir))

	content, err := os.ReadFile(filepath.Join(dir, "index.html"))
	require.NoError(t, err)
	assert.Equal(t, "Hello, Gophers!", string(content))
}

func TestCreateDirectoryExisting(t *testing.T) {
	dir := t.TempDir() // already exists

	assert.NoError(t, CreateDirectory(dir))
	assert.FileExists(t, filepath.Join(dir, "index.html"))
}

func TestCreateDirectoryMissingParent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "no", "such", "parent")

	assert.Error(t, CreateDirectory(dir))
}

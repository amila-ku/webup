package bootstrap

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsCommandAvailable(t *testing.T) {
	assert.True(t, commandExists("ls"))
	assert.False(t, commandExists("lsl"))
}

// fakeHugo puts a "hugo" script on PATH (and nothing else) that runs body.
// Hugo is invoked as: hugo new site <name>, so the site name is $3.
func fakeHugo(t *testing.T, body string) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\n" + body + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "hugo"), []byte(script), 0o755))
	t.Setenv("PATH", bin)
}

// chdir changes the working directory for the duration of the test.
func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(old) })
}

func TestSetUpBasicWebSite(t *testing.T) {
	fakeHugo(t, `/bin/mkdir "$3"`)
	dir := t.TempDir()
	chdir(t, dir)

	require.NoError(t, SetUpBasicWebSite("mysite"))
	assert.DirExists(t, filepath.Join(dir, "mysite"))
}

func TestSetUpBasicWebSiteHugoMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	assert.False(t, isHugoInstalled())
	err := SetUpBasicWebSite("mysite")
	assert.ErrorContains(t, err, "hugo not installed")
}

func TestSetUpBasicWebSiteHugoFails(t *testing.T) {
	fakeHugo(t, "exit 1")

	assert.True(t, isHugoInstalled())
	assert.Error(t, SetUpBasicWebSite("mysite"))
}

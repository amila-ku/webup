package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// resetFlags puts every flag of every command back to its default, since
// cobra keeps flag state in package globals between executions.
func resetFlags(c *cobra.Command) {
	reset := func(f *pflag.Flag) {
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	}
	c.Flags().VisitAll(reset)
	c.PersistentFlags().VisitAll(reset)
	for _, sub := range c.Commands() {
		resetFlags(sub)
	}
}

// writeConfig writes a webup config file and returns its path.
func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "webup.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

// run executes webup with args against an isolated config file and AWS
// environment, returning combined output.
func run(t *testing.T, config string, args ...string) (string, error) {
	t.Helper()
	isolateAWSEnv(t)
	resetFlags(rootCmd)
	t.Cleanup(func() { cfgFile = "" })

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs(append([]string{"--config", writeConfig(t, config)}, args...))
	err := rootCmd.ExecuteContext(context.Background())
	return out.String(), err
}

func isolateAWSEnv(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	for _, k := range []string{"AWS_REGION", "AWS_DEFAULT_REGION", "AWS_PROFILE", "AWS_DEFAULT_PROFILE"} {
		t.Setenv(k, "")
	}
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(old) })
}

func TestRootShowsHelp(t *testing.T) {
	out, err := run(t, "")
	require.NoError(t, err)
	assert.Contains(t, out, "--region")
	assert.Contains(t, out, "create")
}

func TestGuide(t *testing.T) {
	out, err := run(t, "", "guide")
	require.NoError(t, err)
	assert.Contains(t, out, "guide called")
}

func TestRegionResolution(t *testing.T) {
	_, err := run(t, "", "guide")
	require.NoError(t, err)
	assert.Equal(t, "", region(), "no flag and no config: leave it to the AWS SDK")

	_, err = run(t, "region: eu-west-1\n", "guide")
	require.NoError(t, err)
	assert.Equal(t, "eu-west-1", region(), "config file")

	_, err = run(t, "region: eu-west-1\n", "guide", "--region", "us-east-2")
	require.NoError(t, err)
	assert.Equal(t, "us-east-2", region(), "flag overrides config file")
}

func TestCreateUnsupportedRegionFlag(t *testing.T) {
	_, err := run(t, "", "create", "--region", "xx-nowhere-1", "-n", "www.example.com", "-z", "Z123")
	assert.ErrorContains(t, err, `unsupported region "xx-nowhere-1"`)
}

func TestCreateUsesRegionFromConfig(t *testing.T) {
	_, err := run(t, "region: xx-from-config-1\n", "create", "-n", "www.example.com", "-z", "Z123")
	assert.ErrorContains(t, err, `unsupported region "xx-from-config-1"`)
}

func TestUploadFolderMissing(t *testing.T) {
	chdir(t, t.TempDir()) // no webcontent/ here
	_, err := run(t, "", "upload", "-w", "www.example.com", "--region", "eu-central-1")
	assert.ErrorContains(t, err, "reading folder")
}

func TestUploadSingleFileMissing(t *testing.T) {
	chdir(t, t.TempDir())
	_, err := run(t, "", "upload", "-r=false", "-w", "www.example.com", "--region", "eu-central-1")
	assert.ErrorContains(t, err, "unable to open file")
}

func TestInit(t *testing.T) {
	bin := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(bin, "hugo"), []byte("#!/bin/sh\n/bin/mkdir \"$3\"\n"), 0o755))
	t.Setenv("PATH", bin)
	dir := t.TempDir()
	chdir(t, dir)

	_, err := run(t, "", "init")

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(dir, "webcontent", "index.html"))
	assert.DirExists(t, filepath.Join(dir, "testweb"))
}

func TestInitWithoutHugo(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	chdir(t, t.TempDir())

	_, err := run(t, "", "init")
	assert.ErrorContains(t, err, "hugo not installed")
}

func TestExecute(t *testing.T) {
	isolateAWSEnv(t)
	resetFlags(rootCmd)
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"--config", writeConfig(t, ""), "guide"})
	t.Cleanup(func() { cfgFile = "" })

	Execute()

	assert.Contains(t, out.String(), "guide called")
}

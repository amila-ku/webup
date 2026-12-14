package aws

import (
	"context"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// isolateAWSEnv makes the AWS SDK ignore the developer's / CI machine's AWS
// configuration so region resolution is deterministic.
func isolateAWSEnv(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	for _, k := range []string{"AWS_REGION", "AWS_DEFAULT_REGION", "AWS_PROFILE", "AWS_DEFAULT_PROFILE"} {
		t.Setenv(k, "")
	}
}

func TestLoadConfigRegion(t *testing.T) {
	t.Run("explicit region wins", func(t *testing.T) {
		isolateAWSEnv(t)
		t.Setenv("AWS_REGION", "us-west-2")
		cfg, err := LoadConfig(context.TODO(), "eu-west-1")
		require.NoError(t, err)
		assert.Equal(t, "eu-west-1", cfg.Region)
	})
	t.Run("environment region", func(t *testing.T) {
		isolateAWSEnv(t)
		t.Setenv("AWS_REGION", "us-west-2")
		cfg, err := LoadConfig(context.TODO(), "")
		require.NoError(t, err)
		assert.Equal(t, "us-west-2", cfg.Region)
	})
	t.Run("falls back to default", func(t *testing.T) {
		isolateAWSEnv(t)
		cfg, err := LoadConfig(context.TODO(), "")
		require.NoError(t, err)
		assert.Equal(t, DefaultRegion, cfg.Region)
	})
}

func TestNewClients(t *testing.T) {
	isolateAWSEnv(t)

	s3c, err := NewS3Client(context.TODO(), "eu-west-2")
	require.NoError(t, err)
	assert.NotNil(t, s3c)

	r53c, err := NewR53Client(context.TODO(), "eu-west-2")
	require.NoError(t, err)
	assert.NotNil(t, r53c)
}

func TestWebsiteEndpoint(t *testing.T) {
	ep, err := websiteEndpoint("eu-west-2")
	require.NoError(t, err)
	assert.Equal(t, "s3-website.eu-west-2.amazonaws.com", ep.Host)
	assert.Equal(t, "Z3GKZC51ZF0DB4", ep.ZoneID)

	_, err = websiteEndpoint("xx-nowhere-1")
	assert.ErrorContains(t, err, "unsupported region")
}

func TestSupportedRegions(t *testing.T) {
	regions := SupportedRegions()
	assert.True(t, sort.StringsAreSorted(regions))
	assert.Len(t, regions, len(s3WebsiteEndpoints))
	assert.Contains(t, regions, DefaultRegion)
}

package aws

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetupWebResources(t *testing.T) {
	s3client := &S3BucketImpl{}
	r53client := &R53APIImpl{}

	err := setupWebResources(context.TODO(), s3client, r53client, "abc.com", "Z1TI4H711TUAOG", "eu-west-1", false)

	require.NoError(t, err)
	assert.Equal(t, "abc.com", *s3client.LastCreate.Bucket)
	assert.NotNil(t, s3client.LastWebsite)
	target := r53client.LastInput.ChangeBatch.Changes[0].ResourceRecordSet.AliasTarget
	assert.Equal(t, "abc.com.s3-website-eu-west-1.amazonaws.com", *target.DNSName)
}

func TestSetupWebResourcesSkipBucket(t *testing.T) {
	s3client := &S3BucketImpl{}
	r53client := &R53APIImpl{}

	err := setupWebResources(context.TODO(), s3client, r53client, "abc.com", "Z1TI4H711TUAOG", "eu-central-1", true)

	require.NoError(t, err)
	assert.Nil(t, s3client.LastCreate, "bucket must not be created")
	assert.NotNil(t, r53client.LastInput)
}

func TestSetupWebResourcesErrors(t *testing.T) {
	t.Run("unsupported region creates nothing", func(t *testing.T) {
		s3client, r53client := &S3BucketImpl{}, &R53APIImpl{}
		err := setupWebResources(context.TODO(), s3client, r53client, "abc.com", "Z1", "xx-nowhere-1", false)
		assert.ErrorContains(t, err, "unsupported region")
		assert.Nil(t, s3client.LastCreate)
		assert.Nil(t, r53client.LastInput)
	})
	t.Run("bucket failure skips dns", func(t *testing.T) {
		s3client, r53client := &S3BucketImpl{CreateErr: errors.New("bucket exists")}, &R53APIImpl{}
		err := setupWebResources(context.TODO(), s3client, r53client, "abc.com", "Z1", "eu-central-1", false)
		assert.ErrorContains(t, err, "bucket exists")
		assert.Nil(t, r53client.LastInput)
	})
	t.Run("dns failure", func(t *testing.T) {
		r53client := &R53APIImpl{Err: errors.New("no such zone")}
		err := setupWebResources(context.TODO(), &S3BucketImpl{}, r53client, "abc.com", "Z1", "eu-central-1", false)
		assert.ErrorContains(t, err, "no such zone")
	})
}

// The exported entry points create real AWS clients; these cases fail before
// any request is sent.
func TestNewWebResourcesUnsupportedRegion(t *testing.T) {
	isolateAWSEnv(t)
	err := NewWebResources(context.TODO(), "abc.com", "Z1", "xx-nowhere-1", false)
	assert.ErrorContains(t, err, "unsupported region")
}

func TestUploadContentMissingFile(t *testing.T) {
	isolateAWSEnv(t)
	chdir(t, t.TempDir()) // no webcontent/ here
	err := UploadContent(context.TODO(), "abc.com", "eu-central-1")
	assert.ErrorContains(t, err, "unable to open file")
}

func TestUploadContentFolderMissingFolder(t *testing.T) {
	isolateAWSEnv(t)
	err := UploadContentFolder(context.TODO(), t.TempDir()+"/missing", "abc.com", "eu-central-1")
	assert.ErrorContains(t, err, "reading folder")
}

// chdir changes the working directory for the duration of the test.
func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(old) })
}

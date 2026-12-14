package aws

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// S3BucketImpl is for implementing testable s3 client without calling aws services.
// It records the calls it receives and can be told to fail.
type S3BucketImpl struct {
	LastCreate  *s3.CreateBucketInput
	LastWebsite *s3.PutBucketWebsiteInput
	Puts        map[string]string // key -> body
	PutInputs   []*s3.PutObjectInput

	CreateErr, WebsiteErr, PutErr error
}

func (dt *S3BucketImpl) CreateBucket(ctx context.Context,
	params *s3.CreateBucketInput,
	optFns ...func(*s3.Options)) (*s3.CreateBucketOutput, error) {
	dt.LastCreate = params
	if dt.CreateErr != nil {
		return nil, dt.CreateErr
	}
	return &s3.CreateBucketOutput{Location: aws.String("us-west-2")}, nil
}

func (dt *S3BucketImpl) PutBucketWebsite(ctx context.Context,
	params *s3.PutBucketWebsiteInput,
	optFns ...func(*s3.Options)) (*s3.PutBucketWebsiteOutput, error) {
	dt.LastWebsite = params
	if dt.WebsiteErr != nil {
		return nil, dt.WebsiteErr
	}
	return &s3.PutBucketWebsiteOutput{ResultMetadata: middleware.Metadata{}}, nil
}

func (dt *S3BucketImpl) PutObject(ctx context.Context,
	params *s3.PutObjectInput,
	optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	if dt.PutErr != nil {
		return nil, dt.PutErr
	}
	body, err := io.ReadAll(params.Body)
	if err != nil {
		return nil, err
	}
	if dt.Puts == nil {
		dt.Puts = map[string]string{}
	}
	dt.Puts[aws.ToString(params.Key)] = string(body)
	dt.PutInputs = append(dt.PutInputs, params)
	return &s3.PutObjectOutput{ETag: aws.String("etag"), ResultMetadata: middleware.Metadata{}}, nil
}

// The multipart calls complete manager.UploadAPIClient; the files in these
// tests are far below the multipart threshold so they are never used.
var errMultipart = errors.New("multipart upload not expected in tests")

func (dt *S3BucketImpl) UploadPart(context.Context, *s3.UploadPartInput, ...func(*s3.Options)) (*s3.UploadPartOutput, error) {
	return nil, errMultipart
}
func (dt *S3BucketImpl) CreateMultipartUpload(context.Context, *s3.CreateMultipartUploadInput, ...func(*s3.Options)) (*s3.CreateMultipartUploadOutput, error) {
	return nil, errMultipart
}
func (dt *S3BucketImpl) CompleteMultipartUpload(context.Context, *s3.CompleteMultipartUploadInput, ...func(*s3.Options)) (*s3.CompleteMultipartUploadOutput, error) {
	return nil, errMultipart
}
func (dt *S3BucketImpl) AbortMultipartUpload(context.Context, *s3.AbortMultipartUploadInput, ...func(*s3.Options)) (*s3.AbortMultipartUploadOutput, error) {
	return nil, errMultipart
}

// writeFile creates dir/name (and parent folders) with the given content.
func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func TestMakeBucket(t *testing.T) {
	api := &S3BucketImpl{}

	bucket, err := MakeBucket(context.TODO(), api, "abc.com", "eu-central-1")

	assert.NoError(t, err)
	assert.Equal(t, "abc.com", bucket)
	assert.Equal(t, "abc.com", *api.LastCreate.Bucket)
	assert.Equal(t, "index.html", *api.LastWebsite.WebsiteConfiguration.IndexDocument.Suffix)
	assert.Equal(t, "error.html", *api.LastWebsite.WebsiteConfiguration.ErrorDocument.Key)
}

func TestMakeBucketLocationConstraint(t *testing.T) {
	api := &S3BucketImpl{}
	_, err := MakeBucket(context.TODO(), api, "abc.com", "eu-west-1")
	assert.NoError(t, err)
	assert.Equal(t, types.BucketLocationConstraint("eu-west-1"), api.LastCreate.CreateBucketConfiguration.LocationConstraint)

	// us-east-1 must be sent without a location constraint
	_, err = MakeBucket(context.TODO(), api, "abc.com", "us-east-1")
	assert.NoError(t, err)
	assert.Nil(t, api.LastCreate.CreateBucketConfiguration)
}

func TestMakeBucketErrors(t *testing.T) {
	_, err := MakeBucket(context.TODO(), &S3BucketImpl{}, "", "eu-central-1")
	assert.Error(t, err)

	api := &S3BucketImpl{CreateErr: errors.New("bucket exists")}
	_, err = MakeBucket(context.TODO(), api, "abc.com", "eu-central-1")
	assert.ErrorContains(t, err, "bucket exists")
	assert.Nil(t, api.LastWebsite, "website config must not be set when bucket creation fails")

	api = &S3BucketImpl{WebsiteErr: errors.New("access denied")}
	_, err = MakeBucket(context.TODO(), api, "abc.com", "eu-central-1")
	assert.ErrorContains(t, err, "access denied")
}

func TestUploadFile(t *testing.T) {
	path := writeFile(t, t.TempDir(), "page.html", "<h1>hi</h1>")
	api := &S3BucketImpl{}

	err := UploadFile(context.TODO(), api, path, "abc.com")

	require.NoError(t, err)
	assert.Equal(t, map[string]string{"page.html": "<h1>hi</h1>"}, api.Puts)
	assert.Equal(t, "abc.com", *api.PutInputs[0].Bucket)
	assert.Equal(t, types.ObjectCannedACLPublicRead, api.PutInputs[0].ACL)
}

func TestUploadFileErrors(t *testing.T) {
	path := writeFile(t, t.TempDir(), "index.html", "x")

	assert.Error(t, UploadFile(context.TODO(), &S3BucketImpl{}, "", "abc.com"))
	assert.Error(t, UploadFile(context.TODO(), &S3BucketImpl{}, path, ""))
	assert.Error(t, UploadFile(context.TODO(), &S3BucketImpl{}, filepath.Join(t.TempDir(), "missing.html"), "abc.com"))

	err := UploadFile(context.TODO(), &S3BucketImpl{PutErr: errors.New("throttled")}, path, "abc.com")
	assert.ErrorContains(t, err, "throttled")
}

func TestUploadFolder(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "index.html", "home")
	writeFile(t, dir, "error.html", "oops")
	writeFile(t, dir, filepath.Join("css", "site.css"), "body{}")
	writeFile(t, dir, filepath.Join("blog", "2024", "post.html"), "post")
	api := &S3BucketImpl{}

	err := UploadFolder(context.TODO(), api, dir, "abc.com")

	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"index.html":          "home",
		"error.html":          "oops",
		"css/site.css":        "body{}",
		"blog/2024/post.html": "post",
	}, api.Puts)
	for _, in := range api.PutInputs {
		assert.Equal(t, "abc.com", *in.Bucket)
		assert.Equal(t, types.ObjectCannedACLPublicRead, in.ACL)
	}
}

func TestUploadFolderErrors(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "index.html", "home")

	assert.Error(t, UploadFolder(context.TODO(), &S3BucketImpl{}, "", "abc.com"))
	assert.Error(t, UploadFolder(context.TODO(), &S3BucketImpl{}, dir, ""))
	assert.ErrorContains(t, UploadFolder(context.TODO(), &S3BucketImpl{}, filepath.Join(dir, "missing"), "abc.com"), "reading folder")

	err := UploadFolder(context.TODO(), &S3BucketImpl{PutErr: errors.New("throttled")}, dir, "abc.com")
	assert.ErrorContains(t, err, "throttled")
}

func TestListFiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.html", "")
	writeFile(t, dir, filepath.Join("sub", "b.html"), "")
	require.NoError(t, os.Mkdir(filepath.Join(dir, "empty"), 0o755))

	files, err := listFiles(dir)

	require.NoError(t, err)
	sort.Strings(files)
	assert.Equal(t, []string{filepath.Join(dir, "a.html"), filepath.Join(dir, "sub", "b.html")}, files)
}

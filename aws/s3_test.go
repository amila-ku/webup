package aws

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go/middleware"
	"github.com/stretchr/testify/assert"
)

// S3BucketImpl is for implementing testable s3 client without calling aws services
type S3BucketImpl struct {
	LastCreate *s3.CreateBucketInput
}

func (dt *S3BucketImpl) CreateBucket(ctx context.Context,
	params *s3.CreateBucketInput,
	optFns ...func(*s3.Options)) (*s3.CreateBucketOutput, error) {

	dt.LastCreate = params
	output := &s3.CreateBucketOutput{
		Location: aws.String("us-west-2"),
	}

	return output, nil

}

func (dt *S3BucketImpl) PutBucketWebsite(ctx context.Context,
	params *s3.PutBucketWebsiteInput,
	optFns ...func(*s3.Options)) (*s3.PutBucketWebsiteOutput, error) {

	output := &s3.PutBucketWebsiteOutput{
		ResultMetadata: middleware.Metadata{},
	}

	return output, nil

}

func (dt *S3BucketImpl) PutObject(ctx context.Context,
	params *s3.PutObjectInput,
	optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {

	output := &s3.PutObjectOutput{
		ResultMetadata: middleware.Metadata{},
	}

	return output, nil

}

func TestMakeBucket(t *testing.T) {
	api := &S3BucketImpl{}

	_, err := MakeBucket(context.TODO(), api, "abc.com", "eu-central-1")

	assert.Nil(t, err)
}

func TestMakeBucketLocationConstraint(t *testing.T) {
	api := &S3BucketImpl{}
	_, err := MakeBucket(context.TODO(), api, "abc.com", "eu-west-1")
	assert.Nil(t, err)
	assert.Equal(t, types.BucketLocationConstraint("eu-west-1"), api.LastCreate.CreateBucketConfiguration.LocationConstraint)

	// us-east-1 must be sent without a location constraint
	_, err = MakeBucket(context.TODO(), api, "abc.com", "us-east-1")
	assert.Nil(t, err)
	assert.Nil(t, api.LastCreate.CreateBucketConfiguration)
}

package aws

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// S3BucketAPI defines the interface for the S3 functionaliteis with Create Bucket, PutBucketWebiste, PutObject functions.
// We use this interface to test the function using a mocked service.
type S3BucketAPI interface {
	CreateBucket(ctx context.Context,
		params *s3.CreateBucketInput,
		optFns ...func(*s3.Options)) (*s3.CreateBucketOutput, error)
	PutBucketWebsite(ctx context.Context,
		params *s3.PutBucketWebsiteInput,
		optFns ...func(*s3.Options)) (*s3.PutBucketWebsiteOutput, error)
	PutObject(ctx context.Context,
		params *s3.PutObjectInput,
		optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
}

// S3PutObjectAPI defines the interface for the PutObject function.
// We use this interface to test the function using a mocked service.
// type S3PutObjectAPI interface {
// 	PutObject(ctx context.Context,
// 		params *s3.PutObjectInput,
// 		optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
// }

// // S3PutBucketWebsiteAPI defines the interface for the CreateBucket function.
// // We use this interface to test the function using a mocked service.
// type S3PutBucketWebsiteAPI interface {
// 	PutBucketWebsite(ctx context.Context,
// 		params *s3.PutBucketWebsiteInput,
// 		optFns ...func(*s3.Options)) (*s3.PutBucketWebsiteOutput, error)
// }

// NewS3Client initializes a new aws s3 client for the given region
// (empty region: use the AWS shared config / environment, then DefaultRegion).
func NewS3Client(ctx context.Context, region string) (*s3.Client, error) {
	cfg, err := LoadConfig(ctx, region)
	if err != nil {
		return nil, err
	}
	return s3.NewFromConfig(cfg), nil
}

// MakeBucket is used to create an s3 bucket with website config
// input: website name, region the bucket is created in
func MakeBucket(c context.Context, client S3BucketAPI, bucketname, region string) (string, error) {
	if bucketname == "" {
		return "", errors.New("empty bucket name")
	}
	input := &s3.CreateBucketInput{
		Bucket: &bucketname,
	}
	// us-east-1 is the default location and must not be passed as a constraint.
	if region != "us-east-1" {
		input.CreateBucketConfiguration = &types.CreateBucketConfiguration{
			LocationConstraint: types.BucketLocationConstraint(region),
		}
	}

	_, err := createBucket(c, client, input)
	if err != nil {
		return "", fmt.Errorf("creating bucket: %w", err)
	}

	webinput := &s3.PutBucketWebsiteInput{
		Bucket: &bucketname,
		WebsiteConfiguration: &types.WebsiteConfiguration{
			ErrorDocument: &types.ErrorDocument{
				Key: aws.String("error.html"),
			},
			IndexDocument: &types.IndexDocument{
				Suffix: aws.String("index.html"),
			},
		},
	}

	_, err = putBucketConfg(c, bucketname, client, webinput)
	if err != nil {
		return "", fmt.Errorf("enabling website hosting: %w", err)
	}

	return bucketname, nil

}

// UploadFile uploads a single local file to the root of the bucket, keyed by its base name.
func UploadFile(c context.Context, client S3BucketAPI, filename, bucketname string) error {
	if bucketname == "" || filename == "" {
		return errors.New("website name and file name are required")
	}

	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("unable to open file %s: %w", filename, err)
	}
	defer file.Close()

	key := filepath.Base(filename)

	// set ACL and other parameters according to
	// https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/s3#PutObjectInput
	// more on Canned ACL : https://docs.aws.amazon.com/AmazonS3/latest/userguide/acl-overview.html#CannedACL
	input := &s3.PutObjectInput{
		Bucket: &bucketname,
		Key:    &key,
		Body:   file,
		ACL:    types.ObjectCannedACLPublicRead,
	}

	log.Printf("Trying to upload file: %s to s3", key)

	st, err := putFile(c, client, input)
	if err != nil {
		return fmt.Errorf("unable to upload file %s: %w", filename, err)
	}
	log.Printf("Uploaded file: %s to s3, object ETag: %v\n", key, aws.ToString(st.ETag))

	return nil
}

// listFiles returns all regular files under root, recursively.
func listFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

// UploadFolder uploads every file under localPath to the bucket, keeping the
// folder structure relative to localPath.
// Implemented using https://aws.github.io/aws-sdk-go-v2/docs/sdk-utilities/s3/
func UploadFolder(c context.Context, client manager.UploadAPIClient, localPath, bucketname string) error {
	if bucketname == "" || localPath == "" {
		return errors.New("website name and folder are required")
	}

	files, err := listFiles(localPath)
	if err != nil {
		return fmt.Errorf("reading folder %s: %w", localPath, err)
	}

	uploader := manager.NewUploader(client)
	for _, path := range files {
		if err := uploadOne(c, uploader, localPath, path, bucketname); err != nil {
			return err
		}
	}

	return nil
}

func uploadOne(c context.Context, uploader *manager.Uploader, root, path, bucketname string) error {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return fmt.Errorf("unable to get relative path for %s: %w", path, err)
	}
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("unable to open file %s: %w", path, err)
	}
	defer file.Close()

	result, err := uploader.Upload(c, &s3.PutObjectInput{
		Bucket: &bucketname,
		// S3 keys always use forward slashes
		Key:  aws.String(filepath.ToSlash(rel)),
		Body: file,
		// more on Canned ACL : https://docs.aws.amazon.com/AmazonS3/latest/userguide/acl-overview.html#CannedACL
		ACL: types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		return fmt.Errorf("failed to upload %s: %w", path, err)
	}
	log.Println("Uploaded", path, result.Location)
	return nil
}

// createBucket creates an Amazon Simple Storage Service (Amazon S3) bucket.
// Inputs:
//
//	c is the context of the method call, which includes the AWS Region
//	api is the interface that defines the method call
//	input defines the input arguments to the service call.
//
// Output:
//
//	If success, a CreateBucketOutput object containing the result of the service call and nil.
//	Otherwise, nil and an error from the call to CreateBucket.
func createBucket(c context.Context, api S3BucketAPI, input *s3.CreateBucketInput) (*s3.CreateBucketOutput, error) {
	return api.CreateBucket(c, input)
}

// putBucketConfig creates an Amazon Simple Storage Service (Amazon S3) bucket configuration.
// Inputs:
//
//	c is the context of the method call, which includes the AWS Region
//	bucketname is the s3 resource name configuration is to be applied
//
// Output:
//
//	If success, a CreateBucketOutput object containing the result of the service call and nil.
//	Otherwise, nil and an error from the call to CreateBucket.
func putBucketConfg(c context.Context, bucketname string, api S3BucketAPI, input *s3.PutBucketWebsiteInput) (*s3.PutBucketWebsiteOutput, error) {
	return api.PutBucketWebsite(c, input)
}

// putFile uploads a file to an Amazon Simple Storage Service (Amazon S3) bucket
// Inputs:
//
//	c is the context of the method call, which includes the AWS Region
//	api is the interface that defines the method call
//	input defines the input arguments to the service call.
//
// Output:
//
//	If success, a PutObjectOutput object containing the result of the service call and nil
//	Otherwise, nil and an error from the call to PutObject
func putFile(c context.Context, api S3BucketAPI, input *s3.PutObjectInput) (*s3.PutObjectOutput, error) {
	return api.PutObject(c, input)
}

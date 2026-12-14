package aws

import (
	"context"
	"fmt"
	"log"

	r53 "github.com/aws/aws-sdk-go-v2/service/route53"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// NewWebResources creates an s3 bucket with website config and adds the required dns entries in Route53.
// input: website name, route 53 hosted zone id, aws region (empty: from aws config, then DefaultRegion)
func NewWebResources(c context.Context, webSiteName, route53HostedZoneID, region string, skipBucketCreation bool) error {
	cfg, err := LoadConfig(c, region)
	if err != nil {
		return err
	}

	return setupWebResources(c, s3.NewFromConfig(cfg), r53.NewFromConfig(cfg), webSiteName, route53HostedZoneID, cfg.Region, skipBucketCreation)
}

// setupWebResources does the work of NewWebResources against the given clients.
func setupWebResources(c context.Context, s3client S3BucketAPI, r53client R53API, webSiteName, route53HostedZoneID, region string, skipBucketCreation bool) error {
	// fail before creating anything if the region can't be wired up in Route53
	if _, err := websiteEndpoint(region); err != nil {
		return err
	}
	log.Printf("Using region %s", region)

	// creates s3 bucket if skip bucket creation is not true
	if !skipBucketCreation {
		bucket, err := MakeBucket(c, s3client, webSiteName, region)
		if err != nil {
			return fmt.Errorf("could not set up s3 bucket %s: %w", webSiteName, err)
		}
		log.Printf("Bucket %s created \n", bucket)
	}

	// create route53 rules
	// example hosted zone value "Z1TI4H711TUGO5"
	dns, err := MakeRoutes(c, r53client, webSiteName, route53HostedZoneID, region)
	if err != nil {
		return err
	}
	log.Printf("DNS %s created ", dns)

	return nil
}

// UploadContent is used to upload a file to a s3 bucket with website config.
// input: website name, aws region
func UploadContent(c context.Context, webSiteName, region string) error {
	s3client, err := NewS3Client(c, region)
	if err != nil {
		return err
	}

	if err := UploadFile(c, s3client, "webcontent/index.html", webSiteName); err != nil {
		return fmt.Errorf("could not upload to aws s3: %w", err)
	}

	return nil
}

// UploadContentFolder is used to upload multiple files to a s3 bucket with website config.
// input: local folder, website name, aws region
func UploadContentFolder(c context.Context, uploadPath, webSiteName, region string) error {
	s3client, err := NewS3Client(c, region)
	if err != nil {
		return err
	}

	if err := UploadFolder(c, s3client, uploadPath, webSiteName); err != nil {
		return fmt.Errorf("could not upload folder content to aws s3: %w", err)
	}

	return nil
}

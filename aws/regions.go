package aws

import (
	"context"
	"fmt"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
)

// DefaultRegion is used when no region is given on the command line,
// in the webup config file, or in the AWS shared config / environment.
const DefaultRegion = "eu-central-1"

// s3WebsiteEndpoint describes the S3 static website endpoint of a region and
// the Route53 hosted zone id to use for alias records pointing at it.
// Older regions use a dash (s3-website-<region>), newer ones a dot (s3-website.<region>).
// Source: https://docs.aws.amazon.com/general/latest/gr/s3.html#s3_website_region_endpoints
type s3WebsiteEndpoint struct {
	Host   string
	ZoneID string
}

var s3WebsiteEndpoints = map[string]s3WebsiteEndpoint{
	"us-east-1":      {"s3-website-us-east-1.amazonaws.com", "Z3AQBSTGFYJSTF"},
	"us-east-2":      {"s3-website.us-east-2.amazonaws.com", "Z2O1EMRO9K5GLX"},
	"us-west-1":      {"s3-website-us-west-1.amazonaws.com", "Z2F56UZL2M1ACD"},
	"us-west-2":      {"s3-website-us-west-2.amazonaws.com", "Z3BJ6K6RIION7M"},
	"ca-central-1":   {"s3-website.ca-central-1.amazonaws.com", "Z1QDHH18159H29"},
	"sa-east-1":      {"s3-website-sa-east-1.amazonaws.com", "Z7KQH4QJS55SO"},
	"eu-central-1":   {"s3-website.eu-central-1.amazonaws.com", "Z21DNDUVLTQW6Q"},
	"eu-west-1":      {"s3-website-eu-west-1.amazonaws.com", "Z1BKCTXD74EZPE"},
	"eu-west-2":      {"s3-website.eu-west-2.amazonaws.com", "Z3GKZC51ZF0DB4"},
	"eu-west-3":      {"s3-website.eu-west-3.amazonaws.com", "Z3R1K369G5AVDG"},
	"eu-north-1":     {"s3-website.eu-north-1.amazonaws.com", "Z3BAZG2TWCNX0D"},
	"eu-south-1":     {"s3-website.eu-south-1.amazonaws.com", "Z30OZKI7KPW7MI"},
	"ap-south-1":     {"s3-website.ap-south-1.amazonaws.com", "Z11RGJOFQNVJUP"},
	"ap-northeast-1": {"s3-website-ap-northeast-1.amazonaws.com", "Z2M4EHUR26P7ZW"},
	"ap-northeast-2": {"s3-website.ap-northeast-2.amazonaws.com", "Z3W03O7B5YMIYP"},
	"ap-northeast-3": {"s3-website.ap-northeast-3.amazonaws.com", "Z2YQB5RD63NC85"},
	"ap-southeast-1": {"s3-website-ap-southeast-1.amazonaws.com", "Z3O0J2DXBE1FTB"},
	"ap-southeast-2": {"s3-website-ap-southeast-2.amazonaws.com", "Z1WCIGYICN2BYD"},
	"ap-east-1":      {"s3-website.ap-east-1.amazonaws.com", "ZNB98KWMFR0R6"},
	"af-south-1":     {"s3-website.af-south-1.amazonaws.com", "Z83WF9RJE8B12"},
	"me-south-1":     {"s3-website.me-south-1.amazonaws.com", "Z1MPMWCPA7YB62"},
}

// websiteEndpoint returns the S3 website endpoint details for a region,
// or an error if webup does not know the region.
func websiteEndpoint(region string) (s3WebsiteEndpoint, error) {
	ep, ok := s3WebsiteEndpoints[region]
	if !ok {
		return s3WebsiteEndpoint{}, fmt.Errorf("unsupported region %q, supported regions: %v", region, SupportedRegions())
	}
	return ep, nil
}

// SupportedRegions lists the regions webup can configure website hosting in.
func SupportedRegions() []string {
	regions := make([]string, 0, len(s3WebsiteEndpoints))
	for r := range s3WebsiteEndpoints {
		regions = append(regions, r)
	}
	sort.Strings(regions)
	return regions
}

// LoadConfig loads the AWS shared configuration. A non-empty region overrides
// the region from the environment / shared config; if neither sets one,
// DefaultRegion is used.
func LoadConfig(ctx context.Context, region string) (aws.Config, error) {
	var opts []func(*config.LoadOptions) error
	if region != "" {
		opts = append(opts, config.WithRegion(region))
	}
	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return aws.Config{}, fmt.Errorf("loading aws config: %w", err)
	}
	if cfg.Region == "" {
		cfg.Region = DefaultRegion
	}
	return cfg, nil
}

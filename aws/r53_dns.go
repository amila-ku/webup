package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	r53 "github.com/aws/aws-sdk-go-v2/service/route53"
	r53types "github.com/aws/aws-sdk-go-v2/service/route53/types"
)

// R53API defines the interface for the CreateHostedZone function.
// We use this interface to test the function using a mocked service.
type R53API interface {
	ChangeResourceRecordSets(ctx context.Context,
		params *r53.ChangeResourceRecordSetsInput,
		optFns ...func(*r53.Options)) (*r53.ChangeResourceRecordSetsOutput, error)
	// CreateHostedZone(ctx context.Context,
	// 	params *r53.CreateHostedZoneInput,
	// 	optFns ...func(*r53.Options)) (*r53.CreateHostedZoneOutput, error)
}

// // R53ChangeResourceRecordSetsAPI defines the interface for the CreateHostedZone function.
// // We use this interface to test the function using a mocked service.
// type R53ChangeResourceRecordSetsAPI interface {
// 	ChangeResourceRecordSets(ctx context.Context,
// 		params *r53.ChangeResourceRecordSetsInput,
// 		optFns ...func(*r53.Options)) (*r53.ChangeResourceRecordSetsOutput, error)
// }

// NewR53Client initializes a new aws R53 client.
func NewR53Client(ctx context.Context, region string) (*r53.Client, error) {
	cfg, err := LoadConfig(ctx, region)
	if err != nil {
		return nil, err
	}
	return r53.NewFromConfig(cfg), nil
}

// MakeRoutes is used to create an R53 route for  s3 bucket with website config
// input:
//
//	s3 website endpoint (https://docs.aws.amazon.com/general/latest/gr/s3.html#s3_website_region_endpoints)
//	dns name of the website
//	dns zone id
//	region of the s3 bucket
//
// example endpoint http://www.testwebsite.devops.lk.s3-website.eu-central-1.amazonaws.com
func MakeRoutes(c context.Context, client R53API, dnsname, zoneid, region string) (string, error) {
	ep, err := websiteEndpoint(region)
	if err != nil {
		return "", err
	}
	s3websiteendpoint := dnsname + "." + ep.Host
	input := &r53.ChangeResourceRecordSetsInput{
		ChangeBatch: &r53types.ChangeBatch{
			Changes: []r53types.Change{
				{
					Action: r53types.ChangeActionCreate,
					ResourceRecordSet: &r53types.ResourceRecordSet{
						Name: aws.String(dnsname),
						AliasTarget: &r53types.AliasTarget{
							DNSName:      &s3websiteendpoint,
							HostedZoneId: aws.String(ep.ZoneID),
						},
						Type: r53types.RRTypeA,
					},
				},
			},
			Comment: aws.String("Web server for example.com"),
		},
		HostedZoneId: aws.String(zoneid),
	}

	_, err = createRoute(c, client, input, zoneid)
	if err != nil {
		return "", fmt.Errorf("could not create R53 record for %s: %w", dnsname, err)
	}

	return dnsname, nil
}

func createRoute(c context.Context, api R53API, input *r53.ChangeResourceRecordSetsInput, hostedzone string) (*r53.ChangeResourceRecordSetsOutput, error) {
	return api.ChangeResourceRecordSets(c, input)
}

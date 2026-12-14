package aws

import (
	"context"
	"testing"

	r53 "github.com/aws/aws-sdk-go-v2/service/route53"
	r53types "github.com/aws/aws-sdk-go-v2/service/route53/types"
	"github.com/aws/smithy-go/middleware"
	"github.com/stretchr/testify/assert"
)

// R53APIImpl is for implementing testable r53 client without calling aws services
type R53APIImpl struct {
	LastInput *r53.ChangeResourceRecordSetsInput
}

func (dt *R53APIImpl) ChangeResourceRecordSets(ctx context.Context,
	params *r53.ChangeResourceRecordSetsInput,
	optFns ...func(*r53.Options)) (*r53.ChangeResourceRecordSetsOutput, error) {

	dt.LastInput = params
	output := &r53.ChangeResourceRecordSetsOutput{
		ChangeInfo:     &r53types.ChangeInfo{},
		ResultMetadata: middleware.Metadata{},
	}

	return output, nil
	//return output, errors.New("random error")
}

func TestMakeRoutes(t *testing.T) {
	api := &R53APIImpl{}
	_, err := MakeRoutes(context.TODO(), api, "abc-test.com", "Z1TI4H711TUAOG", "eu-central-1")

	assert.Nil(t, err)
}

func TestMakeRoutesUsesRegionEndpoint(t *testing.T) {
	tests := []struct {
		region, wantDNS, wantZone string
	}{
		{"eu-central-1", "abc-test.com.s3-website.eu-central-1.amazonaws.com", "Z21DNDUVLTQW6Q"},
		{"eu-west-1", "abc-test.com.s3-website-eu-west-1.amazonaws.com", "Z1BKCTXD74EZPE"},
		{"us-east-1", "abc-test.com.s3-website-us-east-1.amazonaws.com", "Z3AQBSTGFYJSTF"},
	}
	for _, tt := range tests {
		t.Run(tt.region, func(t *testing.T) {
			api := &R53APIImpl{}
			_, err := MakeRoutes(context.TODO(), api, "abc-test.com", "Z1TI4H711TUAOG", tt.region)
			assert.Nil(t, err)
			target := api.LastInput.ChangeBatch.Changes[0].ResourceRecordSet.AliasTarget
			assert.Equal(t, tt.wantDNS, *target.DNSName)
			assert.Equal(t, tt.wantZone, *target.HostedZoneId)
		})
	}
}

func TestMakeRoutesUnsupportedRegion(t *testing.T) {
	api := &R53APIImpl{}
	_, err := MakeRoutes(context.TODO(), api, "abc-test.com", "Z1TI4H711TUAOG", "xx-nowhere-1")
	assert.Error(t, err)
	assert.Nil(t, api.LastInput, "no record should be created for an unknown region")
}

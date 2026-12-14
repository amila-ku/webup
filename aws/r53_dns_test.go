package aws

import (
	"context"
	"errors"
	"testing"

	r53 "github.com/aws/aws-sdk-go-v2/service/route53"
	r53types "github.com/aws/aws-sdk-go-v2/service/route53/types"
	"github.com/aws/smithy-go/middleware"
	"github.com/stretchr/testify/assert"
)

// R53APIImpl is for implementing testable r53 client without calling aws services
type R53APIImpl struct {
	LastInput *r53.ChangeResourceRecordSetsInput
	Err       error
}

func (dt *R53APIImpl) ChangeResourceRecordSets(ctx context.Context,
	params *r53.ChangeResourceRecordSetsInput,
	optFns ...func(*r53.Options)) (*r53.ChangeResourceRecordSetsOutput, error) {
	dt.LastInput = params
	if dt.Err != nil {
		return nil, dt.Err
	}
	return &r53.ChangeResourceRecordSetsOutput{
		ChangeInfo:     &r53types.ChangeInfo{},
		ResultMetadata: middleware.Metadata{},
	}, nil
}

func TestMakeRoutes(t *testing.T) {
	api := &R53APIImpl{}
	dns, err := MakeRoutes(context.TODO(), api, "abc-test.com", "Z1TI4H711TUAOG", "eu-central-1")

	assert.NoError(t, err)
	assert.Equal(t, "abc-test.com", dns)
	assert.Equal(t, "Z1TI4H711TUAOG", *api.LastInput.HostedZoneId)
	rrs := api.LastInput.ChangeBatch.Changes[0].ResourceRecordSet
	assert.Equal(t, "abc-test.com", *rrs.Name)
	assert.Equal(t, r53types.RRTypeA, rrs.Type)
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
			assert.NoError(t, err)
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

func TestMakeRoutesError(t *testing.T) {
	api := &R53APIImpl{Err: errors.New("record exists")}
	_, err := MakeRoutes(context.TODO(), api, "abc-test.com", "Z1TI4H711TUAOG", "eu-central-1")
	assert.ErrorContains(t, err, "record exists")
}

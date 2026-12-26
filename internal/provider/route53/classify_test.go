package route53

import (
	"context"
	"testing"

	"github.com/aws/smithy-go"

	"github.com/treestack/homeddns/internal/failure"
	"github.com/treestack/homeddns/internal/provider"
)

func TestClassifiedFailures(t *testing.T) {
	record := provider.Record{Name: "home.example.com", Type: "A", Value: "198.51.0.10", TTL: 60}
	tests := []struct {
		code string
		want failure.Reason
	}{
		{"AccessDenied", failure.CredentialsRejected},
		{"InvalidClientTokenId", failure.CredentialsRejected},
		{"SignatureDoesNotMatch", failure.CredentialsRejected},
		{"ExpiredTokenException", failure.CredentialsRejected},
		{"Throttling", failure.RateLimited},
		{"PriorRequestNotComplete", failure.RateLimited},
		{"NoSuchHostedZone", failure.ZoneNotFound},
		{"InvalidChangeBatch", failure.ProviderError},
	}
	for _, test := range tests {
		t.Run(test.code, func(t *testing.T) {
			api := newFakeAPI()
			api.addZone("Z1", "example.com", false)
			api.changeErr = &smithy.GenericAPIError{Code: test.code, Message: "secret detail"}
			_, err := newClient(api, "").Upsert(context.Background(), "example.com", record)
			if got := provider.Classify(err); got != test.want {
				t.Errorf("%s: %q (%v)", test.code, got, err)
			}
		})
	}

	api := newFakeAPI()
	api.addZone("Z1", "other.org", false)
	_, err := newClient(api, "").Upsert(context.Background(), "example.com", record)
	if got := provider.Classify(err); got != failure.ZoneNotFound {
		t.Errorf("no matching zone: %q (%v)", got, err)
	}
}

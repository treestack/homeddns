package status

// Reason is the cause of a recorded 911. The values are stable ids used on
// the status page and in its JSON.
type Reason string

// Reasons set by the update use case before the provider is called.
const (
	AddressNotPublic     Reason = "address_not_public"
	AddressInvalid       Reason = "address_invalid"
	ClientAddressUnknown Reason = "client_address_unknown"
)

// Reasons from a provider failure; they equal the provider.Reason ids.
const (
	CredentialsRejected Reason = "credentials_rejected"
	RateLimited         Reason = "rate_limited"
	ZoneNotFound        Reason = "zone_not_found"
	Timeout             Reason = "timeout"
	ProviderUnreachable Reason = "provider_unreachable"
	ProviderError       Reason = "provider_error"
)

// Reasons lists every reason, in display order.
var Reasons = []Reason{
	AddressNotPublic, AddressInvalid, ClientAddressUnknown,
	CredentialsRejected, RateLimited, ZoneNotFound,
	Timeout, ProviderUnreachable, ProviderError,
}

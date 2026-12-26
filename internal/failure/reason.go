// Package failure holds the reasons of a failed update. The values are
// stable ids shown on the status page and in its JSON; they never carry an
// error text.
package failure

// Reason is the cause of a failed update.
type Reason string

// Reasons set by the update use case before the provider is called.
const (
	AddressNotPublic     Reason = "address_not_public"
	AddressInvalid       Reason = "address_invalid"
	ClientAddressUnknown Reason = "client_address_unknown"
)

// Reasons a provider marks with provider.Failure.
const (
	CredentialsRejected Reason = "credentials_rejected"
	RateLimited         Reason = "rate_limited"
	ZoneNotFound        Reason = "zone_not_found"
)

// Reasons provider.Classify derives from the error itself.
const (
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

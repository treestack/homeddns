package provider

import (
	"context"
	"errors"
	"net"
)

// Reason classifies a provider failure. The values are stable ids shown on
// the status page; they never carry the provider's error text.
type Reason string

// Reasons a provider marks with Failure.
const (
	CredentialsRejected Reason = "credentials_rejected"
	RateLimited         Reason = "rate_limited"
	ZoneNotFound        Reason = "zone_not_found"
)

// Reasons Classify derives from the error itself.
const (
	Timeout     Reason = "timeout"
	Unreachable Reason = "provider_unreachable"
	Other       Reason = "provider_error"
)

// Reasons lists every reason Classify can return.
var Reasons = []Reason{CredentialsRejected, RateLimited, ZoneNotFound, Timeout, Unreachable, Other}

type failure struct {
	reason Reason
	err    error
}

func (f *failure) Error() string { return f.err.Error() }
func (f *failure) Unwrap() error { return f.err }

// Failure marks err with reason, keeping its text for the log and its
// chain for errors.Is and errors.As. Failure(r, nil) is nil.
func Failure(reason Reason, err error) error {
	if err == nil {
		return nil
	}
	return &failure{reason: reason, err: err}
}

// Classify returns the reason of a provider error: the one marked with
// Failure, otherwise Timeout for an expired time limit, Unreachable for a
// failed connection or name lookup, and Other for everything else.
func Classify(err error) Reason {
	var marked *failure
	if errors.As(err, &marked) {
		return marked.reason
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return Timeout
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return Timeout
	}
	var opErr *net.OpError
	var dnsErr *net.DNSError
	if errors.As(err, &opErr) || errors.As(err, &dnsErr) {
		return Unreachable
	}
	return Other
}

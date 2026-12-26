package provider

import (
	"context"
	"errors"
	"net"

	"github.com/treestack/homeddns/internal/failure"
)

type marked struct {
	reason failure.Reason
	err    error
}

func (f *marked) Error() string { return f.err.Error() }
func (f *marked) Unwrap() error { return f.err }

// Failure marks err with reason, keeping its text for the log and its
// chain for errors.Is and errors.As. Failure(r, nil) is nil.
func Failure(reason failure.Reason, err error) error {
	if err == nil {
		return nil
	}
	return &marked{reason: reason, err: err}
}

// Classify returns the reason of a provider error: the one marked with
// Failure, otherwise Timeout for an expired time limit, ProviderUnreachable
// for a failed connection or name lookup, and ProviderError for everything
// else.
func Classify(err error) failure.Reason {
	var m *marked
	if errors.As(err, &m) {
		return m.reason
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return failure.Timeout
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return failure.Timeout
	}
	var opErr *net.OpError
	var dnsErr *net.DNSError
	if errors.As(err, &opErr) || errors.As(err, &dnsErr) {
		return failure.ProviderUnreachable
	}
	return failure.ProviderError
}

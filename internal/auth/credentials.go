package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"sync/atomic"
)

// Credentials are the expected Basic Auth username and password. They can
// be replaced while the server runs; requests see either the old or the new
// pair, never a mix.
type Credentials struct {
	digests atomic.Pointer[digestPair]
}

type digestPair struct{ user, password [sha256.Size]byte }

// NewCredentials returns credentials for the given username and password.
func NewCredentials(user, password string) *Credentials {
	c := &Credentials{}
	c.Set(user, password)
	return c
}

// Set replaces the expected username and password.
func (c *Credentials) Set(user, password string) {
	c.digests.Store(&digestPair{sha256.Sum256([]byte(user)), sha256.Sum256([]byte(password))})
}

// Matches reports whether the pair equals the expected one. It compares
// fixed-length digests in constant time and always evaluates both, so
// timing reveals neither length nor which of the two failed.
func (c *Credentials) Matches(user, password string) bool {
	want := c.digests.Load()
	userDigest := sha256.Sum256([]byte(user))
	passwordDigest := sha256.Sum256([]byte(password))
	return subtle.ConstantTimeCompare(userDigest[:], want.user[:])&
		subtle.ConstantTimeCompare(passwordDigest[:], want.password[:]) == 1
}

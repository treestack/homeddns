package auth

import (
	"crypto/sha256"
	"crypto/subtle"
)

// Credentials are the expected Basic Auth username and password, kept as
// SHA-256 digests so that they can be compared in constant time.
type Credentials struct {
	user, password [sha256.Size]byte
}

// NewCredentials returns credentials for the given username and password.
func NewCredentials(user, password string) *Credentials {
	return &Credentials{sha256.Sum256([]byte(user)), sha256.Sum256([]byte(password))}
}

// Matches reports whether the pair equals the expected one. It compares
// fixed-length digests in constant time and always evaluates both, so
// timing reveals neither length nor which of the two failed.
func (c *Credentials) Matches(user, password string) bool {
	userDigest := sha256.Sum256([]byte(user))
	passwordDigest := sha256.Sum256([]byte(password))
	return subtle.ConstantTimeCompare(userDigest[:], c.user[:])&
		subtle.ConstantTimeCompare(passwordDigest[:], c.password[:]) == 1
}

package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/treestack/homeddns/internal/hostname"
)

// MinCost is the lowest bcrypt cost accepted without a warning.
const MinCost = 10

// MaxHashChecks limits concurrent bcrypt checks, so password guessing
// cannot occupy the CPU.
const MaxHashChecks = 4

// HashWait is how long a login waits for a free bcrypt slot.
const HashWait = 10 * time.Second

// Client is one set of credentials with the hostnames it may update.
type Client struct {
	Name string
	// Allowlist limits the hostnames; empty allows every hostname, which
	// only the AUTH_USERNAME client may have.
	Allowlist hostname.Allowlist

	plain [sha256.Size]byte // digest of a plain-text password
	hash  []byte            // bcrypt hash; set for hashed clients
}

// PlainClient returns a client whose password is compared as plain text.
func PlainClient(name, password string, allowlist hostname.Allowlist) Client {
	return Client{Name: name, Allowlist: allowlist, plain: sha256.Sum256([]byte(password))}
}

// HashedClient returns a client whose password is a bcrypt hash.
func HashedClient(name, hash string, allowlist hostname.Allowlist) (Client, error) {
	if !strings.HasPrefix(hash, "$2a$") && !strings.HasPrefix(hash, "$2b$") && !strings.HasPrefix(hash, "$2y$") {
		return Client{}, errors.New("password_hash is not a bcrypt hash ($2a$, $2b$ or $2y$)")
	}
	if _, err := bcrypt.Cost([]byte(hash)); err != nil {
		return Client{}, fmt.Errorf("password_hash is not a valid bcrypt hash: %w", err)
	}
	return Client{Name: name, Allowlist: allowlist, hash: []byte(hash)}, nil
}

// Hashed reports whether the client's password is a bcrypt hash.
func (c Client) Hashed() bool { return c.hash != nil }

// Cost returns the bcrypt cost of a hashed client, 0 otherwise.
func (c Client) Cost() int {
	cost, _ := bcrypt.Cost(c.hash)
	return cost
}

// HashPassword returns the bcrypt hash of password with the given cost.
func HashPassword(password string, cost int) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	return string(hash), err
}

// DefaultCost is the bcrypt cost for new hashes.
const DefaultCost = 12

// newDummyHash returns the bcrypt hash of a random value nobody knows, with
// the given cost. It is checked for unknown usernames and plain-text
// clients, so they take as long as a hashed client.
func newDummyHash(cost int) []byte {
	secret := make([]byte, 32)
	_, _ = rand.Read(secret)
	hash, err := bcrypt.GenerateFromPassword(secret, cost)
	if err != nil {
		panic("bcrypt: " + err.Error()) // only for an invalid cost, which Cost already rejected
	}
	return hash
}

// clients looks up credentials. If any client is hashed, every check runs
// exactly one bcrypt comparison (the real or a dummy one), so the time
// does not reveal whether a username exists or which kind it is.
type clients struct {
	byName    map[string]Client
	anyHashed bool
	dummy     []byte // bcrypt hash with the highest cost of the hashed clients
	slots     chan struct{}
}

func newClients(list []Client) *clients {
	c := &clients{byName: make(map[string]Client, len(list)), slots: make(chan struct{}, MaxHashChecks)}
	maxCost := 0
	for _, client := range list {
		c.byName[client.Name] = client
		if client.Hashed() {
			c.anyHashed = true
			maxCost = max(maxCost, client.Cost())
		}
	}
	if c.anyHashed {
		c.dummy = newDummyHash(maxCost)
	}
	return c
}

// errBusy reports that no bcrypt slot became free in time.
var errBusy = errors.New("too many concurrent password checks")

// check returns the client for the credentials, or ok=false.
func (c *clients) check(ctx context.Context, user, password string) (Client, bool, error) {
	client, known := c.byName[user]
	digest := sha256.Sum256([]byte(password))
	plainMatch := subtle.ConstantTimeCompare(digest[:], client.plain[:]) == 1

	if !c.anyHashed {
		return client, known && plainMatch, nil
	}
	hash := c.dummy
	if known && client.Hashed() {
		hash = client.hash
	}
	ctx, cancel := context.WithTimeout(ctx, HashWait)
	defer cancel()
	select {
	case c.slots <- struct{}{}:
	case <-ctx.Done():
		return Client{}, false, errBusy
	}
	hashMatch := bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil
	<-c.slots

	if !known {
		return Client{}, false, nil
	}
	if client.Hashed() {
		return client, hashMatch, nil
	}
	return client, plainMatch, nil
}

type contextKey struct{}

// ClientFrom returns the client a request was authenticated as.
func ClientFrom(ctx context.Context) (Client, bool) {
	client, ok := ctx.Value(contextKey{}).(Client)
	return client, ok
}

func withClient(ctx context.Context, client Client) context.Context {
	return context.WithValue(ctx, contextKey{}, client)
}

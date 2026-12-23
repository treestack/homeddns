package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/treestack/homeddns/internal/auth"
	"github.com/treestack/homeddns/internal/hostname"
)

// RequireCredentials loads the clients the server accepts besides the
// AUTH_USERNAME client into c.Clients: those from CLIENTS_FILE and from the
// Home Assistant clients option. It fails if AUTH_USERNAME and
// AUTH_PASSWORD are only half set, a client name is used twice, or no
// client exists at all. Only the server needs clients.
func (c *Config) RequireCredentials() error {
	switch {
	case c.Username != "" && c.Password == "":
		return errors.New("AUTH_PASSWORD is required when AUTH_USERNAME is set")
	case c.Username == "" && c.Password != "":
		return errors.New("AUTH_USERNAME is required when AUTH_PASSWORD is set")
	}

	var clients []auth.Client
	if c.ClientsFile != "" {
		fromFile, err := loadClientsFile(c.ClientsFile)
		if err != nil {
			return err
		}
		clients = append(clients, fromFile...)
	}
	fromOptions, err := parseOptionClients(c.Settings("CLIENTS"))
	if err != nil {
		return err
	}
	clients = append(clients, fromOptions...)

	seen := map[string]bool{}
	if c.Username != "" {
		seen[c.Username] = true
	}
	for _, client := range clients {
		if seen[client.Name] {
			return fmt.Errorf("client %q is defined twice", client.Name)
		}
		seen[client.Name] = true
		if client.Hashed() && client.Cost() < auth.MinCost {
			slog.Warn("weak password hash: bcrypt cost below the recommended minimum",
				"user", client.Name, "cost", client.Cost(), "minimum", auth.MinCost)
		}
	}
	if len(seen) == 0 {
		return errors.New("no client configured: set AUTH_USERNAME and AUTH_PASSWORD, CLIENTS_FILE or the add-on's clients option")
	}
	c.Clients = clients
	slog.Info("clients loaded", "count", len(seen))
	return nil
}

// clientsFile is the TOML structure of CLIENTS_FILE.
type clientsFile struct {
	Clients map[string]struct {
		PasswordHash string   `toml:"password_hash"`
		Hostnames    []string `toml:"hostnames"`
	} `toml:"clients"`
}

// loadClientsFile reads CLIENTS_FILE strictly: unknown keys fail.
func loadClientsFile(path string) ([]auth.Client, error) {
	var file clientsFile
	meta, err := toml.DecodeFile(path, &file)
	if err != nil {
		return nil, fmt.Errorf("clients file %s: %w", path, err)
	}
	if undecoded := meta.Undecoded(); len(undecoded) > 0 {
		key := undecoded[0]
		if len(key) >= 3 && key[0] == "clients" {
			return nil, fmt.Errorf("clients file %s: client %q: unknown key %q", path, key[1], strings.Join(key[2:], "."))
		}
		return nil, fmt.Errorf("clients file %s: unknown key %q", path, key.String())
	}

	names := make([]string, 0, len(file.Clients))
	for name := range file.Clients {
		names = append(names, name)
	}
	slices.Sort(names)
	clients := make([]auth.Client, 0, len(names))
	for _, name := range names {
		entry := file.Clients[name]
		allowlist := hostname.ParseAllowlist(strings.Join(entry.Hostnames, ","))
		if err := checkClient(name, allowlist); err != nil {
			return nil, fmt.Errorf("clients file %s: %w", path, err)
		}
		if entry.PasswordHash == "" {
			return nil, fmt.Errorf("clients file %s: client %q: password_hash is missing", path, name)
		}
		client, err := auth.HashedClient(name, entry.PasswordHash, allowlist)
		if err != nil {
			return nil, fmt.Errorf("clients file %s: client %q: %w", path, name, err)
		}
		clients = append(clients, client)
	}
	return clients, nil
}

// optionClient is one entry of the add-on's clients option.
type optionClient struct {
	Name      string `json:"name"`
	Password  string `json:"password"`
	Hostnames string `json:"hostnames"`
}

// parseOptionClients reads the clients option, which arrives as JSON text.
// Its passwords are plain text, like auth_password.
func parseOptionClients(text string) ([]auth.Client, error) {
	text = strings.TrimSpace(text)
	if text == "" || text == "[]" {
		return nil, nil
	}
	var entries []optionClient
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&entries); err != nil {
		return nil, fmt.Errorf("clients option: %w", err)
	}
	clients := make([]auth.Client, 0, len(entries))
	for i, entry := range entries {
		name := strings.TrimSpace(entry.Name)
		if name == "" {
			return nil, fmt.Errorf("clients option: entry %d has no name", i+1)
		}
		allowlist := hostname.ParseAllowlist(entry.Hostnames)
		if err := checkClient(name, allowlist); err != nil {
			return nil, fmt.Errorf("clients option: %w", err)
		}
		if entry.Password == "" {
			return nil, fmt.Errorf("clients option: client %q has no password", name)
		}
		clients = append(clients, auth.PlainClient(name, entry.Password, allowlist))
	}
	return clients, nil
}

// checkClient enforces the rules every listed client shares: a name usable
// as a Basic Auth username and at least one hostname.
func checkClient(name string, allowlist hostname.Allowlist) error {
	if name == "" || strings.ContainsAny(name, ": \t") {
		return fmt.Errorf("client %q: names must not be empty or contain colons or spaces", name)
	}
	if len(allowlist) == 0 {
		return fmt.Errorf("client %q: hostnames must not be empty", name)
	}
	return nil
}

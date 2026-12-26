package netcup

import (
	"fmt"
	"strings"

	"github.com/treestack/homeddns/internal/provider"
)

// Setting names of the netcup credentials.
const (
	settingCustomer = "NETCUP_CUSTOMER_NUMBER"
	settingKey      = "NETCUP_API_KEY"
	settingPassword = "NETCUP_API_PASSWORD"
)

type credentials struct {
	customer string
	apiKey   string
	password string
}

func (c credentials) complete() bool {
	return c.customer != "" && c.apiKey != "" && c.password != ""
}

// loadCredentials reads the credentials from the settings, which resolve
// the <NAME>_FILE variants. Errors never contain credential values.
func loadCredentials(settings provider.Settings) (credentials, error) {
	creds := credentials{
		customer: strings.TrimSpace(settings(settingCustomer)),
		apiKey:   strings.TrimSpace(settings(settingKey)),
		password: settings(settingPassword),
	}
	if !creds.complete() {
		return credentials{}, fmt.Errorf("netcup credentials incomplete: set %s, %s and %s (or their _FILE variants)",
			settingCustomer, settingKey, settingPassword)
	}
	return creds, nil
}

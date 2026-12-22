package netcup

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/treestack/homeddns/internal/provider"
)

// Setting names of the netcup credentials.
const (
	settingCustomer = "NETCUP_CUSTOMER_NUMBER"
	settingKey      = "NETCUP_API_KEY"
	settingPassword = "NETCUP_API_PASSWORD"
)

// credentialsFile is the fallback file, relative to the home directory.
var credentialsFile = filepath.Join(".homeddns", "netcup_credentials")

// userHome is replaced in tests.
var userHome = os.UserHomeDir

type credentials struct {
	customer string
	apiKey   string
	password string
}

func (c credentials) complete() bool {
	return c.customer != "" && c.apiKey != "" && c.password != ""
}

// loadCredentials reads the credentials from the settings and fills
// missing values from ~/.homeddns/netcup_credentials. Errors never contain
// credential values.
func loadCredentials(settings provider.Settings) (credentials, error) {
	creds := credentials{
		customer: strings.TrimSpace(settings(settingCustomer)),
		apiKey:   strings.TrimSpace(settings(settingKey)),
		password: settings(settingPassword),
	}
	if creds.complete() {
		return creds, nil
	}

	path := "~/" + credentialsFile
	if home, err := userHome(); err == nil {
		path = filepath.Join(home, credentialsFile)
		fromFile, err := readCredentialsFile(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return credentials{}, err
		}
		fill(&creds.customer, fromFile.customer)
		fill(&creds.apiKey, fromFile.apiKey)
		fill(&creds.password, fromFile.password)
	}
	if !creds.complete() {
		return credentials{}, fmt.Errorf("netcup credentials incomplete: set %s, %s and %s or provide them in %s",
			settingCustomer, settingKey, settingPassword, path)
	}
	return creds, nil
}

func fill(target *string, fallback string) {
	if *target == "" {
		*target = fallback
	}
}

// readCredentialsFile parses "key = value" lines with the keys
// customer_number, api_key and api_password. Blank lines and lines
// starting with # are ignored.
func readCredentialsFile(path string) (credentials, error) {
	file, err := os.Open(path)
	if err != nil {
		return credentials{}, fmt.Errorf("open netcup credentials file: %w", err)
	}
	defer file.Close()

	var creds credentials
	targets := map[string]*string{
		"customer_number": &creds.customer,
		"api_key":         &creds.apiKey,
		"api_password":    &creds.password,
	}
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		key, value, hasValue := strings.Cut(text, "=")
		target, known := targets[strings.TrimSpace(key)]
		if !hasValue || !known {
			return credentials{}, fmt.Errorf("%s line %d: expected customer_number, api_key or api_password = <value>", path, line)
		}
		*target = strings.TrimSpace(value)
	}
	if err := scanner.Err(); err != nil {
		return credentials{}, fmt.Errorf("read %s: %w", path, err)
	}
	return creds, nil
}

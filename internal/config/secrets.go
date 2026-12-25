package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// SecretNames lists the settings that can also be given as <NAME>_FILE,
// naming a file that holds the value. No other setting has a file variant.
var SecretNames = []string{
	"AUTH_USERNAME",
	"AUTH_PASSWORD",
	"NETCUP_CUSTOMER_NUMBER",
	"NETCUP_API_KEY",
	"NETCUP_API_PASSWORD",
	"AWS_ACCESS_KEY_ID",
	"AWS_SECRET_ACCESS_KEY",
	"AWS_SESSION_TOKEN",
	"CLOUDFLARE_API_TOKEN",
}

func isSecretName(name string) bool {
	for _, secret := range SecretNames {
		if secret == name {
			return true
		}
	}
	return false
}

// fileSetting is the name of the file variant of a secret setting.
func fileSetting(name string) string { return name + "_FILE" }

// ReadSecretFile returns the content of a secret file without trailing line
// breaks. A missing, unreadable or empty file is an error naming the path;
// the content never appears in an error.
func ReadSecretFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		var pathErr *fs.PathError
		if errors.As(err, &pathErr) {
			err = pathErr.Err
		}
		return "", fmt.Errorf("cannot read %s: %w", path, err)
	}
	value := strings.TrimRight(string(data), "\r\n")
	if value == "" {
		return "", fmt.Errorf("%s is empty", path)
	}
	return value, nil
}

// SecretFiles returns the secret settings whose file variant is set in the
// given lookup, with the file path of each.
func SecretFiles(direct func(string) string) map[string]string {
	files := map[string]string{}
	for _, name := range SecretNames {
		if path := direct(fileSetting(name)); path != "" {
			files[name] = path
		}
	}
	return files
}

// checkSecretFiles validates the file variants at startup: a secret must not
// be given both directly and as a file, and its file must be readable and
// not empty.
func checkSecretFiles(direct func(string) string) error {
	for _, name := range SecretNames {
		path := direct(fileSetting(name))
		if path == "" {
			continue
		}
		if direct(name) != "" {
			return fmt.Errorf("%s and %s are both set; use only one", name, fileSetting(name))
		}
		if _, err := ReadSecretFile(path); err != nil {
			return fmt.Errorf("%s: %w", fileSetting(name), err)
		}
	}
	return nil
}

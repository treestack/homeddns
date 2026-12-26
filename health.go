package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// healthTimeout limits the whole health check.
const healthTimeout = 5 * time.Second

const healthUsage = `HomeDDNS · Check the local server

Usage:
  homeddns health [options]

Options:
  --port N    Port of the server (overrides PORT; default 8053)
  -h, --help  Show help

Requests /health from the server on this host and exits with status 0 if
it answers 200, otherwise 1. Reads only PORT and SSL, so it needs no
credentials; use it as a container health check.
`

// runHealth checks the server on the local host.
func runHealth(e env, args []string) error {
	flags := flag.NewFlagSet("health", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	port := flags.Int("port", 0, "port of the server (overrides PORT)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return printHelp(e.stdout, "health")
		}
		return usageError{err.Error()}
	}
	if flags.NArg() > 0 {
		return usageError{"health takes no arguments"}
	}
	if *port < 0 || *port > 65535 {
		return usageError{fmt.Sprintf("invalid --port %d", *port)}
	}
	target, err := healthURL(e.getenv, *port)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(e.ctx, healthTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Transport: &http.Transport{
		// The server's certificate is issued for its public name, not for
		// localhost, and may be self-signed. The request goes to our own
		// process over loopback and carries no secret, so verifying the
		// certificate would only make the check fail without protecting
		// anything.
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // see above
	}}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1024))
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed: %s answered HTTP %d", target, response.StatusCode)
	}
	return nil
}

// healthURL returns the /health URL of the local server from the port flag
// (0 if unset), PORT and SSL.
func healthURL(getenv func(string) string, port int) (string, error) {
	if port == 0 {
		port = 8053
		if text := strings.TrimSpace(getenv("PORT")); text != "" {
			value, err := strconv.Atoi(text)
			if err != nil || value < 1 || value > 65535 {
				return "", fmt.Errorf("invalid PORT %q: must be a number from 1 to 65535", text)
			}
			port = value
		}
	}
	scheme := "http"
	switch ssl := strings.TrimSpace(getenv("SSL")); strings.ToLower(ssl) {
	case "true", "1":
		scheme = "https"
	case "", "false", "0":
	default:
		return "", fmt.Errorf("invalid SSL %q: must be true, false, 1 or 0", ssl)
	}
	return scheme + "://" + net.JoinHostPort("localhost", strconv.Itoa(port)) + "/health", nil
}

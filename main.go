// Command homeddns is a self-hosted DynDNS server: routers and other
// dyndns2 clients update address records through a DNS provider.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/treestack/homeddns/internal/config"
	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
	_ "github.com/treestack/homeddns/internal/provider/netcup"  // registers netcup_ccp
	_ "github.com/treestack/homeddns/internal/provider/route53" // registers aws_route53
	"github.com/treestack/homeddns/internal/server"
	"github.com/treestack/homeddns/internal/update"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// serve runs the HTTP server; replaced in tests.
var serve = server.Run

const usage = `Usage:
  homeddns [--list-providers] [command]

Commands:
  server [--port N]                 run the DynDNS server (default)
  update <hostname> [--type A|AAAA] set a record to this machine's public address
  version                           print the version
`

// usageError is a command line mistake; it exits with status 2.
type usageError struct{ message string }

func (e usageError) Error() string { return e.message }

// env bundles what a command needs from the process.
type env struct {
	ctx      context.Context
	stdout   io.Writer
	getenv   func(string) string
	registry *provider.Registry
}

func main() {
	logging.Init(os.Stdout)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	e := env{ctx: ctx, stdout: os.Stdout, getenv: os.Getenv, registry: provider.Default}
	os.Exit(exitCode(run(e, os.Args[1:]), os.Stderr))
}

func exitCode(err error, stderr io.Writer) int {
	if err == nil {
		return 0
	}
	fmt.Fprintln(stderr, "homeddns:", err)
	var usageErr usageError
	if errors.As(err, &usageErr) {
		fmt.Fprint(stderr, usage)
		return 2
	}
	return 1
}

func run(e env, args []string) error {
	global := flag.NewFlagSet("homeddns", flag.ContinueOnError)
	global.SetOutput(io.Discard)
	listProviders := global.Bool("list-providers", false, "list the providers included in this build")
	if err := global.Parse(args); err != nil {
		return usageError{err.Error()}
	}
	if *listProviders {
		for _, name := range e.registry.List() {
			fmt.Fprintln(e.stdout, name)
		}
		return nil
	}

	command, rest := "server", global.Args()
	if len(rest) > 0 {
		command, rest = rest[0], rest[1:]
	}
	switch command {
	case "version":
		if len(rest) > 0 {
			return usageError{"version takes no arguments"}
		}
		fmt.Fprintln(e.stdout, version)
		return nil
	case "server":
		return runServer(e, rest)
	case "update":
		return runUpdate(e, rest)
	default:
		return usageError{fmt.Sprintf("unknown command %q", command)}
	}
}

func runServer(e env, args []string) error {
	flags := flag.NewFlagSet("server", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	port := flags.Int("port", 0, "port to listen on (overrides PORT)")
	if err := flags.Parse(args); err != nil {
		return usageError{err.Error()}
	}
	if flags.NArg() > 0 {
		return usageError{"server takes no arguments"}
	}
	if *port < 0 || *port > 65535 {
		return usageError{fmt.Sprintf("invalid --port %d", *port)}
	}

	cfg, err := config.Load(e.registry, e.getenv)
	if err != nil {
		return err
	}
	if err := cfg.RequireCredentials(); err != nil {
		return err
	}
	if *port != 0 {
		cfg.Port = *port
	}
	p, err := e.registry.New(e.ctx, cfg.Provider, cfg.Settings)
	if err != nil {
		return err
	}
	return serve(e.ctx, server.Config{
		Port:           cfg.Port,
		TLS:            cfg.TLS,
		CertFile:       cfg.CertFile,
		KeyFile:        cfg.KeyFile,
		Username:       cfg.Username,
		Password:       cfg.Password,
		TrustedProxies: cfg.TrustedProxies,
		Service: &update.Service{
			Provider:           p,
			Domain:             cfg.Domain,
			TTL:                cfg.TTL,
			Allowlist:          cfg.AllowedHostnames,
			AllowPrivateIPs:    cfg.AllowPrivateIPs,
			CleanupStaleRecord: cfg.CleanupStaleRecord,
		},
	})
}

func runUpdate(e env, args []string) error {
	flags := flag.NewFlagSet("update", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	recordType := flags.String("type", "A", "record type: A or AAAA")
	// Allow flags before and after the hostname.
	if err := flags.Parse(args); err != nil {
		return usageError{err.Error()}
	}
	if flags.NArg() == 0 {
		return usageError{"update needs a hostname"}
	}
	name := flags.Arg(0)
	if err := flags.Parse(flags.Args()[1:]); err != nil {
		return usageError{err.Error()}
	}
	if flags.NArg() > 0 {
		return usageError{"update takes exactly one hostname"}
	}
	*recordType = strings.ToUpper(*recordType)
	if *recordType != "A" && *recordType != "AAAA" {
		return usageError{fmt.Sprintf("unsupported --type %q, use A or AAAA", *recordType)}
	}

	cfg, err := config.Load(e.registry, e.getenv)
	if err != nil {
		return err
	}
	return selfUpdate(e.ctx, e.registry, cfg, name, *recordType)
}

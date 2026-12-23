// Command homeddns is a self-hosted DynDNS server: routers and other
// dyndns2 clients update address records through a DNS provider.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/term"

	"github.com/treestack/homeddns/internal/auth"
	"github.com/treestack/homeddns/internal/config"
	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider"
	_ "github.com/treestack/homeddns/internal/provider/cloudflare" // registers cloudflare
	_ "github.com/treestack/homeddns/internal/provider/netcup"     // registers netcup_ccp
	_ "github.com/treestack/homeddns/internal/provider/route53"    // registers aws_route53
	"github.com/treestack/homeddns/internal/server"
	"github.com/treestack/homeddns/internal/update"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// serve runs the HTTP server; replaced in tests.
var serve = server.Run

const usage = `HomeDDNS · Self-hosted dynamic DNS

Usage:
  homeddns [command] [options]

Commands:
  server         Run the DynDNS server (default)
  update         Update a record with this machine's public address
  version        Print the version
  hash-password  Hash a password for CLIENTS_FILE
  help           Show help for a command

Options:
  --list-providers  List available DNS providers
  -h, --help        Show help

Examples:
  homeddns server --port 8053
  homeddns update home.example.com --type AAAA
  homeddns help update
`

const hashPasswordUsage = `HomeDDNS · Hash a password for CLIENTS_FILE

Usage:
  homeddns hash-password

Reads the password from standard input (without echo in a terminal) and
prints its bcrypt hash for password_hash in CLIENTS_FILE.

Examples:
  homeddns hash-password
  printf '%s' "$PASSWORD" | homeddns hash-password
`

const serverUsage = `HomeDDNS · Run the DynDNS server

Usage:
  homeddns server [options]

Options:
  --port N    Listen on port N (overrides PORT; default 8053)
  -h, --help  Show help

Configuration:
  Set AUTH_USERNAME, AUTH_PASSWORD and your DNS provider credentials.
  Set LOG_LEVEL for verbosity and LOG_FORMAT for log output.
`

const updateUsage = `HomeDDNS · Update a DNS record

Usage:
  homeddns update <hostname> [options]

Options:
  --type A|AAAA  Address family (default A)
  -h, --help     Show help

Configuration:
  Set DOMAIN and your DNS provider credentials.

Examples:
  homeddns update home.example.com
  homeddns update home.example.com --type AAAA
`

const versionUsage = `HomeDDNS · Print the version

Usage:
  homeddns version
`

func printHelp(w io.Writer, command string) error {
	var help string
	switch command {
	case "", "help":
		help = usage
	case "server":
		help = serverUsage
	case "update":
		help = updateUsage
	case "version":
		help = versionUsage
	case "hash-password":
		help = hashPasswordUsage
	default:
		return usageError{fmt.Sprintf("unknown command %q", command)}
	}
	if logging.ColorEnabled(w) {
		for _, heading := range []string{"Usage:", "Commands:", "Options:", "Configuration:", "Examples:"} {
			help = strings.ReplaceAll(help, heading, "\x1b[1;36m"+heading+"\x1b[0m")
		}
	}
	_, err := fmt.Fprint(w, help)
	return err
}

// usageError is a command line mistake; it exits with status 2.
type usageError struct{ message string }

func (e usageError) Error() string { return e.message }

// env bundles what a command needs from the process.
type env struct {
	ctx      context.Context
	stdin    io.Reader
	stdout   io.Writer
	getenv   func(string) string
	registry *provider.Registry
}

func main() {
	logging.Init(os.Stdout)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	e := env{ctx: ctx, stdin: os.Stdin, stdout: os.Stdout, getenv: os.Getenv, registry: provider.Default}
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

// globalFlag reports whether arg is one of the options before the command.
func globalFlag(arg string) bool {
	name, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
	return name == "h" || name == "help" || name == "list-providers"
}

func run(e env, args []string) error {
	// Flags of the default command may be given without naming it, e.g.
	// "homeddns --port 9000".
	if len(args) > 0 && strings.HasPrefix(args[0], "-") && !globalFlag(args[0]) {
		return runServer(e, args)
	}
	global := flag.NewFlagSet("homeddns", flag.ContinueOnError)
	global.SetOutput(io.Discard)
	listProviders := global.Bool("list-providers", false, "list the providers included in this build")
	if err := global.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return printHelp(e.stdout, "")
		}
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
	case "help":
		if len(rest) > 1 {
			return usageError{"help takes at most one command"}
		}
		if len(rest) == 1 && rest[0] != "-h" && rest[0] != "--help" {
			return printHelp(e.stdout, rest[0])
		}
		return printHelp(e.stdout, "")
	case "hash-password":
		return runHashPassword(e, rest)
	case "version":
		if len(rest) == 1 && (rest[0] == "--help" || rest[0] == "-h") {
			return printHelp(e.stdout, "version")
		}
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
		if errors.Is(err, flag.ErrHelp) {
			return printHelp(e.stdout, flags.Name())
		}
		return usageError{err.Error()}
	}
	if flags.NArg() > 0 {
		return usageError{"server takes no arguments"}
	}
	if *port < 0 || *port > 65535 {
		return usageError{fmt.Sprintf("invalid --port %d", *port)}
	}

	// --port takes precedence over PORT, also in the configuration summary.
	getenv := e.getenv
	if *port != 0 {
		getenv = func(name string) string {
			if name == "PORT" {
				return strconv.Itoa(*port)
			}
			return e.getenv(name)
		}
	}
	cfg, err := config.Load(e.registry, getenv)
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
	slog.Info("starting HomeDDNS", "version", version)
	return serve(e.ctx, server.Config{
		Port:           cfg.Port,
		TLS:            cfg.TLS,
		CertFile:       cfg.CertFile,
		KeyFile:        cfg.KeyFile,
		Username:       cfg.Username,
		Password:       cfg.Password,
		Allowlist:      cfg.AllowedHostnames,
		Clients:        cfg.Clients,
		TrustedProxies: cfg.TrustedProxies,
		Service: &update.Service{
			Provider:           p,
			Domain:             cfg.Domain,
			TTL:                cfg.TTL,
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
		if errors.Is(err, flag.ErrHelp) {
			return printHelp(e.stdout, flags.Name())
		}
		return usageError{err.Error()}
	}
	if flags.NArg() == 0 {
		return usageError{"update needs a hostname"}
	}
	name := flags.Arg(0)
	if err := flags.Parse(flags.Args()[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return printHelp(e.stdout, "update")
		}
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

// runHashPassword prints the bcrypt hash of a password read from stdin. It
// reads no settings.
func runHashPassword(e env, args []string) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		return printHelp(e.stdout, "hash-password")
	}
	if len(args) > 0 {
		return usageError{"hash-password takes no arguments; it reads the password from standard input"}
	}
	password, err := readPassword(e.stdin)
	if err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	if password == "" {
		return usageError{"empty password"}
	}
	hash, err := auth.HashPassword(password, auth.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	_, err = fmt.Fprintln(e.stdout, hash)
	return err
}

// readPassword reads one line; on a terminal it prompts on stderr and
// does not echo.
func readPassword(in io.Reader) (string, error) {
	if file, ok := in.(*os.File); ok && term.IsTerminal(int(file.Fd())) {
		fmt.Fprint(os.Stderr, "Password: ")
		password, err := term.ReadPassword(int(file.Fd()))
		fmt.Fprintln(os.Stderr)
		return string(password), err
	}
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

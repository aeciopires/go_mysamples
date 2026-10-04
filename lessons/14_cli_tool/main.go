// Command cli_tool is a small command-line tool in the style of the ones a
// DevOps engineer writes: flags, environment variables with defaults,
// validation, stdout/stderr and exit codes.
//
//	go run ./14_cli_tool -help
//	go run ./14_cli_tool -env prd -replicas 3 web api
//	APP_ENV=stg go run ./14_cli_tool web
//	go build -o ../bin/cli_tool ./14_cli_tool && ../bin/cli_tool -env qa web; echo "exit code: $?"
//
// Official references:
//   - https://pkg.go.dev/flag
//   - https://pkg.go.dev/os#Getenv and https://pkg.go.dev/os#LookupEnv
//   - https://pkg.go.dev/os#Exit
//   - https://go.dev/doc/tutorial/compile-install
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// Exit codes. 0 means success; 2 is what the flag package uses for usage
// errors (flag.ExitOnError calls os.Exit(2)).
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

var validEnvironments = []string{"dev", "stg", "prd"}

// Options holds the parsed command line.
type Options struct {
	Environment string
	Replicas    int
	DryRun      bool
	Services    []string
}

// envOrDefault returns the environment variable, or def when it is unset
// or empty. LookupEnv tells "unset" from "set to an empty string".
func envOrDefault(getenv func(string) (string, bool), key, def string) string {
	if v, ok := getenv(key); ok && v != "" {
		return v
	}
	return def
}

// ParseOptions parses args with a dedicated FlagSet (instead of the global
// flag.CommandLine), which keeps it testable. Precedence: flag > env > default.
func ParseOptions(args []string, getenv func(string) (string, bool), stderr io.Writer) (Options, error) {
	fs := flag.NewFlagSet("cli_tool", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: cli_tool [flags] SERVICE [SERVICE...]")
		fs.PrintDefaults()
	}

	var opts Options
	fs.StringVar(&opts.Environment, "env", envOrDefault(getenv, "APP_ENV", "dev"), "target environment: dev, stg or prd (env APP_ENV)")
	fs.IntVar(&opts.Replicas, "replicas", 1, "replicas per service (1-10)")
	fs.BoolVar(&opts.DryRun, "dry-run", false, "only print what would be done")
	if err := fs.Parse(args); err != nil {
		return Options{}, err
	}
	opts.Services = fs.Args() // the positional arguments left after the flags

	switch {
	case !slices.Contains(validEnvironments, opts.Environment):
		return Options{}, fmt.Errorf("invalid -env %q: use one of %s", opts.Environment, strings.Join(validEnvironments, ", "))
	case opts.Replicas < 1 || opts.Replicas > 10:
		return Options{}, fmt.Errorf("invalid -replicas %d: use 1-10", opts.Replicas)
	case len(opts.Services) == 0:
		return Options{}, errors.New("at least one SERVICE is required")
	}
	return opts, nil
}

// run is main without os.Exit, so tests can check output and exit codes.
func run(args []string, getenv func(string) (string, bool), stdout, stderr io.Writer) int {
	opts, err := ParseOptions(args, getenv, stderr)
	if errors.Is(err, flag.ErrHelp) { // -h or -help
		return exitOK
	}
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return exitUsage
	}
	if opts.Environment == "prd" && opts.Replicas < 2 {
		fmt.Fprintln(stderr, "error: prd needs at least 2 replicas")
		return exitError
	}
	prefix := ""
	if opts.DryRun {
		prefix = "[dry-run] "
	}
	for _, svc := range opts.Services {
		fmt.Fprintf(stdout, "%sscale %s-%s to %d replica(s)\n", prefix, opts.Environment, svc, opts.Replicas)
	}
	return exitOK
}

func main() {
	os.Exit(run(os.Args[1:], os.LookupEnv, os.Stdout, os.Stderr))
}

// Command exec_commands runs external programs (git, kubectl, terraform,
// ...) from Go with a timeout, capturing stdout, stderr and the exit code.
//
//	go run ./17_exec_commands
//	go run ./17_exec_commands -- git --version
//
// Official references:
//   - https://pkg.go.dev/os/exec
//   - https://pkg.go.dev/os/exec#CommandContext
//   - https://pkg.go.dev/os/exec#ExitError
//   - https://pkg.go.dev/os/exec#LookPath
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Result is what a command produced.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Run executes name with args and waits at most timeout. Arguments are
// passed directly to the program - no shell is involved - so there is no
// shell injection and no need to quote anything.
func Run(ctx context.Context, timeout time.Duration, name string, args ...string) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Running a caller-chosen program is this function's purpose, hence the nolint.
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // killed when ctx is done
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	res := Result{Stdout: stdout.String(), Stderr: stderr.String()}

	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return res, nil
	case ctx.Err() != nil:
		return res, fmt.Errorf("%s: %w", name, ctx.Err())
	case errors.As(err, &exitErr): // the program ran and exited non-zero
		res.ExitCode = exitErr.ExitCode()
		return res, fmt.Errorf("%s exited with code %d: %s", name, res.ExitCode, strings.TrimSpace(res.Stderr))
	default: // e.g. executable not found in $PATH
		return res, err
	}
}

// Available reports which of the given tools are installed in $PATH.
func Available(tools ...string) map[string]bool {
	found := make(map[string]bool, len(tools))
	for _, t := range tools {
		_, err := exec.LookPath(t)
		found[t] = err == nil
	}
	return found
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		for _, tool := range []string{"git", "docker", "kubectl", "terraform", "aws"} {
			fmt.Fprintf(stdout, "%-10s installed=%t\n", tool, Available(tool)[tool])
		}
		return 0
	}
	res, err := Run(ctx, 30*time.Second, args[0], args[1:]...)
	fmt.Fprint(stdout, res.Stdout)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		if res.ExitCode != 0 {
			return res.ExitCode
		}
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

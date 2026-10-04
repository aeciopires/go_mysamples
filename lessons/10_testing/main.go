// Command testing is the code under test for the testing lesson. It parses
// Kubernetes-style memory quantities such as "512Mi" or "2Gi".
//
//	go run ./10_testing 512Mi 2Gi 1G
//	go test ./10_testing -v
//	go test ./10_testing -run 'TestParseMemory/gibibytes' -v
//	go test ./10_testing -bench . -run '^$'
//	go test ./10_testing -fuzz FuzzParseMemory -fuzztime 10s
//	go test ./10_testing -cover
//
// Official references:
//   - https://pkg.go.dev/testing
//   - https://go.dev/doc/tutorial/add-a-test
//   - https://go.dev/doc/tutorial/fuzz
//   - https://go.dev/blog/subtests
//   - https://go.dev/wiki/TableDrivenTests
//   - https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// ErrInvalidQuantity is returned for text that is not a valid quantity.
var ErrInvalidQuantity = errors.New("invalid quantity")

// suffixes maps a unit suffix to its multiplier. Binary suffixes (Ki, Mi,
// Gi) are powers of 1024; decimal ones (k, M, G) are powers of 1000.
// Longer suffixes come first so "Mi" is tried before "M".
var suffixes = []struct {
	suffix     string
	multiplier int64
}{
	{"Ki", 1 << 10}, {"Mi", 1 << 20}, {"Gi", 1 << 30},
	{"k", 1_000}, {"M", 1_000_000}, {"G", 1_000_000_000},
}

// ParseMemory converts a quantity such as "512Mi" into bytes. Only a
// non-negative integer followed by an optional suffix is accepted.
func ParseMemory(text string) (int64, error) {
	number, multiplier := text, int64(1)
	for _, s := range suffixes {
		if rest, found := strings.CutSuffix(text, s.suffix); found {
			number, multiplier = rest, s.multiplier
			break
		}
	}
	value, err := strconv.ParseInt(number, 10, 64)
	if err != nil || value < 0 || strings.HasPrefix(number, "+") {
		return 0, fmt.Errorf("%w: %q", ErrInvalidQuantity, text)
	}
	if value > (1<<63-1)/multiplier {
		return 0, fmt.Errorf("%w: %q overflows int64", ErrInvalidQuantity, text)
	}
	return value * multiplier, nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run holds what main would do, but writes to the given writers and returns
// an exit code instead of exiting, so tests can call it.
func run(args []string, stdout, stderr io.Writer) int {
	exitCode := 0
	for _, arg := range args {
		bytes, err := ParseMemory(arg)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			exitCode = 1
			continue
		}
		fmt.Fprintf(stdout, "%s = %d bytes\n", arg, bytes)
	}
	return exitCode
}

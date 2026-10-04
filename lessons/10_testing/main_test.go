package main

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// A table-driven test: one table of cases, one loop, one subtest per case.
func TestParseMemory(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{name: "plain bytes", input: "1024", want: 1024},
		{name: "kibibytes", input: "1Ki", want: 1024},
		{name: "mebibytes", input: "512Mi", want: 512 * 1024 * 1024},
		{name: "gibibytes", input: "2Gi", want: 2 * 1024 * 1024 * 1024},
		{name: "decimal kilo", input: "1k", want: 1000},
		{name: "decimal mega", input: "3M", want: 3_000_000},
		{name: "decimal giga", input: "1G", want: 1_000_000_000},
		{name: "zero", input: "0Mi", want: 0},
		{name: "empty", input: "", wantErr: true},
		{name: "only suffix", input: "Gi", wantErr: true},
		{name: "negative", input: "-1Gi", wantErr: true},
		{name: "plus sign", input: "+1Gi", wantErr: true},
		{name: "fraction", input: "1.5Gi", wantErr: true},
		{name: "unknown suffix", input: "1Ti", wantErr: true},
		{name: "overflow", input: "9223372036854775807Gi", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // subtests may run at the same time
			got, err := ParseMemory(tt.input)
			if tt.wantErr {
				assertInvalid(t, err)
				return
			}
			if err != nil {
				t.Fatalf("ParseMemory(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ParseMemory(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

// assertInvalid is a test helper: t.Helper makes failures point to the
// caller's line instead of this function.
func assertInvalid(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrInvalidQuantity) {
		t.Errorf("error = %v, want ErrInvalidQuantity", err)
	}
}

// A benchmark: b.Loop (Go 1.24+) runs the body as many times as needed to
// get a stable measurement. Run with: go test -bench . -run '^$'
func BenchmarkParseMemory(b *testing.B) {
	for b.Loop() {
		if _, err := ParseMemory("512Mi"); err != nil {
			b.Fatal(err)
		}
	}
}

// A fuzz test: Go generates new inputs from the seeds below and checks the
// property in the function body. Without -fuzz, only the seeds run.
func FuzzParseMemory(f *testing.F) {
	for _, seed := range []string{"0", "1Ki", "512Mi", "2Gi", "1k", "-1", "Gi", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		got, err := ParseMemory(input)
		if err != nil {
			return // rejecting input is fine; it must never panic
		}
		if got < 0 {
			t.Errorf("ParseMemory(%q) = %d, a negative size", input, got)
		}
		// Property: a plain number round-trips unchanged.
		if n, convErr := strconv.ParseInt(input, 10, 64); convErr == nil && n != got {
			t.Errorf("ParseMemory(%q) = %d, want %d", input, got, n)
		}
	})
}

// An example appears in `go doc` and is checked by `go test`.
func ExampleParseMemory() {
	bytes, _ := ParseMemory("256Mi")
	fmt.Println(bytes)
	// Output: 268435456
}

// run writes to io.Writer values, so a bytes.Buffer captures the output.
func TestRun(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"1Ki", "bad"}, &stdout, &stderr)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if got, want := stdout.String(), "1Ki = 1024 bytes\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if !strings.Contains(stderr.String(), `invalid quantity: "bad"`) {
		t.Errorf("stderr = %q", stderr.String())
	}
}

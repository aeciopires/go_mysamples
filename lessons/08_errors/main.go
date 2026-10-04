// Command errors shows how Go handles errors: errors are values, wrapping
// with %w, errors.Is / errors.As, custom error types, errors.Join, and
// panic/recover for truly exceptional situations.
//
//	go run ./08_errors
//
// Official references:
//   - https://go.dev/blog/error-handling-and-go
//   - https://go.dev/blog/go1.13-errors
//   - https://pkg.go.dev/errors
//   - https://go.dev/blog/defer-panic-and-recover
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// ErrNotFound is a sentinel error: a package-level value callers can
// compare against with errors.Is.
var ErrNotFound = errors.New("not found")

// ValidationError is a custom error type that carries extra data.
type ValidationError struct {
	Field  string
	Reason string
}

// Error satisfies the built-in error interface.
func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Reason
}

var instances = map[string]string{"i-0abc": "running"}

// FindInstance returns ErrNotFound wrapped with context. %w keeps the
// original error inside, so errors.Is still finds it.
func FindInstance(id string) (string, error) {
	state, ok := instances[id]
	if !ok {
		return "", fmt.Errorf("find instance %s: %w", id, ErrNotFound)
	}
	return state, nil
}

// ValidateName returns a *ValidationError for invalid names.
func ValidateName(name string) error {
	if name == "" {
		return &ValidationError{Field: "name", Reason: "must not be empty"}
	}
	if strings.ToLower(name) != name {
		return &ValidationError{Field: "name", Reason: "must be lower case"}
	}
	return nil
}

// ValidateAll checks every name and returns all problems at once with
// errors.Join (nil when there is no error).
func ValidateAll(names []string) error {
	var errs []error
	for _, n := range names {
		if err := ValidateName(n); err != nil {
			errs = append(errs, fmt.Errorf("%q: %w", n, err))
		}
	}
	return errors.Join(errs...)
}

// ReadConfig wraps an error from the os package. Callers can check for
// fs.ErrNotExist without knowing which function failed.
func ReadConfig(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	return data, nil
}

// SafeDivide turns a panic (integer division by zero) into an error with
// recover. Prefer returning errors; use recover only at boundaries.
func SafeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return a / b, nil
}

func main() {
	if _, err := FindInstance("i-999"); err != nil {
		fmt.Println("error:", err)
		fmt.Println("is ErrNotFound?", errors.Is(err, ErrNotFound))
	}

	err := ValidateName("WebServer")
	var ve *ValidationError
	if errors.As(err, &ve) { // extracts the concrete type from the chain
		fmt.Println("invalid field:", ve.Field, "-", ve.Reason)
	}

	fmt.Println(ValidateAll([]string{"web", "", "API"}))

	_, err = ReadConfig("/path/that/does/not/exist.yaml")
	fmt.Println("missing file?", errors.Is(err, fs.ErrNotExist))

	_, err = SafeDivide(10, 0)
	fmt.Println(err)
}

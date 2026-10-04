package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindInstance(t *testing.T) {
	if state, err := FindInstance("i-0abc"); err != nil || state != "running" {
		t.Fatalf("got %q, %v", state, err)
	}
	_, err := FindInstance("i-missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("errors.Is(%v, ErrNotFound) = false", err)
	}
	if !strings.Contains(err.Error(), "i-missing") {
		t.Errorf("error lacks context: %v", err)
	}
}

func TestValidateName(t *testing.T) {
	if err := ValidateName("web"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	for _, name := range []string{"", "Web"} {
		var ve *ValidationError
		if err := ValidateName(name); !errors.As(err, &ve) || ve.Field != "name" {
			t.Errorf("ValidateName(%q) = %v, want *ValidationError", name, err)
		}
	}
}

func TestValidateAll(t *testing.T) {
	if err := ValidateAll([]string{"a", "b"}); err != nil {
		t.Errorf("want nil, got %v", err)
	}
	err := ValidateAll([]string{"ok", "", "BAD"})
	if err == nil || strings.Count(err.Error(), "\n") != 1 {
		t.Fatalf("want two joined errors, got %v", err)
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Error("errors.As should find a ValidationError inside the joined error")
	}
}

func TestReadConfig(t *testing.T) {
	// t.TempDir is deleted automatically when the test ends.
	path := filepath.Join(t.TempDir(), "app.yaml")
	if err := os.WriteFile(path, []byte("port: 8080"), 0o600); err != nil {
		t.Fatal(err)
	}
	if data, err := ReadConfig(path); err != nil || string(data) != "port: 8080" {
		t.Errorf("got %q, %v", data, err)
	}
	if _, err := ReadConfig(filepath.Join(t.TempDir(), "missing")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("want fs.ErrNotExist, got %v", err)
	}
}

func TestSafeDivide(t *testing.T) {
	if r, err := SafeDivide(10, 2); err != nil || r != 5 {
		t.Errorf("got %d, %v", r, err)
	}
	if _, err := SafeDivide(1, 0); err == nil {
		t.Error("expected an error from the recovered panic")
	}
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below.
func Example_main() {
	main()
	// Output:
	// error: find instance i-999: not found
	// is ErrNotFound? true
	// invalid field: name - must be lower case
	// "": name: must not be empty
	// "API": name: must be lower case
	// missing file? true
	// recovered: runtime error: integer divide by zero
}

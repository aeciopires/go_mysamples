package main

import (
	"fmt"
	"os"
	"testing"
)

func TestGreeting(t *testing.T) {
	got := Greeting("Gopher")
	want := "Hello, Gopher!"
	if got != want {
		t.Errorf("Greeting(%q) = %q, want %q", "Gopher", got, want)
	}
}

func TestGreetingEmptyName(t *testing.T) {
	if got, want := Greeting(""), "Hello, World!"; got != want {
		t.Errorf("Greeting(\"\") = %q, want %q", got, want)
	}
}

// An Example function is documentation AND a test: `go test` compares what
// it prints with the "Output:" comment.
func ExampleGreeting() {
	fmt.Println(Greeting("Go"))
	// Output: Hello, Go!
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below. os.Args is replaced because, inside
// go test, it holds the test binary's own flags.
func Example_main() {
	os.Args = []string{"hello_world", "Gopher"}
	main()
	// Output: Hello, Gopher!
}

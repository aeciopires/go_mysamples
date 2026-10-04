package main

import (
	"testing"

	"github.com/aeciopires/go_mysamples/lessons/09_packages_modules/inventory"
)

func TestSummary(t *testing.T) {
	inv := &inventory.Inventory{}
	inv.Add("Web-01", "web")
	inv.Add("db", "database")
	if got, want := Summary(inv), "2 hosts; web: web-01"; got != want {
		t.Errorf("Summary() = %q, want %q", got, want)
	}
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below.
func Example_main() {
	main()
	// Output:
	// 3 hosts; web: web-01,web-02
}

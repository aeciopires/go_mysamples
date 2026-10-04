package main

import (
	"slices"
	"strings"
	"testing"
)

func TestSplitHostPort(t *testing.T) {
	host, port, ok := SplitHostPort("localhost:8080")
	if !ok || host != "localhost" || port != "8080" {
		t.Errorf("got %q %q %v", host, port, ok)
	}
	for _, bad := range []string{"localhost", ":80", "host:", ""} {
		if _, _, ok := SplitHostPort(bad); ok {
			t.Errorf("SplitHostPort(%q) ok = true, want false", bad)
		}
	}
}

func TestSum(t *testing.T) {
	if Sum() != 0 || Sum(1, 2, 3) != 6 || Sum([]int{4, 5}...) != 9 {
		t.Error("unexpected Sum result")
	}
}

func TestApply(t *testing.T) {
	got := Apply([]string{"a", "b"}, strings.ToUpper)
	if !slices.Equal(got, []string{"A", "B"}) {
		t.Errorf("got %v", got)
	}
}

func TestCounterIsIndependent(t *testing.T) {
	a, b := Counter(), Counter()
	a()
	a()
	if got := a(); got != 3 {
		t.Errorf("a() = %d, want 3", got)
	}
	if got := b(); got != 1 {
		t.Errorf("b() = %d, want 1 (each closure has its own count)", got)
	}
}

func TestStepsDeferOrder(t *testing.T) {
	want := []string{"open connection", "send data", "flush buffer", "close connection"}
	if got := Steps(); !slices.Equal(got, want) {
		t.Errorf("Steps() = %v, want %v", got, want)
	}
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below.
func Example_main() {
	main()
	// Output:
	// db.internal 5432 true
	// valid: false
	// sum: 0 6
	// sum of slice: 10
	// [WEB API]
	// [web-svc api-svc]
	// counter: 3
	// open connection -> send data -> flush buffer -> close connection
}

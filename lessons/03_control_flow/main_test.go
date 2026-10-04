package main

import (
	"slices"
	"testing"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		usage int
		want  string
	}{
		{-1, "invalid"}, {0, "ok"}, {74, "ok"}, {75, "warning"},
		{89, "warning"}, {90, "critical"}, {100, "critical"}, {101, "invalid"},
	}
	for _, tt := range tests {
		if got := Classify(tt.usage); got != tt.want {
			t.Errorf("Classify(%d) = %q, want %q", tt.usage, got, tt.want)
		}
	}
}

func TestDefaultPort(t *testing.T) {
	tests := map[string]int{"http": 80, "https": 443, "ssh": 22, "postgres": 5432, "postgresql": 5432, "gopher": 0}
	for protocol, want := range tests {
		if got := DefaultPort(protocol); got != want {
			t.Errorf("DefaultPort(%q) = %d, want %d", protocol, got, want)
		}
	}
}

func TestSumUpTo(t *testing.T) {
	if got := SumUpTo(100); got != 5050 {
		t.Errorf("SumUpTo(100) = %d, want 5050", got)
	}
}

func TestRetries(t *testing.T) {
	if got := Retries(3); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("Retries(3) = %v", got)
	}
	if got := Retries(0); len(got) != 0 {
		t.Errorf("Retries(0) = %v, want empty", got)
	}
}

func TestFirstFailed(t *testing.T) {
	if got := FirstFailed([]bool{true, false}); got != 1 {
		t.Errorf("got %d, want 1", got)
	}
	if got := FirstFailed([]bool{true, true}); got != -1 {
		t.Errorf("got %d, want -1", got)
	}
}

func TestWaitUntil(t *testing.T) {
	if polls, ok := WaitUntil(func(p int) bool { return p == 2 }, 5); !ok || polls != 2 {
		t.Errorf("got %d, %v; want 2, true", polls, ok)
	}
	if polls, ok := WaitUntil(func(int) bool { return false }, 4); ok || polls != 4 {
		t.Errorf("got %d, %v; want 4, false", polls, ok)
	}
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below.
func Example_main() {
	main()
	// Output:
	// disk  10% -> fine
	// disk  80% -> warning
	// disk  95% -> critical
	// disk 150% -> invalid
	// https port: 443
	// sum 1..10: 55
	// attempts: [1 2 3]
	// first failed: 2
	// ready after 3 polls: true
}

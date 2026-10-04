package main

import (
	"slices"
	"strings"
	"testing"
)

func TestMap(t *testing.T) {
	got := Map([]string{"a", "b"}, strings.ToUpper)
	if !slices.Equal(got, []string{"A", "B"}) {
		t.Errorf("got %v", got)
	}
	lengths := Map([]string{"go", "rust"}, func(s string) int { return len(s) })
	if !slices.Equal(lengths, []int{2, 4}) {
		t.Errorf("got %v", lengths)
	}
}

func TestFilter(t *testing.T) {
	got := Filter([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 })
	if !slices.Equal(got, []int{2, 4}) {
		t.Errorf("got %v", got)
	}
}

func TestMax(t *testing.T) {
	if Max(1) != 1 || Max(1, 5, 3) != 5 || Max(2.5, 1.5) != 2.5 || Max("a", "c", "b") != "c" {
		t.Error("unexpected Max result")
	}
}

func TestSum(t *testing.T) {
	if got := Sum([]Millicores{100, 200}); got != 300 {
		t.Errorf("got %d", got)
	}
	if got := Sum([]int{}); got != 0 {
		t.Errorf("got %d", got)
	}
}

func TestCache(t *testing.T) {
	c := NewCache[string, int]()
	c.Set("a", 1)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Errorf("Get(a) = %d, %v", v, ok)
	}
	if _, ok := c.Get("b"); ok {
		t.Error("Get(b) should not be found")
	}
	doubled := c.Transform(func(v int) float64 { return float64(v) * 2 })
	if v, _ := doubled.Get("a"); v != 2 || doubled.Len() != 1 {
		t.Errorf("Transform: %v, len %d", v, doubled.Len())
	}
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below.
func Example_main() {
	main()
	// Output:
	// [:80 :443 :8080 :9090]
	// [8080 9090]
	// 9 web
	// 0.75 750
	// web replicas: 3
	// api: 2 pods
}

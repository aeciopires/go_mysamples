package main

import (
	"maps"
	"slices"
	"testing"
)

func TestArrayIsCopied(t *testing.T) {
	orig, cp := ArrayIsCopied()
	if orig[0] != "us-east-1" || cp[0] != "changed" {
		t.Errorf("orig=%v cp=%v", orig, cp)
	}
}

func TestSliceSharesArray(t *testing.T) {
	all, window := SliceSharesArray()
	if !slices.Equal(all, []string{"a", "B", "c", "d"}) || !slices.Equal(window, []string{"B", "c"}) {
		t.Errorf("all=%v window=%v", all, window)
	}
}

func TestGrowWithAppend(t *testing.T) {
	lengths, caps := GrowWithAppend(4)
	if !slices.Equal(lengths, []int{1, 2, 3, 4}) {
		t.Errorf("lengths = %v", lengths)
	}
	for i := range caps {
		if caps[i] < lengths[i] {
			t.Errorf("cap %d < len %d", caps[i], lengths[i])
		}
	}
}

func TestCountByStatus(t *testing.T) {
	got := CountByStatus([]string{"Running", "Failed", "Running"})
	want := map[string]int{"Running": 2, "Failed": 1}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestLookup(t *testing.T) {
	tags := map[string]string{"Team": ""}
	if v, ok := Lookup(tags, "Team"); !ok || v != "" {
		t.Errorf("Team: %q %v", v, ok)
	}
	if _, ok := Lookup(tags, "Owner"); ok {
		t.Error("Owner should not exist")
	}
}

func TestSortedKeys(t *testing.T) {
	got := SortedKeys(map[string]int{"b": 1, "a": 2, "c": 3})
	if !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("got %v", got)
	}
}

// Example_main runs the whole program; go test compares what it prints
// with the Output comment below.
func Example_main() {
	main()
	// Output:
	// array original: [us-east-1 sa-east-1 eu-west-1] copy: [changed sa-east-1 eu-west-1]
	// slice all: [a B c d] window: [B c]
	// len: [1 2 3 4 5] cap >= len: true
	// contains sa-east-1: true
	// sorted: [eu-west-1 sa-east-1 us-east-1] original: [us-east-1 sa-east-1 eu-west-1]
	// Failed   1
	// Pending  1
	// Running  3
	// Team exists with value ""
	// Team after delete: false
	// us-east-1,sa-east-1,eu-west-1
}

// Command collections shows arrays, slices and maps, plus the slices and
// maps packages of the standard library.
//
//	go run ./05_collections
//
// Official references:
//   - https://go.dev/tour/moretypes/6 (arrays) to /moretypes/23 (maps)
//   - https://go.dev/blog/slices-intro
//   - https://go.dev/blog/maps
//   - https://pkg.go.dev/slices and https://pkg.go.dev/maps
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ArrayIsCopied shows that arrays are values: assigning one copies every
// element. Arrays have a fixed size that is part of their type ([3]string).
func ArrayIsCopied() (original, copied [3]string) {
	original = [3]string{"us-east-1", "sa-east-1", "eu-west-1"}
	copied = original
	copied[0] = "changed"
	return original, copied
}

// SliceSharesArray shows that a slice is a "window" over an underlying
// array: two slices of the same array see each other's changes.
func SliceSharesArray() (all, window []string) {
	all = []string{"a", "b", "c", "d"}
	window = all[1:3] // elements 1 and 2: "b", "c"
	window[0] = "B"   // also changes all[1]
	return all, window
}

// GrowWithAppend appends n items and reports len and cap after each step.
// append returns a new slice header; always assign the result back.
func GrowWithAppend(n int) (lengths, capacities []int) {
	var s []int // nil slice: len 0, cap 0, and append works on it
	for i := range n {
		s = append(s, i)
		lengths = append(lengths, len(s))
		capacities = append(capacities, cap(s))
	}
	return lengths, capacities
}

// CountByStatus counts pods by status with a map[string]int. Reading a
// missing key returns the zero value (0), so counting needs no checks.
func CountByStatus(statuses []string) map[string]int {
	counts := make(map[string]int)
	for _, s := range statuses {
		counts[s]++
	}
	return counts
}

// Lookup shows the "comma ok" idiom to tell a missing key from a key whose
// value is the zero value.
func Lookup(tags map[string]string, key string) (string, bool) {
	value, ok := tags[key]
	return value, ok
}

// SortedKeys returns a map's keys in order. Map iteration order is not
// specified (and is randomized), so sort whenever order matters.
func SortedKeys(m map[string]int) []string {
	return slices.Sorted(maps.Keys(m))
}

func main() {
	orig, cp := ArrayIsCopied()
	fmt.Println("array original:", orig, "copy:", cp)

	all, window := SliceSharesArray()
	fmt.Println("slice all:", all, "window:", window)

	lengths, caps := GrowWithAppend(5)
	// The exact capacities are a runtime implementation detail (they differ
	// even between a normal and a -race build), so only print the lengths.
	fmt.Println("len:", lengths, "cap >= len:", caps[len(caps)-1] >= lengths[len(lengths)-1])

	regions := []string{"us-east-1", "sa-east-1", "eu-west-1"}
	fmt.Println("contains sa-east-1:", slices.Contains(regions, "sa-east-1"))
	sorted := slices.Clone(regions) // copy before sorting to keep the original
	slices.Sort(sorted)
	fmt.Println("sorted:", sorted, "original:", regions)

	counts := CountByStatus([]string{"Running", "Pending", "Running", "Failed", "Running"})
	for _, status := range SortedKeys(counts) {
		fmt.Printf("%-8s %d\n", status, counts[status])
	}

	tags := map[string]string{"Environment": "dev", "Team": ""}
	if v, ok := Lookup(tags, "Team"); ok {
		fmt.Printf("Team exists with value %q\n", v)
	}
	delete(tags, "Team")
	_, ok := Lookup(tags, "Team")
	fmt.Println("Team after delete:", ok)

	fmt.Println(strings.Join(regions, ","))
}

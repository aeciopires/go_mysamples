// Command functions shows multiple return values, variadic functions,
// functions as values, closures and defer.
//
//	go run ./04_functions
//
// Official references:
//   - https://go.dev/tour/basics/4 (functions) and /moretypes/24 (function values)
//   - https://go.dev/doc/effective_go#multiple-returns
//   - https://go.dev/doc/effective_go#defer
//   - https://go.dev/blog/defer-panic-and-recover
package main

import (
	"fmt"
	"strings"
)

// SplitHostPort returns two values. Returning (result, error) or
// (result, ok) is the most common Go idiom.
func SplitHostPort(address string) (host, port string, ok bool) {
	host, port, found := strings.Cut(address, ":")
	if !found || host == "" || port == "" {
		return "", "", false
	}
	return host, port, true
}

// Sum is variadic: it accepts zero or more ints, received as a slice.
func Sum(values ...int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

// Apply receives a function as a parameter: functions are values in Go.
func Apply(names []string, transform func(string) string) []string {
	result := make([]string, 0, len(names))
	for _, name := range names {
		result = append(result, transform(name))
	}
	return result
}

// Counter returns a closure: the returned function "remembers" the
// variable count, even after Counter has returned.
func Counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// Steps records the order in which deferred calls run. Deferred calls run
// when the surrounding function returns, last-in first-out (like a stack).
func Steps() []string {
	var steps []string
	record := func(s string) { steps = append(steps, s) }

	func() {
		record("open connection")
		defer record("close connection") // runs last
		defer record("flush buffer")     // runs before "close connection"
		record("send data")
	}()
	return steps
}

func main() {
	host, port, ok := SplitHostPort("db.internal:5432")
	fmt.Println(host, port, ok)

	// The blank identifier _ discards values you don't need.
	_, _, ok = SplitHostPort("no-port")
	fmt.Println("valid:", ok)

	fmt.Println("sum:", Sum(), Sum(1, 2, 3))
	replicas := []int{2, 3, 5}
	fmt.Println("sum of slice:", Sum(replicas...)) // expand a slice with ...

	fmt.Println(Apply([]string{"web", "api"}, strings.ToUpper))
	// An anonymous function (function literal) passed inline.
	fmt.Println(Apply([]string{"web", "api"}, func(s string) string { return s + "-svc" }))

	next := Counter()
	next()
	next()
	fmt.Println("counter:", next())

	fmt.Println(strings.Join(Steps(), " -> "))
}

// Command control_flow shows if, for (Go's only loop), switch and range.
//
//	go run ./03_control_flow
//
// Official references:
//   - https://go.dev/tour/flowcontrol/1
//   - https://go.dev/ref/spec#For_statements (including range over an integer, Go 1.22+)
//   - https://go.dev/ref/spec#Switch_statements
package main

import "fmt"

// Classify returns a status for a disk usage percentage. It uses a
// tagless switch, which reads like a chain of if/else if.
func Classify(usagePercent int) string {
	switch {
	case usagePercent < 0 || usagePercent > 100:
		return "invalid"
	case usagePercent >= 90:
		return "critical"
	case usagePercent >= 75:
		return "warning"
	default:
		return "ok"
	}
}

// DefaultPort maps a protocol to its well-known port with an expression
// switch. Unlike C or Java, Go does not fall through to the next case.
func DefaultPort(protocol string) int {
	switch protocol {
	case "http":
		return 80
	case "https":
		return 443
	case "ssh":
		return 22
	case "postgres", "postgresql": // several values in one case
		return 5432
	default:
		return 0
	}
}

// SumUpTo adds 1..n with the classic three-part for loop.
func SumUpTo(n int) int {
	total := 0
	for i := 1; i <= n; i++ {
		total += i
	}
	return total
}

// Retries returns the attempt numbers used by a retry loop, using range
// over an integer (Go 1.22+): `for i := range n` runs i = 0..n-1.
func Retries(n int) []int {
	attempts := []int{}
	for i := range n {
		attempts = append(attempts, i+1)
	}
	return attempts
}

// FirstFailed returns the index of the first unhealthy server, or -1.
// It shows range over a slice, `continue` and an early return.
func FirstFailed(healthy []bool) int {
	for i, ok := range healthy {
		if ok {
			continue
		}
		return i
	}
	return -1
}

// WaitUntil simulates polling: a for loop with only a condition is Go's
// "while". check is called until it returns true or maxPolls is reached.
func WaitUntil(check func(poll int) bool, maxPolls int) (polls int, ok bool) {
	for polls < maxPolls {
		polls++
		if check(polls) {
			return polls, true
		}
	}
	return polls, false
}

func main() {
	for _, usage := range []int{10, 80, 95, 150} {
		// if with a short statement: `status` only exists inside the if/else.
		if status := Classify(usage); status != "ok" {
			fmt.Printf("disk %3d%% -> %s\n", usage, status)
		} else {
			fmt.Printf("disk %3d%% -> fine\n", usage)
		}
	}
	fmt.Println("https port:", DefaultPort("https"))
	fmt.Println("sum 1..10:", SumUpTo(10))
	fmt.Println("attempts:", Retries(3))
	fmt.Println("first failed:", FirstFailed([]bool{true, true, false, true}))
	polls, ok := WaitUntil(func(poll int) bool { return poll == 3 }, 5)
	fmt.Println("ready after", polls, "polls:", ok)
}

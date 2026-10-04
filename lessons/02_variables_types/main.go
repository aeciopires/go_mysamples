// Command variables_types shows variables, constants, basic types, zero
// values and type conversions.
//
//	go run ./02_variables_types
//
// Official references:
//   - https://go.dev/tour/basics/8 (variables) to /basics/16 (constants)
//   - https://go.dev/ref/spec#Variable_declarations
//   - https://go.dev/ref/spec#The_zero_value
//   - https://go.dev/ref/spec#Iota
//   - https://pkg.go.dev/strconv
package main

import (
	"fmt"
	"strconv"
)

// Environment is a named type based on int. Combined with iota it is the
// idiomatic way to create an "enum" in Go.
type Environment int

// iota starts at 0 and increases by one on each line of the const block.
const (
	Dev Environment = iota // 0
	Stg                    // 1
	Prd                    // 2
)

// String makes Environment satisfy fmt.Stringer, so fmt prints a name
// instead of a number.
func (e Environment) String() string {
	switch e {
	case Dev:
		return "dev"
	case Stg:
		return "stg"
	case Prd:
		return "prd"
	default:
		return "unknown(" + strconv.Itoa(int(e)) + ")"
	}
}

// MaxReplicas is an untyped constant: its value is known at compile time.
const MaxReplicas = 10

// ZeroValues returns the zero value of some basic types formatted with %q
// (strings) and %v (everything else). Variables declared without a value
// are never "undefined" in Go: they hold their type's zero value.
func ZeroValues() string {
	var i int
	var f float64
	var b bool
	var s string
	return fmt.Sprintf("int=%v float64=%v bool=%v string=%q", i, f, b, s)
}

// ParsePort converts text (for example, read from an environment variable)
// into an int and validates the range. strconv.Atoi returns an error
// instead of crashing when the text is not a number.
func ParsePort(text string) (int, error) {
	port, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("invalid port %q: %w", text, err)
	}
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("port %d out of range 1-65535", port)
	}
	return port, nil
}

// AverageCPU shows an explicit conversion: Go never converts between
// numeric types implicitly, so int must become float64 before dividing.
func AverageCPU(totalMillicores, pods int) float64 {
	if pods == 0 {
		return 0
	}
	return float64(totalMillicores) / float64(pods)
}

func main() {
	// Long form: var name type = value
	var cluster string = "learning" //nolint:revive,staticcheck // the long form, shown on purpose
	// Short form (only inside functions): the type is inferred.
	replicas := 3
	ratio := 0.75   // float64
	healthy := true // bool

	fmt.Printf("cluster=%s (%T)\n", cluster, cluster)
	fmt.Printf("replicas=%d (%T), max=%d\n", replicas, replicas, MaxReplicas)
	fmt.Printf("ratio=%.2f (%T), healthy=%t (%T)\n", ratio, ratio, healthy, healthy)
	fmt.Println("zero values:", ZeroValues())
	fmt.Println("environments:", Dev, Stg, Prd)

	port, err := ParsePort("8080")
	fmt.Println("port:", port, "err:", err)
	_, err = ParsePort("http")
	fmt.Println("err:", err)

	fmt.Printf("average CPU: %.1fm\n", AverageCPU(1000, 3))
}

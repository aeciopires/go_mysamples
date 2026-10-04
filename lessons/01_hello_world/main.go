// Command hello_world is the first program of the learning path.
//
// Run it with:
//
//	go run ./01_hello_world
//	go run ./01_hello_world Gopher
//
// Official references:
//   - https://go.dev/doc/tutorial/getting-started
//   - https://go.dev/tour/basics/1
//   - https://pkg.go.dev/fmt
package main

import (
	"fmt"
	"os"
)

// Greeting returns the message the program prints. Keeping the logic in a
// function (instead of inside main) is what makes it testable.
func Greeting(name string) string {
	if name == "" {
		name = "World"
	}
	return fmt.Sprintf("Hello, %s!", name)
}

func main() {
	name := ""
	// os.Args[0] is the program itself; the first argument is os.Args[1].
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println(Greeting(name))
}

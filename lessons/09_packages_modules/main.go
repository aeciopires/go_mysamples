// Command packages_modules imports a package from this same module
// (inventory), which in turn imports an internal package (naming).
//
//	go run ./09_packages_modules
//	go list ./09_packages_modules/...     # the packages in this lesson
//	go doc ./09_packages_modules/inventory
//
// Official references:
//   - https://go.dev/doc/tutorial/create-module
//   - https://go.dev/doc/modules/layout
//   - https://go.dev/ref/mod
package main

import (
	"fmt"
	"strings"

	"github.com/aeciopires/go_mysamples/lessons/09_packages_modules/inventory"
)

// Summary builds a one-line summary of an inventory.
func Summary(inv *inventory.Inventory) string {
	return fmt.Sprintf("%d hosts; web: %s", inv.Len(), strings.Join(inv.ByRole("web"), ","))
}

func main() {
	inv := &inventory.Inventory{}
	inv.Add("WEB-01", "web")
	inv.Add("web-02", "web")
	inv.Add("db-01", "database")
	fmt.Println(Summary(inv))
	// inv.hosts would not compile here: hosts is unexported.
}

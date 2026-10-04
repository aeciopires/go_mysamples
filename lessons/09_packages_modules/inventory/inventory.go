// Package inventory keeps a list of hosts. It is imported by the
// 09_packages_modules command to show packages, exported names and
// unexported names.
//
// Official references:
//   - https://go.dev/doc/code
//   - https://go.dev/ref/spec#Exported_identifiers
//   - https://go.dev/doc/effective_go#package-names
package inventory

import (
	"slices"

	"github.com/aeciopires/go_mysamples/lessons/09_packages_modules/internal/naming"
)

// Host is exported (upper-case H): other packages can use it.
type Host struct {
	Name string
	Role string
}

// Inventory is exported, but its hosts field is not (lower-case h), so
// other packages can only change it through methods.
type Inventory struct {
	hosts []Host
}

// Add normalizes the name with the internal naming package and stores it.
func (inv *Inventory) Add(name, role string) Host {
	h := Host{Name: naming.Normalize(name), Role: role}
	inv.hosts = append(inv.hosts, h)
	return h
}

// ByRole returns the names of the hosts with the given role, sorted.
func (inv *Inventory) ByRole(role string) []string {
	var names []string
	for _, h := range inv.hosts {
		if h.Role == role {
			names = append(names, h.Name)
		}
	}
	slices.Sort(names)
	return names
}

// Len returns the number of hosts.
func (inv *Inventory) Len() int {
	return len(inv.hosts)
}

// Package naming is internal: the go tool only lets code rooted at
// 09_packages_modules/ import it. See https://pkg.go.dev/cmd/go#hdr-Internal_packages
// and https://go.dev/doc/go1.4#internalpackages.
package naming

import "strings"

// Normalize trims spaces and lower-cases a host name.
func Normalize(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

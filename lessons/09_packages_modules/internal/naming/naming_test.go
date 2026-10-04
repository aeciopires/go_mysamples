package naming_test // an external test package sees only exported names

import (
	"fmt"

	"github.com/aeciopires/go_mysamples/lessons/09_packages_modules/internal/naming"
)

func ExampleNormalize() {
	fmt.Println(naming.Normalize("  API-Gateway "))
	// Output: api-gateway
}

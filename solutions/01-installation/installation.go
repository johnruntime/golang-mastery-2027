package installation

import (
	"fmt"
	"strings"
)

// Greet returns "Hello, <name>!", using "Gopher" when name is blank.
func Greet(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Gopher"
	}
	return fmt.Sprintf("Hello, %s!", name)
}

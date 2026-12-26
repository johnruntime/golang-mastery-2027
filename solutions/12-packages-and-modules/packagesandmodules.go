package packagesandmodules

import (
	"unicode"
	"unicode/utf8"
)

// IsExported reports whether an identifier starts with an upper-case letter.
func IsExported(name string) bool {
	r, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(r)
}

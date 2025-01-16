package auth

import (
	"strings"
	"unicode"
)

// TidyName trims a display name and, when it arrives all in lower case
// as Google often sends it, capitalises each word.
func TidyName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" || name != strings.ToLower(name) {
		return name
	}
	words := strings.Fields(name)
	for i, w := range words {
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

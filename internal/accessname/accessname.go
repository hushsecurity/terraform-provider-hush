// Package accessname holds the Hush API's limit on the names of access
// credentials, privileges and policies.
package accessname

import (
	"fmt"
	"unicode/utf8"
)

// MaxLength is the most characters the Hush API takes in such a name.
const MaxLength = 128

// Validate counts characters, not bytes, as the Hush API does.
func Validate(v any, k string) ([]string, []error) {
	if n := utf8.RuneCountInString(v.(string)); n < 1 || n > MaxLength {
		return nil, []error{fmt.Errorf(
			"%s must be 1 to %d characters, got %d", k, MaxLength, n)}
	}
	return nil, nil
}

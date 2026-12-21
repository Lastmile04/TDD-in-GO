// Package iteration performs iteration function on a single character
package iteration

import "strings"

func Repeat(char string, rep int) string {
	var repeated strings.Builder
	for range rep {
		repeated.WriteString(char)
	}
	return repeated.String()
}

package strlib

import "strings"

func containsAny(s, substr string) bool {
	return strings.Contains(s, substr)
}

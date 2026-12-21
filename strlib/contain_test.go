// Package strlib contains TDD examples for string library functions
package strlib

import (
	"fmt"
	"testing"
)

func TestContain(t *testing.T) {
	t.Run("substring is in the string", func(t *testing.T) {
		give := containsAny("foobar", "foo")
		shouldHave := true

		if give != shouldHave {
			t.Errorf("gives: %t, should have: %t", give, shouldHave)
		}
	})
	t.Run("substring is not in string", func(t *testing.T) {
		give := containsAny("foobar", "char")
		shouldHave := false

		if give != shouldHave {
			t.Errorf("gives: %t, should have: %t", give, shouldHave)
		}

	})
}

func ExampleContainsAny() {
	contains := containsAny("reparations", "rep")
	fmt.Println(contains)
	// Output: true
}

func ExampleContainsAny_caseSensitive() {
	contains := containsAny("Reparations", "rep")
	fmt.Print(contains)
	// Output: false
}

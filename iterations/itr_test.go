package iteration

import (
	"fmt"
	"testing"
)

func TestRepeat(t *testing.T) {
	repeated := Repeat("r", 2)
	expected := "rr"

	if expected != repeated {
		t.Errorf("expected %q but got %q", expected, repeated)
	}
}

func ExampleRepeat() {
	exampleStr := Repeat("c", 7)
	fmt.Print(exampleStr)
	// Output: ccccccc
}

func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("p", 6)
	}
}

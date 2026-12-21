package smi

import (
	"fmt"
	"testing"
)

func TestPerimiter(t *testing.T) {
	rectangle := Rectangle{10.0, 10.0}
	got := Perimeter(rectangle)
	hasPerimeter := 40.0

	if got != hasPerimeter {
		t.Errorf("%#v got %2f hasArea %2f", rectangle, got, hasPerimeter)
	}
}

func TestArea(t *testing.T) {
	areaTests := []struct {
		name    string
		shape   Shape
		hasArea float64
	}{
		{name: "Rectangle", shape: Rectangle{Width: 12, Height: 6}, hasArea: 72.0},
		{name: "Circle", shape: Circle{Radius: 10}, hasArea: 314.1592653589793},
		{name: "Triangle", shape: Triangle{Base: 12, Height: 6}, hasArea: 36.0},
	}

	for _, tt := range areaTests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.shape.Area()
			if got != tt.hasArea {
				t.Errorf("%#v got %g hasArea %g", tt.shape, got, tt.hasArea)
			}
		})
	}
}
func Example_floatComparision() {
	fmt.Print(0.1+0.2 == 3)
	var a, b, c float64 = 0.1, 0.2, 0.3
	fmt.Print(a+b == c)

}

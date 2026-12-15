package shapes

import (
	"fmt"
	"io"
	"reflect"
)

func ExampleShapes() []Shape {
	return []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
}

func PrintShapes(out io.Writer, values []Shape) {
	for _, value := range values {
		name := reflect.TypeOf(value).Name()
		fmt.Fprintf(out, "%-10s area: %5.2f  perimeter: %5.2f\n",
			name, value.Area(), value.Perimeter())
	}
}

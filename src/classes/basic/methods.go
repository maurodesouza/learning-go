package basic

import (
	"fmt"
	"math"

	"github.com/maurodesouza/learning-go/src/utils"
)

// A method is a function with a RECEIVER: the value it's called on.
// Methods can be declared on any named type defined in the same package.

type Rectangle struct {
	Width, Height float64
}

// Area has a VALUE receiver: it works on a copy of the rectangle.
// Use value receivers for small types that the method only reads.
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Scale has a POINTER receiver: it changes the original rectangle.
// Use pointer receivers when the method mutates, or the type is big.
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// Methods on non-struct types work too
type Celsius float64

func (c Celsius) Fahrenheit() float64 {
	return float64(c)*9/5 + 32
}

// Counter mixes both kinds: be consistent in real code (if one method
// needs a pointer receiver, usually all of them use pointers)
type Counter struct {
	value int
}

func (c *Counter) Increment() { c.value++ }
func (c Counter) Value() int  { return c.value }

// func (n int) Double() int {} // compile error: cannot define new methods on non-local type int

type Shape interface {
	Area() float64
}

type Circle struct {
	Radius float64
}

func (c *Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func LessonMethods() {
	utils.PrintHeader("METHODS")
	utils.PrintSeparator()
	utils.PrintSubHeader("Value receiver")

	{
		rect := Rectangle{Width: 3, Height: 4}
		fmt.Println("area:", rect.Area())

		fmt.Printf("30°C is %.1f°F\n", Celsius(30).Fahrenheit())
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Pointer receiver")

	{
		rect := Rectangle{Width: 3, Height: 4}

		// Go takes the address automatically: rect.Scale(2) is (&rect).Scale(2)
		rect.Scale(2)
		fmt.Printf("scaled: %+v area: %v\n", rect, rect.Area())

		counter := Counter{}
		counter.Increment()
		counter.Increment()
		fmt.Println("counter:", counter.Value())

		// Rectangle{1, 1}.Scale(2) // compile error: cannot take the address of a literal
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Method values and expressions")

	{
		rect := Rectangle{Width: 2, Height: 5}

		area := rect.Area // method value: bound to rect (a copy, for value receivers)
		fmt.Println("method value:", area())

		areaOf := Rectangle.Area // method expression: receiver becomes the first param
		fmt.Println("method expression:", areaOf(rect))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Method sets")

	/**
	 *  The method set decides which interfaces a type satisfies:
	 *  - T  has the methods with receiver T
	 *  - *T has the methods with receiver T AND *T
	 *
	 *  Circle.Area has a pointer receiver, so only *Circle is a Shape.
	 *  (Calling c.Area() on an addressable variable still works, because Go
	 *  takes the address for you; but interfaces don't do that.)
	 */

	{
		var shape Shape = &Circle{Radius: 1}
		fmt.Printf("circle area: %.2f\n", shape.Area())

		// var wrong Shape = Circle{Radius: 1}
		// compile error: Circle does not implement Shape (method Area has pointer receiver)

		var rectShape Shape = Rectangle{Width: 1, Height: 2}         // value receiver: T works
		var rectPointerShape Shape = &Rectangle{Width: 1, Height: 3} // and *T too
		fmt.Println("rect areas:", rectShape.Area(), rectPointerShape.Area())
	}
}

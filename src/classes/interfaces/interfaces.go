package interfaces

import (
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/maurodesouza/learning-go/src/utils"
)

// An interface is a set of method signatures.
// A type implements it IMPLICITLY, just by having the methods:
// there's no `implements` keyword. That's structural typing ("duck typing"
// checked at compile time).

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

// Compile-time check that Rectangle implements Shape.
// If a method goes missing, this line stops compiling.
var _ Shape = Rectangle{}

// totalArea works with ANY Shape, now or in the future
func totalArea(shapes ...Shape) float64 {
	total := 0.0

	for _, shape := range shapes {
		total += shape.Area()
	}

	return total
}

// fmt.Stringer is a one-method interface from the standard library:
// type Stringer interface { String() string }
// fmt uses it whenever it prints a value.
type Temperature float64

func (t Temperature) String() string {
	return fmt.Sprintf("%.1f°C", float64(t))
}

// MyError is used to show the "nil interface vs nil pointer" gotcha
type MyError struct{}

func (e *MyError) Error() string { return "my error" }

// findBad returns a nil *MyError wrapped in an error interface: NOT nil!
func findBad() error {
	var err *MyError // nil pointer
	return err       // interface value = (type: *MyError, value: nil)
}

// findGood returns a real nil interface
func findGood() error {
	return nil // interface value = (type: nil, value: nil)
}

// countBytes accepts any io.Reader: a file, a network connection, a string...
func countBytes(reader io.Reader) (int, error) {
	data, err := io.ReadAll(reader)
	return len(data), err
}

// describe receives `any` (alias for interface{}): every type satisfies it
func describe(value any) string {
	return fmt.Sprintf("(%v, %T)", value, value)
}

func LessonInterfaces() {
	utils.PrintHeader("INTERFACES")
	utils.PrintSeparator()
	utils.PrintSubHeader("Implicit implementation")

	{
		shapes := []Shape{
			Rectangle{Width: 2, Height: 3},
			Circle{Radius: 1},
		}

		for _, shape := range shapes {
			fmt.Printf("%T area: %.2f perimeter: %.2f\n", shape, shape.Area(), shape.Perimeter())
		}

		fmt.Printf("total area: %.2f\n", totalArea(shapes...))

		// var s Shape = "square" // compile error: string does not implement Shape (missing method Area)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Interface values: (type, value)")

	// An interface value holds two things: a concrete TYPE and a VALUE.
	// Calling a method dispatches to the concrete type's method (dynamic dispatch).

	{
		var shape Shape
		fmt.Println("zero value:", describe(shape), "is nil:", shape == nil)

		shape = Rectangle{Width: 1, Height: 1}
		fmt.Println("holding a rectangle:", describe(shape))

		shape = Circle{Radius: 2}
		fmt.Println("now a circle:", describe(shape))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("nil interface vs interface holding a nil pointer")

	// An interface is nil ONLY when both type and value are nil.
	// Returning a typed nil pointer as an interface is a famous Go gotcha.

	{
		bad := findBad()
		good := findGood()

		fmt.Println("findBad() == nil:", bad == nil)   // false!
		fmt.Println("findGood() == nil:", good == nil) // true
		fmt.Printf("bad holds: %T\n", bad)

		// Rule: return a literal `nil` for "no error", never a typed nil variable
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("any")

	{
		values := []any{42, "text", 3.14, true, Rectangle{}}

		for _, value := range values {
			fmt.Println(describe(value))
		}

		// You can't call methods or do math on `any` without asserting the type first
		// (see the type assertions lesson)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Small interfaces: fmt.Stringer and io.Reader")

	// "The bigger the interface, the weaker the abstraction."
	// Go favours one or two method interfaces, composed when needed.

	{
		temperature := Temperature(21.5)
		fmt.Println("Stringer:", temperature) // fmt calls String()

		size, _ := countBytes(strings.NewReader("hello reader"))
		fmt.Println("bytes read from a strings.Reader:", size)
	}
}

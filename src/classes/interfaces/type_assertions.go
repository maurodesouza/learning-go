package interfaces

import (
	"fmt"

	"github.com/maurodesouza/learning-go/src/utils"
)

// typeName uses a TYPE SWITCH: like a switch, but on the dynamic type
// stored in the interface. Inside each case, `v` has that concrete type.
func typeName(value any) string {
	switch v := value.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int doubled is %d", v*2) // v is an int here
	case string:
		return fmt.Sprintf("string of length %d", len(v)) // v is a string here
	case bool, float64:
		return fmt.Sprintf("bool or float64: %v", v) // many types: v stays `any`
	case Shape:
		return fmt.Sprintf("a Shape with area %.2f", v.Area()) // interfaces work too
	case fmt.Stringer:
		return "a Stringer: " + v.String()
	default:
		return fmt.Sprintf("unknown type %T", v)
	}
}

// asInt uses the comma-ok form, which never panics
func asInt(value any) (int, bool) {
	number, ok := value.(int)
	return number, ok
}

// area asserts to an INTERFACE: "does the value have an Area method?"
func area(value any) float64 {
	if shape, ok := value.(Shape); ok {
		return shape.Area()
	}

	return 0
}

func LessonTypeAssertions() {
	utils.PrintHeader("TYPE ASSERTIONS")

	// A type assertion `value.(T)` gets the concrete value out of an interface.
	// - single result: panics if the value isn't a T
	// - comma ok: returns (zero value, false) instead of panicking

	utils.PrintSeparator()
	utils.PrintSubHeader("value.(T)")

	{
		var value any = "hello"

		text := value.(string)
		fmt.Println("asserted string:", text)

		// number := value.(int) // runtime panic: interface conversion: interface {} is string, not int
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("comma ok")

	{
		if number, ok := asInt(42); ok {
			fmt.Println("it's an int:", number)
		}

		number, ok := asInt("42")
		fmt.Println("asInt(\"42\"):", number, ok) // 0 false, a string is not an int
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Asserting to an interface")

	{
		fmt.Println("area of a rectangle:", area(Rectangle{Width: 2, Height: 2}))
		fmt.Println("area of a string:", area("not a shape"))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Type switch")

	// Cases are checked in order: Rectangle matches Shape before Stringer

	{
		values := []any{nil, 21, "gopher", true, 1.5, Rectangle{Width: 1, Height: 2}, Temperature(30), []int{1}}

		for _, value := range values {
			fmt.Println(typeName(value))
		}
	}
}

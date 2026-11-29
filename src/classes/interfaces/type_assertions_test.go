package interfaces

import (
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestTypeAssertions(t *testing.T) {
	number, ok := asInt(42)
	utils.AssertEqual(t, 42, number)
	utils.Assert(t, ok, "42 is an int")

	number, ok = asInt("42")
	utils.AssertEqual(t, 0, number)
	utils.Assert(t, !ok, "\"42\" is a string, not an int")

	utils.AssertEqual(t, 4.0, area(Rectangle{Width: 2, Height: 2}))
	utils.AssertEqual(t, 0.0, area("nope"))

	utils.AssertEqual(t, "nil", typeName(nil))
	utils.AssertEqual(t, "int doubled is 42", typeName(21))
	utils.AssertEqual(t, "string of length 6", typeName("gopher"))
	utils.AssertEqual(t, "bool or float64: true", typeName(true))
	utils.AssertEqual(t, "a Shape with area 2.00", typeName(Rectangle{Width: 1, Height: 2}))
	utils.AssertEqual(t, "a Stringer: 30.0°C", typeName(Temperature(30)))
	utils.AssertEqual(t, "unknown type []int", typeName([]int{1}))

	defer func() {
		utils.Assert(t, recover() != nil, "single-result assertion to the wrong type panics")
	}()
	var value any = "text"
	_ = value.(int)
}

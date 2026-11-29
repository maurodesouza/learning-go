package interfaces

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestInterfaces(t *testing.T) {
	utils.AssertEqual(t, 6.0+math.Pi, totalArea(Rectangle{Width: 2, Height: 3}, Circle{Radius: 1}))
	utils.AssertEqual(t, 0.0, totalArea())

	utils.Assert(t, findBad() != nil, "a nil pointer inside an interface is not a nil interface")
	utils.Assert(t, findGood() == nil, "returning literal nil gives a nil interface")

	utils.AssertEqual(t, "21.5°C", fmt.Sprint(Temperature(21.5)))

	size, err := countBytes(strings.NewReader("hello"))
	utils.AssertEqual(t, 5, size)
	utils.Assert(t, err == nil, "reading a string should not fail")

	utils.AssertEqual(t, "(42, int)", describe(42))
}

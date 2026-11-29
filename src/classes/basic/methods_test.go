package basic

import (
	"math"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestMethods(t *testing.T) {
	rect := Rectangle{Width: 3, Height: 4}
	utils.AssertEqual(t, 12.0, rect.Area())

	rect.Scale(2)
	utils.AssertEqual(t, Rectangle{Width: 6, Height: 8}, rect)

	utils.AssertEqual(t, 86.0, Celsius(30).Fahrenheit())

	counter := Counter{}
	counter.Increment()
	counter.Increment()
	utils.AssertEqual(t, 2, counter.Value())

	areaOf := Rectangle.Area
	utils.AssertEqual(t, 10.0, areaOf(Rectangle{Width: 2, Height: 5}))

	var shape Shape = &Circle{Radius: 1}
	utils.AssertEqual(t, math.Pi, shape.Area())
}

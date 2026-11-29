// Package shapes is a tiny sub-package used by the packages lesson.
// Every .go file in this folder belongs to the same package.
package shapes

import (
	"fmt"
	"math"

	"github.com/maurodesouza/learning-go/src/classes/basic/shapes/internal/mathx"
)

// Package-level variables are initialized before any init() runs,
// in dependency order.
var (
	// Created counts how many shapes were built. Exported: starts with a capital letter.
	Created int

	// defaultName is unexported: only code inside package shapes can see it
	defaultName = "shape"

	// InitMessage is set by init()
	InitMessage string
)

// init runs automatically, once, when the package is first imported,
// before main() starts. A package can have many init functions; you can't call them.
func init() {
	InitMessage = "shapes package initialized"
}

// Circle is exported, and so are its capitalized fields
type Circle struct {
	Radius float64
	name   string // unexported field: other packages can't read or set it
}

// NewCircle is the usual way to build a value with unexported fields
func NewCircle(radius float64) Circle {
	Created++
	return Circle{Radius: radius, name: defaultName}
}

// Area is exported
func (c Circle) Area() float64 {
	return mathx.Round2(math.Pi * c.Radius * c.Radius)
}

// Describe uses the unexported field from inside the package
func (c Circle) Describe() string {
	return fmt.Sprintf("%s with radius %v", c.name, c.Radius)
}

// perimeter is unexported: shapes.perimeter is not accessible from outside
func perimeter(c Circle) float64 {
	return mathx.Round2(2 * math.Pi * c.Radius)
}

// Perimeter exposes the unexported helper
func Perimeter(c Circle) float64 {
	return perimeter(c)
}

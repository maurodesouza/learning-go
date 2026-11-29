package shapes

import (
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestShapes(t *testing.T) {
	utils.AssertEqual(t, "shapes package initialized", InitMessage)

	before := Created
	circle := NewCircle(1)
	utils.AssertEqual(t, before+1, Created)

	utils.AssertEqual(t, 3.14, circle.Area())
	utils.AssertEqual(t, 6.28, perimeter(circle)) // tests in the same package see unexported names
	utils.AssertEqual(t, "shape with radius 1", circle.Describe())
}

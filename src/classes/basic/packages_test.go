package basic

import (
	"testing"

	"github.com/maurodesouza/learning-go/src/classes/basic/shapes"
	"github.com/maurodesouza/learning-go/src/utils"
)

func TestPackages(t *testing.T) {
	area, perimeter, description := buildCircle(2)

	utils.AssertEqual(t, 12.57, area)
	utils.AssertEqual(t, 12.57, perimeter)
	utils.AssertEqual(t, "shape with radius 2", description)

	utils.AssertEqual(t, "shapes package initialized", shapes.InitMessage) // init() already ran
	utils.Assert(t, shapes.Created > 0, "Created is a shared package-level var")
}

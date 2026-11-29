package basic

import (
	"fmt"
	str "strings" // import alias: use the package as `str`

	"github.com/maurodesouza/learning-go/src/classes/basic/shapes"
	"github.com/maurodesouza/learning-go/src/utils"
)

// buildCircle uses only the EXPORTED API of package shapes
func buildCircle(radius float64) (float64, float64, string) {
	circle := shapes.NewCircle(radius)
	return circle.Area(), shapes.Perimeter(circle), circle.Describe()
}

func LessonPackages() {
	utils.PrintHeader("PACKAGES")

	/**
	 *  - A package is a folder of .go files that share the same `package name`.
	 *  - A module (go.mod) is a collection of packages with a common path:
	 *    here `github.com/maurodesouza/learning-go`.
	 *  - Import a package by its path: module path + folder.
	 *  - Visibility is decided by the FIRST LETTER of the name:
	 *    Capitalized = exported (public), lowercase = unexported (package private).
	 *  - Unused imports are a compile error.
	 *  - Import cycles (a imports b, b imports a) are a compile error.
	 */

	utils.PrintSeparator()
	utils.PrintSubHeader("Exported vs unexported")

	{
		area, perimeter, description := buildCircle(2)
		fmt.Println("area:", area, "perimeter:", perimeter)
		fmt.Println("describe:", description)

		circle := shapes.NewCircle(1)
		fmt.Println("radius is exported:", circle.Radius)

		// circle.name               // compile error: circle.name undefined (unexported field)
		// shapes.perimeter(circle)  // compile error: name perimeter not exported by package shapes
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Package-level vars and init()")

	// Order: imported packages are initialized first (their vars, then their
	// init functions), then this package, and finally main() runs.
	// That's why "initializing package" (main.go's init) prints before the lesson.

	{
		fmt.Println("shapes.InitMessage:", shapes.InitMessage)
		fmt.Println("shapes.Created so far:", shapes.Created)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Internal packages")

	// shapes uses shapes/internal/mathx. A package under `internal/` can only be
	// imported by code rooted at the parent of `internal`, so this file can't:
	// import "github.com/maurodesouza/learning-go/src/classes/basic/shapes/internal/mathx"
	// compile error: use of internal package ... not allowed

	{
		fmt.Println("areas are rounded by the internal mathx package:", shapes.NewCircle(3).Area())
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Import aliases")

	// Aliases solve name clashes. `_` imports a package only for its init()
	// side effects (e.g. database drivers), `.` (dot import) is discouraged.

	{
		fmt.Println(str.ToUpper("aliased strings package"))
	}
}

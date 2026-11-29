package basic

import (
	"fmt"

	"github.com/maurodesouza/learning-go/src/utils"
)

// A struct groups named fields. Capitalized fields are exported (visible
// outside the package), lowercase ones are private to the package.
type User struct {
	Name   string
	Age    int
	Active bool
}

type Point struct {
	X, Y int // fields of the same type can share the declaration
}

// Struct tags are metadata read at runtime through reflection.
// encoding/json, for instance, uses them to name the JSON keys.
type Product struct {
	ID    int     `json:"id"`
	Title string  `json:"title"`
	Price float64 `json:"price,omitempty"`
}

// newUser is a "constructor": Go has no constructors, just functions
// that return an initialized value. By convention they're called NewX/newX.
func newUser(name string, age int) User {
	return User{Name: name, Age: age, Active: true}
}

// birthday receives a copy of the struct (value semantics, like arrays)
func birthday(user User) User {
	user.Age++
	return user
}

func LessonStructs() {
	utils.PrintHeader("STRUCTS")
	utils.PrintSeparator()
	utils.PrintSubHeader("Literals")

	{
		// Named fields: order doesn't matter, missing fields get the zero value
		alice := User{Name: "Alice", Age: 30}
		fmt.Printf("%+v\n", alice) // %+v prints the field names

		// Positional: every field, in order. Fragile, avoid for big structs
		bob := User{"Bob", 25, true}
		fmt.Printf("%+v\n", bob)

		var empty User // zero value: every field is its zero value
		fmt.Printf("%+v\n", empty)

		// bad := User{"Carol"} // compile error: too few values in struct literal
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Accessing and changing fields")

	{
		user := newUser("Dave", 40)
		user.Age = 41
		fmt.Println(user.Name, "is", user.Age)

		pointer := &user
		pointer.Age = 42 // Go dereferences automatically: same as (*pointer).Age
		fmt.Println("through the pointer:", user.Age)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Copy on assign")

	{
		original := User{Name: "Eve", Age: 20}
		copied := original
		copied.Name = "Changed"

		older := birthday(original)

		fmt.Println("original:", original.Name, original.Age)
		fmt.Println("copied:", copied.Name)
		fmt.Println("older:", older.Age)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Anonymous structs")

	// Useful for one-off data like test tables or config

	{
		config := struct {
			Host string
			Port int
		}{
			Host: "localhost",
			Port: 8080,
		}
		fmt.Printf("%+v\n", config)

		tests := []struct {
			input    int
			expected string
		}{
			{1, "odd"},
			{2, "even"},
		}

		for _, test := range tests {
			fmt.Println(test.input, "->", test.expected, "got:", classifyNumber(test.input))
		}
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Comparison")

	// Structs whose fields are all comparable can use == (field by field)
	// and be map keys. A struct with a slice/map/func field can't.

	{
		a := Point{1, 2}
		b := Point{X: 1, Y: 2}

		fmt.Println("a == b:", a == b)

		visited := map[Point]bool{a: true}
		fmt.Println("visited {1, 2}:", visited[Point{1, 2}])
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Struct tags")

	{
		product := Product{ID: 1, Title: "Book"}
		fmt.Printf("%+v\n", product)
		// json.Marshal(product) would give {"id":1,"title":"Book"}
		// (price is omitted because of omitempty and the zero value)
	}
}

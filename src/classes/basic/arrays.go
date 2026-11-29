package basic

import (
	"fmt"

	"github.com/maurodesouza/learning-go/src/utils"
)

// doubleArray receives a COPY of the array: changing it here doesn't change
// the caller's array. Arrays are values in Go, like int or bool.
func doubleArray(numbers [3]int) [3]int {
	for i := range numbers {
		numbers[i] *= 2
	}

	return numbers
}

// doubleArrayInPlace receives a pointer, so it changes the caller's array
func doubleArrayInPlace(numbers *[3]int) {
	for i := range numbers { // range works on a pointer to an array too
		numbers[i] *= 2 // same as (*numbers)[i] *= 2
	}
}

func LessonArrays() {
	utils.PrintHeader("ARRAYS")
	utils.PrintSeparator()
	utils.PrintSubHeader("Declaration")

	// An array has a FIXED size, and the size is part of the type:
	// [3]int and [4]int are different types

	{
		var zeros [3]int // zero value: every element is the zero value of int
		fmt.Println("zeros:", zeros)

		primes := [5]int{2, 3, 5, 7, 11}
		fmt.Println("primes:", primes, "len:", len(primes))

		// `...` lets the compiler count the elements
		vowels := [...]string{"a", "e", "i", "o", "u"}
		fmt.Println("vowels:", vowels, "len:", len(vowels))

		// Indexed literal: unspecified indexes get the zero value
		sparse := [5]int{1: 10, 3: 30}
		fmt.Println("sparse:", sparse)

		// var wrong [3]int = [4]int{} // compile error: cannot use [4]int as [3]int
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Reading and writing")

	{
		letters := [3]string{"a", "b", "c"}
		letters[1] = "B"

		fmt.Println("first:", letters[0], "last:", letters[len(letters)-1])
		fmt.Println("letters:", letters)

		// letters[3] = "d" // compile error: index 3 out of bounds (constant index)
		// With a variable index, an out of bounds access panics at runtime
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Value semantics (copy on assign)")

	// Assigning an array or passing it to a function COPIES every element.
	// That's the biggest difference from slices (next lesson).

	{
		original := [3]int{1, 2, 3}
		copied := original // full copy

		copied[0] = 100

		fmt.Println("original:", original) // [1 2 3] untouched
		fmt.Println("copied:", copied)     // [100 2 3]

		doubled := doubleArray(original)
		fmt.Println("doubled:", doubled, "original still:", original)

		doubleArrayInPlace(&original)
		fmt.Println("after doubleArrayInPlace:", original)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Comparison")

	// Arrays of comparable elements can be compared with == (element by element)
	// and can even be map keys

	{
		a := [2]int{1, 2}
		b := [2]int{1, 2}
		c := [2]int{2, 1}

		fmt.Println("a == b:", a == b)
		fmt.Println("a == c:", a == c)

		grid := map[[2]int]string{{0, 0}: "origin"}
		fmt.Println("grid[{0,0}]:", grid[[2]int{0, 0}])
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Multidimensional")

	{
		var board [2][3]int
		board[1][2] = 9

		for _, row := range board {
			fmt.Println(row)
		}
	}
}

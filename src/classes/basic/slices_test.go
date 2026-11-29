package basic

import (
	"slices"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestSlices(t *testing.T) {
	original := []int{1, 2, 3, 4}

	part := original[1:3]
	utils.AssertEqual(t, 2, len(part))
	utils.AssertEqual(t, 3, cap(part))

	part[0] = 20
	utils.AssertEqual(t, 20, original[1]) // shared backing array

	setFirst(original, 100)
	utils.AssertEqual(t, 100, original[0])

	appendWithoutReturn(original)
	utils.AssertEqual(t, 4, len(original)) // caller's header didn't change

	utils.Assert(t, slices.Equal(evens([]int{1, 2, 3, 4, 6}), []int{2, 4, 6}), "evens should keep even numbers")

	source := []int{1, 2, 3}
	destination := make([]int, 2)
	utils.AssertEqual(t, 2, copy(destination, source))
	destination[0] = 999
	utils.AssertEqual(t, 1, source[0]) // copy is independent

	var nilSlice []int
	utils.Assert(t, nilSlice == nil, "zero value of a slice is nil")
	nilSlice = append(nilSlice, 1)
	utils.AssertEqual(t, 1, len(nilSlice))
}

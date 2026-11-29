package basic

import (
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestArrays(t *testing.T) {
	original := [3]int{1, 2, 3}

	doubled := doubleArray(original)
	utils.AssertEqual(t, [3]int{2, 4, 6}, doubled)
	utils.AssertEqual(t, [3]int{1, 2, 3}, original) // passed by value: untouched

	copied := original
	copied[0] = 100
	utils.AssertEqual(t, 1, original[0]) // assignment copies

	doubleArrayInPlace(&original)
	utils.AssertEqual(t, [3]int{2, 4, 6}, original)

	utils.AssertEqual(t, 5, len([...]string{"a", "e", "i", "o", "u"}))
	utils.AssertEqual(t, [5]int{0, 10, 0, 30, 0}, [5]int{1: 10, 3: 30})
}

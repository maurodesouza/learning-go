package basic

import (
	"fmt"
	"slices"

	"github.com/maurodesouza/learning-go/src/utils"
)

// appendWithoutReturn shows a classic bug: append may allocate a NEW backing
// array, and the new slice header only exists inside this function.
func appendWithoutReturn(numbers []int) {
	numbers = append(numbers, 99)
	_ = numbers
}

// setFirst changes an element of the caller's slice: the slice header is
// copied, but it points to the same backing array.
func setFirst(numbers []int, value int) {
	if len(numbers) > 0 {
		numbers[0] = value
	}
}

// evens builds a new slice, pre-allocating capacity with make
func evens(numbers []int) []int {
	result := make([]int, 0, len(numbers)) // len 0, cap len(numbers)

	for _, n := range numbers {
		if n%2 == 0 {
			result = append(result, n)
		}
	}

	return result
}

func LessonSlices() {
	utils.PrintHeader("SLICES")

	/**
	 *  A slice is a small header with 3 fields:
	 *  - a pointer to a backing array
	 *  - len: how many elements the slice sees
	 *  - cap: how many elements fit from the start of the slice to the end
	 *         of the backing array
	 *
	 *  Unlike arrays, the size is NOT part of the type: []int fits any length.
	 *  Slices are what you use 99% of the time in Go.
	 */

	utils.PrintSeparator()
	utils.PrintSubHeader("Creating")

	{
		var empty []int // zero value is nil: len 0, cap 0, and append works on it
		fmt.Println("nil slice:", empty, empty == nil, len(empty))

		literal := []string{"go", "rust", "zig"}
		fmt.Println("literal:", literal, "len:", len(literal))

		made := make([]int, 3, 10) // len 3 (zeroed), cap 10
		fmt.Println("made:", made, "len:", len(made), "cap:", cap(made))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Slicing [low:high]")

	// s[low:high] includes low and excludes high. Both are optional.

	{
		array := [6]int{0, 1, 2, 3, 4, 5}

		middle := array[2:4]
		fmt.Println("array[2:4]:", middle, "len:", len(middle), "cap:", cap(middle))
		fmt.Println("array[:2]:", array[:2])
		fmt.Println("array[4:]:", array[4:])
		fmt.Println("array[:]:", array[:])

		// Full slice expression s[low:high:max] limits the capacity
		limited := array[2:4:4]
		fmt.Println("array[2:4:4] cap:", cap(limited))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Shared backing array")

	// Slicing doesn't copy: both slices see the same memory

	{
		original := []int{1, 2, 3, 4}
		part := original[1:3]

		part[0] = 20
		fmt.Println("original after part[0] = 20:", original) // [1 20 3 4]

		setFirst(original, 100)
		fmt.Println("after setFirst:", original)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("append and reallocation")

	// append returns a NEW slice header: ALWAYS use the result (s = append(s, x)).
	// When len == cap, append allocates a bigger array and copies the elements,
	// so the new slice stops sharing memory with the old one.

	{
		var numbers []int
		previousCap := cap(numbers)

		for i := range 10 {
			numbers = append(numbers, i)

			if cap(numbers) != previousCap {
				fmt.Println("len:", len(numbers), "cap grew to:", cap(numbers))
				previousCap = cap(numbers)
			}
		}

		appendWithoutReturn(numbers)
		fmt.Println("after appendWithoutReturn, len is still:", len(numbers))

		more := []int{100, 200}
		numbers = append(numbers, more...) // append another slice with ...
		fmt.Println("numbers:", numbers)

		fmt.Println("evens:", evens(numbers))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("copy")

	// copy(dst, src) copies min(len(dst), len(src)) elements and returns that number.
	// Use it (or slices.Clone) when you need an independent slice.

	{
		source := []int{1, 2, 3}
		destination := make([]int, 2)

		copied := copy(destination, source)
		fmt.Println("copied", copied, "elements:", destination)

		destination[0] = 999
		fmt.Println("source untouched:", source)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("slices package")

	// The standard `slices` package has generic helpers for any slice type

	{
		names := []string{"carol", "alice", "bob"}

		sorted := slices.Clone(names)
		slices.Sort(sorted)

		fmt.Println("sorted:", sorted, "original:", names)
		fmt.Println("contains bob:", slices.Contains(names, "bob"))
		fmt.Println("index of alice:", slices.Index(names, "alice"))
		fmt.Println("max:", slices.Max(names))
		fmt.Println("equal:", slices.Equal(sorted, []string{"alice", "bob", "carol"}))

		reversed := slices.Clone(sorted)
		slices.Reverse(reversed)
		fmt.Println("reversed:", reversed)

		// names == sorted // compile error: slices can only be compared to nil
	}
}

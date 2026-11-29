package basic

import (
	"cmp"
	"fmt"

	"github.com/maurodesouza/learning-go/src/utils"
)

// Type parameters go in square brackets: [T Constraint].
// A constraint is an interface that says what T must support.

// Map works for any input and output types (`any` = interface{}, no restriction)
func Map[T, U any](items []T, transform func(T) U) []U {
	result := make([]U, 0, len(items))

	for _, item := range items {
		result = append(result, transform(item))
	}

	return result
}

// IndexOf needs `comparable`: types that support == and !=
func IndexOf[T comparable](items []T, target T) int {
	for i, item := range items {
		if item == target {
			return i
		}
	}

	return -1
}

// MaxOf needs cmp.Ordered: types that support < <= > >= (numbers and strings)
func MaxOf[T cmp.Ordered](first T, rest ...T) T {
	result := first

	for _, value := range rest {
		if value > result {
			result = value
		}
	}

	return result
}

// Number is a custom constraint made of a UNION of types.
// `~int` means "int or any type whose underlying type is int" (like `type Age int`).
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](numbers ...T) T {
	var total T // zero value of T

	for _, n := range numbers {
		total += n // allowed because every type in Number supports +
	}

	return total
}

type Age int // underlying type is int, so it satisfies ~int

// Stack is a GENERIC TYPE: the type parameter is declared on the type
// and the methods reuse it (methods can't declare new type params).
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pop returns the zero value and false when empty (no exceptions in Go)
func (s *Stack[T]) Pop() (T, bool) {
	var zero T

	if len(s.items) == 0 {
		return zero, false
	}

	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]

	return last, true
}

func (s *Stack[T]) Len() int { return len(s.items) }

// Pair has two type params
type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func LessonGenerics() {
	utils.PrintHeader("GENERICS")
	utils.PrintSeparator()
	utils.PrintSubHeader("Generic functions")

	{
		lengths := Map([]string{"go", "rust", "zig"}, func(s string) int { return len(s) })
		fmt.Println("lengths:", lengths)

		// Type args are usually inferred, but you can pass them explicitly
		labels := Map[int, string]([]int{1, 2}, func(n int) string { return fmt.Sprint("#", n) })
		fmt.Println("labels:", labels)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Constraints: any, comparable, cmp.Ordered")

	{
		fmt.Println("IndexOf b:", IndexOf([]string{"a", "b", "c"}, "b"))
		fmt.Println("IndexOf 9:", IndexOf([]int{1, 2, 3}, 9))
		fmt.Println("MaxOf ints:", MaxOf(3, 7, 1))
		fmt.Println("MaxOf strings:", MaxOf("apple", "pear", "banana"))

		// MaxOf([]int{1}, []int{2}) // compile error: []int does not satisfy cmp.Ordered

		// The builtins min and max (Go 1.21+) do the same for ordered types
		fmt.Println("builtin max:", max(3, 7, 1), "min:", min(3, 7, 1))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Custom unions with ~")

	{
		fmt.Println("Sum ints:", Sum(1, 2, 3))
		fmt.Println("Sum floats:", Sum(1.5, 2.5))
		fmt.Println("Sum ages:", Sum(Age(20), Age(30))) // works thanks to ~int

		// Sum("a", "b") // compile error: string does not satisfy Number
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Generic types")

	{
		var stack Stack[string] // the type argument is required for types
		stack.Push("first")
		stack.Push("second")

		top, _ := stack.Pop()
		fmt.Println("popped:", top, "len:", stack.Len())

		stack.Pop()
		_, ok := stack.Pop()
		fmt.Println("pop on empty ok:", ok)

		pair := Pair[string, int]{Key: "answer", Value: 42}
		fmt.Printf("pair: %+v\n", pair)
	}
}

package basic

import (
	"slices"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestGenerics(t *testing.T) {
	lengths := Map([]string{"go", "rust"}, func(s string) int { return len(s) })
	utils.Assert(t, slices.Equal(lengths, []int{2, 4}), "Map should transform every item")

	utils.AssertEqual(t, 1, IndexOf([]string{"a", "b"}, "b"))
	utils.AssertEqual(t, -1, IndexOf([]int{1, 2}, 9))

	utils.AssertEqual(t, 7, MaxOf(3, 7, 1))
	utils.AssertEqual(t, "pear", MaxOf("apple", "pear", "banana"))

	utils.AssertEqual(t, 6, Sum(1, 2, 3))
	utils.AssertEqual(t, 4.0, Sum(1.5, 2.5))
	utils.AssertEqual(t, Age(50), Sum(Age(20), Age(30)))

	var stack Stack[int]
	stack.Push(1)
	stack.Push(2)

	value, ok := stack.Pop()
	utils.AssertEqual(t, 2, value)
	utils.Assert(t, ok, "pop should succeed")

	stack.Pop()
	value, ok = stack.Pop()
	utils.AssertEqual(t, 0, value)
	utils.Assert(t, !ok, "pop on empty stack should fail")
}

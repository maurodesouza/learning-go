package errorslesson

import (
	"slices"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestPanicAndRecover(t *testing.T) {
	result, err := safeDivide(10, 2)
	utils.AssertEqual(t, 5, result)
	utils.Assert(t, err == nil, "10 / 2 should not panic")

	_, err = safeDivide(1, 0)
	utils.AssertEqual(t, "recovered: runtime error: integer divide by zero", err.Error())

	panicked, message := runSafely(func() { mustPositive(0) })
	utils.Assert(t, panicked, "mustPositive(0) should panic")
	utils.AssertEqual(t, "mustPositive: 0 is not positive", message)

	panicked, _ = runSafely(func() { mustPositive(1) })
	utils.Assert(t, !panicked, "mustPositive(1) should not panic")

	expected := []string{"before panic", "first defer", "second defer", "recovered"}
	utils.Assert(t, slices.Equal(deferOrder(), expected), "deferred calls run in LIFO order during a panic")
}

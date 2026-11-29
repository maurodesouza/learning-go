package exercises

import (
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestFactorial(t *testing.T) {
	for _, factorial := range []func(int) int{factorialLoop, factorialWhile, factorialRecursive, factorialSwitch} {
		utils.AssertEqual(t, 1, factorial(0))
		utils.AssertEqual(t, 1, factorial(1))
		utils.AssertEqual(t, 120, factorial(5))
		utils.AssertEqual(t, 3628800, factorial(10))
	}

	utils.AssertEqual(t, "120", factorialBig(5).String())
	utils.AssertEqual(t, "51090942171709440000", factorialBig(21).String())
}

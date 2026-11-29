package exercises

import (
	"fmt"
	"math/big"
)

const FACTORIAL = 5

// factorialLoop multiplies with a classic for loop
func factorialLoop(n int) int {
	amount := 1

	for number := 2; number <= n; number++ {
		amount *= number
	}

	return amount
}

// factorialWhile counts down with a "while" style loop
func factorialWhile(n int) int {
	amount := 1

	for n > 1 {
		amount *= n
		n--
	}

	return amount
}

// factorialRecursive calls itself until the base case
func factorialRecursive(n int) int {
	if n <= 1 {
		return 1
	}

	return n * factorialRecursive(n-1)
}

// factorialSwitch is the recursive version written with a switch,
// the closest thing to Rust's match
func factorialSwitch(n int) int {
	switch {
	case n <= 1:
		return 1
	default:
		return n * factorialSwitch(n-1)
	}
}

// factorialBig uses math/big: an int overflows after 20! (it silently wraps),
// big.Int grows as needed
func factorialBig(n int64) *big.Int {
	result := big.NewInt(1)

	for number := int64(2); number <= n; number++ {
		result.Mul(result, big.NewInt(number)) // result = result * number
	}

	return result
}

func execFactorial() {
	fmt.Println("Result is:", factorialLoop(FACTORIAL))
	fmt.Println("Result is:", factorialWhile(FACTORIAL))
	fmt.Println("Result is:", factorialRecursive(FACTORIAL))
	fmt.Println("Result is:", factorialSwitch(FACTORIAL))
	fmt.Println("Result is:", factorialBig(FACTORIAL))

	fmt.Println("21! with int overflows:", factorialLoop(21))
	fmt.Println("21! with big.Int:", factorialBig(21))

	// MulRange computes the product of a..b directly
	fmt.Println("50! with MulRange:", new(big.Int).MulRange(1, 50))
}

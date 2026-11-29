package exercises

import (
	"slices"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestPrimeNumbers(t *testing.T) {
	expected := []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29}

	for _, primes := range []func(int) []int{primesByTrialDivision, primesBySieve, primesBySieveOddOnly} {
		utils.Assert(t, slices.Equal(primes(30), expected), "primes until 30")
		utils.Assert(t, len(primes(1)) == 0, "no primes below 2")
		utils.Assert(t, slices.Equal(primes(2), []int{2}), "2 is the first prime")
		utils.AssertEqual(t, 25, len(primes(100)))
		utils.AssertEqual(t, 168, len(primes(1000)))
	}

	utils.Assert(t, !isPrime(1), "1 is not prime")
	utils.Assert(t, isPrime(97), "97 is prime")
	utils.Assert(t, !isPrime(91), "91 = 7 * 13")
}

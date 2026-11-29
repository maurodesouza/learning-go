package exercises

import "fmt"

const NUMBER = 100

// isPrime checks divisors only up to the square root:
// if n = a * b, one of them is always <= sqrt(n)
func isPrime(n int) bool {
	if n < 2 {
		return false
	}

	for divisor := 2; divisor*divisor <= n; divisor++ {
		if n%divisor == 0 {
			return false
		}
	}

	return true
}

// primesByTrialDivision tests every number on its own
func primesByTrialDivision(limit int) []int {
	var primes []int

	for number := 2; number <= limit; number++ {
		if isPrime(number) {
			primes = append(primes, number)
		}
	}

	return primes
}

// primesBySieve is the sieve of Eratosthenes: start assuming everything is
// prime, then cross out the multiples of each prime found. O(n log log n).
func primesBySieve(limit int) []int {
	if limit < 2 {
		return nil
	}

	composite := make([]bool, limit+1) // false = still possibly prime

	for number := 2; number*number <= limit; number++ {
		if composite[number] {
			continue
		}

		// smaller multiples were already crossed out by smaller primes
		for multiple := number * number; multiple <= limit; multiple += number {
			composite[multiple] = true
		}
	}

	var primes []int

	for number := 2; number <= limit; number++ {
		if !composite[number] {
			primes = append(primes, number)
		}
	}

	return primes
}

// primesBySieveOddOnly only stores odd numbers (index i is the number 2i+3),
// using half the memory. 2 is added by hand.
func primesBySieveOddOnly(limit int) []int {
	if limit < 2 {
		return nil
	}

	primes := []int{2}
	size := (limit - 1) / 2 // how many odd numbers in 3..limit
	composite := make([]bool, size)

	for index := range size {
		if composite[index] {
			continue
		}

		number := 2*index + 3
		primes = append(primes, number)

		for multiple := (number*number - 3) / 2; multiple < size; multiple += number {
			composite[multiple] = true
		}
	}

	return primes
}

func execPrimeNumbers() {
	if NUMBER < 2 {
		fmt.Println("There are no prime numbers less than 2.")
		return
	}

	fmt.Printf("The prime numbers until %d are: %v\n", NUMBER, primesByTrialDivision(NUMBER))
	fmt.Printf("The prime numbers until %d are: %v\n", NUMBER, primesBySieve(NUMBER))
	fmt.Printf("The prime numbers until %d are: %v\n", NUMBER, primesBySieveOddOnly(NUMBER))
}

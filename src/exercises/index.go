package exercises

import "fmt"

// Pick the exercise to run. Exercises run when CURRENT_CLASS in src/main.go
// doesn't match any class.
const CURRENT_EXERCISE = "guess the number"

func Exec() {
	switch CURRENT_EXERCISE {
	case "factorial":
		execFactorial()
	case "prime numbers":
		execPrimeNumbers()
	case "catch typed words":
		execCatchTypedWords()
	case "count words":
		execCountWords()
	case "guess the number":
		execGuessTheNumber()
	default:
		fmt.Println("Hello!")
	}
}

package exercises

import "fmt"

// Pick the exercise to run. Exercises run when CURRENT_CLASS in src/main.go
// doesn't match any class.
const CURRENT_EXERCISE = "factorial"

func Exec() {
	switch CURRENT_EXERCISE {
	case "factorial":
		execFactorial()
	default:
		fmt.Println("Hello!")
	}
}

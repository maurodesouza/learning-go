package errorslesson

import (
	"fmt"

	"github.com/maurodesouza/learning-go/src/utils"
)

/**
 *  panic stops the normal flow of the current goroutine: deferred calls run,
 *  the stack unwinds, and if nothing recovers, the program crashes.
 *
 *  recover() stops the panic and returns the value passed to panic.
 *  It ONLY works when called directly inside a deferred function.
 *
 *  When to use each:
 *  - error: anything that can reasonably go wrong (bad input, missing file,
 *    network down). This is 99% of the cases.
 *  - panic: programmer bugs and impossible states (index out of range,
 *    nil map write, a "this can never happen" branch), or failing at startup.
 *  - recover: at boundaries, to keep one bad request/job from killing the
 *    whole program (HTTP servers do this per request). Convert it to an error.
 */

// safeDivide converts a runtime panic into an error with defer + recover.
// The named result `err` lets the deferred function change what is returned.
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("recovered: %v", recovered)
		}
	}()

	return a / b, nil // b == 0 panics: runtime error: integer divide by zero
}

// mustPositive follows the `Must` convention: panic instead of returning an
// error. Only use it when failing means a bug, e.g. constants at startup.
func mustPositive(n int) int {
	if n <= 0 {
		panic(fmt.Sprintf("mustPositive: %d is not positive", n))
	}

	return n
}

// runSafely calls any function and reports whether it panicked
func runSafely(task func()) (panicked bool, message string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			panicked = true
			message = fmt.Sprint(recovered)
		}
	}()

	task()

	return false, ""
}

// deferOrder records the order deferred calls run while a panic unwinds
func deferOrder() (steps []string) {
	defer func() {
		recover()
		steps = append(steps, "recovered")
	}()
	defer func() { steps = append(steps, "second defer") }()
	defer func() { steps = append(steps, "first defer") }()

	steps = append(steps, "before panic")
	panic("boom")
}

func LessonPanicAndRecover() {
	utils.PrintHeader("PANIC AND RECOVER")
	utils.PrintSeparator()
	utils.PrintSubHeader("panic")

	{
		panicked, message := runSafely(func() {
			numbers := []int{1, 2, 3}
			index := 5
			fmt.Println(numbers[index]) // runtime panic: index out of range
		})
		fmt.Println("index out of range panicked:", panicked, "|", message)

		panicked, message = runSafely(func() { mustPositive(-1) })
		fmt.Println("mustPositive(-1) panicked:", panicked, "|", message)

		fmt.Println("mustPositive(3):", mustPositive(3))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("recover inside defer")

	{
		result, err := safeDivide(10, 2)
		fmt.Println("safeDivide(10, 2):", result, err)

		result, err = safeDivide(1, 0)
		fmt.Println("safeDivide(1, 0):", result, err)

		// recover() outside a deferred function does nothing and returns nil
		fmt.Println("recover() outside defer:", recover())
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Deferred calls still run (LIFO)")

	{
		fmt.Println(deferOrder())
	}

	// A panic in another goroutine can't be recovered from here: each goroutine
	// must recover its own panics, otherwise the whole program crashes.
}

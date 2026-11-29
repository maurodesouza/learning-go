// Package errorslesson holds the errors lessons. The folder is `errors`, but
// the package can't be called `errors` without shadowing the standard library
// package we want to teach, so it gets a different name.
package errorslesson

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/maurodesouza/learning-go/src/utils"
)

/**
 *  Go has no exceptions. Errors are VALUES of the built-in interface:
 *
 *    type error interface {
 *        Error() string
 *    }
 *
 *  Functions that can fail return the error as their LAST result,
 *  and the caller checks it right away: `if err != nil { ... }`.
 */

// Sentinel errors: package-level values that callers can compare against.
// By convention their names start with Err.
var (
	ErrDivisionByZero = errors.New("division by zero")
	ErrNegative       = errors.New("negative number")
)

// divide returns (T, error): the result is only meaningful when err is nil
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}

	return a / b, nil // nil means "no error"
}

// parseAge builds errors with fmt.Errorf, which formats like Printf
func parseAge(text string) (int, error) {
	age, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("parseAge: %q is not a number", text)
	}

	if age < 0 {
		return 0, ErrNegative
	}

	return age, nil
}

// averageAge propagates errors up: check, return early, keep the happy path unindented
func averageAge(texts ...string) (float64, error) {
	if len(texts) == 0 {
		return 0, errors.New("no ages given")
	}

	total := 0

	for _, text := range texts {
		age, err := parseAge(text)
		if err != nil {
			return 0, err
		}

		total += age
	}

	return float64(total) / float64(len(texts)), nil
}

func LessonErrors() {
	utils.PrintHeader("ERRORS")
	utils.PrintSeparator()
	utils.PrintSubHeader("Returning (T, error)")

	{
		result, err := divide(10, 2)
		fmt.Println("10 / 2 =", result, "err:", err)

		result, err = divide(1, 0)
		if err != nil {
			fmt.Println("1 / 0 failed:", err) // Println calls err.Error()
		}
		_ = result

		// result := divide(1, 0) // compile error: assignment mismatch: 1 variable but divide returns 2 values
		// Ignoring an error on purpose must be explicit: result, _ := divide(1, 0)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("errors.New and fmt.Errorf")

	{
		err := errors.New("something went wrong")
		fmt.Println("errors.New:", err)

		_, err = parseAge("abc")
		fmt.Println("fmt.Errorf:", err)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Sentinel errors")

	// Compare with == (or better, errors.Is, see the wrapping lesson)

	{
		_, err := divide(5, 0)
		fmt.Println("is ErrDivisionByZero:", err == ErrDivisionByZero)

		_, err = parseAge("-3")
		fmt.Println("is ErrNegative:", err == ErrNegative)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Propagating errors")

	{
		average, err := averageAge("20", "30", "40")
		fmt.Println("average:", average, "err:", err)

		_, err = averageAge("20", "oops")
		fmt.Println("average failed:", err)

		_, err = averageAge()
		fmt.Println("average failed:", err)
	}
}

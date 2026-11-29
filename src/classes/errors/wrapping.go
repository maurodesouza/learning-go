package errorslesson

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/maurodesouza/learning-go/src/utils"
)

var ErrNotFound = errors.New("not found")

// ValidationError is a CUSTOM ERROR TYPE: any type with an Error() string
// method is an error. Use one when callers need extra data, not just a message.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Reason)
}

// findUser returns a sentinel when the user doesn't exist
func findUser(id int) (string, error) {
	if id != 1 {
		return "", ErrNotFound
	}

	return "alice", nil
}

// loadProfile WRAPS the error with %w: it adds context but keeps the
// original error inside, so callers can still inspect it.
func loadProfile(id int) (string, error) {
	name, err := findUser(id)
	if err != nil {
		return "", fmt.Errorf("loadProfile(%d): %w", id, err)
	}

	return "profile of " + name, nil
}

// validateEmail returns a custom error type, wrapped one level
func validateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("signup: %w", &ValidationError{Field: "email", Reason: "empty"})
	}

	return nil
}

// validateAll collects every problem with errors.Join instead of stopping at the first
func validateAll(name, email string) error {
	var problems []error

	if name == "" {
		problems = append(problems, &ValidationError{Field: "name", Reason: "empty"})
	}

	if email == "" {
		problems = append(problems, &ValidationError{Field: "email", Reason: "empty"})
	}

	return errors.Join(problems...) // nil when there are no problems
}

func LessonWrapping() {
	utils.PrintHeader("ERROR WRAPPING")
	utils.PrintSeparator()
	utils.PrintSubHeader("%w wraps, %v doesn't")

	{
		_, err := loadProfile(42)
		fmt.Println("wrapped:", err)
		fmt.Println("unwrapped once:", errors.Unwrap(err))

		flattened := fmt.Errorf("loadProfile: %v", ErrNotFound)                      // %v only copies the text
		fmt.Println("errors.Unwrap of a flattened error:", errors.Unwrap(flattened)) // <nil>
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("errors.Is")

	// errors.Is walks the chain of wrapped errors looking for a match.
	// Prefer it over == as soon as errors may be wrapped.

	{
		_, err := loadProfile(42)

		fmt.Println("err == ErrNotFound:", err == ErrNotFound)                   // false, it's wrapped
		fmt.Println("errors.Is(err, ErrNotFound):", errors.Is(err, ErrNotFound)) // true

		// The standard library works the same way
		_, err = os.Open("this-file-does-not-exist.txt")
		fmt.Println("errors.Is(err, fs.ErrNotExist):", errors.Is(err, fs.ErrNotExist))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("errors.As and errors.AsType")

	// errors.As finds the first error in the chain of a given TYPE and
	// stores it in the target, so you can read its fields.
	// errors.AsType (Go 1.26+) does the same with generics, no target variable.

	{
		err := validateEmail("")

		var validation *ValidationError
		if errors.As(err, &validation) {
			fmt.Println("errors.As field:", validation.Field, "reason:", validation.Reason)
		}

		if found, ok := errors.AsType[*ValidationError](err); ok {
			fmt.Println("errors.AsType field:", found.Field)
		}

		var pathError *fs.PathError
		_, err = os.Open("missing.txt")
		if errors.As(err, &pathError) {
			fmt.Println("PathError op:", pathError.Op, "path:", pathError.Path)
		}
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("errors.Join")

	{
		err := validateAll("", "")
		fmt.Println("joined errors:")
		fmt.Println(err) // one message per line

		fmt.Println("is a ValidationError:", errors.As(err, new(*ValidationError)))
		fmt.Println("no problems is nil:", validateAll("bob", "bob@mail.com") == nil)
	}
}

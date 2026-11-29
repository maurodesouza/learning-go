package errorslesson

import (
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestErrors(t *testing.T) {
	result, err := divide(10, 2)
	utils.AssertEqual(t, 5, result)
	utils.Assert(t, err == nil, "10 / 2 should not fail")

	_, err = divide(1, 0)
	utils.Assert(t, err == ErrDivisionByZero, "dividing by zero returns the sentinel")

	_, err = parseAge("abc")
	utils.AssertEqual(t, `parseAge: "abc" is not a number`, err.Error())

	_, err = parseAge("-1")
	utils.Assert(t, err == ErrNegative, "negative ages return ErrNegative")

	average, err := averageAge("20", "30", "40")
	utils.AssertEqual(t, 30.0, average)
	utils.Assert(t, err == nil, "valid ages should not fail")

	_, err = averageAge("20", "-5")
	utils.Assert(t, err == ErrNegative, "errors propagate unchanged")

	_, err = averageAge()
	utils.Assert(t, err != nil, "no ages is an error")
}

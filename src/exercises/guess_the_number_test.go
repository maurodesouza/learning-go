package exercises

import (
	"io"
	"strings"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestGuessTheNumber(t *testing.T) {
	utils.AssertEqual(t, -1, compareGuess(10, 50))
	utils.AssertEqual(t, 1, compareGuess(90, 50))
	utils.AssertEqual(t, 0, compareGuess(50, 50))

	// invalid input doesn't count as a try
	tries := playGuess(42, strings.NewReader("50\nabc\n25\n42\n"), io.Discard)
	utils.AssertEqual(t, 3, tries)

	utils.AssertEqual(t, 0, playGuess(42, strings.NewReader("1\n2\n"), io.Discard))
}

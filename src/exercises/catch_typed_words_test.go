package exercises

import (
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestCatchTypedWords(t *testing.T) {
	input := strings.NewReader("hello   world\n go is fun \n\nignored after empty line\n")
	words := catchWords(input, io.Discard)

	utils.Assert(t, slices.Equal(words, []string{"hello", "world", "go", "is", "fun"}), "should stop at the empty line")

	words = catchWords(strings.NewReader("no newline at the end"), io.Discard)
	utils.AssertEqual(t, 5, len(words))

	utils.AssertEqual(t, 0, len(catchWords(strings.NewReader(""), io.Discard)))
}

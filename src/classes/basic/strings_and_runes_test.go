package basic

import (
	"testing"
	"unicode/utf8"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestStringsAndRunes(t *testing.T) {
	word := "São"
	utils.AssertEqual(t, 4, len(word)) // bytes
	utils.AssertEqual(t, 3, utf8.RuneCountInString(word))
	utils.AssertEqual(t, 3, len([]rune(word)))

	utils.AssertEqual(t, "oãS", reverseString(word))
	utils.Assert(t, utf8.ValidString(reverseString("ação")), "reversing by rune keeps valid UTF-8")

	utils.AssertEqual(t, "go, go, go", repeatJoin("go", 3, ", "))
	utils.AssertEqual(t, "", repeatJoin("go", 0, ", "))
	utils.AssertEqual(t, "A", string(rune(65)))
}

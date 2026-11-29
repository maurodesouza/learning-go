package exercises

import (
	"os"
	"strings"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestCountWords(t *testing.T) {
	utils.AssertEqual(t, "hello", normalizeWord("Hello,"))
	utils.AssertEqual(t, "", normalizeWord("..."))

	counter, err := countWords(strings.NewReader("Go is fun. go IS fast!\nGo."))
	utils.Assert(t, err == nil, "reading a string should not fail")
	utils.AssertEqual(t, 3, counter["go"])
	utils.AssertEqual(t, 2, counter["is"])
	utils.AssertEqual(t, 1, counter["fun"])

	sorted := sortByCount(counter)
	utils.AssertEqual(t, WordCount{Word: "go", Count: 3}, sorted[0])
	utils.AssertEqual(t, WordCount{Word: "is", Count: 2}, sorted[1])
	utils.AssertEqual(t, WordCount{Word: "fast", Count: 1}, sorted[2]) // ties sorted alphabetically

	// Tests run inside the package folder, so the asset is two levels up
	file, err := os.Open("../assets/random-text.txt")
	utils.Assert(t, err == nil, "the asset file should exist")
	defer file.Close()

	counter, err = countWords(file)
	utils.Assert(t, err == nil, "reading the asset should not fail")
	utils.Assert(t, len(counter) > 0, "the asset should have words")
}

package exercises

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
)

// Relative to the folder where `go run ./src` is executed (the repo root)
const TEXT_PATH = "src/assets/random-text.txt"

type WordCount struct {
	Word  string
	Count int
}

// normalizeWord lowercases and strips punctuation: "Hello," -> "hello"
func normalizeWord(word string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPunct(r) {
			return -1 // returning a negative rune drops it
		}
		return unicode.ToLower(r)
	}, word)
}

// countWords counts every word of the text with a map
func countWords(reader io.Reader) (map[string]int, error) {
	counter := make(map[string]int)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanWords) // scan word by word instead of line by line

	for scanner.Scan() {
		if word := normalizeWord(scanner.Text()); word != "" {
			counter[word]++ // missing keys start at 0
		}
	}

	return counter, scanner.Err()
}

// sortByCount turns the map into a slice, most frequent first, ties alphabetically
func sortByCount(counter map[string]int) []WordCount {
	words := make([]WordCount, 0, len(counter))

	for word, count := range counter {
		words = append(words, WordCount{Word: word, Count: count})
	}

	slices.SortFunc(words, func(a, b WordCount) int {
		if byCount := cmp.Compare(b.Count, a.Count); byCount != 0 {
			return byCount
		}
		return cmp.Compare(a.Word, b.Word)
	})

	return words
}

func execCountWords() {
	file, err := os.Open(TEXT_PATH)
	if err != nil {
		fmt.Fprintln(os.Stderr, "An error occurred:", err)
		return
	}
	defer file.Close()

	counter, err := countWords(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "An error occurred:", err)
		return
	}

	for _, word := range sortByCount(counter) {
		fmt.Printf("%s: %d\n", word.Word, word.Count)
	}
}

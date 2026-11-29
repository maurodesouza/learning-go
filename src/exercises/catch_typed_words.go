package exercises

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// catchWords reads lines until an empty one (or end of input) and returns
// every word typed. Taking an io.Reader instead of os.Stdin makes it testable.
func catchWords(input io.Reader, output io.Writer) []string {
	var words []string
	scanner := bufio.NewScanner(input) // reads line by line by default

	for {
		fmt.Fprintln(output, "\nType words or press enter to finish")

		if !scanner.Scan() { // false on end of input (Ctrl+D) or error
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			break
		}

		newWords := strings.Fields(line) // splits on any amount of whitespace
		words = append(words, newWords...)

		fmt.Fprintf(output, "\nAdded %d words. Total words: %d\n", len(newWords), len(words))
	}

	return words
}

func execCatchTypedWords() {
	words := catchWords(os.Stdin, os.Stdout)

	fmt.Printf("\nYou typed %d words:\n\n", len(words))

	for _, word := range words {
		fmt.Println(word)
	}
}

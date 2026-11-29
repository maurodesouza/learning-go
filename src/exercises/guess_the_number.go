package exercises

import (
	"bufio"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

// compareGuess returns the hint for a guess: -1 too low, 1 too high, 0 found
func compareGuess(guess, secret int) int {
	switch {
	case guess < secret:
		return -1
	case guess > secret:
		return 1
	default:
		return 0
	}
}

// playGuess runs the game loop and returns how many valid tries it took
// (0 if the input ended before the number was found)
func playGuess(secret int, input io.Reader, output io.Writer) int {
	scanner := bufio.NewScanner(input)
	tries := 0

	fmt.Fprintln(output, "Guess the number\nIt is between 1 and 100!")

	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())

		number, err := strconv.Atoi(text)
		if err != nil {
			// The error is a value: print it and keep looping
			fmt.Fprintf(output, "It wasn't possible to parse '%s' to a number.\nErr: %v\nPlease, type a valid number.\n", text, err)
			continue
		}

		tries++

		switch compareGuess(number, secret) {
		case 0:
			fmt.Fprintf(output, "🎉🎉🎉 You found it! Total tries: %d\n", tries)
			return tries
		case 1:
			fmt.Fprintf(output, "Your last try was %d. Total tries: %d\nThe correct number is less than %d\n", number, tries, number)
		case -1:
			fmt.Fprintf(output, "Your last try was %d. Total tries: %d\nThe correct number is more than %d\n", number, tries, number)
		}
	}

	return 0
}

func execGuessTheNumber() {
	// math/rand/v2 is seeded automatically; IntN(100) gives 0..99
	secret := rand.IntN(100) + 1

	playGuess(secret, os.Stdin, os.Stdout)
}

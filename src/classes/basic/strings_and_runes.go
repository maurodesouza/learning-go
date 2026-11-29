package basic

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/maurodesouza/learning-go/src/utils"
)

// reverseString reverses by RUNE, not by byte. Reversing the bytes of a
// multi-byte character (like "ã") would produce invalid UTF-8.
func reverseString(text string) string {
	runes := []rune(text)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

// repeatJoin builds a string efficiently with strings.Builder.
// `s += x` in a loop creates a new string every time (strings are immutable).
func repeatJoin(word string, times int, separator string) string {
	var builder strings.Builder

	for i := range times {
		if i > 0 {
			builder.WriteString(separator)
		}
		builder.WriteString(word)
	}

	return builder.String()
}

func LessonStringsAndRunes() {
	utils.PrintHeader("STRINGS AND RUNES")

	/**
	 *  A string is an IMMUTABLE sequence of BYTES (usually UTF-8 text).
	 *  - byte = uint8: one byte
	 *  - rune = int32: one Unicode code point (a "character")
	 *
	 *  ASCII characters take 1 byte, others take 2 to 4 bytes in UTF-8.
	 *  So len(s) counts BYTES, not characters.
	 */

	utils.PrintSeparator()
	utils.PrintSubHeader("Bytes vs runes")

	{
		word := "São"

		fmt.Println("len (bytes):", len(word))                                 // 4: "ã" takes 2 bytes
		fmt.Println("runes:", utf8.RuneCountInString(word))                    // 3
		fmt.Println("word[1] is a byte:", word[1])                             // 195, half of "ã"
		fmt.Println("[]byte:", []byte(word))                                   // [83 195 163 111]
		fmt.Println("[]rune:", []rune(word))                                   // [83 227 111]
		fmt.Println("string(rune 227):", string(rune(227)))                    // "ã"
		fmt.Printf("%%c of 'G': %c, %%q of 'G': %q, %%U: %U\n", 'G', 'G', 'G') // formatting runes

		// word[0] = 's' // compile error: cannot assign to word[0] (strings are immutable)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("range over a string")

	// range decodes UTF-8: it yields the BYTE index and the RUNE

	{
		for index, r := range "Olá!" {
			fmt.Printf("byte index %d: %c\n", index, r) // notice the index jumps from 2 to 4
		}

		fmt.Println("reversed:", reverseString("São Paulo"))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Raw strings")

	{
		raw := `no \n escapes here, "quotes" are fine
and it can span lines`

		fmt.Println(raw)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("strings package")

	{
		text := "  Go is fun, Go is fast  "
		trimmed := strings.TrimSpace(text)

		fmt.Printf("TrimSpace: %q\n", trimmed)
		fmt.Println("Contains \"fun\":", strings.Contains(trimmed, "fun"))
		fmt.Println("HasPrefix \"Go\":", strings.HasPrefix(trimmed, "Go"))
		fmt.Println("Count \"Go\":", strings.Count(trimmed, "Go"))
		fmt.Println("Index \"fast\":", strings.Index(trimmed, "fast"))
		fmt.Println("ToUpper:", strings.ToUpper(trimmed))
		fmt.Println("ReplaceAll:", strings.ReplaceAll(trimmed, "Go", "Gopher"))
		fmt.Printf("Split: %q\n", strings.Split(trimmed, ", "))
		fmt.Printf("Fields: %q\n", strings.Fields(trimmed)) // splits on any whitespace
		fmt.Println("Join:", strings.Join([]string{"a", "b", "c"}, "-"))

		before, after, found := strings.Cut("key=value", "=")
		fmt.Println("Cut:", before, after, found)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("strconv: strings <-> numbers")

	// Go never converts implicitly: string(65) is "A" (a rune), not "65"!

	{
		n, err := strconv.Atoi("123")
		fmt.Println("Atoi:", n, err)

		_, err = strconv.Atoi("12a")
		fmt.Println("Atoi error:", err)

		fmt.Println("Itoa:", strconv.Itoa(456)+"!")

		f, _ := strconv.ParseFloat("3.14", 64)
		b, _ := strconv.ParseBool("true")
		fmt.Println("ParseFloat:", f, "ParseBool:", b)
		fmt.Println("FormatInt base 2:", strconv.FormatInt(10, 2))
		fmt.Println("Quote:", strconv.Quote("hi\n"))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("strings.Builder")

	{
		fmt.Println(repeatJoin("go", 3, ", "))

		// fmt.Sprintf is the other way to build strings, good for formatting
		fmt.Println(fmt.Sprintf("%s has %d letters", "gopher", len("gopher")))
	}
}

package basic

import (
	"fmt"
	"maps"
	"slices"

	"github.com/maurodesouza/learning-go/src/utils"
)

// countLetters counts each rune of a word. Reading a missing key returns the
// zero value (0 here), so `counter[r]++` works without checking first.
func countLetters(word string) map[rune]int {
	counter := make(map[rune]int)

	for _, r := range word {
		counter[r]++
	}

	return counter
}

// lookup uses the "comma ok" idiom to tell "missing" apart from "zero value"
func lookup(ages map[string]int, name string) (int, bool) {
	age, ok := ages[name]
	return age, ok
}

// sortedKeys returns the keys in order. Map iteration order is random,
// so sort the keys whenever the output order matters.
func sortedKeys(m map[string]int) []string {
	return slices.Sorted(maps.Keys(m))
}

func LessonMaps() {
	utils.PrintHeader("MAPS")

	// map[KeyType]ValueType is Go's hash map.
	// Keys must be comparable (==): numbers, strings, bools, pointers,
	// arrays and structs of comparable fields. Slices, maps and funcs can't be keys.

	utils.PrintSeparator()
	utils.PrintSubHeader("Creating")

	{
		ages := map[string]int{
			"alice": 30,
			"bob":   25, // trailing comma is required in multi-line literals
		}
		fmt.Println("literal:", ages, "len:", len(ages))

		scores := make(map[string]int) // empty and ready to use
		scores["carol"] = 10
		fmt.Println("make:", scores)

		var nilMap map[string]int // zero value is nil
		fmt.Println("nil map read:", nilMap["anything"], "len:", len(nilMap))
		// nilMap["x"] = 1 // runtime panic: assignment to entry in nil map
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Reading with comma ok")

	{
		ages := map[string]int{"alice": 30, "baby": 0}

		fmt.Println("ages[\"nobody\"]:", ages["nobody"]) // 0, but is it missing or zero?

		if age, ok := lookup(ages, "baby"); ok {
			fmt.Println("baby exists with age", age)
		}

		if _, ok := lookup(ages, "nobody"); !ok {
			fmt.Println("nobody is not in the map")
		}
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Updating and deleting")

	{
		stock := map[string]int{"apple": 5, "pear": 2}

		stock["apple"] += 10 // update
		stock["kiwi"] = 1    // insert
		delete(stock, "pear")
		delete(stock, "banana") // deleting a missing key is a no-op

		fmt.Println("stock:", stock)

		clear(stock) // removes every entry
		fmt.Println("after clear, len:", len(stock))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Iteration order")

	// The order of `range` over a map is intentionally randomized.
	// Never rely on it: run this a few times and the first loop may change.

	{
		ages := map[string]int{"carol": 35, "alice": 30, "bob": 25, "dave": 40}

		for name, age := range ages {
			fmt.Println("random order:", name, age)
		}

		for _, name := range sortedKeys(ages) {
			fmt.Println("sorted:", name, ages[name])
		}
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Maps are references")

	// Assigning a map or passing it to a function does NOT copy it:
	// both variables point to the same data. Use maps.Clone for a copy.

	{
		original := map[string]int{"a": 1}
		alias := original
		alias["b"] = 2

		fmt.Println("original sees the change:", original)

		cloned := maps.Clone(original)
		cloned["c"] = 3
		fmt.Println("original after changing the clone:", original)
		fmt.Println("equal:", maps.Equal(original, cloned))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Counting")

	{
		counter := countLetters("banana")
		fmt.Println("a:", counter['a'], "n:", counter['n'], "b:", counter['b'])
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Set with map[T]struct{}")

	// Go has no set type. map[T]struct{} is the idiom: struct{} takes no memory.

	{
		seen := map[string]struct{}{}

		for _, word := range []string{"go", "is", "go", "fun"} {
			seen[word] = struct{}{}
		}

		_, hasGo := seen["go"]
		fmt.Println("unique words:", len(seen), "has go:", hasGo)
	}
}

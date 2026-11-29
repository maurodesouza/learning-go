package basic

import (
	"fmt"
	"strconv"

	"github.com/maurodesouza/learning-go/src/utils"
)

// classifyNumber uses a switch with no condition (same as `switch true`).
// Each case is a boolean expression, evaluated top to bottom, and the first
// true one wins. It's the idiomatic way to write a long if/else-if chain.
func classifyNumber(n int) string {
	switch {
	case n < 0:
		return "negative"
	case n == 0:
		return "zero"
	case n%2 == 0:
		return "even"
	default:
		return "odd"
	}
}

// weekdayKind shows a switch with a value and several values per case
func weekdayKind(day string) string {
	switch day {
	case "saturday", "sunday": // a case can match many values, separated by comma
		return "weekend"
	case "monday", "tuesday", "wednesday", "thursday", "friday":
		return "weekday"
	default:
		return "unknown"
	}
}

// fallthroughLevels collects the levels reached from `start` downwards.
// `fallthrough` jumps into the NEXT case body without checking its condition.
func fallthroughLevels(start int) []string {
	levels := []string{}

	switch start {
	case 3:
		levels = append(levels, "three")
		fallthrough
	case 2:
		levels = append(levels, "two")
		fallthrough
	case 1:
		levels = append(levels, "one")
	}

	return levels
}

// parseOrZero uses an if with an init statement: `if init; condition {}`
// The variables declared in the init only live inside the if/else blocks.
func parseOrZero(text string) int {
	if value, err := strconv.Atoi(text); err == nil {
		return value
	} else {
		// value and err are visible here too
		_ = value
		return 0
	}

	// println(value) // compile error: undefined: value (it's out of scope)
}

func LessonFlowControl() {
	utils.PrintHeader("FLOW CONTROL")
	utils.PrintSeparator()
	utils.PrintSubHeader("if / else")

	// No parentheses around the condition, braces are ALWAYS required
	// The condition must be a bool: `if 1 {}` doesn't compile (no truthy/falsy)

	{
		age := 20

		if age >= 18 {
			fmt.Println("adult")
		} else if age >= 13 {
			fmt.Println("teenager")
		} else {
			fmt.Println("child")
		}

		// if age { } // compile error: non-boolean condition in if statement
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("if with init statement")

	// Very common with functions that return (value, error) or (value, ok)

	{
		if n, err := strconv.Atoi("42"); err == nil {
			fmt.Println("parsed:", n)
		}

		fmt.Println("parseOrZero(\"10\"):", parseOrZero("10"))
		fmt.Println("parseOrZero(\"abc\"):", parseOrZero("abc"))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("switch")

	// Unlike C/JS, Go does NOT fall through by default:
	// only the matching case runs, no `break` needed

	{
		fmt.Println("saturday is a", weekdayKind("saturday"))
		fmt.Println("monday is a", weekdayKind("monday"))
		fmt.Println("funday is", weekdayKind("funday"))

		// switch also accepts an init statement
		switch length := len("gopher"); {
		case length > 5:
			fmt.Println("long word:", length)
		default:
			fmt.Println("short word:", length)
		}
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("switch with no condition")

	{
		for _, n := range []int{-3, 0, 4, 7} {
			fmt.Println(n, "is", classifyNumber(n))
		}
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("fallthrough")

	// `fallthrough` must be the last statement of a case and can't be used in
	// the last case. Use it rarely: it's usually clearer to list values.

	{
		fmt.Println("from 3:", fallthroughLevels(3))
		fmt.Println("from 2:", fallthroughLevels(2))
		fmt.Println("from 1:", fallthroughLevels(1))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("break and continue with labels")

	// A plain `break` inside a switch only leaves the switch.
	// To leave an outer loop, give it a label.

	{
	outer:
		for i := range 3 {
			for j := range 3 {
				if j == 1 {
					continue outer // skip to the next i
				}
				if i == 2 {
					break outer // leave both loops
				}
				fmt.Println("i:", i, "j:", j)
			}
		}
	}
}

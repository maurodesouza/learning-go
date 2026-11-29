package main

import (
	"fmt"

	"github.com/maurodesouza/learning-go/src/classes/basic"
	"github.com/maurodesouza/learning-go/src/classes/goroutines"
)

const CURRENT_CLASS = "generics"

func init() {
	fmt.Println("initializing package")
}

func main() {
	switch CURRENT_CLASS {
	case "loops":
		basic.LessonLoops()
	case "variables_and_mutability":
		basic.LessonVariablesAndMutability()
	case "funcs":
		basic.LessonFuncs()
	case "wait_group":
		goroutines.LessonWaitGroup()
	case "flow_control":
		basic.LessonFlowControl()
	case "arrays":
		basic.LessonArrays()
	case "slices":
		basic.LessonSlices()
	case "maps":
		basic.LessonMaps()
	case "strings_and_runes":
		basic.LessonStringsAndRunes()
	case "structs":
		basic.LessonStructs()
	case "pointers":
		basic.LessonPointers()
	case "methods":
		basic.LessonMethods()
	case "packages":
		basic.LessonPackages()
	case "generics":
		basic.LessonGenerics()
	}
}

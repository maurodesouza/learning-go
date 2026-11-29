package main

import (
	"fmt"

	"github.com/maurodesouza/learning-go/src/classes/basic"
	errorslesson "github.com/maurodesouza/learning-go/src/classes/errors"
	"github.com/maurodesouza/learning-go/src/classes/goroutines"
	"github.com/maurodesouza/learning-go/src/classes/interfaces"
	"github.com/maurodesouza/learning-go/src/exercises"
)

const CURRENT_CLASS = "exercises" // any value that isn't a class runs the exercises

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
	case "interfaces":
		interfaces.LessonInterfaces()
	case "embedding":
		interfaces.LessonEmbedding()
	case "type_assertions":
		interfaces.LessonTypeAssertions()
	case "errors":
		errorslesson.LessonErrors()
	case "wrapping":
		errorslesson.LessonWrapping()
	case "panic_and_recover":
		errorslesson.LessonPanicAndRecover()
	case "channels":
		goroutines.LessonChannels()
	case "buffered_channels":
		goroutines.LessonBufferedChannels()
	case "select":
		goroutines.LessonSelect()
	case "mutex":
		goroutines.LessonMutex()
	case "rw_mutex":
		goroutines.LessonRWMutex()
	case "once_and_atomic":
		goroutines.LessonOnceAndAtomic()
	case "cond":
		goroutines.LessonCond()
	case "context":
		goroutines.LessonContext()
	case "worker_pool":
		goroutines.LessonWorkerPool()
	default:
		exercises.Exec()
	}
}

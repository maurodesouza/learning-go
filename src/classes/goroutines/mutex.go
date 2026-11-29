package goroutines

import (
	"fmt"
	"sync"

	"github.com/maurodesouza/learning-go/src/utils"
)

// unsafeCount has a DATA RACE: many goroutines read and write `count`
// at the same time. `count++` is read + add + write, and goroutines overwrite
// each other's updates, so the result is usually LESS than expected.
//
// Run `go run -race ./src` or `go test -race ./...` and the race detector
// reports it. (The detector needs cgo, i.e. a C compiler installed.)
func unsafeCount(goroutines, increments int) int {
	var waitGroup sync.WaitGroup
	count := 0

	for range goroutines {
		waitGroup.Go(func() {
			for range increments {
				count++ // RACE: unsynchronized read-modify-write
			}
		})
	}

	waitGroup.Wait()

	return count
}

// SafeCounter guards its data with a mutex. Keep the mutex next to the data
// it protects, and never copy a struct holding a mutex (pass a pointer).
type SafeCounter struct {
	mutex  sync.Mutex
	counts map[string]int
}

func NewSafeCounter() *SafeCounter {
	return &SafeCounter{counts: make(map[string]int)}
}

func (c *SafeCounter) Increment(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock() // defer guarantees the unlock, even on panic or early return

	c.counts[key]++
}

func (c *SafeCounter) Value(key string) int {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.counts[key]
}

// safeCount is unsafeCount fixed with a sync.Mutex
func safeCount(goroutines, increments int) int {
	var waitGroup sync.WaitGroup
	var mutex sync.Mutex
	count := 0

	for range goroutines {
		waitGroup.Go(func() {
			for range increments {
				mutex.Lock() // only one goroutine at a time past this line
				count++
				mutex.Unlock()
			}
		})
	}

	waitGroup.Wait()

	return count
}

func LessonMutex() {
	utils.PrintHeader("MUTEX")
	utils.PrintSeparator()
	utils.PrintSubHeader("Data race")

	{
		// Expected 100000, but the race usually loses updates
		fmt.Println("unsafe count (expected 100000):", unsafeCount(100, 1000))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("sync.Mutex")

	// Lock() blocks until the mutex is free, Unlock() releases it.
	// The code between them is the CRITICAL SECTION: keep it small.
	// Unlike Rust, Go's mutex doesn't wrap the data: it's on you to lock
	// every time you touch it (the race detector helps).

	{
		fmt.Println("safe count (expected 100000):", safeCount(100, 1000))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Mutex inside a struct")

	{
		counter := NewSafeCounter()
		var waitGroup sync.WaitGroup

		for range 50 {
			waitGroup.Go(func() {
				counter.Increment("visits")
			})
		}

		waitGroup.Wait()
		fmt.Println("visits:", counter.Value("visits"))

		// Locking a mutex you already hold in the same goroutine deadlocks:
		// Go mutexes are NOT reentrant.
	}
}

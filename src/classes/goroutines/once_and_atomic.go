package goroutines

import (
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/maurodesouza/learning-go/src/utils"
)

// Config is loaded lazily, exactly once, no matter how many goroutines ask
type Config struct {
	once  sync.Once
	loads atomic.Int32 // counts how many times load really ran
	value string
}

func (c *Config) Get() string {
	// Do runs the function only the FIRST time; every other call waits for
	// that first call to finish, then returns immediately.
	c.once.Do(func() {
		c.loads.Add(1)
		c.value = "loaded config"
	})

	return c.value
}

// atomicCount fixes the data race of the mutex lesson without a mutex:
// atomic operations are indivisible CPU instructions.
func atomicCount(goroutines, increments int) int64 {
	var count atomic.Int64 // typed atomics (Go 1.19+): the zero value is ready to use
	var waitGroup sync.WaitGroup

	for range goroutines {
		waitGroup.Go(func() {
			for range increments {
				count.Add(1)
			}
		})
	}

	waitGroup.Wait()

	return count.Load()
}

// claimOnce shows CompareAndSwap: only one goroutine can flip false -> true
func claimOnce(goroutines int) int {
	var claimed atomic.Bool
	var winners atomic.Int32
	var waitGroup sync.WaitGroup

	for range goroutines {
		waitGroup.Go(func() {
			if claimed.CompareAndSwap(false, true) {
				winners.Add(1)
			}
		})
	}

	waitGroup.Wait()

	return int(winners.Load())
}

func LessonOnceAndAtomic() {
	utils.PrintHeader("ONCE AND ATOMIC")
	utils.PrintSeparator()
	utils.PrintSubHeader("sync.Once")

	{
		config := &Config{}
		var waitGroup sync.WaitGroup

		for range 10 {
			waitGroup.Go(func() {
				config.Get()
			})
		}

		waitGroup.Wait()
		fmt.Println("value:", config.Get(), "| times loaded:", config.loads.Load())

		// sync.OnceValue (Go 1.21+) wraps a function and caches its result
		getAnswer := sync.OnceValue(func() int {
			fmt.Println("computing the answer...") // prints once
			return 42
		})
		fmt.Println("answer:", getAnswer(), getAnswer())
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("sync/atomic typed values")

	// atomic.Int32, Int64, Uint64, Bool, Pointer[T], Value...
	// Load, Store, Add, Swap, CompareAndSwap
	// Great for counters and flags. For anything bigger than one value, use a mutex.

	{
		fmt.Println("atomic count (expected 100000):", atomicCount(100, 1000))

		var flag atomic.Bool
		flag.Store(true)
		fmt.Println("flag:", flag.Load())

		var total atomic.Int64
		old := total.Swap(10) // sets the new value and returns the old one
		fmt.Println("swap returned:", old, "now:", total.Load())
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("CompareAndSwap")

	{
		fmt.Println("winners out of 20 goroutines:", claimOnce(20))
	}
}

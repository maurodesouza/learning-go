package goroutines

import (
	"fmt"
	"sync"
	"time"

	"github.com/maurodesouza/learning-go/src/utils"
)

// Cache is read way more often than written: a perfect fit for sync.RWMutex.
// - RLock/RUnlock: MANY readers can hold the lock at the same time
// - Lock/Unlock:   ONE writer, and it waits until every reader leaves
type Cache struct {
	mutex sync.RWMutex
	data  map[string]string
}

func NewCache() *Cache {
	return &Cache{data: make(map[string]string)}
}

func (c *Cache) Get(key string) (string, bool) {
	c.mutex.RLock() // shared lock: other readers aren't blocked
	defer c.mutex.RUnlock()

	value, ok := c.data[key]
	return value, ok
}

func (c *Cache) Set(key, value string) {
	c.mutex.Lock() // exclusive lock: blocks readers and writers
	defer c.mutex.Unlock()

	c.data[key] = value
}

func (c *Cache) Len() int {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return len(c.data)
}

// concurrentReaders measures how many readers held the read lock together
func concurrentReaders(readers int) int {
	var lock sync.RWMutex
	var counter sync.Mutex
	var waitGroup sync.WaitGroup
	inside, maxInside := 0, 0

	for range readers {
		waitGroup.Go(func() {
			lock.RLock()
			defer lock.RUnlock()

			counter.Lock()
			inside++
			maxInside = max(maxInside, inside)
			counter.Unlock()

			time.Sleep(20 * time.Millisecond) // readers overlap while sleeping

			counter.Lock()
			inside--
			counter.Unlock()
		})
	}

	waitGroup.Wait()

	return maxInside
}

func LessonRWMutex() {
	utils.PrintHeader("RW MUTEX")
	utils.PrintSeparator()
	utils.PrintSubHeader("Many readers, one writer")

	{
		cache := NewCache()
		var waitGroup sync.WaitGroup

		// 1 writer
		waitGroup.Go(func() {
			for i := range 5 {
				cache.Set(fmt.Sprint("key", i), fmt.Sprint("value", i))
			}
		})

		// many readers
		for range 10 {
			waitGroup.Go(func() {
				for range 100 {
					cache.Get("key0")
				}
			})
		}

		waitGroup.Wait()

		value, ok := cache.Get("key4")
		fmt.Println("cache size:", cache.Len(), "key4:", value, ok)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Readers run together")

	{
		fmt.Println("max readers holding RLock at once:", concurrentReaders(5))
	}

	// Mutex or RWMutex? RWMutex has more overhead per lock. Only reach for it
	// when reads clearly dominate AND the critical section isn't tiny.
	// Never upgrade: calling Lock while holding RLock deadlocks.
}

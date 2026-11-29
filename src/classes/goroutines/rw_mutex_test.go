package goroutines

import (
	"fmt"
	"sync"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestRWMutex(t *testing.T) {
	cache := NewCache()
	var waitGroup sync.WaitGroup

	for i := range 20 {
		waitGroup.Go(func() { cache.Set(fmt.Sprint(i), "v") })
		waitGroup.Go(func() { cache.Get(fmt.Sprint(i)) })
	}

	waitGroup.Wait()
	utils.AssertEqual(t, 20, cache.Len())

	value, ok := cache.Get("3")
	utils.AssertEqual(t, "v", value)
	utils.Assert(t, ok, "key 3 should exist")

	_, ok = cache.Get("missing")
	utils.Assert(t, !ok, "missing key should not exist")

	utils.Assert(t, concurrentReaders(5) > 1, "readers should hold the read lock together")
}

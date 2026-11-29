package goroutines

import (
	"sync"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

// unsafeCount is not tested on purpose: it races, and its result isn't
// deterministic (and `go test -race` would flag it).

func TestMutex(t *testing.T) {
	utils.AssertEqual(t, 100000, safeCount(100, 1000))

	counter := NewSafeCounter()
	var waitGroup sync.WaitGroup

	for range 50 {
		waitGroup.Go(func() { counter.Increment("visits") })
	}

	waitGroup.Wait()
	utils.AssertEqual(t, 50, counter.Value("visits"))
	utils.AssertEqual(t, 0, counter.Value("missing"))
}

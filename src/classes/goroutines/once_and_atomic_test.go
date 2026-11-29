package goroutines

import (
	"sync"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestOnceAndAtomic(t *testing.T) {
	config := &Config{}
	var waitGroup sync.WaitGroup

	for range 20 {
		waitGroup.Go(func() { config.Get() })
	}

	waitGroup.Wait()
	utils.AssertEqual(t, "loaded config", config.Get())
	utils.AssertEqual(t, int32(1), config.loads.Load())

	utils.AssertEqual(t, int64(100000), atomicCount(100, 1000))
	utils.AssertEqual(t, 1, claimOnce(20))
}

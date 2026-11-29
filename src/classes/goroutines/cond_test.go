package goroutines

import (
	"slices"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestCond(t *testing.T) {
	queue := NewQueue()
	results := make(chan int)

	go func() {
		for range 3 {
			results <- queue.Take()
		}
		close(results)
	}()

	for i := 1; i <= 3; i++ {
		queue.Put(i)
	}

	var taken []int
	for item := range results {
		taken = append(taken, item)
	}

	utils.Assert(t, slices.Equal(taken, []int{1, 2, 3}), "items should be taken in FIFO order")
	utils.AssertEqual(t, 5, startGate(5))
}

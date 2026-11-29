package goroutines

import (
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestBufferedChannels(t *testing.T) {
	queue := make(chan int, 2)
	queue <- 1
	queue <- 2
	utils.AssertEqual(t, 2, len(queue))
	utils.AssertEqual(t, 2, cap(queue))
	utils.AssertEqual(t, 1, <-queue) // FIFO

	jobs := make(chan int, 5)
	go produce(jobs, 100)
	utils.AssertEqual(t, 5050, consumeAll(jobs, 4))

	empty := make(chan int, 1)
	go produce(empty, 0)
	utils.AssertEqual(t, 0, consumeAll(empty, 2))
}

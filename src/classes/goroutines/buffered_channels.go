package goroutines

import (
	"fmt"
	"sync"
	"time"

	"github.com/maurodesouza/learning-go/src/utils"
)

// produce sends `count` jobs into a buffered queue and closes it
func produce(queue chan<- int, count int) {
	defer close(queue)

	for i := 1; i <= count; i++ {
		queue <- i // only blocks when the buffer is FULL
	}
}

// consumeAll runs `consumers` goroutines that sum the queue.
// The result is deterministic even though the order of work isn't.
func consumeAll(queue <-chan int, consumers int) int {
	var mutex sync.Mutex
	var waitGroup sync.WaitGroup
	total := 0

	for range consumers {
		waitGroup.Go(func() { // Go 1.25+: Add(1) + go + defer Done() in one call
			for job := range queue {
				mutex.Lock()
				total += job
				mutex.Unlock()
			}
		})
	}

	waitGroup.Wait()

	return total
}

func LessonBufferedChannels() {
	utils.PrintHeader("BUFFERED CHANNELS")

	// make(chan T, capacity) creates a channel with a BUFFER (a queue).
	// - send blocks only when the buffer is full
	// - receive blocks only when the buffer is empty
	// Senders and receivers don't need to meet anymore: it decouples them.

	utils.PrintSeparator()
	utils.PrintSubHeader("Capacity, len and cap")

	{
		queue := make(chan string, 3)

		queue <- "a" // doesn't block: there's room in the buffer
		queue <- "b"
		fmt.Println("len:", len(queue), "cap:", cap(queue)) // 2 3

		fmt.Println("received:", <-queue) // FIFO: "a" first
		fmt.Println("len after receive:", len(queue))

		queue <- "c"
		queue <- "d"
		fmt.Println("full:", len(queue) == cap(queue))
		// queue <- "e" // would block forever here: the buffer is full and nobody receives

		close(queue)

		for item := range queue { // a closed channel still delivers what's buffered
			fmt.Println("drained:", item)
		}
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Producer / consumer")

	{
		queue := make(chan int, 5)

		go produce(queue, 100)

		fmt.Println("sum of 1..100 by 4 consumers:", consumeAll(queue, 4))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Buffered channel as a semaphore")

	// A channel with capacity N limits how many goroutines run at once

	{
		semaphore := make(chan struct{}, 2) // at most 2 at a time
		var waitGroup sync.WaitGroup
		var mutex sync.Mutex
		running, maxRunning := 0, 0

		for range 6 {
			waitGroup.Go(func() {
				semaphore <- struct{}{}        // acquire (blocks when 2 are running)
				defer func() { <-semaphore }() // release

				mutex.Lock()
				running++
				maxRunning = max(maxRunning, running)
				mutex.Unlock()

				time.Sleep(20 * time.Millisecond) // pretend to work

				mutex.Lock()
				running--
				mutex.Unlock()
			})
		}

		waitGroup.Wait()
		fmt.Println("max goroutines running at once:", maxRunning) // never more than 2
	}
}

package goroutines

import (
	"fmt"
	"sync"
	"time"

	"github.com/maurodesouza/learning-go/src/utils"
)

// Queue blocks consumers while it's empty, using sync.Cond.
// A Cond is always paired with a Locker (usually a Mutex) that protects
// the condition being waited on (here: len(items) > 0).
type Queue struct {
	mutex sync.Mutex
	cond  *sync.Cond
	items []int
}

func NewQueue() *Queue {
	queue := &Queue{}
	queue.cond = sync.NewCond(&queue.mutex)
	return queue
}

func (q *Queue) Put(item int) {
	q.mutex.Lock()
	q.items = append(q.items, item)
	q.mutex.Unlock()

	q.cond.Signal() // wake up ONE waiting goroutine
}

func (q *Queue) Take() int {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	// ALWAYS wait in a loop: when Wait returns, another goroutine may have
	// already taken the item (or the wake up was spurious).
	for len(q.items) == 0 {
		q.cond.Wait() // atomically unlocks, sleeps, and locks again on wake up
	}

	item := q.items[0]
	q.items = q.items[1:]

	return item
}

// startGate makes every runner wait for a single "go!" signal with Broadcast
func startGate(runners int) int {
	var mutex sync.Mutex
	cond := sync.NewCond(&mutex)
	started := false
	var ready, ran sync.WaitGroup
	var count int

	for range runners {
		ready.Add(1)
		ran.Go(func() {
			mutex.Lock()
			ready.Done()
			for !started {
				cond.Wait()
			}
			count++ // still holding the lock here
			mutex.Unlock()
		})
	}

	ready.Wait() // every runner is now waiting (or about to wait) on the cond

	mutex.Lock()
	started = true
	mutex.Unlock()
	cond.Broadcast() // wake up ALL waiting goroutines

	ran.Wait()

	return count
}

func LessonCond() {
	utils.PrintHeader("COND")

	// sync.Cond lets goroutines SLEEP until some condition becomes true,
	// instead of spinning in a loop checking it. Go's version of Rust's Condvar.
	// - Wait():      unlock + sleep + relock (call it with the lock held)
	// - Signal():    wake one waiter
	// - Broadcast(): wake every waiter
	//
	// In most Go code a channel is simpler. Cond shines when many goroutines
	// wait on a shared state that changes many times.

	utils.PrintSeparator()
	utils.PrintSubHeader("Signal: blocking queue")

	{
		queue := NewQueue()
		results := make(chan int)

		go func() {
			for range 3 {
				results <- queue.Take() // blocks while the queue is empty
			}
			close(results)
		}()

		for i := 1; i <= 3; i++ {
			time.Sleep(10 * time.Millisecond)
			fmt.Println("put", i)
			queue.Put(i)
		}

		for item := range results {
			fmt.Println("took", item)
		}
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Broadcast: start gate")

	{
		fmt.Println("runners started after broadcast:", startGate(5))
	}
}

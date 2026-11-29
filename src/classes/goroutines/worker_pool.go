package goroutines

import (
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/maurodesouza/learning-go/src/utils"
)

type Job struct {
	ID     int
	Number int
}

type Result struct {
	JobID    int
	WorkerID int
	Square   int
}

// worker takes jobs until the jobs channel is closed
func worker(id int, jobs <-chan Job, results chan<- Result) {
	for job := range jobs {
		time.Sleep(5 * time.Millisecond) // pretend the job is slow
		results <- Result{JobID: job.ID, WorkerID: id, Square: job.Number * job.Number}
	}
}

// runPool puts everything together:
//  1. a jobs channel feeds N workers (fan-out)
//  2. the workers write into one results channel (fan-in)
//  3. a WaitGroup tells us when every worker is done, so results can be closed
func runPool(workers int, numbers []int) []Result {
	jobs := make(chan Job, len(numbers))
	results := make(chan Result, len(numbers))

	var waitGroup sync.WaitGroup

	for id := 1; id <= workers; id++ {
		waitGroup.Go(func() { // Go 1.25+: replaces Add(1) + go func() { defer Done() }()
			worker(id, jobs, results)
		})
	}

	for i, number := range numbers {
		jobs <- Job{ID: i + 1, Number: number}
	}
	close(jobs) // no more jobs: workers leave their range loop when it's drained

	// Close results only after EVERY worker returned, in its own goroutine,
	// so this function can start reading results right away.
	go func() {
		waitGroup.Wait()
		close(results)
	}()

	var collected []Result
	for result := range results {
		collected = append(collected, result)
	}

	// Results arrive in completion order, not job order: sort them back
	slices.SortFunc(collected, func(a, b Result) int { return a.JobID - b.JobID })

	return collected
}

func LessonWorkerPool() {
	utils.PrintHeader("WORKER POOL")

	// A worker pool limits concurrency to a fixed number of goroutines that
	// pull work from a shared channel. It's the Go answer to "process N items
	// using at most M goroutines".

	utils.PrintSeparator()
	utils.PrintSubHeader("3 workers, 9 jobs")

	{
		start := time.Now()
		results := runPool(3, []int{1, 2, 3, 4, 5, 6, 7, 8, 9})

		for _, result := range results {
			fmt.Printf("job %d -> %d (worker %d)\n", result.JobID, result.Square, result.WorkerID)
		}

		// 9 jobs of ~5ms on 3 workers take ~15ms instead of ~45ms
		fmt.Println("took less than 45ms:", time.Since(start) < 45*time.Millisecond)
	}
}

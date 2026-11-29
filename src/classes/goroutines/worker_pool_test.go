package goroutines

import (
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestWorkerPool(t *testing.T) {
	results := runPool(3, []int{1, 2, 3, 4, 5})

	utils.AssertEqual(t, 5, len(results))

	workersUsed := map[int]bool{}

	for i, result := range results {
		utils.AssertEqual(t, i+1, result.JobID) // sorted back to job order
		utils.AssertEqual(t, (i+1)*(i+1), result.Square)
		utils.Assert(t, result.WorkerID >= 1 && result.WorkerID <= 3, "worker id must be within the pool")
		workersUsed[result.WorkerID] = true
	}

	utils.Assert(t, len(workersUsed) >= 1, "at least one worker did the work")
	utils.AssertEqual(t, 0, len(runPool(2, nil)))
}

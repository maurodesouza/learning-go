package goroutines

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	results := make(chan int)
	go countUntilCancelled(ctx, results)

	utils.AssertEqual(t, 1, <-results)
	utils.AssertEqual(t, 2, <-results)
	cancel()

	for range results { // the producer closes the channel after cancellation
	}
	utils.Assert(t, errors.Is(ctx.Err(), context.Canceled), "ctx should be cancelled")

	timeoutCtx, timeoutCancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer timeoutCancel()

	utils.Assert(t, slowOperation(timeoutCtx, time.Millisecond) == nil, "fast operation finishes in time")
	utils.Assert(t, errors.Is(slowOperation(timeoutCtx, time.Second), context.DeadlineExceeded), "slow operation hits the deadline")

	utils.AssertEqual(t, 3, cancelChildren(3))

	valueCtx := context.WithValue(context.Background(), requestIDKey{}, "req-1")
	utils.AssertEqual(t, "req-1", requestID(valueCtx))
	utils.AssertEqual(t, "unknown", requestID(context.Background()))
}

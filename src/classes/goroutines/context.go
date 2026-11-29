package goroutines

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/maurodesouza/learning-go/src/utils"
)

// countUntilCancelled works until the context is cancelled.
// ctx.Done() is a channel that is CLOSED when the context is cancelled or
// times out, so it fits right into a select.
func countUntilCancelled(ctx context.Context, results chan<- int) {
	defer close(results)

	for i := 1; ; i++ {
		select {
		case <-ctx.Done():
			return // stop: someone cancelled us
		case results <- i:
			time.Sleep(5 * time.Millisecond)
		}
	}
}

// slowOperation respects the caller's deadline: it returns ctx.Err() when
// the context ends first (context.DeadlineExceeded or context.Canceled)
func slowOperation(ctx context.Context, duration time.Duration) error {
	select {
	case <-time.After(duration):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type requestIDKey struct{} // unexported key type avoids collisions between packages

// requestID reads a request-scoped value. Use context values only for data
// that crosses API boundaries (request IDs, auth), never for optional params.
func requestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		return id
	}

	return "unknown"
}

// cancelChildren shows that cancelling a parent cancels every child context
func cancelChildren(children int) int {
	parent, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{}, children)

	for range children {
		child, childCancel := context.WithCancel(parent)

		go func() {
			defer childCancel()
			<-child.Done() // waits for the PARENT to be cancelled
			stopped <- struct{}{}
		}()
	}

	cancel()

	for range children {
		<-stopped
	}

	return children
}

func LessonContext() {
	utils.PrintHeader("CONTEXT")

	/**
	 *  context.Context carries CANCELLATION, DEADLINES and request-scoped values
	 *  across goroutines and API calls. Conventions:
	 *  - it's the FIRST parameter, called ctx: func Do(ctx context.Context, ...)
	 *  - never store it in a struct, pass it along
	 *  - context.Background() is the root; context.TODO() when unsure
	 *  - every WithCancel/WithTimeout returns a cancel func: ALWAYS call it
	 *    (defer cancel()) to release resources
	 */

	utils.PrintSeparator()
	utils.PrintSubHeader("WithCancel")

	{
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel() // safe to call more than once
		results := make(chan int)

		go countUntilCancelled(ctx, results)

		for n := range results {
			fmt.Println("count:", n)

			if n == 3 {
				cancel() // tell the goroutine to stop
				break
			}
		}

		fmt.Println("ctx.Err() after cancel:", ctx.Err())
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("WithTimeout")

	{
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()

		fmt.Println("fast operation:", slowOperation(ctx, 5*time.Millisecond))

		err := slowOperation(ctx, time.Second)
		fmt.Println("slow operation:", err)
		fmt.Println("is DeadlineExceeded:", errors.Is(err, context.DeadlineExceeded))

		// WithDeadline is the same, but with an absolute time.Time
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Propagation to children")

	// Contexts form a tree: cancelling a parent cancels all its children,
	// but cancelling a child doesn't affect the parent.

	{
		fmt.Println("children stopped by the parent:", cancelChildren(3))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("WithValue")

	{
		ctx := context.WithValue(context.Background(), requestIDKey{}, "req-42")
		fmt.Println("request id:", requestID(ctx))
		fmt.Println("without value:", requestID(context.Background()))
	}
}

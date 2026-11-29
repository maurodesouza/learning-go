package goroutines

import (
	"fmt"

	"github.com/maurodesouza/learning-go/src/utils"
)

// "Don't communicate by sharing memory; share memory by communicating."
// A channel is a typed pipe: one goroutine sends, another receives.

// generate is a PRODUCER. It returns a receive-only channel (<-chan int),
// sends the numbers from a goroutine and closes the channel when done.
func generate(numbers ...int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out) // only the SENDER closes, and only once

		for _, n := range numbers {
			out <- n // blocks until someone receives
		}
	}()

	return out
}

// square is a pipeline STAGE: it reads from one channel and writes to another.
// Directional types document (and enforce) who sends and who receives.
func square(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for n := range in { // range ends when `in` is closed
			out <- n * n
		}
	}()

	return out
}

// collect drains a channel into a slice
func collect(in <-chan int) []int {
	var result []int

	for n := range in {
		result = append(result, n)
	}

	return result
}

// sendGreeting only sends: receiving from `out` here wouldn't compile
func sendGreeting(out chan<- string, name string) {
	out <- "hello, " + name
	// <-out // compile error: invalid operation: cannot receive from send-only channel
}

func LessonChannels() {
	utils.PrintHeader("CHANNELS")
	utils.PrintSeparator()
	utils.PrintSubHeader("Unbuffered channel")

	// make(chan T) creates an UNBUFFERED channel: a send blocks until a
	// receiver is ready, and a receive blocks until a sender is ready.
	// The two goroutines meet ("synchronize") at that point.

	{
		messages := make(chan string)

		go sendGreeting(messages, "gopher")

		message := <-messages // blocks until the goroutine sends
		fmt.Println("received:", message)

		// Sending with nobody receiving blocks forever. In main, Go detects it:
		// messages <- "lost" // fatal error: all goroutines are asleep - deadlock!
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Channel as a done signal")

	{
		done := make(chan struct{}) // struct{} carries no data, just the event

		go func() {
			fmt.Println("working in a goroutine...")
			close(done) // closing wakes up every receiver
		}()

		<-done
		fmt.Println("goroutine finished")
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("close and range")

	{
		for n := range generate(1, 2, 3) {
			fmt.Println("generated:", n)
		}

		// Receiving from a closed channel returns the zero value immediately.
		// The comma-ok form tells you if the channel is closed.
		closed := generate()
		value, ok := <-closed
		fmt.Println("from closed channel:", value, "ok:", ok)

		// Sending to a closed channel panics: send on closed channel
		// Closing a closed channel panics too
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Pipeline with directional channels")

	{
		fmt.Println("squares:", collect(square(generate(1, 2, 3, 4))))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("nil channel")

	// The zero value of a channel is nil. Sending or receiving on a nil
	// channel blocks FOREVER (useful in select to disable a case).

	{
		var nilChannel chan int
		fmt.Println("nil channel:", nilChannel == nil)
	}
}

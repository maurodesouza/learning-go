package goroutines

import (
	"fmt"
	"time"

	"github.com/maurodesouza/learning-go/src/utils"
)

// tryReceive uses select with `default`: if no case is ready, default runs
// immediately, so the receive never blocks.
func tryReceive(channel <-chan string) (string, bool) {
	select {
	case message := <-channel:
		return message, true
	default:
		return "", false
	}
}

// trySend is the non-blocking send version
func trySend(channel chan<- string, message string) bool {
	select {
	case channel <- message:
		return true
	default:
		return false // buffer full or nobody receiving
	}
}

// fetchWithTimeout waits for the result OR the timeout, whichever comes first
func fetchWithTimeout(delay, timeout time.Duration) (string, error) {
	result := make(chan string, 1) // buffered: the goroutine never gets stuck if we give up

	go func() {
		time.Sleep(delay) // pretend to do slow work
		result <- "data"
	}()

	select {
	case data := <-result:
		return data, nil
	case <-time.After(timeout): // time.After returns a channel that receives after the duration
		return "", fmt.Errorf("timed out after %v", timeout)
	}
}

// merge reads from two channels until BOTH are closed.
// Setting a closed channel to nil disables its case (a nil channel never is ready).
func merge(first, second <-chan int) []int {
	var result []int

	for first != nil || second != nil {
		select {
		case n, ok := <-first:
			if !ok {
				first = nil
				continue
			}
			result = append(result, n)
		case n, ok := <-second:
			if !ok {
				second = nil
				continue
			}
			result = append(result, n)
		}
	}

	return result
}

func LessonSelect() {
	utils.PrintHeader("SELECT")

	// select waits on many channel operations at once and runs the FIRST one
	// that is ready. If several are ready, it picks one at RANDOM.
	// An empty `select {}` blocks forever.

	utils.PrintSeparator()
	utils.PrintSubHeader("Waiting on many channels")

	{
		fast := make(chan string)
		slow := make(chan string)

		go func() { time.Sleep(10 * time.Millisecond); fast <- "fast" }()
		go func() { time.Sleep(50 * time.Millisecond); slow <- "slow" }()

		for range 2 {
			select {
			case message := <-fast:
				fmt.Println("received", message)
			case message := <-slow:
				fmt.Println("received", message)
			}
		}
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("default: non-blocking operations")

	{
		mailbox := make(chan string, 1)

		_, ok := tryReceive(mailbox)
		fmt.Println("receive from empty mailbox:", ok)

		fmt.Println("send to mailbox:", trySend(mailbox, "hi"))
		fmt.Println("send to full mailbox:", trySend(mailbox, "again"))

		message, ok := tryReceive(mailbox)
		fmt.Println("receive:", message, ok)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Timeouts with time.After")

	{
		data, err := fetchWithTimeout(10*time.Millisecond, 200*time.Millisecond)
		fmt.Println("fast fetch:", data, err)

		data, err = fetchWithTimeout(200*time.Millisecond, 20*time.Millisecond)
		fmt.Printf("slow fetch: %q %v\n", data, err)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Merging channels")

	{
		fmt.Println("merged length:", len(merge(generate(1, 2, 3), generate(10, 20))))
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Ticker")

	// time.Ticker sends on its channel C at every interval

	{
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()

		stop := time.After(70 * time.Millisecond)
		ticks := 0

	loop:
		for {
			select {
			case <-ticker.C:
				ticks++
			case <-stop:
				break loop // a plain break would only leave the select
			}
		}

		fmt.Println("ticks:", ticks)
	}
}

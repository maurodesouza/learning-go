package goroutines

import (
	"slices"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestChannels(t *testing.T) {
	utils.Assert(t, slices.Equal(collect(generate(1, 2, 3)), []int{1, 2, 3}), "generate keeps the order")
	utils.Assert(t, slices.Equal(collect(square(generate(1, 2, 3, 4))), []int{1, 4, 9, 16}), "pipeline squares every number")
	utils.AssertEqual(t, 0, len(collect(generate())))

	messages := make(chan string)
	go sendGreeting(messages, "go")
	utils.AssertEqual(t, "hello, go", <-messages)

	value, ok := <-generate()
	utils.AssertEqual(t, 0, value)
	utils.Assert(t, !ok, "receiving from a closed channel reports ok=false")
}

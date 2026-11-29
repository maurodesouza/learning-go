package goroutines

import (
	"slices"
	"testing"
	"time"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestSelect(t *testing.T) {
	mailbox := make(chan string, 1)

	_, ok := tryReceive(mailbox)
	utils.Assert(t, !ok, "empty mailbox: default case runs")
	utils.Assert(t, trySend(mailbox, "hi"), "there is room for one message")
	utils.Assert(t, !trySend(mailbox, "again"), "full mailbox: default case runs")

	message, ok := tryReceive(mailbox)
	utils.AssertEqual(t, "hi", message)
	utils.Assert(t, ok, "message should be received")

	data, err := fetchWithTimeout(time.Millisecond, time.Second)
	utils.AssertEqual(t, "data", data)
	utils.Assert(t, err == nil, "fast fetch should not time out")

	_, err = fetchWithTimeout(time.Second, 10*time.Millisecond)
	utils.Assert(t, err != nil, "slow fetch should time out")

	merged := merge(generate(1, 2, 3), generate(10, 20))
	slices.Sort(merged)
	utils.Assert(t, slices.Equal(merged, []int{1, 2, 3, 10, 20}), "merge receives every value")
}

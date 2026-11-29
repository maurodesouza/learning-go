package basic

import (
	"slices"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestFlowControl(t *testing.T) {
	utils.AssertEqual(t, "negative", classifyNumber(-1))
	utils.AssertEqual(t, "zero", classifyNumber(0))
	utils.AssertEqual(t, "even", classifyNumber(4))
	utils.AssertEqual(t, "odd", classifyNumber(7))

	utils.AssertEqual(t, "weekend", weekdayKind("sunday"))
	utils.AssertEqual(t, "weekday", weekdayKind("friday"))
	utils.AssertEqual(t, "unknown", weekdayKind("funday"))

	utils.Assert(t, slices.Equal(fallthroughLevels(3), []string{"three", "two", "one"}), "fallthrough from 3 should reach every level")
	utils.Assert(t, slices.Equal(fallthroughLevels(1), []string{"one"}), "fallthrough from 1 should only reach one")
	utils.Assert(t, len(fallthroughLevels(9)) == 0, "no case matches 9")

	utils.AssertEqual(t, 10, parseOrZero("10"))
	utils.AssertEqual(t, 0, parseOrZero("abc"))
}

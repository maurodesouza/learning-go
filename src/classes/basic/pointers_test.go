package basic

import (
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestPointers(t *testing.T) {
	count := 0

	incrementValue(count)
	utils.AssertEqual(t, 0, count)

	incrementPointer(&count)
	utils.AssertEqual(t, 1, count)

	user := User{Name: "old"}
	renameUser(&user, "new")
	utils.AssertEqual(t, "new", user.Name)

	renameUser(nil, "nobody") // must not panic

	utils.AssertEqual(t, 10, *counterAddress())
	utils.Assert(t, counterAddress() != counterAddress(), "each call returns a new address")

	utils.AssertEqual(t, 0, *new(int))
	utils.AssertEqual(t, 42, *new(42))
}

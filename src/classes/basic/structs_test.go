package basic

import (
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestStructs(t *testing.T) {
	user := newUser("Alice", 30)
	utils.AssertEqual(t, User{Name: "Alice", Age: 30, Active: true}, user)

	older := birthday(user)
	utils.AssertEqual(t, 31, older.Age)
	utils.AssertEqual(t, 30, user.Age) // copy: original untouched

	pointer := &user
	pointer.Age = 50
	utils.AssertEqual(t, 50, user.Age)

	utils.AssertEqual(t, Point{1, 2}, Point{X: 1, Y: 2})

	var empty User
	utils.AssertEqual(t, "", empty.Name)
	utils.AssertEqual(t, false, empty.Active)
}

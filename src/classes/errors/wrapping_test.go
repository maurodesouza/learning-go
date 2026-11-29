package errorslesson

import (
	"errors"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestWrapping(t *testing.T) {
	profile, err := loadProfile(1)
	utils.AssertEqual(t, "profile of alice", profile)
	utils.Assert(t, err == nil, "user 1 exists")

	_, err = loadProfile(42)
	utils.Assert(t, err != ErrNotFound, "the error is wrapped, so == fails")
	utils.Assert(t, errors.Is(err, ErrNotFound), "errors.Is finds the wrapped sentinel")
	utils.AssertEqual(t, "loadProfile(42): not found", err.Error())

	err = validateEmail("")
	validation, ok := errors.AsType[*ValidationError](err)
	utils.Assert(t, ok, "errors.AsType finds the custom error")
	utils.AssertEqual(t, "email", validation.Field)
	utils.AssertEqual(t, "signup: invalid email: empty", err.Error())
	utils.Assert(t, validateEmail("a@b.c") == nil, "valid email has no error")

	err = validateAll("", "")
	utils.AssertEqual(t, "invalid name: empty\ninvalid email: empty", err.Error())
	utils.Assert(t, validateAll("bob", "bob@mail.com") == nil, "errors.Join of nothing is nil")
}

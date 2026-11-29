package basic

import (
	"slices"
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestMaps(t *testing.T) {
	counter := countLetters("banana")
	utils.AssertEqual(t, 3, counter['a'])
	utils.AssertEqual(t, 2, counter['n'])
	utils.AssertEqual(t, 1, counter['b'])
	utils.AssertEqual(t, 0, counter['z']) // missing key gives the zero value

	ages := map[string]int{"alice": 30, "baby": 0}

	age, ok := lookup(ages, "baby")
	utils.AssertEqual(t, 0, age)
	utils.Assert(t, ok, "baby exists even with a zero value")

	_, ok = lookup(ages, "nobody")
	utils.Assert(t, !ok, "nobody should be missing")

	keys := sortedKeys(map[string]int{"c": 1, "a": 2, "b": 3})
	utils.Assert(t, slices.Equal(keys, []string{"a", "b", "c"}), "keys should be sorted")

	alias := ages
	alias["new"] = 1
	_, ok = ages["new"]
	utils.Assert(t, ok, "maps are shared on assignment")
}

package interfaces

import (
	"testing"

	"github.com/maurodesouza/learning-go/src/utils"
)

func TestEmbedding(t *testing.T) {
	dog := Dog{Animal: Animal{Name: "Rex"}, Breed: "Labrador"}

	utils.AssertEqual(t, "Rex", dog.Name)
	utils.AssertEqual(t, "I am Rex", dog.Describe())
	utils.AssertEqual(t, "Woof", dog.Sound())
	utils.AssertEqual(t, "...", dog.Animal.Sound())

	utils.AssertEqual(t, "I am Rex and I say Woof", introduce(dog))
	utils.AssertEqual(t, "I am Cat and I say ...", introduce(Animal{Name: "Cat"}))

	service := Service{Logger: &Logger{}}
	service.Log("a")
	service.Log("b")
	utils.AssertEqual(t, 2, len(service.lines))
}

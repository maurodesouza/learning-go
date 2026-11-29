package interfaces

import (
	"fmt"
	"strings"

	"github.com/maurodesouza/learning-go/src/utils"
)

// Go has no inheritance. Instead it has EMBEDDING: put a type inside another
// without a field name, and its fields and methods are PROMOTED to the outer type.
// It's composition with a shortcut, not an "is-a" relationship.

type Animal struct {
	Name string
}

func (a Animal) Describe() string {
	return "I am " + a.Name
}

func (a Animal) Sound() string {
	return "..."
}

type Dog struct {
	Animal // embedded: Dog gets Name, Describe() and Sound()
	Breed  string
}

// Dog "shadows" the promoted Sound. There's no virtual dispatch:
// Animal.Describe will never call Dog.Sound.
func (d Dog) Sound() string {
	return "Woof"
}

// Logger shows embedding a pointer to add behaviour to a struct
type Logger struct {
	lines []string
}

func (l *Logger) Log(message string) {
	l.lines = append(l.lines, message)
}

type Service struct {
	*Logger // embedded pointer: Service gets Log()
	Name    string
}

// Interfaces can embed other interfaces: the method sets are merged.
// That's how io.ReadWriter = io.Reader + io.Writer is defined.

type Speaker interface {
	Sound() string
}

type Describer interface {
	Describe() string
}

type SpeakingDescriber interface {
	Speaker
	Describer
}

// introduce accepts the combined interface
func introduce(value SpeakingDescriber) string {
	return value.Describe() + " and I say " + value.Sound()
}

func LessonEmbedding() {
	utils.PrintHeader("EMBEDDING")
	utils.PrintSeparator()
	utils.PrintSubHeader("Struct embedding and promotion")

	{
		dog := Dog{
			Animal: Animal{Name: "Rex"}, // the field name is the type name
			Breed:  "Labrador",
		}

		fmt.Println("promoted field:", dog.Name)        // same as dog.Animal.Name
		fmt.Println("promoted method:", dog.Describe()) // same as dog.Animal.Describe()
		fmt.Println("outer method wins:", dog.Sound())  // Dog.Sound
		fmt.Println("inner still there:", dog.Animal.Sound())
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Not inheritance")

	// A Dog is NOT an Animal: you can't pass a Dog where an Animal is expected

	{
		dog := Dog{Animal: Animal{Name: "Rex"}}

		// var animal Animal = dog // compile error: cannot use dog (type Dog) as Animal
		var animal Animal = dog.Animal // you must pick the embedded value explicitly
		fmt.Println(animal.Describe())
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Embedding a pointer")

	{
		service := Service{Logger: &Logger{}, Name: "api"}
		service.Log("starting " + service.Name)
		service.Log("ready")

		fmt.Println("logs:", strings.Join(service.lines, " | "))

		// If Logger were nil, service.Log would panic: initialize embedded pointers!
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Interface embedding")

	// Promoted methods count for interfaces: Dog satisfies SpeakingDescriber
	// with its own Sound() and the promoted Describe()

	{
		fmt.Println(introduce(Dog{Animal: Animal{Name: "Rex"}}))
		fmt.Println(introduce(Animal{Name: "Generic animal"}))
	}
}

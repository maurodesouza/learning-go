package basic

import (
	"fmt"

	"github.com/maurodesouza/learning-go/src/utils"
)

// incrementValue gets a copy: the caller never sees the change
func incrementValue(n int) {
	n++
	_ = n
}

// incrementPointer gets the address: *n reads/writes the caller's variable
func incrementPointer(n *int) {
	*n++
}

// renameUser changes the struct the pointer points to
func renameUser(user *User, name string) {
	if user == nil { // always guard pointers that may be nil
		return
	}

	user.Name = name // automatic dereference for fields
}

// counterAddress returns a pointer to a local variable. That's SAFE in Go:
// the compiler sees the address escapes and allocates it on the heap
// (escape analysis). There are no dangling pointers.
func counterAddress() *int {
	count := 10
	return &count
}

func LessonPointers() {
	utils.PrintHeader("POINTERS")

	/**
	 *  A pointer holds the memory address of a value.
	 *  - &x  : "address of x"           -> type *T
	 *  - *p  : "value pointed by p"     -> type T (dereference)
	 *  - the zero value of a pointer is nil
	 *
	 *  Go has no pointer arithmetic (p++ on a pointer doesn't compile).
	 *  Go is ALWAYS pass by value: passing a pointer copies the address,
	 *  so both copies point to the same value.
	 */

	utils.PrintSeparator()
	utils.PrintSubHeader("& and *")

	{
		x := 1
		p := &x

		fmt.Println("x:", x, "p points to:", *p)
		fmt.Printf("p type: %T\n", p)

		*p = 2 // write through the pointer
		fmt.Println("x after *p = 2:", x)

		// p++ // compile error: invalid operation (no pointer arithmetic)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("Pass by value vs pointer")

	{
		count := 0

		incrementValue(count)
		fmt.Println("after incrementValue:", count) // 0

		incrementPointer(&count)
		fmt.Println("after incrementPointer:", count) // 1

		user := User{Name: "old"}
		renameUser(&user, "new")
		fmt.Println("after renameUser:", user.Name)
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("new")

	// new(T) allocates a zeroed T and returns *T.
	// Since Go 1.26, new also accepts an expression: new(42) is a *int to 42.

	{
		zero := new(int)
		fmt.Println("new(int):", *zero)

		answer := new(42)
		fmt.Println("new(42):", *answer)

		// &T{} is the common way for structs
		user := &User{Name: "pointer user"}
		fmt.Println("&User{}:", user.Name)

		fmt.Println("escaping local:", *counterAddress())
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("nil pointer")

	{
		var user *User
		fmt.Println("user == nil:", user == nil)

		renameUser(user, "nobody") // guarded, so no panic

		// fmt.Println(user.Name) // runtime panic: nil pointer dereference
	}

	utils.PrintSeparator()
	utils.PrintSubHeader("When to use pointers")

	// - The function must change the caller's value
	// - The struct is big and copying it would be expensive
	// - You need to represent "no value" (nil)
	// Slices, maps, channels and funcs already carry references inside,
	// so you rarely need a pointer to them.
}

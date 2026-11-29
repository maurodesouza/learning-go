# learning-go

## Overview

This project is a hands-on guide to learning how to **read and write Go**. It is
organized as a sequence of incremental lessons ("classes"), each focused on a
single topic. Lessons live under `src/classes/` and are run one at a time from
`src/main.go`, so you can follow along, tweak the code, and run the tests to see
how the language behaves.

Lessons are grouped by concept: the **basics** first, then what makes Go
different: **interfaces**, **errors as values** and **goroutines**. Every lesson
has a `_test.go` next to it asserting what it teaches.

This README is a **quick recap** of the lessons. Read it when you forget how
something works, then jump into the lesson file for the full example.

## Contents

**Basics**

1. [Variables and Mutability](#1-variables-and-mutability)
2. [Loops](#2-loops)
3. [Functions](#3-functions)
4. [Flow Control](#4-flow-control)
5. [Arrays](#5-arrays)
6. [Slices](#6-slices)
7. [Maps](#7-maps)
8. [Strings and Runes](#8-strings-and-runes)
9. [Structs](#9-structs)
10. [Pointers](#10-pointers)
11. [Methods](#11-methods)
12. [Packages](#12-packages)
13. [Generics](#13-generics)

**Interfaces**

14. [Interfaces](#14-interfaces)
15. [Embedding](#15-embedding)
16. [Type Assertions](#16-type-assertions)

**Errors**

17. [Errors](#17-errors)
18. [Error Wrapping](#18-error-wrapping)
19. [Panic and Recover](#19-panic-and-recover)

**Goroutines**

20. [Goroutines and WaitGroups](#20-goroutines-and-waitgroups)
21. [Channels](#21-channels)
22. [Buffered Channels](#22-buffered-channels)
23. [Select](#23-select)
24. [Mutex](#24-mutex)
25. [RWMutex](#25-rwmutex)
26. [Once and Atomic](#26-once-and-atomic)
27. [Cond](#27-cond)
28. [Context](#28-context)
29. [Worker Pool](#29-worker-pool)

**Extras**

- [Exercises](#exercises)
- [Which one do I use?](#which-one-do-i-use)
- [How to run](#how-to-run)

---

# Basics

## 1. Variables and Mutability

> Lesson file: [`src/classes/basic/variables_and_mutability.go`](src/classes/basic/variables_and_mutability.go)

### Three ways to declare

```go
const name = "value" // immutable, cannot be reassigned
var age = 30         // mutable, type inferred from the value
city := "Lisbon"     // short declaration, only valid inside a function
```

### Zero values

Every variable has an initial value. If you don't set one, Go uses the **zero
value** for its type:

```go
var s string  // ""
var i int     // 0
var b bool    // false
var f float64 // 0.0
```

### Mutability

Variables declared with `var` or `:=` can be reassigned; `const` cannot.

```go
count := 1
count = 2 // ok

const max = 10
// max = 20 // compile error: cannot assign to constant
```

### Short declaration rules

`:=` only works inside a function. It can also reassign existing variables, as
long as **at least one new variable** is introduced on the left side:

```go
a := "test"
a, b := "modified", 2 // ok: b is new, so a is reassigned
```

[Back to top](#learning-go)

## 2. Loops

> Lesson file: [`src/classes/basic/loops.go`](src/classes/basic/loops.go)

Go has a single loop keyword, `for`, which covers every looping style.

### Condition ("while")

Runs while the condition is true — Go's version of a `while` loop:

```go
for condition {
}
```

### Classic for

The traditional three-part loop:

```go
for initialization; condition; update {
}
```

### Range

Iterates over a collection (slice, map, string, ...), yielding the index/key
and the value:

```go
for index, value := range collection {
}
```

### Infinite

Loops forever until a `break` (or `return`) is reached:

```go
for {
}
```

[Back to top](#learning-go)

## 3. Functions

> Lesson file: [`src/classes/basic/funcs.go`](src/classes/basic/funcs.go)

### Functions are values

Functions can be assigned to variables or invoked immediately (IIFE).
Consecutive params of the same type can share the type declaration:

```go
sum := func(a, b int) int {
	return a + b
}
sum(1, 2) // 3

// IIFE: declared and called at once
result := func(a, b int) int {
	return a + b
}(1, 2)
```

### Variadic params

`...T` accepts any number of arguments and receives them as a slice. Spread
a slice into the call with `slice...`:

```go
func sum(numbers ...int) int { ... }

sum(1, 2, 3, 4, 5)
sum(slice...)
```

### Multiple and named returns

A function can return several values. Naming the returns lets a bare
`return` yield them:

```go
func calc(numbers ...int) (int, int) {
	return sumTotal, multiplyTotal
}

func calc(numbers ...int) (sumTotal int, multiplyTotal int) {
	// ...
	return // naked return
}
```

### Closures and higher-order functions

Functions can take and return other functions. The returned function
captures variables from the enclosing scope:

```go
counter := func() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}()

counter() // 1
counter() // 2
```

### defer

`defer` schedules a call to run when the surrounding function returns —
after the return value is computed, before the caller resumes:

```go
defer first()
second() // prints "second", then deferred "first" runs on return
```

[Back to top](#learning-go)

## 4. Flow Control

> Lesson file: [`src/classes/basic/flow_control.go`](src/classes/basic/flow_control.go)

No parentheses around conditions, braces are always required, and the
condition must be a `bool` (no truthy/falsy).

### if with init statement

The variable only lives inside the `if`/`else` blocks:

```go
if value, err := strconv.Atoi(text); err == nil {
	return value
}
```

### switch

Only the matching case runs, no `break` needed. A case can match many values:

```go
switch day {
case "saturday", "sunday":
	return "weekend"
default:
	return "weekday"
}
```

A switch with no condition is a cleaner if/else-if chain:

```go
switch {
case n < 0:
	return "negative"
case n == 0:
	return "zero"
}
```

`fallthrough` jumps into the next case body **without** checking it. Labels let
`break`/`continue` reach an outer loop:

```go
outer:
	for i := range 3 {
		for j := range 3 {
			if j == 1 {
				continue outer
			}
		}
	}
```

[Back to top](#learning-go)

## 5. Arrays

> Lesson file: [`src/classes/basic/arrays.go`](src/classes/basic/arrays.go)

Fixed size, and the size is **part of the type** (`[3]int` and `[4]int` are
different types).

```go
var zeros [3]int                    // [0 0 0]
primes := [5]int{2, 3, 5, 7, 11}
vowels := [...]string{"a", "e", "i"} // compiler counts: [3]string
sparse := [5]int{1: 10, 3: 30}       // [0 10 0 30 0]
```

Arrays are **values**: assigning or passing one copies every element.

```go
copied := original
copied[0] = 100 // original is untouched

func doubleArrayInPlace(numbers *[3]int) {} // use a pointer to change the caller's
```

Arrays of comparable elements work with `==` and as map keys.

[Back to top](#learning-go)

## 6. Slices

> Lesson file: [`src/classes/basic/slices.go`](src/classes/basic/slices.go)

A slice is a header: **pointer** to a backing array + **len** + **cap**. It's
what you use most of the time.

```go
var empty []int           // nil, but append works on it
literal := []string{"go"}
made := make([]int, 3, 10) // len 3, cap 10

array[2:4]   // from index 2 up to (not including) 4
array[2:4:4] // limits the capacity too
```

Slicing **shares** the backing array, so changes show up in both:

```go
part := original[1:3]
part[0] = 20 // original[1] is now 20
```

`append` may allocate a new array when `len == cap`. **Always use its result**:

```go
numbers = append(numbers, 1)
numbers = append(numbers, more...)
```

Independent copies with `copy(dst, src)` or `slices.Clone`. The `slices`
package has `Sort`, `Contains`, `Index`, `Max`, `Equal`, `Reverse`...

[Back to top](#learning-go)

## 7. Maps

> Lesson file: [`src/classes/basic/maps.go`](src/classes/basic/maps.go)

```go
ages := map[string]int{"alice": 30}
scores := make(map[string]int)

ages["bob"] = 25    // insert / update
delete(ages, "bob") // delete (no-op if missing)
clear(ages)         // remove everything
```

A missing key returns the **zero value**. Use "comma ok" to tell them apart:

```go
age, ok := ages["nobody"] // 0, false
```

- Iteration order is **random**: sort the keys when order matters
  (`slices.Sorted(maps.Keys(m))`).
- Maps are references: assigning one doesn't copy it (`maps.Clone` does).
- Writing to a `nil` map panics.
- No set type: use `map[T]struct{}`.

[Back to top](#learning-go)

## 8. Strings and Runes

> Lesson file: [`src/classes/basic/strings_and_runes.go`](src/classes/basic/strings_and_runes.go)

A string is an **immutable** sequence of **bytes** (UTF-8). A `rune` is one
Unicode code point (`int32`).

```go
word := "São"
len(word)                     // 4 bytes!
utf8.RuneCountInString(word)  // 3 runes
word[1]                       // a byte (195), not a character
[]rune(word)                  // [83 227 111]

for index, r := range "Olá!" {} // range decodes runes, index is the byte offset
```

- `strings`: `TrimSpace`, `Contains`, `Split`, `Fields`, `Join`, `ReplaceAll`, `Cut`...
- `strconv`: `Atoi`, `Itoa`, `ParseFloat`, `ParseBool`. (`string(65)` is `"A"`, not `"65"`!)
- Build strings in loops with `strings.Builder`, not `+=`.

[Back to top](#learning-go)

## 9. Structs

> Lesson file: [`src/classes/basic/structs.go`](src/classes/basic/structs.go)

```go
type User struct {
	Name   string // Capitalized = exported
	Age    int
	active bool   // lowercase = package private
}

alice := User{Name: "Alice", Age: 30} // missing fields get the zero value
bob := User{"Bob", 25, true}          // positional: every field, in order

pointer := &alice
pointer.Age = 31 // automatic dereference
```

- Structs are values: assigning one copies it.
- No constructors: write a `NewUser(...)` function.
- Anonymous structs: `config := struct{ Port int }{Port: 8080}`.
- Comparable with `==` when every field is comparable.
- Tags are metadata for reflection: `` `json:"id"` ``.

[Back to top](#learning-go)

## 10. Pointers

> Lesson file: [`src/classes/basic/pointers.go`](src/classes/basic/pointers.go)

```go
x := 1
p := &x  // *int: address of x
*p = 2   // write through the pointer, x is now 2

zero := new(int) // *int to 0
answer := new(42) // Go 1.26+: *int to 42
```

Go is always **pass by value**. Pass a pointer when the function must change
the caller's value (or the struct is big):

```go
func incrementPointer(n *int) { *n++ }
incrementPointer(&count)
```

- The zero value is `nil`; dereferencing it panics.
- No pointer arithmetic.
- Returning `&local` is safe: escape analysis moves it to the heap.

[Back to top](#learning-go)

## 11. Methods

> Lesson file: [`src/classes/basic/methods.go`](src/classes/basic/methods.go)

A method is a function with a **receiver**.

```go
func (r Rectangle) Area() float64 { return r.Width * r.Height } // value receiver: a copy
func (r *Rectangle) Scale(f float64) { r.Width *= f }            // pointer receiver: mutates

rect.Scale(2) // Go takes the address for you: (&rect).Scale(2)
```

### Method sets

| Type | Methods it has |
| --- | --- |
| `T` | receivers `T` |
| `*T` | receivers `T` **and** `*T` |

So if `Area` has a pointer receiver, only `*Circle` satisfies `Shape`.

[Back to top](#learning-go)

## 12. Packages

> Lesson file: [`src/classes/basic/packages.go`](src/classes/basic/packages.go)
> (example sub-package: [`src/classes/basic/shapes/`](src/classes/basic/shapes/))

- A package is a folder of `.go` files with the same `package name`.
- Import it by module path + folder.
- **Capitalized** names are exported, lowercase ones are not.
- Unused imports and import cycles don't compile.

```go
import (
	str "strings" // alias
	"github.com/maurodesouza/learning-go/src/classes/basic/shapes"
)

shapes.NewCircle(2).Area()
// shapes.perimeter(c) // compile error: not exported
```

Initialization order: package-level `var`s, then every `init()`, imported
packages first, and finally `main()`.

A package under `internal/` can only be imported by code rooted at its parent
(`shapes/internal/mathx` is only for `shapes/...`).

[Back to top](#learning-go)

## 13. Generics

> Lesson file: [`src/classes/basic/generics.go`](src/classes/basic/generics.go)

```go
func Map[T, U any](items []T, transform func(T) U) []U
func IndexOf[T comparable](items []T, target T) int // supports == and !=
func MaxOf[T cmp.Ordered](first T, rest ...T) T    // supports < > (numbers, strings)
```

Custom constraints are interfaces with type unions. `~int` means "any type
whose underlying type is `int`":

```go
type Number interface {
	~int | ~int64 | ~float64
}
```

Generic types declare the parameter on the type:

```go
type Stack[T any] struct{ items []T }
func (s *Stack[T]) Push(item T) {}

var stack Stack[string]
```

[Back to top](#learning-go)

---

# Interfaces

## 14. Interfaces

> Lesson file: [`src/classes/interfaces/interfaces.go`](src/classes/interfaces/interfaces.go)

A type implements an interface **implicitly**, just by having its methods.

```go
type Shape interface {
	Area() float64
}

func (r Rectangle) Area() float64 { ... } // Rectangle is now a Shape

var _ Shape = Rectangle{} // compile-time check
```

An interface value holds a **(type, value)** pair. It's `nil` only when both
are nil, so a nil pointer inside an interface is **not** nil:

```go
func find() error {
	var err *MyError // nil pointer
	return err       // != nil! return a literal nil instead
}
```

- `any` is `interface{}`: every type satisfies it.
- Prefer small interfaces: `fmt.Stringer` (`String() string`), `io.Reader` (`Read([]byte)`).

[Back to top](#learning-go)

## 15. Embedding

> Lesson file: [`src/classes/interfaces/embedding.go`](src/classes/interfaces/embedding.go)

Composition instead of inheritance. Fields and methods of the embedded type are
**promoted**:

```go
type Dog struct {
	Animal // embedded
	Breed  string
}

dog.Name       // dog.Animal.Name
dog.Describe() // dog.Animal.Describe()
```

- A `Dog` is **not** an `Animal`: you can't pass it where an `Animal` is expected.
- A method on the outer type shadows the promoted one (no virtual dispatch).
- Interfaces embed interfaces too: `type ReadWriter interface { Reader; Writer }`.

[Back to top](#learning-go)

## 16. Type Assertions

> Lesson file: [`src/classes/interfaces/type_assertions.go`](src/classes/interfaces/type_assertions.go)

```go
text := value.(string)     // panics if value isn't a string
number, ok := value.(int)  // comma ok: never panics
shape, ok := value.(Shape) // asserting to an interface works too
```

Type switch, `v` has the type of each case:

```go
switch v := value.(type) {
case int:
	return v * 2
case string, []byte:
	// many types: v stays the interface type
case nil:
default:
}
```

[Back to top](#learning-go)

---

# Errors

## 17. Errors

> Lesson file: [`src/classes/errors/errors.go`](src/classes/errors/errors.go)
> (package `errorslesson`, so it doesn't shadow the standard `errors`)

No exceptions: errors are **values** of the `error` interface
(`Error() string`), returned as the **last** result.

```go
var ErrDivisionByZero = errors.New("division by zero") // sentinel error

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return a / b, nil
}

result, err := divide(1, 0)
if err != nil {
	return err // handle or propagate, right away
}
```

`fmt.Errorf("parseAge: %q is not a number", text)` builds formatted errors.

[Back to top](#learning-go)

## 18. Error Wrapping

> Lesson file: [`src/classes/errors/wrapping.go`](src/classes/errors/wrapping.go)

`%w` adds context and **keeps** the original error inside (`%v` only copies the text):

```go
return fmt.Errorf("loadProfile(%d): %w", id, err)
```

| I want to... | Use |
| --- | --- |
| Check for a specific error value | `errors.Is(err, ErrNotFound)` |
| Get a specific error type out | `errors.As(err, &target)` |
| Same, with generics (Go 1.26+) | `errors.AsType[*ValidationError](err)` |
| Return many errors at once | `errors.Join(errs...)` |
| Go one level down | `errors.Unwrap(err)` |

Custom error types carry extra data:

```go
type ValidationError struct{ Field, Reason string }

func (e *ValidationError) Error() string { return "invalid " + e.Field }
```

[Back to top](#learning-go)

## 19. Panic and Recover

> Lesson file: [`src/classes/errors/panic_and_recover.go`](src/classes/errors/panic_and_recover.go)

`panic` unwinds the goroutine, running deferred calls (LIFO). `recover()` stops
it, but only **directly inside a deferred function**:

```go
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("recovered: %v", recovered)
		}
	}()

	return a / b, nil
}
```

- `error` for anything that can reasonably fail.
- `panic` for bugs and impossible states (and `MustX` helpers at startup).
- `recover` at boundaries (per request/job), converting the panic to an error.
- Each goroutine must recover its own panics.

[Back to top](#learning-go)

---

# Goroutines

## 20. Goroutines and WaitGroups

> Lesson file: [`src/classes/goroutines/wait-group.go`](src/classes/goroutines/wait-group.go)

### Goroutines

A **goroutine** is a lightweight thread managed by the Go runtime. Start one
with the `go` keyword followed by a function call (often an inline IIFE):

```go
go func() {
	// runs concurrently with the caller
}()
```

Goroutines run in the same address space, so shared data needs
synchronization. Their execution order is **not** guaranteed.

### WaitGroup

A `sync.WaitGroup` waits for a collection of goroutines to finish. The
pattern is `Add` → `Done` → `Wait`:

```go
var wg sync.WaitGroup

wg.Add(n) // n = number of goroutines to wait for

go func() {
	defer wg.Done() // signal completion when this goroutine exits
	// work...
}()

wg.Wait() // blocks until the counter reaches 0
```

- `Add(n)` increments the counter by `n` (call it **before** launching the
  goroutines).
- `Done()` decrements the counter by 1 (typically `defer`red).
- `Wait()` blocks until the counter is 0.

Since Go 1.25, `wg.Go(f)` does `Add(1)` + `go` + `defer Done()` in one call:

```go
wg.Go(func() {
	// work...
})
```

[Back to top](#learning-go)

## 21. Channels

> Lesson file: [`src/classes/goroutines/channels.go`](src/classes/goroutines/channels.go)

A typed pipe between goroutines. An **unbuffered** channel makes the sender and
the receiver meet: each one blocks until the other is ready.

```go
messages := make(chan string)

go func() { messages <- "hello" }() // send
message := <-messages               // receive (blocks)
```

Only the **sender** closes. `range` reads until the channel is closed:

```go
go func() {
	defer close(out)
	for _, n := range numbers {
		out <- n
	}
}()

for n := range out {}

value, ok := <-out // ok == false: closed and empty
```

Directional types say who does what: `chan<- int` (send only), `<-chan int`
(receive only). Sending to a closed channel panics; a `nil` channel blocks forever.

[Back to top](#learning-go)

## 22. Buffered Channels

> Lesson file: [`src/classes/goroutines/buffered_channels.go`](src/classes/goroutines/buffered_channels.go)

```go
queue := make(chan string, 3) // capacity 3

queue <- "a" // only blocks when the buffer is FULL
<-queue      // only blocks when the buffer is EMPTY
len(queue)   // items waiting
cap(queue)   // 3
```

Good for producer/consumer queues, and as a semaphore that limits concurrency:

```go
semaphore := make(chan struct{}, 2)

semaphore <- struct{}{}        // acquire
defer func() { <-semaphore }() // release
```

[Back to top](#learning-go)

## 23. Select

> Lesson file: [`src/classes/goroutines/select.go`](src/classes/goroutines/select.go)

Waits on many channel operations and runs the first one ready (random if
several are).

```go
select {
case message := <-fast:
case message := <-slow:
case <-time.After(200 * time.Millisecond): // timeout
	return errors.New("timed out")
}
```

`default` makes it non-blocking:

```go
select {
case message := <-mailbox:
	return message, true
default:
	return "", false // nothing ready
}
```

- Set a closed channel to `nil` to disable its case.
- `break` inside `select` only leaves the select: use a label for the loop.
- `time.NewTicker(d)` delivers on `ticker.C` at every interval.

[Back to top](#learning-go)

## 24. Mutex

> Lesson file: [`src/classes/goroutines/mutex.go`](src/classes/goroutines/mutex.go)

Many goroutines doing `count++` at once is a **data race**: updates get lost.
`go run -race ./src` / `go test -race ./...` detect it (needs cgo, i.e. a C compiler).

```go
var mutex sync.Mutex

mutex.Lock()
count++ // critical section: one goroutine at a time
mutex.Unlock()
```

Keep the mutex next to the data it protects, and `defer` the unlock:

```go
type SafeCounter struct {
	mutex  sync.Mutex
	counts map[string]int
}

func (c *SafeCounter) Increment(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.counts[key]++
}
```

> Unlike Rust, the mutex doesn't wrap the data: you must remember to lock. Go
> mutexes are not reentrant and must not be copied (use pointers).

[Back to top](#learning-go)

## 25. RWMutex

> Lesson file: [`src/classes/goroutines/rw_mutex.go`](src/classes/goroutines/rw_mutex.go)

Many readers **or** one writer.

```go
var mutex sync.RWMutex

mutex.RLock()   // shared: readers don't block each other
value := data[key]
mutex.RUnlock()

mutex.Lock()    // exclusive: waits for every reader to leave
data[key] = value
mutex.Unlock()
```

Only worth it when reads clearly dominate. Never call `Lock` while holding `RLock`.

[Back to top](#learning-go)

## 26. Once and Atomic

> Lesson file: [`src/classes/goroutines/once_and_atomic.go`](src/classes/goroutines/once_and_atomic.go)

```go
var once sync.Once
once.Do(loadConfig) // runs only the first time, others wait for it

getAnswer := sync.OnceValue(func() int { return 42 }) // cached result
```

Typed atomics for single values (counters, flags), no mutex needed:

```go
var count atomic.Int64
count.Add(1)
count.Load()

var claimed atomic.Bool
claimed.CompareAndSwap(false, true) // only one goroutine wins
```

[Back to top](#learning-go)

## 27. Cond

> Lesson file: [`src/classes/goroutines/cond.go`](src/classes/goroutines/cond.go)

Sleep until a condition becomes true (Go's version of Rust's `Condvar`).
Always paired with a lock, and always wait **in a loop**:

```go
cond := sync.NewCond(&mutex)

mutex.Lock()
for len(items) == 0 {
	cond.Wait() // unlock + sleep + lock again
}
item := items[0]
mutex.Unlock()

cond.Signal()    // wake one waiter
cond.Broadcast() // wake all of them
```

[Back to top](#learning-go)

## 28. Context

> Lesson file: [`src/classes/goroutines/context.go`](src/classes/goroutines/context.go)

Carries cancellation, deadlines and request-scoped values. It's the first
parameter (`ctx context.Context`), and every cancel func must be called.

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

// or, giving up after a duration:
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()

select {
case <-ctx.Done(): // closed on cancel or timeout
	return ctx.Err() // context.Canceled or context.DeadlineExceeded
case result := <-work:
}
```

Cancelling a parent cancels every child. `context.WithValue` is for
request-scoped data (IDs, auth), never for optional params.

[Back to top](#learning-go)

## 29. Worker Pool

> Lesson file: [`src/classes/goroutines/worker_pool.go`](src/classes/goroutines/worker_pool.go)

A fixed number of workers pull jobs from one channel and push to another.

```go
jobs := make(chan Job, len(numbers))
results := make(chan Result, len(numbers))

for id := 1; id <= workers; id++ {
	waitGroup.Go(func() { worker(id, jobs, results) })
}

for _, job := range allJobs {
	jobs <- job
}
close(jobs) // workers stop when it's drained

go func() {
	waitGroup.Wait()
	close(results) // only after every worker returned
}()

for result := range results {}
```

Results arrive in completion order, sort them if order matters.

[Back to top](#learning-go)

---

# Extras

## Exercises

> Folder: [`src/exercises/`](src/exercises/)

Small programs to practice. They run when `CURRENT_CLASS` doesn't match any
class, and you pick one with `CURRENT_EXERCISE` in [`src/exercises/index.go`](src/exercises/index.go).

| Exercise | What it practices |
| --- | --- |
| [`factorial`](src/exercises/factorial.go) | `for` loops, recursion, `switch`, `math/big` for big numbers |
| [`prime_numbers`](src/exercises/prime_numbers.go) | trial division, sieve of Eratosthenes, slices |
| [`catch_typed_words`](src/exercises/catch_typed_words.go) | reading input with `bufio.Scanner`, `strings.Fields`, `io.Reader` |
| [`count_words`](src/exercises/count_words.go) | reading a file, counting with a map, sorting with `slices.SortFunc` |
| [`guess_the_number`](src/exercises/guess_the_number.go) | `math/rand/v2`, `strconv.Atoi`, errors as values in a loop |

Reading input, the pattern:

```go
scanner := bufio.NewScanner(os.Stdin)

for scanner.Scan() {
	number, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		continue
	}
}
```

[Back to top](#learning-go)

## Which one do I use?

A cheat sheet for when I forget everything again 😅

| I need to... | Use |
| --- | --- |
| Change the caller's value inside a function | a pointer (`*T`) |
| A list that grows | slice (`[]T` + `append`) |
| Look things up by key | `map[K]V` |
| A set | `map[T]struct{}` |
| Accept anything that behaves like X | a small interface |
| Reuse fields and methods of another type | struct embedding |
| Something that can fail | return `(T, error)` |
| Check an error that may be wrapped | `errors.Is` / `errors.As` |
| Run something concurrently | `go f()` |
| Wait for goroutines to finish | `sync.WaitGroup` (`wg.Go`) |
| Send data from one goroutine to another | channel |
| A queue between producers and consumers | buffered channel |
| Wait on many channels / add a timeout | `select` + `time.After` |
| Change shared data from many goroutines | `sync.Mutex` |
| Same, but it's read way more than written | `sync.RWMutex` |
| A single counter or flag | `sync/atomic` (`atomic.Int64`, `atomic.Bool`) |
| Initialize something once | `sync.Once` / `sync.OnceValue` |
| Make goroutines sleep until a shared state changes | `sync.Cond` |
| Cancel work or give it a deadline | `context.WithCancel` / `context.WithTimeout` |
| Process N items with at most M goroutines | worker pool |

[Back to top](#learning-go)

## How to run

The Go version is pinned in [`mise.toml`](mise.toml). With
[mise](https://mise.jdx.dev) installed:

```bash
mise install
```

Pick the lesson by changing `CURRENT_CLASS` in [`src/main.go`](src/main.go)
(the lesson's file name, e.g. `flow_control`, `wait_group`, `worker_pool`):

```go
const CURRENT_CLASS = "worker_pool"
```

Then run it from the repository root:

```bash
go run ./src
```

Any value that isn't a class runs the exercises instead.

Run the tests (and the race detector, which needs a C compiler for cgo):

```bash
go vet ./...
go test ./...
go test -race ./...
```

> Without mise on your `PATH`, prefix the commands with `mise exec --`
> (e.g. `mise exec -- go run ./src`).

[Back to top](#learning-go)

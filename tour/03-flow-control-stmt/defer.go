package main

import "fmt"

func foo() string {
	fmt.Println("Calling `foo` function")
	return "foo"
}

func main() {
	// Defer the execution of a function until the surrounding function returns.
	//
	// Call's arguments are evaluated immediately.
	defer fmt.Println(foo())

	defer fmt.Println("hello")

	fmt.Println("counting")

	// Deferred function calls are pushed onto a stack.
	//
	// When a function returns, its deferred calls are executed in last-in-first-out order.
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)
	}
}

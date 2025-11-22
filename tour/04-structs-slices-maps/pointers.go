package main

import "fmt"

func main() {
	// A pointer holds the memory address of a value.
	//
	// The type `*T` is a pointer to a `T` value. Its zero value is `nil`.
	var p *int
	fmt.Println(p)

	// The & operator generates a pointer to its operand.
	//
	// The * operator denotes the pointer's underlying value.
	i := 30
	p = &i
	fmt.Println(p, *p)

	*p = 10
	fmt.Println(p, *p, i)

	// No pointer arithmetic as we have in C.
}

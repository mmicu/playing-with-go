package main

import (
	"fmt"
	"math/rand"
)

func add(x int, y int) int {
	return x + y
}

// We can specify the type only once.
func add2(x, y int) int {
	return x + y
}

// A function can return multiple values.
func swap(x, y int) (int, int) {
	return y, x
}

// Go return values may be named.
// These names should be used to document the meaning of the return values.
//
// A return statement without arguments returns the named return values -> "naked" return.
func rand_values(max int) (x, y int) {
	x = rand.Intn(max)
	y = rand.Intn(max)
	return
}

func main() {
	fmt.Println("add(1, 4) = ", add(1, 4))
	fmt.Println("add(11, 24) = ", add(11, 24))

	fmt.Println("add2(1, 4) = ", add2(1, 4))
	fmt.Println("add2(11, 24) = ", add2(11, 24))

	a, b := swap(10, 11)
	fmt.Println(a, b)

	a, b = rand_values(1000)
	fmt.Println(a, b)
}

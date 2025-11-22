package main

import "fmt"

func main() {
	// The type [n]T is an array of n values of type T.
	//
	// Arrays cannot be resized.
	var a [10]int
	fmt.Println(a, len(a))

	a[0] = 10
	a[1] = 12
	fmt.Println(a)
}

package main

import (
	"fmt"
	"strings"
)

func main() {
	// A slice is a dynamically-sized, flexible view into the elements of an array.
	// In practice, slices are much more common than arrays.

	primes := [6]int{2, 3, 5, 7, 11, 13}
	fmt.Println(primes, len(primes))

	// The type []T is a slice with elements of type T.
	//
	// A slice is formed by specifying two indices, a low and high bound, separated by a colon: `a[low : high]`
	// This selects a half-open range which includes the first element, but excludes the last one.
	//
	// `low` and `high` are optional. The default is zero for the low bound and the length of the slice for the high bound.
	//
	// For the array
	//
	// ```
	// var a [10]int
	// ```
	//
	// These slice expressions are equivalent:
	//
	// ```
	// a[0:10]
	// a[:10]
	// a[0:]
	// a[:]
	// ```
	var s []int = primes[1:4]
	fmt.Println(s)

	// Slices are like references to arrays.
	// They do not store any data, and changing the elements of a slice modifies the corresponding elements of its underlying array.
	s[0] = 17
	fmt.Println(primes, s)

	// Slice literals.
	//
	// Like an array literal without the length (e.g. `[6]int{...}` instead of `[]int{...}`).
	q := []int{2, 3, 5, 7, 11, 13}
	fmt.Println(q)

	// A slice has both length and capacity.
	//
	//   * The length of a slice is the number of elements it contains.
	//   * The capacity of a slice is the number of elements in the underlying array, counting from the first element in the slice.
	fmt.Println(len(q), cap(q))

	// Nil slices.
	//
	// The zero value of a slice is nil.
	var ns []int
	fmt.Println(ns, len(ns), cap(ns))
	if ns == nil {
		fmt.Println("nil!")
	}

	// `make` usage.
	//
	// Slices can be created with the built-in `make` function; this is how you create dynamically-sized arrays.
	//
	// ```
	// b := make([]int, 0, 5) // len(b)=0, cap(b)=5
	// ```
	a := make([]int, 5)
	fmt.Printf("len=%d cap=%d %v\n", len(a), cap(a), a)

	// Slices of slices
	//
	// Slices can contain any type, including other slices.
	board := [][]string{
		[]string{"_", "_", "_"},
		[]string{"_", "_", "_"},
		[]string{"_", "_", "_"},
	}
	for i := 0; i < len(board); i++ {
		fmt.Printf("%s\n", strings.Join(board[i], " "))
	}

	// Appending to a slice
	//
	// ```
	// func append(s []T, vs ...T) []T
	// ```
	//
	// If the backing array of s is too small to fit all the given values a bigger array will be allocated. The returned slice will point to the newly allocated array.
	{
		var s []int
		fmt.Printf("%p len=%d cap=%d %v\n", s, len(s), cap(s), s)

		s = append(s, 1)
		fmt.Printf("%p len=%d cap=%d %v\n", s, len(s), cap(s), s)

		s = append(s, 2, 3, 4, 5, 6, 7, 8)
		fmt.Printf("%p len=%d cap=%d %v\n", s, len(s), cap(s), s)
	}
}

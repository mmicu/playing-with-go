package main

import "fmt"

// `var` usage at package level.
var x, y, z float32

// It cannot be used at package level.
// foo := 33

func main() {
	// `var` usage at function level.
	//
	// Without a value, every variable gets its own zero value:
	//
	// 	* 0 for the numeric types.
	// 	* false for the boolean type.
	// 	* "" for strings.
	var a, b, c int

	fmt.Println(x, y, z)
	fmt.Println(a, b, c)

	// `var` can include initializers.
	var i, j int = 1, 2
	fmt.Println(i, j)

	// Inside a function, the `:=` short assignment can be used in place of a `var`.
	k := 3
	fmt.Println(k)
}

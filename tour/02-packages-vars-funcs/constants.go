package main

import "fmt"

// Constants can be character, string, boolean, or numeric values.
//
// Constants cannot be declared using the := syntax.
const A = 100

func main() {
	fmt.Println(A)

	const B = "Hi!"
	fmt.Println(B)
}

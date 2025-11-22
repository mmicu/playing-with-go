package main

import "fmt"

func main() {
	i := 100
	// Braces are always required.
	if i > 100 {
		fmt.Println("i > 100")
	} else {
		fmt.Println("i <= 100")
	}

	// Similar to `for`, we can have a short statement to execute before the condition.
	if j := 200; j > 200 {
		fmt.Println("j > 200 since its value is", j)
	} else {
		fmt.Println("j <= 200 since its value is", j)
	}
	// `j` is not here anymore
}

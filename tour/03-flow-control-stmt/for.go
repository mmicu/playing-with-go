package main

import "fmt"

func main() {
	sum := 0

	for i := 0; i < 10; i++ {
		sum += i
	}
	fmt.Println(sum)

	// Init and post are optional.
	//
	// `; sum < 100;` is also valid, but `go fmt` will change it:
	for sum < 100 {
		sum += 10
	}
	fmt.Println(sum)

	// Infinite loop: `for {}`
}

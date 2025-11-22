package main

import "fmt"

var pow = []int{1, 2, 4, 8}

func main() {
	// The `range` form of the for loop iterates over a slice or map.
	//
	// When ranging over a slice, two values are returned for each iteration:
	//   1. The index.
	//   2. A copy of the element at that index.
	for i, v := range pow {
		fmt.Printf("2**%d = %d (%p, %p)\n", i, v, &v, &pow[i])
	}

	// We can skip the index or value by assigning to _.
	for i, _ := range pow {
		fmt.Printf("index %d\n", i)
	}
	for _, v := range pow {
		fmt.Printf("value %d\n", v)
	}

	// If we only want the index, we can omit the second variable.
	for i := range pow {
		fmt.Printf("index %d\n", i)
	}
}

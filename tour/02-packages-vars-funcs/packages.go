package main

// Preferred parenthesized and "factored" import statement.
import (
	"fmt"
	"math"
	"math/rand"
)

func main() {
	fmt.Println("Random number:", rand.Intn(10))

	// A name is exported if it begins with a capital letter.
	// That's why we can use `math.Pi` and not `math.pi`.
	fmt.Println("math.Pi = ", math.Pi)
}

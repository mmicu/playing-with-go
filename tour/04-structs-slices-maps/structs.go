package main

import "fmt"

// A `struct` is a collection of fields.
type Point struct {
	X int
	Y int
}

func main() {
	p := Point{1, 2}
	fmt.Println(p)
	// Use a dot to access struct fields.
	p.X = 10
	p.Y = 20
	fmt.Println(p)

	// Struct fields can be accessed through a struct pointer.
	pp := &p
	fmt.Println(p, pp)
	pp.X = 100
	fmt.Println(p, pp)
	// `pp.x` is just syntax sugar for `(*pp).X`.
	(*pp).X = 1000
	fmt.Println(p, pp)

	// Struct literals denotes a newly allocated struct value by listing the values of its fields.
	fmt.Println(
		Point{1, 2},
		Point{},
		Point{Y: 10},
		&Point{},
	)
}

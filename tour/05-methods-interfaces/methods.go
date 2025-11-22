package main

import (
	"fmt"
	"math"
)

type Vertex struct {
	X, Y float64
}

// Method on `Vertex`.
func (v Vertex) Abs() float64 {
	// `v` is a copy of the original `Vertex` object.
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

// Function on `Vertex`.
func Abs(v Vertex) float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

// Method on a `Vertex` pointer receiver.
//
// Methods with pointer receivers can modify the value to which the receiver points (as the one below).
// Since methods often need to modify their receiver, pointer receivers are more common than value receivers.
func (v *Vertex) Double() {
	v.X *= 2
	v.Y *= 2
}

// Methods can be defined on non-struct types too.
//
// However, we cannot declare a method with a receiver whose type is defined in another package
// (which includes the built-in types such as int).
type MyFloat float64

func (f MyFloat) Abs() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}

func main() {
	// Go does not have classes, but you can define methods on types.
	//
	// A method is a function with a special *receiver* argument (between `func` and the method name).
	v := Vertex{3, 4}

	// Method.
	fmt.Println(v.Abs())
	// Method on pointer receiver.
	fmt.Println("Original", v)
	v.Double()
	fmt.Println("After first double", v)
	// Same as:
	(&v).Double()
	fmt.Println("After second double", v)

	// General function.
	fmt.Println(Abs(v))

	// Method on non-struct type.
	f := MyFloat(-10.3)
	fmt.Println(f, f.Abs())

	// Unlike functions, methods with value receivers take either a value or a pointer as the receiver when they are called.
	fmt.Println(v.Abs())
	fmt.Println((&v).Abs())
	p := &Vertex{3, 4}
	fmt.Println(p.Abs())
	fmt.Println((*p).Abs())

	// Choosing a value or pointer receiver?
	//
	// There are two reasons to use a pointer receiver:
	//   1. The method can modify the value that its receiver points to.
	//   2. Avoid copying the value on each method call.
	//
	// In general, all methods on a given type should have either value or pointer receivers, but not a mixture of both.
}

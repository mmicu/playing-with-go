package main

import (
	"fmt"
	"math"
)

// An interface type is defined as a set of method signatures.
// A value of interface type can hold any value that implements those methods.
//
// A type implements an interface by implementing all its methods. There is no explicit declaration of intent, no "implements" keyword.
//
// Under the hood, interface values can be thought of as a tuple of a value and a concrete type:
//
// (value, type)
//
// An interface value holds a value of a specific underlying concrete type.
// Calling a method on an interface value executes the method of the same name on its underlying type.
type Abser interface {
	Abs() float64
	// If such interface contains other methods,
	// we have to implement them all.
}

type MyFloat float64

func (f MyFloat) Abs() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}

type Vertex struct {
	X, Y float64
}

func (v *Vertex) Abs() float64 {
	// Just to prove the usage of a concrete `nil` value.
	if v == nil {
		return 0
	}

	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func main() {
	var a Abser

	f := MyFloat(-11.2)
	v := Vertex{3, 4}

	a = f // `a` `MyFloat` implements `Abser`
	fmt.Println(a.Abs())

	a = &v // `a` `*Vertex` implements `Abser`
	fmt.Println(a.Abs())

	// In the following line, v is a Vertex (not *Vertex) and does not implement Abser.
	//
	// We would get a compiler error from:
	// a = v

	// Interface values with nil underlying values
	//
	// If the concrete value inside the interface itself is `nil`, the method will be called with a `nil` receiver.
	var i Abser

	var nv *Vertex
	i = nv
	fmt.Println(i.Abs())

	// Nil interface values
	//
	// A nil interface value holds neither value nor concrete type.
	{
		var i Abser
		fmt.Printf("(%v, %T)\n", i, i)
		// Runtime error:
		// i.Abs()
	}
}

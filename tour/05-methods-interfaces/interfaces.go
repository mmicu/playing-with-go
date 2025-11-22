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

	// The empty interface
	//
	// The interface type that specifies zero methods is known as the empty interface:
	//
	// ```
	// interface{}
	// ```
	//
	// An empty interface may hold values of any type.
	// Empty interfaces are used by code that handles values of unknown type. For example, `fmt.Print` takes any number of arguments of type `interface{}`.
	{
		var i interface{}
		fmt.Printf("(%v, %T)\n", i, i)

		i = "Hello, world!"
		fmt.Printf("(%v, %T)\n", i, i)

		i = 10
		fmt.Printf("(%v, %T)\n", i, i)
	}

	// Type assertions
	//
	// A type assertion provides access to an interface value's underlying concrete value.
	//
	// ```
	// t := i.(T)
	// ```
	//
	// If `i` does not hold a `T`, the statement will trigger a `panic`.
	//
	// To test whether an interface value holds a specific type, a type assertion can return two values: the underlying value and a boolean value that reports whether the assertion succeeded.
	//
	// ```
	// t, ok := i.(T)
	// ```
	//
	{
		var i interface{} = "hello"

		s := i.(string)
		fmt.Println(s)

		s, ok := i.(string)
		fmt.Println(s, ok)

		f, ok := i.(float64)
		fmt.Println(f, ok)

		// panic.
		// f = i.(float64)
	}

	// Type switches
	//
	// A type switch is a construct that permits several type assertions in series.
	// The cases in a type switch specify types (not values), and those values are compared against the type of the value held by the given interface value.
	{
		do := func(i interface{}) {
			switch v := i.(type) {
			case int:
				fmt.Printf("Twice %v is %v\n", v, v*2)
			case string:
				fmt.Printf("%q is %v bytes long\n", v, len(v))
			default:
				fmt.Printf("I don't know about type %T!\n", v)
			}
		}

		do(1)
		do("hi")
		do(true)
	}
}

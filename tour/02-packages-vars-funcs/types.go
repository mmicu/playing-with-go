package main

import (
	"fmt"
	"math/cmplx"
)

/*
bool

string

int  int8  int16  int32  int64
uint uint8 uint16 uint32 uint64 uintptr

byte // alias for uint8

rune // alias for int32. It represents a Unicode code point.

float32 float64

complex64 complex128
*/

var (
	ToBe   bool       = false
	MaxInt uint64     = 1<<64 - 1
	z      complex128 = cmplx.Sqrt(-5 + 12i)
)

func main() {
	fmt.Printf("Type: %T Value: %v\n", ToBe, ToBe)
	fmt.Printf("Type: %T Value: %v\n", MaxInt, MaxInt)
	fmt.Printf("Type: %T Value: %v\n", z, z)

	// The expression T(v) converts the value v to the type T.
	var i int = 100
	f := float64(i)
	fmt.Printf("Type: %T Value: %v\n", f, f)

	a := 42           // int
	b := 3.142        // float64
	c := 0.867 + 0.5i // complex128
	fmt.Println(a, b, c)
}

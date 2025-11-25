package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

// One of the most ubiquitous interfaces is `Stringer` defined by the `fmt` package.
//
//	type Stringer interface {
//	    String() string
//	}
func (p Person) String() string {
	return fmt.Sprintf("%v (%v years)", p.Name, p.Age)
}

func main() {
	a := Person{"Arthur Dent", 42}
	z := Person{"Zaphod Beeblebrox", 9001}
	fmt.Println(a, z)
}

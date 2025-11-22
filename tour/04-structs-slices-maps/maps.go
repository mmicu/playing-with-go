package main

import "fmt"

type Vertex struct {
	Lat, Long float64
}

var m map[string]Vertex

func main() {
	// A map maps keys to values.
	//
	// The zero value of a map is `nil`. A `nil` map has no keys, nor can keys be added.
	//
	// The make function returns a map of the given type, initialized and ready for use.
	m = make(map[string]Vertex)
	m["Bell Labs"] = Vertex{
		40.68433, -74.39967,
	}
	fmt.Println(m["Bell Labs"])

	// Map literals.
	m = map[string]Vertex{
		"Bell Labs": Vertex{
			40.68433, -74.39967,
		},
		"Google": Vertex{
			37.42202, -122.08408,
		},
	}
	fmt.Println(m)
	fmt.Println(m["foo"])

	// If the top-level type is just a type name, you can omit it from the elements of the literal.
	m = map[string]Vertex{
		"Bell Labs": {40.68433, -74.39967},
		"Google":    {37.42202, -122.08408},
	}
	fmt.Println(m)

	// Mutating maps.
	m2 := make(map[string]int)
	m2["foo"] = 10
	fmt.Println(m2)

	elem := m2["foo"]
	zero_elem := m2["bar"]
	fmt.Println(elem, zero_elem)

	delete(m2, "foo")
	fmt.Println(m2)

	_, ok := m2["foo"]
	if ok {
		fmt.Println("`foo` is in the map")
	} else {
		fmt.Println("`foo` is not in the map")
	}
}

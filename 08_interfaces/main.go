package main

import (
	"fmt"
	"math"
)

// interfaces in go
// an interface defines a set of methods a type must have
// go uses implicit interface implementation - no "implements" keyword needed

// define an interface
type Shape interface {
	Area() float64
	Perimeter() float64
}

// these types implement Shape implicitly
// as long as they have Area() and Perimeter() methods

type Rect struct {
	W, H float64
}

func (r Rect) Area() float64 {
	return r.W * r.H
}

func (r Rect) Perimeter() float64 {
	return 2 * (r.W + r.H)
}

type Circ struct {
	R float64
}

func (c Circ) Area() float64 {
	return math.Pi * c.R * c.R
}

func (c Circ) Perimeter() float64 {
	return 2 * math.Pi * c.R
}

// function that accepts any Shape
func printShapeInfo(s Shape) {
	fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

// Stringer interface - if a type has String() method, fmt uses it automatically
type Dog struct {
	Name string
	Breed string
}

func (d Dog) String() string {
	return fmt.Sprintf("Dog(%s, %s)", d.Name, d.Breed)
}

// empty interface - can hold any value
// in newer go versions you can use `any` instead of `interface{}`
func printAnything(v interface{}) {
	fmt.Printf("value: %v, type: %T\n", v, v)
}

// interface with multiple methods
type Animal interface {
	Sound() string
	Name() string
}

type Cat struct{}
type Duck struct{}

func (c Cat) Sound() string { return "meow" }
func (c Cat) Name() string  { return "cat" }

func (d Duck) Sound() string { return "quack" }
func (d Duck) Name() string  { return "duck" }

func makeNoise(a Animal) {
	fmt.Printf("the %s says %s\n", a.Name(), a.Sound())
}

func main() {
	r := Rect{W: 4, H: 5}
	c := Circ{R: 3}

	// both satisfy the Shape interface
	printShapeInfo(r)
	printShapeInfo(c)

	// slice of interfaces - can hold different types
	shapes := []Shape{r, c, Rect{W: 2, H: 2}}
	for _, s := range shapes {
		printShapeInfo(s)
	}

	// Stringer
	dog := Dog{Name: "Rex", Breed: "Labrador"}
	fmt.Println(dog) // uses String() method automatically

	// empty interface
	printAnything(42)
	printAnything("hello")
	printAnything(true)
	printAnything(r)

	// type assertion - get the concrete type back from interface
	var s Shape = Rect{W: 3, H: 4}
	if rect, ok := s.(Rect); ok {
		fmt.Println("it's a rect with width:", rect.W)
	}

	// type switch - check multiple types
	// i dont fully get this but it runs
	values := []interface{}{42, "hello", 3.14, true, Rect{W: 1, H: 2}}
	for _, v := range values {
		switch t := v.(type) {
		case int:
			fmt.Println("int:", t)
		case string:
			fmt.Println("string:", t)
		case float64:
			fmt.Println("float64:", t)
		case bool:
			fmt.Println("bool:", t)
		default:
			fmt.Printf("unknown type: %T\n", t)
		}
	}

	// animals
	makeNoise(Cat{})
	makeNoise(Duck{})
}

package main

import (
	"fmt"
	"math"
)

// structs and methods
// structs are like classes in other languages but simpler (no inheritance)

// basic struct
type Person struct {
	Name string
	Age  int
	City string
}

// struct with different types
type Rectangle struct {
	Width  float64
	Height float64
}

// method on Rectangle - note the receiver (r Rectangle)
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// pointer receiver - use this when you want to modify the struct
// or when the struct is large (avoids copying)
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// method on Person
func (p Person) Greet() string {
	return fmt.Sprintf("Hi, I'm %s and I'm %d years old", p.Name, p.Age)
}

// pointer receiver to modify
func (p *Person) Birthday() {
	p.Age++
}

// Circle struct
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// embedded struct (like composition, not inheritance)
type Employee struct {
	Person     // embedded - Employee gets all Person fields
	Company string
	Salary  float64
}

func (e Employee) Info() string {
	return fmt.Sprintf("%s works at %s", e.Name, e.Company)
}

// struct with tags (used for json etc, just showing the syntax)
// type User struct {
// 	Name  string `json:"name"`
// 	Email string `json:"email"`
// }

func main() {
	// create a struct
	p1 := Person{Name: "Alice", Age: 28, City: "Boston"}
	fmt.Println(p1)
	fmt.Println(p1.Name)

	// another way to create (positional, but less readable)
	p2 := Person{"Bob", 32, "Seattle"}
	fmt.Println(p2)

	// zero value struct
	var p3 Person
	fmt.Println("zero person:", p3) // empty strings, 0 age

	// pointer to struct
	p4 := &Person{Name: "Carol", Age: 25, City: "Denver"}
	fmt.Println(p4.Name) // go auto-dereferences, dont need (*p4).Name

	// methods
	fmt.Println(p1.Greet())

	// pointer receiver method
	fmt.Println("before birthday:", p1.Age)
	p1.Birthday()
	fmt.Println("after birthday:", p1.Age)

	// rectangle
	rect := Rectangle{Width: 5, Height: 3}
	fmt.Printf("area: %.2f\n", rect.Area())
	fmt.Printf("perimeter: %.2f\n", rect.Perimeter())

	// scale modifies the rect (pointer receiver)
	rect.Scale(2)
	fmt.Printf("after scale - width: %.2f height: %.2f\n", rect.Width, rect.Height)

	// circle
	c := Circle{Radius: 7}
	fmt.Printf("circle area: %.2f\n", c.Area())

	// embedded struct
	emp := Employee{
		Person:  Person{Name: "Dave", Age: 35, City: "NYC"},
		Company: "TechCorp",
		Salary:  75000,
	}
	fmt.Println(emp.Info())
	fmt.Println(emp.Name)    // promoted field from Person
	fmt.Println(emp.Greet()) // promoted method from Person

	// anonymous struct - useful for quick one-off things
	point := struct {
		X, Y int
	}{X: 10, Y: 20}
	fmt.Println("point:", point)
}

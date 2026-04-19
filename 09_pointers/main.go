package main

import "fmt"

// pointers in go
// a pointer holds the memory address of a value
// use & to get address, * to dereference (get the value at that address)

func main() {
	// basic pointer
	x := 42
	p := &x // p is a pointer to x
	fmt.Println("x:", x)
	fmt.Println("address of x:", p)  // prints something like 0xc000014090
	fmt.Println("value at p:", *p)   // dereference - prints 42

	// modifying through pointer
	*p = 100
	fmt.Println("x after modifying through pointer:", x) // x is now 100

	// pointer to different types
	name := "alice"
	namePtr := &name
	fmt.Println("name ptr:", namePtr)
	fmt.Println("name value:", *namePtr)

	// nil pointer - default value for pointers
	var ptr *int
	fmt.Println("nil pointer:", ptr) // prints <nil>
	// fmt.Println(*ptr) // this would PANIC - cant dereference nil pointer

	// new() - allocates memory and returns a pointer
	// maybe this is wrong? but it seems to work
	numPtr := new(int)
	fmt.Println("new int pointer:", numPtr)
	fmt.Println("value:", *numPtr) // zero value = 0
	*numPtr = 55
	fmt.Println("after assign:", *numPtr)

	// passing pointer to function
	val := 10
	fmt.Println("before:", val)
	increment(&val)
	fmt.Println("after increment:", val) // should be 11

	// without pointer - value is copied, original unchanged
	val2 := 10
	fmt.Println("before:", val2)
	incrementCopy(val2)
	fmt.Println("after incrementCopy:", val2) // still 10

	// pointer to struct
	type Point struct {
		X, Y int
	}

	pt := &Point{X: 1, Y: 2}
	fmt.Println("point:", pt)
	fmt.Println("x:", pt.X) // go auto-dereferences, same as (*pt).X
	pt.X = 99
	fmt.Println("after modify:", pt)

	// double pointer (pointer to pointer) - rarely needed but exists
	a := 5
	b := &a
	c := &b
	fmt.Println("a:", a)
	fmt.Println("*b:", *b)
	fmt.Println("**c:", **c) // double dereference
}

// this modifies the original because we pass a pointer
func increment(n *int) {
	*n++
}

// this does NOT modify the original, just a copy
func incrementCopy(n int) {
	n++ // only changes local copy
}

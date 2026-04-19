package main

import (
	"fmt"
	"math"
)

// basic data types in go
// there are a lot of int types which is overwhelming at first

func main() {
	// integers
	var a int = 100
	var b int8 = 127    // max value for int8
	var c int16 = 32000
	var d int32 = 2000000
	var e int64 = 9000000000

	fmt.Println("ints:", a, b, c, d, e)

	// unsigned ints (no negatives)
	var u uint = 42
	var u8 uint8 = 255 // max is 255 for uint8
	fmt.Println("uints:", u, u8)

	// floats
	var f32 float32 = 3.14
	var f64 float64 = 3.141592653589793
	fmt.Println("floats:", f32, f64)

	// using math package
	fmt.Println("sqrt of 16:", math.Sqrt(16))

	// booleans
	var isReady bool = true
	var isDone = false
	fmt.Println("bools:", isReady, isDone)

	// strings
	var greeting string = "hello go"
	fmt.Println("string:", greeting)
	fmt.Println("length:", len(greeting)) // length in bytes not characters i think

	// string concatenation
	firstName := "john"
	lastName := "doe"
	fullName := firstName + " " + lastName
	fmt.Println("full name:", fullName)

	// rune - this is basically a character (unicode code point)
	// i dont fully get this but it runs
	var letter rune = 'A'
	fmt.Println("rune:", letter) // prints 65 (ascii value), not 'A'... weird

	// byte is alias for uint8
	var myByte byte = 'z'
	fmt.Println("byte:", myByte) // also prints number

	// complex numbers (probably wont use these much)
	var comp complex64 = 1 + 2i
	fmt.Println("complex:", comp)

	// type checking with %T
	fmt.Printf("type of a: %T\n", a)
	fmt.Printf("type of f64: %T\n", f64)
	fmt.Printf("type of greeting: %T\n", greeting)
}

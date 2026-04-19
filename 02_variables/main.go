package main

import "fmt"

// variables and constants in go
// there are like 3 ways to declare variables which is kinda annoying

const Pi = 3.14159
const AppName = "my go app"

// you can also do a const block i guess
const (
	MaxRetries = 5
	Version    = "1.0"
)

func main() {
	// long way to declare a variable
	var name string = "alice"

	// go can infer the type, so this works too
	var age = 25

	// short declaration, this is the most common way i think
	city := "new york"

	// multiple variables at once
	var x, y int = 10, 20

	fmt.Println(name, age, city)
	fmt.Println(x, y)

	// zero values - go sets defaults if you dont initialize
	var score int     // 0
	var active bool   // false
	var label string  // ""
	fmt.Println("zero values:", score, active, label)

	// constants
	fmt.Println("Pi is:", Pi)
	fmt.Println("App:", AppName)
	fmt.Println("Max retries:", MaxRetries)

	// iota - this is confusing but i think it works
	// moved iota example to its own const block below main, see bottom of file

	// reassigning variables
	name = "bob"
	age = 30
	fmt.Println("updated:", name, age)

	// NOTE: cant reassign constants, this would cause error:
	// Pi = 3.0  <-- nope

	// type conversion, go doesnt do implicit conversion
	var myInt int = 42
	var myFloat float64 = float64(myInt) // have to be explicit
	fmt.Println(myInt, myFloat)
}

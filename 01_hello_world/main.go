package main

import "fmt"

// this is my first go program!! pretty excited
// go is weird coming from python but i think i get it

func main() {
	// just printing hello world, classic first program
	fmt.Println("Hello, World!")

	// tried Println vs Printf, Printf needs \n at the end i think
	fmt.Printf("hello again from printf\n")

	// Print doesnt add newline automatically, learned that the hard way
	fmt.Print("no newline here")
	fmt.Print(" ...see?\n")
}

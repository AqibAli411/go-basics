package main

import "fmt"

// control structures - if/else and loops
// go only has one loop keyword: for. no while loop!

func main() {
	// basic if/else
	age := 20
	if age >= 18 {
		fmt.Println("adult")
	} else {
		fmt.Println("not adult")
	}

	// if with else if
	score := 75
	if score >= 90 {
		fmt.Println("A")
	} else if score >= 80 {
		fmt.Println("B")
	} else if score >= 70 {
		fmt.Println("C")
	} else {
		fmt.Println("F")
	}

	// if with short statement - this is a go thing, kinda cool
	// the variable declared here only exists inside the if block
	if num := 10; num > 5 {
		fmt.Println("num is greater than 5:", num)
	}
	// fmt.Println(num) // this would error, num is out of scope here

	// basic for loop
	for i := 0; i < 5; i++ {
		fmt.Println("i =", i)
	}

	// for as a while loop (go doesnt have while keyword)
	count := 0
	for count < 3 {
		fmt.Println("count:", count)
		count++
	}

	// infinite loop with break
	// maybe this is wrong? but it works
	x := 0
	for {
		if x >= 3 {
			break
		}
		fmt.Println("x:", x)
		x++
	}

	// continue - skip current iteration
	for i := 0; i < 5; i++ {
		if i == 2 {
			continue // skip 2
		}
		fmt.Println("loop val:", i)
	}

	// switch statement
	day := "monday"
	switch day {
	case "monday":
		fmt.Println("start of the week ugh")
	case "friday":
		fmt.Println("finally friday")
	case "saturday", "sunday": // multiple values in one case
		fmt.Println("weekend!")
	default:
		fmt.Println("just a regular day")
	}

	// switch with no condition (like if/else chain)
	temp := 35
	switch {
	case temp < 0:
		fmt.Println("freezing")
	case temp < 20:
		fmt.Println("cold")
	case temp < 30:
		fmt.Println("nice")
	default:
		fmt.Println("hot")
	}

	// range loop - used with arrays/slices/maps (preview)
	nums := []int{10, 20, 30, 40}
	for index, value := range nums {
		fmt.Printf("index %d = %d\n", index, value)
	}

	// if you dont need the index use _
	for _, v := range nums {
		fmt.Println("value:", v)
	}
}

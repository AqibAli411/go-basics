package main

import "fmt"

// functions in go
// go functions can return multiple values which is really useful

// basic function
func greet(name string) string {
	return "Hello, " + name + "!"
}

// function with multiple params
func add(a int, b int) int {
	return a + b
}

// shorthand when params have same type
func multiply(a, b int) int {
	return a * b
}

// multiple return values!! this is one of my favorite go features
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cant divide by zero")
	}
	return a / b, nil
}

// named return values - i dont use this much but its a thing
func minMax(nums []int) (min, max int) {
	min = nums[0]
	max = nums[0]
	for _, n := range nums {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return // "naked return" - returns named values
}

// variadic function - accepts any number of arguments
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// functions are first class in go, can pass them around
func applyTwice(f func(int) int, x int) int {
	return f(f(x))
}

// returning a function (closure)
func makeMultiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

func main() {
	// basic calls
	fmt.Println(greet("world"))
	fmt.Println(add(3, 4))
	fmt.Println(multiply(5, 6))

	// multiple return values
	result, err := divide(10, 3)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Printf("10 / 3 = %.4f\n", result)
	}

	// error case
	_, err = divide(5, 0)
	if err != nil {
		fmt.Println("got error:", err)
	}

	// named returns
	nums := []int{3, 1, 4, 1, 5, 9, 2, 6}
	mn, mx := minMax(nums)
	fmt.Println("min:", mn, "max:", mx)

	// variadic
	fmt.Println("sum:", sum(1, 2, 3, 4, 5))
	fmt.Println("sum:", sum(10, 20))

	// spread a slice into variadic function
	vals := []int{1, 2, 3, 4}
	fmt.Println("sum from slice:", sum(vals...))

	// anonymous function
	double := func(x int) int {
		return x * 2
	}
	fmt.Println("double 5:", double(5))

	// passing function as argument
	fmt.Println("apply double twice to 3:", applyTwice(double, 3))

	// closure
	triple := makeMultiplier(3)
	fmt.Println("triple 7:", triple(7))

	// immediately invoked function
	result2 := func(a, b int) int {
		return a + b
	}(10, 20)
	fmt.Println("immediately invoked:", result2)

	// defer - runs at end of function, useful for cleanup
	// this is confusing but i think it works
	defer fmt.Println("this prints last (deferred)")
	fmt.Println("this prints first")
}

package main

import "fmt"

// arrays, slices, and maps
// slices are more useful than arrays i think, arrays have fixed size

func main() {
	// --- ARRAYS ---
	// fixed size, rarely used directly in go
	var arr [5]int // array of 5 ints, all zero by default
	arr[0] = 10
	arr[1] = 20
	fmt.Println("array:", arr)

	// array literal
	fruits := [3]string{"apple", "banana", "cherry"}
	fmt.Println("fruits:", fruits)
	fmt.Println("first fruit:", fruits[0])

	// let compiler count the size with ...
	colors := [...]string{"red", "green", "blue"}
	fmt.Println("colors:", colors, "len:", len(colors))

	// --- SLICES ---
	// slices are like dynamic arrays, way more common
	var s []int // nil slice
	fmt.Println("nil slice:", s, len(s))

	// make a slice
	s = make([]int, 5) // length 5, capacity 5
	fmt.Println("make slice:", s)

	// slice literal
	nums := []int{1, 2, 3, 4, 5}
	fmt.Println("nums:", nums)

	// append to slice
	nums = append(nums, 6, 7)
	fmt.Println("after append:", nums)

	// slicing a slice (confusing name lol)
	// [low:high] - low is inclusive, high is exclusive
	fmt.Println("slice[1:4]:", nums[1:4]) // elements at index 1,2,3
	fmt.Println("slice[:3]:", nums[:3])   // first 3
	fmt.Println("slice[3:]:", nums[3:])   // from index 3 to end

	// len vs cap
	// len = number of elements
	// cap = underlying array capacity (i dont fully understand this yet)
	s2 := make([]int, 3, 10)
	fmt.Printf("len=%d cap=%d\n", len(s2), cap(s2))

	// 2d slice
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	fmt.Println("matrix:", matrix)
	fmt.Println("matrix[1][2]:", matrix[1][2]) // should be 6

	// copy slice
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	copy(dst, src)
	dst[0] = 99
	fmt.Println("src:", src) // src unchanged
	fmt.Println("dst:", dst)

	// --- MAPS ---
	// key-value pairs, like dict in python
	var m map[string]int // nil map, cant write to this yet
	fmt.Println("nil map:", m)

	// make a map
	m = make(map[string]int)
	m["alice"] = 90
	m["bob"] = 85
	m["charlie"] = 92
	fmt.Println("map:", m)

	// map literal
	scores := map[string]int{
		"alice":   90,
		"bob":     85,
		"charlie": 92,
	}
	fmt.Println("scores:", scores)

	// access a value
	fmt.Println("alice score:", scores["alice"])

	// check if key exists - the ok pattern
	val, ok := scores["dave"]
	if ok {
		fmt.Println("dave:", val)
	} else {
		fmt.Println("dave not found") // this will print
	}

	// delete from map
	delete(scores, "bob")
	fmt.Println("after delete:", scores)

	// loop over map (order is random! go randomizes map iteration)
	for key, value := range scores {
		fmt.Printf("%s: %d\n", key, value)
	}
}

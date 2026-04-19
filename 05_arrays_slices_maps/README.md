# Arrays, Slices, and Maps

## arrays
- fixed size, defined at compile time
- not used that much in practice, slices are better
- `[3]string` and `[4]string` are DIFFERENT types in go

## slices
- dynamic size, built on top of arrays
- use `make([]int, length)` or literal `[]int{1,2,3}`
- `append()` adds elements, returns new slice (dont forget to reassign!)
- slicing syntax: `s[low:high]` - low inclusive, high exclusive
- len = how many elements, cap = capacity of underlying array

## maps
- key-value store, like dict in python or HashMap in java
- always use make() or literal syntax, nil map will panic on write
- use the "ok" pattern to check if a key exists: `val, ok := m[key]`
- delete with `delete(m, key)`
- map iteration order is NOT guaranteed (go randomizes it)

## gotchas
- slices are reference types! if you do `b := a` they share the same underlying array
- use `copy()` if you want an independent copy
- writing to a nil map causes a panic (runtime error)
- appending to a slice might create a new underlying array if capacity is exceeded

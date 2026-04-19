# Pointers

## basics
- `&x` = address of x (gives you a pointer)
- `*p` = value at address p (dereference)
- pointer type is written as `*int`, `*string` etc

## why use pointers
- pass large structs without copying
- modify a variable inside a function
- share data between parts of your program

## nil pointer
- default value of a pointer is nil
- dereferencing nil pointer causes a PANIC (runtime crash)
- always check if pointer is nil before dereferencing

## new()
- `new(int)` allocates memory for an int and returns a pointer to it
- the value is zero-initialized
- honestly i mostly just use `&SomeStruct{}` instead of new()

## pointer to struct
- go auto-dereferences struct pointers
- `pt.X` works even if pt is a pointer, dont need `(*pt).X`

## things that confused me
- kept forgetting to use * when i wanted the value not the address
- the difference between passing by value vs pointer took some examples to understand
- double pointers (**) are confusing, probably wont use them much

# Interfaces

## what is an interface
- defines a set of method signatures
- any type that has those methods automatically implements the interface
- NO explicit "implements" keyword like java - this is called implicit implementation

## why interfaces are useful
- write functions that work with multiple types
- decouple code - dont care about the concrete type, just the behavior
- makes testing easier (can swap in mock types)

## empty interface
- `interface{}` or `any` can hold any value
- useful but loses type safety, use sparingly

## type assertion
- `val, ok := someInterface.(ConcreteType)` - safely get concrete type
- if ok is false, the assertion failed (type doesnt match)
- dont do `val := someInterface.(ConcreteType)` without ok check, it will panic

## type switch
- like a switch but checks the type of an interface value
- cleaner than a bunch of if/else type assertions

## Stringer interface
- if your type has `String() string` method, fmt.Println uses it automatically
- really handy for printing custom types nicely

## things that confused me
- took me a while to understand implicit implementation
- kept trying to write `implements Shape` like in java lol
- nil interface vs interface holding nil value is apparently different, havent fully figured that out yet

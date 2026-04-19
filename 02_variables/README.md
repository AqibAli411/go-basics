# Variables and Constants

## ways to declare variables
1. `var name string = "alice"` - full declaration
2. `var age = 25` - type inferred
3. `city := "new york"` - short declaration (only inside functions)

## things that tripped me up
- `:=` only works inside a function, not at package level
- go has zero values for everything, so you dont always need to initialize
- NO implicit type conversion!! have to do float64(myInt) etc. this is annoying

## constants
- use `const` keyword
- can group them in a block with `()`
- iota is a thing for auto-incrementing constants, still dont fully understand it

## TODO
- look more into iota
- understand when to use var vs :=

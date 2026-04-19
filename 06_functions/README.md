# Functions

## basics
- `func name(params) returnType { }`
- if multiple params have same type: `func add(a, b int)`
- functions are first-class citizens (can be stored in variables, passed around)

## multiple return values
- go can return multiple values: `func divide(a, b float64) (float64, error)`
- super useful for returning a value + an error
- use `_` to ignore a return value you dont need

## named returns
- can name the return values in the signature
- then just use `return` with no values (naked return)
- i find this a bit confusing, not sure when to use it

## variadic functions
- use `...type` to accept any number of args
- inside the function it's treated as a slice
- spread a slice with `vals...` when calling

## closures
- functions can capture variables from outer scope
- `makeMultiplier` is a good example - the returned function remembers `factor`

## defer
- `defer` delays execution until the surrounding function returns
- deferred calls run in LIFO order (last in, first out)
- useful for closing files, releasing locks etc

## TODO
- practice more with closures
- understand defer order better (multiple defers)

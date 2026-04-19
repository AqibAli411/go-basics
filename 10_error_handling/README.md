# Error Handling

## the go way
- no try/catch/finally
- functions return `(value, error)` and caller checks the error
- if no error, return nil for the error value
- always handle errors, dont just ignore them (well... sometimes i use _ but thats bad)

## creating errors
- `errors.New("message")` - simple error
- `fmt.Errorf("context: %w", err)` - wrap an error with context (%w for wrapping)
- custom error type - implement the `error` interface (just needs `Error() string` method)

## checking errors
- `errors.Is(err, target)` - checks if err matches target (works through wrapped errors)
- `errors.As(err, &target)` - checks if err can be assigned to target type
- use Is for sentinel errors, As for custom error types

## sentinel errors
- predefined error variables like `var ErrNotFound = errors.New("not found")`
- callers can compare with errors.Is()
- common pattern in standard library

## panic and recover
- `panic()` stops normal execution (like throwing an exception)
- `recover()` inside a deferred function can catch a panic
- only use panic for truly unexpected situations, not normal errors
- most go code never uses panic/recover

## things i learned the hard way
- forgot to check err != nil and got weird behavior
- %w vs %v in fmt.Errorf - use %w if you want errors.Is/As to work through the wrap

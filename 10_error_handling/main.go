package main

import (
	"errors"
	"fmt"
)

// error handling in go
// go doesnt have try/catch, errors are just values returned from functions
// this feels weird at first but i kinda like it now

// custom error type
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// simple function that returns an error
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// using fmt.Errorf to add context to errors
func readConfig(filename string) error {
	if filename == "" {
		return fmt.Errorf("readConfig: filename cannot be empty")
	}
	// pretend we tried to open the file
	if filename == "missing.txt" {
		return fmt.Errorf("readConfig: file not found: %s", filename)
	}
	return nil
}

// wrapping errors with %w (go 1.13+)
func processFile(filename string) error {
	err := readConfig(filename)
	if err != nil {
		return fmt.Errorf("processFile failed: %w", err) // wrap the error
	}
	return nil
}

// function using custom error
func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age", Message: "cannot be negative"}
	}
	if age > 150 {
		return &ValidationError{Field: "age", Message: "unrealistically large"}
	}
	return nil
}

// sentinel errors - predefined error values
var ErrNotFound = errors.New("not found")
var ErrPermission = errors.New("permission denied")

func findUser(id int) (string, error) {
	users := map[int]string{1: "alice", 2: "bob"}
	user, ok := users[id]
	if !ok {
		return "", ErrNotFound
	}
	return user, nil
}

func main() {
	// basic error handling pattern
	result, err := divide(10, 3)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Printf("result: %.4f\n", result)
	}

	// error case
	_, err = divide(5, 0)
	if err != nil {
		fmt.Println("got error:", err)
	}

	// chained errors
	err = processFile("missing.txt")
	if err != nil {
		fmt.Println("process error:", err)
	}

	// unwrapping errors - errors.Is checks the chain
	err = processFile("missing.txt")
	innerErr := readConfig("missing.txt")
	if errors.Is(err, innerErr) {
		// this wont match because innerErr is a different instance
		// errors.Is works with sentinel errors or wrapped errors
		fmt.Println("errors match")
	}

	// sentinel error check
	_, err = findUser(99)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("user not found (sentinel error check)")
	}

	// custom error type assertion with errors.As
	err = validateAge(-5)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			fmt.Printf("validation failed - field: %s, msg: %s\n", valErr.Field, valErr.Message)
		} else {
			fmt.Println("some other error:", err)
		}
	}

	// panic and recover - for truly unexpected situations
	// dont use panic for normal error handling!
	fmt.Println("about to call safeDiv...")
	result2 := safeDiv(10, 0)
	fmt.Println("safeDiv result:", result2)
}

// recover from panic - i dont fully get this but it runs
func safeDiv(a, b int) (result int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered from panic:", r)
			result = -1
		}
	}()
	return a / b // this panics if b is 0
}

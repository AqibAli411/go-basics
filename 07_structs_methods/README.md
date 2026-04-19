# Structs and Methods

## structs
- like a class but no inheritance
- fields are capitalized if you want them exported (accessible from other packages)
- lowercase fields are unexported (private to the package)

## creating structs
- `Person{Name: "Alice", Age: 28}` - named fields (recommended)
- `Person{"Alice", 28, "NYC"}` - positional (fragile, dont use much)
- `var p Person` - zero value

## methods
- defined outside the struct with a receiver: `func (p Person) Greet() string`
- value receiver = gets a copy of the struct
- pointer receiver = gets a pointer, can modify the original

## when to use pointer receiver
- when you need to modify the struct
- when the struct is large (avoid copying)
- generally just be consistent within a type

## embedding
- go uses composition instead of inheritance
- embed a struct inside another to "inherit" its fields and methods
- `emp.Name` works because Name is promoted from the embedded Person

## things i got confused about
- forgot to use pointer receiver when i wanted to modify struct, took a while to debug
- the auto-dereferencing is nice, dont need to write (*p).Name

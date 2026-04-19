# Basic Data Types

## integer types
- int, int8, int16, int32, int64
- uint, uint8, uint16, uint32, uint64
- just use `int` most of the time unless you have a reason

## float types
- float32 and float64
- use float64 for more precision (default when you do := with a decimal)

## string stuff
- strings are immutable in go
- len() gives bytes not characters, need to convert to rune slice for actual character count
- concatenate with +

## rune vs byte
- byte = uint8, used for ASCII
- rune = int32, used for unicode characters
- still kinda confused about when to use which

## notes
- go doesnt have a `char` type like C, uses rune instead
- complex numbers exist but i doubt ill ever use them
- %T in Printf shows the type which is useful for debugging

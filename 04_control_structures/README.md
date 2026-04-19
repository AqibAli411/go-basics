# Control Structures

## if/else
- no parentheses around condition (unlike java/c)
- curly braces are required always
- can declare a variable in the if statement itself (short statement syntax)

## loops
- go only has `for`, no `while` or `do-while`
- `for { }` = infinite loop, use break to exit
- `for condition { }` = acts like while
- `for i := 0; i < n; i++ { }` = classic for loop

## switch
- no need for `break` in each case (go does this automatically)
- can have multiple values per case separated by comma
- switch with no condition works like if/else chain

## range
- use `range` to loop over slices, arrays, maps, strings
- gives you index and value
- use `_` to ignore index or value if you dont need it

## things i keep forgetting
- no parentheses on if/for conditions!!
- break and continue work the same as other languages

# Goroutines

## what are goroutines
- lightweight threads managed by the go runtime
- way cheaper than OS threads (can run thousands/millions)
- start one with `go functionName()`

## WaitGroup
- use `sync.WaitGroup` to wait for goroutines to finish
- `wg.Add(1)` before starting goroutine
- `wg.Done()` inside goroutine when finished (use defer!)
- `wg.Wait()` blocks until count reaches zero

## loop variable gotcha
- when using goroutines in a loop, capture the loop variable!
- `i := i` inside the loop creates a new variable for each iteration
- without this, all goroutines might see the same value of i (the final one)
- this tripped me up a lot

## race conditions
- when multiple goroutines access shared data without synchronization = bad
- use `sync.Mutex` to protect shared data
- Lock() before accessing, Unlock() after (use defer Unlock() to be safe)
- can run `go run -race main.go` to detect race conditions

## things i still need to learn
- channels (next section)
- select statement
- context package for cancellation
- sync.RWMutex for read-heavy workloads

## note
- using time.Sleep to wait for goroutines is bad practice, only did it for simple demos
- always use WaitGroup or channels in real code

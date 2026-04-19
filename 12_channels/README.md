# Channels

## what are channels
- typed conduit for sending/receiving values between goroutines
- `make(chan int)` creates an unbuffered channel
- `ch <- value` sends a value
- `value := <-ch` receives a value

## unbuffered vs buffered
- unbuffered: sender blocks until receiver is ready (and vice versa)
- buffered: `make(chan int, 5)` - can hold 5 values, sender only blocks when full
- use buffered when you know how many items youll send

## closing channels
- `close(ch)` signals no more values will be sent
- receivers can check: `val, ok := <-ch` - ok is false when channel is closed
- `for val := range ch` automatically stops when channel is closed
- only the SENDER should close a channel, not the receiver

## directional channels
- `chan<- int` = send only
- `<-chan int` = receive only
- good for function signatures to make intent clear

## select statement
- like switch but for channel operations
- picks whichever case is ready
- if multiple are ready, picks one randomly
- can have a `default` case to avoid blocking

## patterns i learned
- done channel: use `chan struct{}` to signal goroutines to stop
- fan-out: distribute work across multiple goroutines
- pipeline: chain goroutines together with channels

## things that confused me
- deadlock! if nothing is receiving and you try to send on unbuffered channel, program hangs
- forgot to close channels and range loop never ended
- the direction syntax `chan<-` vs `<-chan` still trips me up sometimes

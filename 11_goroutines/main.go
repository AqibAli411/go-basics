package main

import (
	"fmt"
	"sync"
	"time"
)

// goroutines - lightweight threads in go
// just add "go" before a function call to run it concurrently
// this is one of the coolest things about go imo

func sayHello(name string) {
	fmt.Println("Hello from goroutine:", name)
}

func doWork(id int, wg *sync.WaitGroup) {
	defer wg.Done() // signal that this goroutine is done
	fmt.Printf("worker %d starting\n", id)
	time.Sleep(time.Millisecond * 100) // simulate some work
	fmt.Printf("worker %d done\n", id)
}

// race condition example - this is BAD, just showing what not to do
// counter := 0 // shared variable
// func badIncrement() { counter++ } // not safe to call from multiple goroutines

// safe version using mutex
type SafeCounter struct {
	mu    sync.Mutex
	count int
}

func (c *SafeCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func main() {
	// basic goroutine
	// without sleep, main might exit before goroutine runs
	go sayHello("alice")
	go sayHello("bob")
	go sayHello("charlie")

	// give goroutines time to run (bad practice, just for demo)
	time.Sleep(time.Millisecond * 10)
	fmt.Println("---")

	// WaitGroup - proper way to wait for goroutines
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1) // tell waitgroup to expect one more goroutine
		go doWork(i, &wg)
	}

	wg.Wait() // block until all goroutines call Done()
	fmt.Println("all workers finished")
	fmt.Println("---")

	// goroutine with anonymous function
	for i := 0; i < 3; i++ {
		i := i // capture loop variable! important gotcha
		go func() {
			fmt.Println("anon goroutine:", i)
		}()
	}
	time.Sleep(time.Millisecond * 10)
	fmt.Println("---")

	// safe counter with mutex
	counter := SafeCounter{}
	var wg2 sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			counter.Increment()
		}()
	}

	wg2.Wait()
	fmt.Println("final counter:", counter.Value()) // should be 100

	// goroutines are cheap - can run thousands
	// channels are the preferred way to communicate between goroutines
	// see 12_channels for that
}

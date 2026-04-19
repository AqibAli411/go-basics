package main

import (
	"fmt"
	"sync"
	"time"
)

// channels - way to communicate between goroutines
// "dont communicate by sharing memory, share memory by communicating"
// i read that somewhere, sounds smart

func producer(ch chan<- int) {
	for i := 1; i <= 5; i++ {
		fmt.Println("sending:", i)
		ch <- i // send value to channel
		time.Sleep(time.Millisecond * 50)
	}
	close(ch) // important! close when done sending
}

func consumer(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for val := range ch { // range on channel reads until closed
		fmt.Println("received:", val)
	}
}

// buffered channel example
func bufferedExample() {
	// buffered channel - can hold up to 3 values without a receiver
	ch := make(chan string, 3)

	ch <- "first"
	ch <- "second"
	ch <- "third"
	// ch <- "fourth" // this would block because buffer is full

	fmt.Println(<-ch) // first
	fmt.Println(<-ch) // second
	fmt.Println(<-ch) // third
}

// select statement - like switch but for channels
// i dont fully get this but it runs
func selectExample() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(time.Millisecond * 100)
		ch1 <- "from ch1"
	}()

	go func() {
		time.Sleep(time.Millisecond * 50)
		ch2 <- "from ch2"
	}()

	// select picks whichever channel is ready first
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("received:", msg1)
		case msg2 := <-ch2:
			fmt.Println("received:", msg2)
		}
	}
}

// done channel pattern - signal goroutine to stop
func doneChannelExample() {
	done := make(chan struct{}) // empty struct uses no memory

	go func() {
		for {
			select {
			case <-done:
				fmt.Println("goroutine stopping")
				return
			default:
				fmt.Println("working...")
				time.Sleep(time.Millisecond * 30)
			}
		}
	}()

	time.Sleep(time.Millisecond * 100)
	close(done) // signal goroutine to stop
	time.Sleep(time.Millisecond * 50) // give it time to stop
}

// fan-out pattern - one input, multiple workers
func fanOut() {
	jobs := make(chan int, 10)
	results := make(chan int, 10)

	// start 3 workers
	for w := 1; w <= 3; w++ {
		go func(id int) {
			for j := range jobs {
				// simulate work
				results <- j * j // square the number
			}
		}(w)
	}

	// send jobs
	for j := 1; j <= 9; j++ {
		jobs <- j
	}
	close(jobs)

	// collect results
	for i := 0; i < 9; i++ {
		fmt.Println("result:", <-results)
	}
}

func main() {
	// basic unbuffered channel
	ch := make(chan int)

	var wg sync.WaitGroup
	wg.Add(1)
	go consumer(ch, &wg)
	producer(ch)
	wg.Wait()

	fmt.Println("---")

	// buffered channel
	fmt.Println("buffered channel:")
	bufferedExample()

	fmt.Println("---")

	// select
	fmt.Println("select example:")
	selectExample()

	fmt.Println("---")

	// done channel
	fmt.Println("done channel:")
	doneChannelExample()

	fmt.Println("---")

	// fan-out
	fmt.Println("fan-out:")
	fanOut()
}

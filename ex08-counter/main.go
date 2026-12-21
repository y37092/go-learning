package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

const (
	goroutineCount       = 100
	incrementsPerRoutine = 1000
	expectedCount        = goroutineCount * incrementsPerRoutine
)

func runRacy() int {
	count := 0
	var wg sync.WaitGroup

	wg.Add(goroutineCount)

	for i := 0; i < goroutineCount; i++ {
		go func() {
			defer wg.Done()

			for j := 0; j < incrementsPerRoutine; j++ {
				count++
			}
		}()
	}

	wg.Wait()
	return count
}

type Counter struct {
	mu    sync.Mutex
	count int
}

func (c *Counter) Increment() {
	c.mu.Lock()
	c.count++
	c.mu.Unlock()
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.count
}

func runMutex() int {
	counter := &Counter{}
	var wg sync.WaitGroup

	wg.Add(goroutineCount)

	for i := 0; i < goroutineCount; i++ {
		go func() {
			defer wg.Done()

			for j := 0; j < incrementsPerRoutine; j++ {
				counter.Increment()
			}
		}()
	}

	wg.Wait()
	return counter.Value()
}

func runChannel() int {
	ch := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(goroutineCount)

	for i := 0; i < goroutineCount; i++ {
		go func() {
			defer wg.Done()

			for j := 0; j < incrementsPerRoutine; j++ {
				ch <- struct{}{}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	count := 0
	for range ch {
		count++
	}

	return count
}

func usage() {
	fmt.Fprintln(os.Stderr, "用法：go run . [racy|mutex|channel]")
	os.Exit(1)
}

func main() {
	if len(os.Args) != 2 {
		usage()
	}

	mode := os.Args[1]

	var run func() int

	switch mode {
	case "racy":
		run = runRacy
	case "mutex":
		run = runMutex
	case "channel":
		run = runChannel
	default:
		usage()
	}

	start := time.Now()
	actual := run()
	elapsed := time.Since(start)

	fmt.Printf("%s：期望 %d，实际 %d，用时 %s\n",
		mode,
		expectedCount,
		actual,
		elapsed.Round(time.Millisecond),
	)
}

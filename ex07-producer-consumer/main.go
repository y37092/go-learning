package main

import (
	"fmt"
	"sync"
	"time"
)

type Result struct {
	ConsumerID int
	Number     int
	Square     int
}

func producer(tasks chan<- int, total int) {
	defer close(tasks)

	for i := 1; i <= total; i++ {
		tasks <- i
	}
}

func consumer(id int, tasks <-chan int, results chan<- Result) {
	for n := range tasks {
		time.Sleep(10 * time.Millisecond)

		results <- Result{
			ConsumerID: id,
			Number:     n,
			Square:     n * n,
		}
	}
}

func main() {
	const total = 100
	const consumerCount = 3

	tasks := make(chan int)
	results := make(chan Result)

	start := time.Now()

	go producer(tasks, total)

	var wg sync.WaitGroup

	for id := 1; id <= consumerCount; id++ {
		wg.Add(1)

		go func(consumerID int) {
			defer wg.Done()
			consumer(consumerID, tasks, results)
		}(id)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	counts := make([]int, consumerCount+1)
	totalResults := 0
	sum := 0

	for result := range results {
		totalResults++
		sum += result.Square
		counts[result.ConsumerID]++
	}

	elapsed := time.Since(start)

	fmt.Printf("共收到 %d 个结果\n", totalResults)
	fmt.Printf("平方和：%d\n", sum)

	for id := 1; id <= consumerCount; id++ {
		fmt.Printf("消费者 %d 处理了 %d 个\n", id, counts[id])
	}

	fmt.Printf("总用时：%s\n", elapsed.Round(time.Millisecond))
}

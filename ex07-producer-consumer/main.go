// 生产者-消费者模式：一个生产者发送数字，三个消费者并发计算平方，main 汇总结果
//
// 用法：
//
//	go run .
package main

import (
	"fmt"
	"sync"
	"time"
)

// Result 保存一个任务的处理结果，以及处理它的消费者编号。
type Result struct {
	ConsumerID int
	Number     int
	Square     int
}

// producer 依次发送 1 到 total。参数类型 chan<- int 表示只能向 tasks 发送。
func producer(tasks chan<- int, total int) {
	// 生产者是 tasks 唯一的发送方，由它在发送完后关闭，消费者的 range 才能结束。
	defer close(tasks)

	for i := 1; i <= total; i++ {
		tasks <- i
	}
}

// consumer 不断取出任务并发送计算结果，直到 tasks 被关闭且取空。
// <-chan int 表示只能接收，chan<- Result 表示只能发送。
func consumer(id int, tasks <-chan int, results chan<- Result) {
	for n := range tasks {
		// 用休眠模拟处理任务所需的时间。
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

	// 两个 channel 都没有缓冲：发送方会阻塞，直到有接收方取走数据。
	tasks := make(chan int)
	results := make(chan Result)

	start := time.Now()

	go producer(tasks, total)

	var wg sync.WaitGroup

	// 启动多个消费者，它们从同一个 tasks 中争抢任务，每个任务只会被取走一次。
	for id := 1; id <= consumerCount; id++ {
		wg.Add(1)

		go func(consumerID int) {
			defer wg.Done()
			consumer(consumerID, tasks, results)
		}(id)
	}

	// 所有消费者都结束后才能关闭 results，因此由单独的 goroutine 统一等待并关闭。
	// 不能在 main 中先 Wait 再收集：没有人接收结果，消费者会卡在发送，形成死锁。
	go func() {
		wg.Wait()
		close(results)
	}()

	// 消费者编号从 1 开始，多分配一个位置，便于直接用编号作为下标。
	counts := make([]int, consumerCount+1)
	totalResults := 0
	sum := 0

	// 只有 main 会修改这些统计变量，因此不需要加锁；results 关闭后循环结束。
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

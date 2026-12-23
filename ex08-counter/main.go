// 并发计数器：对比存在竞态条件、使用 Mutex 和使用 Channel 三种实现
//
// 用法：
//
//	go run . [racy|mutex|channel]
package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

// 启动 100 个 goroutine，每个加 1000 次，正确结果应为 100000。
const (
	goroutineCount       = 100
	incrementsPerRoutine = 1000
	expectedCount        = goroutineCount * incrementsPerRoutine
)

// runRacy 故意不做同步，用来演示竞态条件，结果通常小于期望值。
func runRacy() int {
	count := 0
	var wg sync.WaitGroup

	wg.Add(goroutineCount)

	for i := 0; i < goroutineCount; i++ {
		go func() {
			defer wg.Done()

			for j := 0; j < incrementsPerRoutine; j++ {
				// count++ 包含读取、加一、写回三步，多个 goroutine 交错执行时会互相覆盖。
				count++
			}
		}()
	}

	wg.Wait()
	return count
}

// Counter 是并发安全的计数器，mu 用来保护 count。
type Counter struct {
	mu    sync.Mutex
	count int
}

// Increment 将计数加一。必须使用指针接收者，否则修改的是副本，锁也会被一起复制。
func (c *Counter) Increment() {
	c.mu.Lock()
	c.count++
	c.mu.Unlock()
}

// Value 返回当前计数。读取同样需要加锁，避免与写入同时发生。
func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.count
}

// runMutex 使用互斥锁，保证同一时刻只有一个 goroutine 修改计数。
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

// runChannel 让各 goroutine 只发送信号，由当前 goroutine 独自累加，不共享计数变量。
func runChannel() int {
	// 这里只需要传递“加一”的信号，不需要数据，因此使用不占空间的空结构体。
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

	// 所有发送方结束后再关闭 channel，让下面的 range 循环能够退出。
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

// usage 将用法打印到标准错误，并以状态码 1 退出。
func usage() {
	fmt.Fprintln(os.Stderr, "用法：go run . [racy|mutex|channel]")
	os.Exit(1)
}

func main() {
	if len(os.Args) != 2 {
		usage()
	}

	mode := os.Args[1]

	// 三种实现的函数签名相同，可以用函数变量保存选中的版本，统一计时和输出。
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

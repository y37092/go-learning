// 演示 goroutine 泄漏：对比超时后 goroutine 永远阻塞的版本与修复后的版本
//
// 用法：
//
//	go run . [leak|fixed]
package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"time"
)

// 共执行 20 次查询，每次随机耗时 10～100 毫秒，超过 50 毫秒算超时。
// observeDelay 大于最长查询耗时，等待后仍存在的 goroutine 就是泄漏的。
const (
	queryCount       = 20
	queryTimeout     = 50 * time.Millisecond
	minQueryDuration = 10
	maxQueryDuration = 100
	observeDelay     = 200 * time.Millisecond
)

// randomQueryDuration 返回 minQueryDuration～maxQueryDuration 毫秒（含两端）的随机时长。
func randomQueryDuration(rng *rand.Rand) time.Duration {
	ms := minQueryDuration + rng.Intn(maxQueryDuration-minQueryDuration+1)
	return time.Duration(ms) * time.Millisecond
}

// queryLeak 模拟带超时的查询，故意使用无缓冲 channel，超时后会泄漏一个 goroutine。
func queryLeak(rng *rand.Rand) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	// 无缓冲 channel：发送方必须等到有接收方才能继续。
	result := make(chan struct{})

	duration := randomQueryDuration(rng)

	go func() {
		time.Sleep(duration)
		// 超时后 queryLeak 已经返回，没有人再接收，goroutine 会永远卡在这里。
		result <- struct{}{}
	}()

	// 等待查询结果或超时，哪个先发生就执行哪个分支。
	select {
	case <-result:
		return nil
	case <-ctx.Done():
		// 使用 %w 包装，调用方可以通过 errors.Is 判断是否超时。
		return fmt.Errorf("查询超时：%w", ctx.Err())
	}
}

// queryFixed 与 queryLeak 的唯一区别是 channel 的缓冲容量为 1，超时后 goroutine 仍能正常退出。
func queryFixed(rng *rand.Rand) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	// 缓冲容量为 1：即使没有接收方，唯一的一次发送也能立即完成。
	result := make(chan struct{}, 1)

	duration := randomQueryDuration(rng)

	go func() {
		time.Sleep(duration)
		// 超时后结果留在缓冲区，goroutine 直接退出，channel 之后由垃圾回收处理。
		result <- struct{}{}
	}()

	// 等待查询结果或超时，哪个先发生就执行哪个分支。
	select {
	case <-result:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("查询超时：%w", ctx.Err())
	}
}

// printUsage 将用法打印到标准错误，并以状态码 1 退出。
func printUsage() {
	fmt.Fprintln(os.Stderr, "用法: go run . leak")
	fmt.Fprintln(os.Stderr, "  或: go run . fixed")
	os.Exit(1)
}

func main() {
	if len(os.Args) != 2 {
		printUsage()
	}

	// 两个版本的函数签名相同，用函数变量保存选中的版本。
	var query func(*rand.Rand) error

	switch os.Args[1] {
	case "leak":
		query = queryLeak
	case "fixed":
		query = queryFixed
	default:
		printUsage()
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// NumGoroutine 返回当前存在的 goroutine 数量，此时只有 main 自己。
	fmt.Printf("开始前: %d 个 goroutine\n", runtime.NumGoroutine())

	successCount := 0
	timeoutCount := 0

	// 逐个执行查询，按返回的错误分别统计成功和超时次数。
	for i := 0; i < queryCount; i++ {
		err := query(rng)

		switch {
		case err == nil:
			successCount++
		case errors.Is(err, context.DeadlineExceeded):
			timeoutCount++
		default:
			fmt.Fprintf(os.Stderr, "查询失败: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Printf(
		"%d 次查询: 成功 %d 次, 超时 %d 次\n",
		queryCount,
		successCount,
		timeoutCount,
	)

	// fixed 版此时可能还有未睡完的 goroutine，因此数量可能暂时大于 1。
	fmt.Printf("刚查完: %d 个 goroutine\n", runtime.NumGoroutine())

	// 等待所有查询的休眠时间都结束，再观察是否有 goroutine 没有退出。
	time.Sleep(observeDelay)

	fmt.Printf("等 %s 后：%d 个 goroutine\n",
		observeDelay,
		runtime.NumGoroutine(),
	)
}

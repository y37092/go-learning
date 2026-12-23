// 模拟并发下载文件，使用 context 控制整体超时，超时后取消未完成的下载
//
// 用法：
//
//	go run .
package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// fileCount 是文件数量，downloadTimeout 是所有下载共用的超时时间。
const (
	fileCount       = 10
	downloadTimeout = 2 * time.Second
)

// downloadFile 模拟下载一个文件。
// 下载完成返回 nil，被取消返回 ctx.Err()。
func downloadFile(ctx context.Context, duration time.Duration) error {
	// 用定时器模拟下载耗时。不用 time.Sleep，因为它无法被 ctx 中途打断。
	timer := time.NewTimer(duration)
	defer timer.Stop()

	// 同时等待“被取消”和“下载完成”，哪个先发生就执行哪个分支。
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		// 两个事件同时就绪时 select 会随机选择，这里再检查一次，确保超时优先。
		if err := ctx.Err(); err != nil {
			return err
		}
		return nil
	}
}

// concurrentDownload 并发下载所有文件，并返回统计结果：
// 成功数、取消数、最长单个文件时长（按计划时长计算，包含被取消的文件）和总用时。
func concurrentDownload(durations []time.Duration) (
	successCount int,
	cancelCount int,
	longestDuration time.Duration,
	totalTime time.Duration,
) {
	for _, duration := range durations {
		if duration > longestDuration {
			longestDuration = duration
		}
	}

	// 所有下载共用一个 ctx，超时后会同时收到取消信号。
	ctx, cancel := context.WithTimeout(
		context.Background(),
		downloadTimeout,
	)
	// 即使没有超时也要调用 cancel，及时释放 ctx 占用的定时器等资源。
	defer cancel()

	start := time.Now()

	var wg sync.WaitGroup

	// 每个 goroutine 完成后发送一个结果。
	// 缓冲区容量等于任务数，因此发送结果时不会阻塞。
	results := make(chan error, len(durations))

	for i, duration := range durations {
		// Add 必须在启动 goroutine 之前调用，否则 Wait 可能在计数增加前就已返回。
		wg.Add(1)

		go func(id int, d time.Duration) {
			defer wg.Done()

			taskStart := time.Now()
			err := downloadFile(ctx, d)

			if err != nil {
				fmt.Printf(
					"文件 %d 已取消(需要 %v): %v\n",
					id,
					d,
					err,
				)
			} else {
				elapsed := time.Since(taskStart).Round(time.Millisecond)
				fmt.Printf("文件 %d 下载完成，用时 %v\n", id, elapsed)
			}

			results <- err
		}(i+1, duration)
	}

	// 等待所有下载完成或被取消，总用时最多约等于 downloadTimeout。
	wg.Wait()

	totalTime = time.Since(start)

	// 所有 goroutine 都结束后再关闭 channel，下面的 range 取完结果后才能退出。
	close(results)

	for err := range results {
		if err != nil {
			cancelCount++
		} else {
			successCount++
		}
	}

	return
}

func main() {
	durations := make([]time.Duration, fileCount)

	// 为每个文件随机生成 500～3000 毫秒的下载时长，因此通常会有一部分超时。
	for i := range durations {
		ms := rand.IntN(2501) + 500
		durations[i] = time.Duration(ms) * time.Millisecond
	}

	fmt.Printf("== 并发下载(超时 %v) ==\n", downloadTimeout)

	success, canceled, longest, total := concurrentDownload(durations)
	fmt.Println("\n== 下载统计 ==")
	fmt.Printf("成功 %d 个，取消 %d 个\n", success, canceled)
	fmt.Printf("最长单个文件时长：%v\n", longest.Round(time.Millisecond))
	fmt.Printf("并发下载总耗时：%v\n", total.Round(time.Millisecond))
}

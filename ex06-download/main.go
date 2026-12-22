// 模拟文件下载，对比顺序下载与并发下载的总用时
// 用法：
// go run .
package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// downloadFile 用休眠模拟下载一个文件，结束后打印文件编号和用时。
func downloadFile(id int, duration time.Duration) {
	time.Sleep(duration)
	fmt.Printf("文件 %d 下载完成，用时 %v\n", id, duration)
}

// sequentialDownload 逐个下载文件并返回总用时，总用时约等于所有文件时长之和。
func sequentialDownload(durations []time.Duration) time.Duration {
	start := time.Now()

	for i, duration := range durations {
		downloadFile(i+1, duration)
	}

	return time.Since(start)
}

// concurrentDownload 为每个文件启动一个 goroutine 并返回总用时，总用时约等于最长的单个文件时长。
func concurrentDownload(durations []time.Duration) time.Duration {
	start := time.Now()

	// WaitGroup 用来等待所有下载 goroutine 结束。
	var wg sync.WaitGroup

	for i, duration := range durations {
		// Add 必须在启动 goroutine 之前调用，否则 Wait 可能在计数增加前就已返回。
		wg.Add(1)

		go func(id int, d time.Duration) {
			// 函数返回时将计数减一；漏掉这一步会让 Wait 一直等待，最终死锁。
			defer wg.Done()

			downloadFile(id, d)
		}(i+1, duration)
	}

	// 等待计数归零，确保所有文件都下载完再计算用时。
	wg.Wait()

	return time.Since(start)
}

func main() {
	const fileCount = 10

	durations := make([]time.Duration, fileCount)

	var totalDuration time.Duration
	var longestDuration time.Duration

	// 为每个文件随机生成下载时长，同时统计时长合计与最长时长。
	for i := range durations {
		// rand.IntN(901) 的范围是 0～900，加上 100 后得到 100～1000 毫秒。
		ms := rand.IntN(901) + 100
		duration := time.Duration(ms) * time.Millisecond

		durations[i] = duration
		totalDuration += duration

		if duration > longestDuration {
			longestDuration = duration
		}
	}

	// 两种方式使用同一组时长，保证对比公平。
	fmt.Println("== 顺序下载 ==")

	sequentialTime := sequentialDownload(durations)

	fmt.Println("顺序下载总用时：", sequentialTime.Round(time.Millisecond))

	fmt.Println("\n== 并发下载 ==")

	concurrentTime := concurrentDownload(durations)

	fmt.Println("并发下载总用时：", concurrentTime.Round(time.Millisecond))

	fmt.Println("\n== 下载统计 ==")

	fmt.Printf("%d个文件时长合计：%v\n", fileCount, totalDuration.Round(time.Millisecond))
	fmt.Printf("最长单个文件时长：%v\n", longestDuration.Round(time.Millisecond))
	fmt.Printf("顺序下载总耗时：%v\n", sequentialTime.Round(time.Millisecond))
	fmt.Printf("并发下载总耗时：%v\n", concurrentTime.Round(time.Millisecond))
}

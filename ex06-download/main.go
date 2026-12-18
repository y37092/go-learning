package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

func downloadFile(id int, duration time.Duration) {
	time.Sleep(duration)
	fmt.Printf("文件 %d 下载完成，用时 %v\n", id, duration)
}

func sequentialDownload(durations []time.Duration) time.Duration {
	start := time.Now()

	for i, duration := range durations {
		downloadFile(i+1, duration)
	}

	return time.Since(start)
}

func concurrentDownload(durations []time.Duration) time.Duration {
	start := time.Now()

	var wg sync.WaitGroup

	for i, duration := range durations {
		wg.Add(1)

		go func(id int, d time.Duration) {
			defer wg.Done()

			downloadFile(id, d)
		}(i+1, duration)
	}

	wg.Wait()

	return time.Since(start)
}

func main() {
	const fileCount = 10

	durations := make([]time.Duration, fileCount)

	var totalDuration time.Duration
	var longestDuration time.Duration

	for i := range durations {
		ms := rand.IntN(901) + 100
		duration := time.Duration(ms) * time.Millisecond

		durations[i] = duration
		totalDuration += duration

		if duration > longestDuration {
			longestDuration = duration
		}
	}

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

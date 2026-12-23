# ex06-download

用定时器模拟并发下载 10 个文件，并通过 `context` 设置 2 秒的整体超时。每个文件的下载时长在 500～3000 毫秒之间随机生成；超时后仍未完成的下载会被取消，最后统计成功和取消的数量。

## 运行

在本目录执行：

```bash
go run .
```

检查是否存在竞态条件：

```bash
go run -race .
```

## 示例输出

时长是随机生成的，每次运行的具体数字和成功、取消的数量都会不同：

```text
== 并发下载(超时 2s) ==
文件 5 下载完成，用时 639ms
文件 1 下载完成，用时 1.032s
文件 6 下载完成，用时 1.35s
文件 8 下载完成，用时 1.673s
文件 7 下载完成，用时 1.867s
文件 10 已取消(需要 2.378s): context deadline exceeded
文件 2 已取消(需要 2.179s): context deadline exceeded
文件 9 已取消(需要 2.688s): context deadline exceeded
文件 4 已取消(需要 3s): context deadline exceeded
文件 3 已取消(需要 2.252s): context deadline exceeded

== 下载统计 ==
成功 5 个，取消 5 个
最长单个文件时长：3s
并发下载总耗时：2.001s
```

可以看到：

- 需要的时长不足 2 秒的文件按时长从短到长依次完成，与文件编号无关。
- 其余文件在 2 秒时几乎同时被取消，它们之间的打印顺序不固定。
- 「最长单个文件时长」是计划时长，包含被取消的文件，因此可能大于总耗时。
- 有文件被取消时，总耗时约为 2 秒；如果全部按时完成，总耗时约等于最长的单个文件时长。

出错情况：下载超时属于本练习的预期结果，会打印 `context deadline exceeded` 并计入取消数量，程序仍然正常退出。

## 用到的知识点

- `context.WithTimeout` 创建带超时的 `ctx`，传给所有 goroutine 后，可以同时通知它们取消。
- `defer cancel()` 确保函数返回时释放 `ctx` 的资源，即使没有超时也要调用。
- `ctx.Done()` 返回的 channel 会在取消或超时后关闭；`ctx.Err()` 说明原因，超时对应 `context.DeadlineExceeded`。
- `select` 同时等待多个 channel；多个分支同时就绪时会随机选择一个，因此定时器触发后还要再检查一次 `ctx.Err()`。
- `time.NewTimer` 可以配合 `select` 使用，而 `time.Sleep` 无法被中途取消；`defer timer.Stop()` 用于停止不再需要的定时器。
- 取消是协作式的：goroutine 需要自己监听 `ctx.Done()` 并返回，不会被强制终止。
- `sync.WaitGroup` 等待所有 goroutine 结束；`wg.Add(1)` 要在启动 goroutine 之前调用。
- `results` 的缓冲容量等于任务数，发送不会阻塞，因此可以先 `wg.Wait()`，再关闭 channel 并统计结果。如果没有缓冲，这样写会死锁。

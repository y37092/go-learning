# ex09-leak

演示 goroutine 泄漏的产生与修复。程序依次执行 20 次模拟查询，每次随机耗时 10～100 毫秒，超过 50 毫秒算超时，再通过 goroutine 数量的变化观察是否有泄漏。

| 模式    | channel                  | 超时后的 goroutine       |
| ------- | ------------------------ | ------------------------ |
| `leak`  | `make(chan struct{})`    | 永远卡在发送，无法退出   |
| `fixed` | `make(chan struct{}, 1)` | 结果放入缓冲区，正常退出 |

## 运行

在本目录执行，并指定一种模式：

```bash
go run . leak
go run . fixed
```

## 示例输出

查询耗时是随机生成的，每次运行的成功和超时次数都会不同。

泄漏版本（`leak`）：

```text
开始前: 1 个 goroutine
20 次查询: 成功 8 次, 超时 12 次
刚查完: 13 个 goroutine
等 200ms 后: 13 个 goroutine
```

修复版本（`fixed`）：

```text
开始前: 1 个 goroutine
20 次查询: 成功 9 次, 超时 11 次
刚查完: 2 个 goroutine
等 200ms 后: 1 个 goroutine
```

可以看到：

- 泄漏版最后剩下的数量等于 1 个 `main` 加上超时次数，每超时一次就泄漏一个 goroutine，等待再久也不会减少。
- 修复版刚查完时可能还有 goroutine 没睡完，稍等之后就只剩下 `main`。

出错情况（没有传入模式、模式不存在或参数过多）：

```text
用法: go run . leak
  或: go run . fixed
exit status 1
```

## 泄漏是怎么发生的

1. 查询函数启动一个 goroutine 执行查询，自己用 `select` 等待结果或超时。
2. 超时先发生，查询函数返回，此后不再有人接收 `result`。
3. goroutine 查询结束后向无缓冲的 `result` 发送，由于没有接收方，永远阻塞。

程序不会报错，查询结果也正常，所以这类问题不容易发现。在长期运行的服务中，泄漏会不断累积，持续占用内存。

将缓冲容量设为 1 后，唯一的一次发送总能立即完成，goroutine 就可以退出。不过它仍会睡完剩余的查询时间；如果想在超时后尽快停止，需要让 goroutine 自己也监听 `ctx.Done()`。

## 用到的知识点

- 无缓冲 channel 的发送要等待接收方；有缓冲的 channel 在缓冲区未满时，发送可以立即完成。
- 阻塞的 goroutine 不会被自动回收，启动 goroutine 时就要想清楚它如何退出。
- `context.WithTimeout` 只负责发出超时通知，不会强制终止 goroutine；`defer cancel()` 释放的是 `ctx` 的资源，也不能解决这里的泄漏。
- `runtime.NumGoroutine` 返回当前的 goroutine 数量，可以用来观察泄漏。
- `fmt.Errorf` 配合 `%w` 包装超时错误，再用 `errors.Is` 判断是否为 `context.DeadlineExceeded`。
- `go run -race` 检查的是数据竞争，不会报告 goroutine 泄漏。

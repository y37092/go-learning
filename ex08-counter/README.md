# ex08-counter

启动 100 个 goroutine，每个将计数器加 1000 次，对比三种实现的结果和用时。正确结果应为 100000。

| 模式      | 实现方式                               | 结果               |
| --------- | -------------------------------------- | ------------------ |
| `racy`    | 多个 goroutine 直接修改同一个变量      | 存在竞态，结果不定 |
| `mutex`   | 使用 `sync.Mutex` 保护计数             | 始终正确           |
| `channel` | goroutine 只发送信号，由接收方独自累加 | 始终正确           |

## 运行

在本目录执行，并指定一种模式：

```bash
go run . racy
go run . mutex
go run . channel
```

使用竞态检测器检查：

```bash
go run -race . racy
```

## 示例输出

正常情况（用时会随机器和运行次数变化）：

```text
mutex：期望 100000，实际 100000，用时 3ms
channel：期望 100000，实际 100000，用时 17ms
```

连续运行三次 `racy`：

```text
racy：期望 100000，实际 97795，用时 0s
racy：期望 100000，实际 100000，用时 0s
racy：期望 100000，实际 61293，用时 0s
```

第二次恰好得到了正确结果，但程序仍然存在竞态。因此不能靠多运行几次来判断，应该使用 `-race`。它会打印 `WARNING: DATA RACE` 和冲突代码的位置，并在最后给出：

```text
Found 2 data race(s)
exit status 66
```

`mutex` 和 `channel` 模式使用 `-race` 运行时没有竞态报告。

出错情况（没有传入模式、模式不存在或参数过多）：

```text
用法：go run . [racy|mutex|channel]
exit status 1
```

## 用到的知识点

- `count++` 包含读取、加一、写回三步，不是原子操作；多个 goroutine 同时执行时，更新可能互相覆盖。
- `sync.Mutex` 保证同一时刻只有一个 goroutine 访问计数；`Lock` 之后必须 `Unlock`，否则会死锁。
- 包含 `Mutex` 的结构体要使用指针接收者。值接收者会复制整个结构体，包括锁，`go vet` 会对此给出警告。
- 使用 channel 时，计数变量只由一个 goroutine 修改，因此不需要加锁；但每次加一都要通信，本练习中比 `Mutex` 慢。
- `chan struct{}` 适合只传递信号、不传递数据的场景。
- 函数可以保存在变量中，`var run func() int` 用来统一运行不同的实现。

### 一、两种思路
1. 用Mutex时，多个goroutine共享同一份数据，但同一时刻只能有一个goroutine修改它。具体过程：①多个goroutine都可以访问同一个count。②谁先拿到mu.Lock()，谁就可以进入临界区修改数据。③其他goroutine在Lock()处等待。④当前goroutine执行Unlock()后，其他goroutine才有机会获得锁。
2. 用channel时，一个goroutine发送消息，另一个goroutine接收消息并处理。具体过程：①发送方把数据发送到channel。②接收方从channel获取数据。③对于无缓冲channel，发送方必须等到接收方接收。④接收方可以独自管理数据，不需要多个goroutine同时修改它。

---
### 二、用练习8对比
| 对比项目 | Mutex 版 | Channel 版 |
| :--: | :--: | :--: |
| 谁直接修改计数 | 100 个 goroutine 轮流修改，都要拿锁 | main goroutine 独自修改 |
| 其他 goroutine 在哪里等 | mu.Lock() 处 | ch <- struct{}{} 处 |
| 怎么知道全部加完了 | wg.Wait() 等所有 goroutine 完成 | wg.Wait() 后关闭 channel，接收循环结束 |
| 用时（3 次） | 3ms、3ms、2ms | 19ms、14ms、24ms |
| 哪一版代码更简单 | Mutex 版 | 相对复杂，需要额外关闭 channel |

**为什么 Channel 版更慢？**

因为练习 8 中，Channel 版每次加一都需要发送一次消息。

总共发送 100000 次消息，每次都涉及：
1. 发送方发送消息。
2. 接收方接收消息。
3. 两个 goroutine 进行同步协调。
而 Mutex 版只需要获取锁、修改计数、释放锁。

所以，在这个场景中，Channel 增加了额外的通信和调度开销。

**为什么练习 7 还是适合使用 Channel？**

Channel 不一定比 Mutex 快，但它更适合 goroutine 之间传递任务和结果。

练习 7 是生产者消费者模式
- 生产者不用关心哪个消费者来处理任务。
- 多个消费者可以同时处理不同任务。
- 每个任务只会被一个消费者取走。
- 没有消费者接收时，生产者会等待，形成自然的反压。
- 处理结果也可以通过另一个 channel 返回。

如果使用 Mutex，就要自己管理任务队列、加锁、取任务、等待和唤醒，代码反而更复杂。


---
### 三、怎么选
1. 多个 goroutine 需要访问同一份共享数据，并且需要保护读写操作时，优先考虑 Mutex。
2. 一个 goroutine 需要把任务、数据或通知传递给另一个 goroutine 时，优先考虑 Channel。
3. 如果多个 goroutine 处理的是互不冲突的数据，只需要使用 WaitGroup 等待它们全部完成，不一定需要 Mutex 或 Channel。

---
### 四、场景判断
| 场景 | 选择 | 理由 |
| ---- | ---- | ---- |
| HTTP 请求总访问次数加 1 | Mutex | 只是对一个整数进行并发加一，不需要通过 Channel 传递消息 |
| 10 万行文本分给 4 个 goroutine | WaitGroup | 把文本分成四份，各自处理不同的数据，最后等待全部完成即可 |
| map 配置每秒读几千次，每分钟更新一次 | sync.RWMutex | 读操作远多于写操作，可以允许多个 goroutine 同时读取 |
| 通知 20 个后台 goroutine 停止 | Channel | 关闭一个通知 channel，可以同时唤醒所有正在等待的 goroutine |
| 账户扣款，余额够才扣 | Mutex | 检查余额和扣款必须作为一个整体执行，避免并发扣款产生错误 |
| 10 个 goroutine 各写 slice 自己的格子 | WaitGroup | 每个 goroutine 修改不同的元素，不需要加锁，只需等全部结束再读取 |
| 查询数据，调用方最多等 1 秒 | Channel + select | 通过 Channel 返回结果，通过 select 和超时机制控制最多等待 1 秒 |

---
### 五、容易踩的坑
1. Mutex常见问题

| 问题 | 现象 | 原因 |
| ---- | ---- | ---- |
| 忘记 Unlock | 其他 goroutine 一直卡在 Lock，程序可能死锁 | 锁没有释放，其他 goroutine 无法进入临界区 |
| 只给写操作加锁，读取不加锁 | 出现数据竞争，读取结果可能不正确 | 并发读写同一个变量也需要同步 |
| 重复 Lock | 当前 goroutine 一直等待，造成死锁 | Mutex 不是可重入锁，自己持有锁时不能再次 Lock |

2. Channel常见问题

| 问题 | 现象 | 原因 |
| ---- | ---- | ---- |
| 无缓冲 Channel 发送后没有接收者 | goroutine 一直阻塞，可能死锁 | 发送必须等待接收 |
| 向已关闭的 Channel 发送数据 | 程序 panic | 已关闭的 Channel 不能再发送 |
| Channel 没有关闭，接收方一直 range | 循环无法结束，程序可能卡住 | range 需要等到 Channel 关闭且数据取完 |
| 多个地方重复关闭 Channel | 程序 panic | Channel 只能关闭一次 |

---
### 六、Go里什么时候用channel，什么时候用Mutex
Go 里面 Mutex 和 Channel 的使用场景不一样。

Mutex 主要用来保护共享数据，比如多个 goroutine 同时修改计数器、map 或账户余额，需要保证同一时间只有一个 goroutine 修改数据。

Channel 主要用来在 goroutine 之间传递数据和协调工作，比如生产者消费者、任务分发、结果返回和停止通知。

简单来说，共享数据需要互斥访问就用 Mutex，goroutine 之间需要传递消息或任务就用 Channel；如果各自处理独立数据，只需要 WaitGroup 等待完成即可。

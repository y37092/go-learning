# go-learning

这是一个用于学习 Go 语言基础知识的练习仓库，包含九个循序渐进的命令行练习，以及一个最初的 [Hello World](hello/) 示例。

## 练习目录

| 编号   | 名称          | 练习链接                                        | 主要知识点                                   |
| ------ | ------------- | ----------------------------------------------- | -------------------------------------------- |
| 练习 1 | 计算器        | [练习 1 计算器](ex01-calculator/)               | 命令行参数、类型转换、`switch`、错误处理     |
| 练习 2 | 词频统计      | [练习 2 词频统计](ex02-wordfreq/)               | 文件读取、字符串处理、`map`、切片排序        |
| 练习 3 | 通讯录        | [练习 3 通讯录](ex03-contacts/)                 | `struct`、方法、包拆分、指针接收者、`map`    |
| 练习 4 | 行数统计      | [练习 4 行数统计](ex04-linecount/)              | 文件操作、`bufio.Scanner`、`defer`、错误包装 |
| 练习 5 | 图形接口      | [练习 5 图形接口](ex05-shapes/)                 | `interface`、方法集、类型断言、多态          |
| 练习 6 | 并发下载      | [练习 6 并发下载](ex06-download/)               | goroutine、`sync.WaitGroup`、`context` 超时  |
| 练习 7 | 生产者-消费者 | [练习 7 生产者-消费者](ex07-producer-consumer/) | `channel`、`range` 与 `close`、单向 channel  |
| 练习 8 | 并发计数器    | [练习 8 并发计数器](ex08-counter/)              | 竞态条件、`sync.Mutex`、`channel`、`-race`   |
| 练习 9 | 协程泄漏      | [练习 9 协程泄漏](ex09-leak/)                   | goroutine 泄漏、缓冲 channel、`context` 超时 |

## 怎么运行

先进入对应练习目录，再运行 `go run .`。需要命令行参数或交互输入的练习，请参考各练习 README 中的运行示例。

例如，运行计算器：

```bash
cd ex01-calculator
go run . 12 + 3
```

运行最初的 Hello World 示例：

```bash
cd hello
go run .
```

## 学习记录与笔记

- `log/`：按日期记录学习进度、完成的练习、遇到的问题、解决方法和复盘内容。
- `notes/`：用于整理 Go 语法、概念解释和复习笔记。

## 环境

仓库的 `go.mod` 声明使用 Go `1.27.5`。

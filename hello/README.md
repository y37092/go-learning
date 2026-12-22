# hello

最初的 Hello World 示例，用于确认 Go 环境已经正确安装，并熟悉最基本的程序结构。

## 运行

在本目录执行：

```bash
go run .
```

## 示例输出

```text
hello, world
你好，世界
```

## 用到的知识点

- 可执行程序必须属于 `main` 包，并从 `main` 函数开始执行。
- 使用 `import` 导入标准库 `fmt`，通过 `fmt.Println` 输出一行文本。
- Go 源文件使用 UTF-8 编码，字符串中可以直接书写中文。

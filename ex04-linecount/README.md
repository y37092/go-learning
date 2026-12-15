# ex04-linecount

一个命令行文件行数统计工具。可以一次接收一个或多个文件路径，逐个统计文本行数；某个文件出错时，会继续处理后面的文件，并在最后以非零状态退出。

## 运行

在本目录执行，并在命令后提供要统计的文件路径：

```bash
go run . three.txt no-newline.txt empty.txt
```

这些测试文件是本地测试时临时创建的，已经在提交前删除，不包含在仓库中。需要复现测试时，可以运行：

```bash
printf 'line1\nline2\nline3\n' > three.txt
printf 'line1\nline2\nline3' > no-newline.txt
: > empty.txt
head -c 100000 /dev/zero | tr '\0' a > long.txt
```

四个测试文件分别用于检查：

- `three.txt`：3 行文本，最后一行以换行符结尾。
- `no-newline.txt`：3 行文本，但最后一行没有换行符，用来确认最后一行仍会被计为一行。
- `empty.txt`：空文件，预期行数为 0。
- `long.txt`：只有一行，但这一行有 100,000 个字符，用来测试 `bufio.Scanner` 对超长行的处理。

## 示例输出

正常情况（统计前三个测试文件）：

```text
three.txt：3 行
no-newline.txt：3 行
empty.txt：0 行
```

出错情况（统计 100,000 个字符的长行）：

```text
错误：统计 long.txt 失败：bufio.Scanner: token too long
exit status 1
```

当前实现直接使用 `bufio.Scanner` 的默认设置，超长行会超过 Scanner 默认的 token 大小限制，因此 `long.txt` 会返回 `token too long` 错误。

## 用到的知识点

- `os.Open` 打开文件，`defer f.Close()` 确保函数结束时关闭文件。
- `bufio.Scanner` 默认按行扫描；即使最后一行没有换行符，只要有文本也会被计为一行。
- `fmt.Errorf` 配合 `%w` 包装底层错误，调用方可以使用 `errors.Is` 判断错误类型。
- 使用 `os.Args` 接收多个文件路径；处理完所有文件后，再根据是否出现错误决定退出状态。

# ex02-wordfreq

读取当前目录中的 `input.txt`，统计文本里每个单词出现的次数，并按出现次数从高到低排列。出现次数相同时，再按单词字母顺序排列。

`input.txt` 是待统计的原始文本文件，本练习默认读取这个固定文件名，不需要把文件路径作为参数传入。当前目录提供的示例内容是：

```text
Go is simple. Go is fast!
Simple is better than complex, and Go is fun.
```

可以在程序后面添加一个正整数参数，限制只显示频率最高的 N 个单词。例如 `3` 表示只显示前三个；不传参数时显示全部单词。

## 运行

显示全部统计结果：

```bash
go run .
```

只显示前 3 个：

```bash
go run . 3
```

## 示例输出

正常情况（只显示频率最高的 3 个单词）：

```text
is         4
go         3
simple     2
```

出错情况（参数不是正整数）：

```text
无效的参数，请输入一个正整数
exit status 1
```

## 用到的知识点

- `os.ReadFile` 读取文件内容；程序从运行时的当前工作目录查找 `input.txt`。
- `strings.ToLower` 和 `strings.FieldsFunc` 统一大小写，并按 Unicode 字母切分单词。
- `map[string]int` 记录每个单词的出现次数。
- 将 `map` 转成切片后，使用 `sort.Slice` 按次数和单词顺序排序，再按参数截取结果。

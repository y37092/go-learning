// 行数统计 传入.txt文件，统计其中的行数
//
// 用法：
//
//	go run . <文件>...
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

// countLines 打开指定文件并统计其中的文本行数。
func countLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		// 使用 %w 包装底层错误，调用方仍可通过 errors.Is 判断错误类型。
		return 0, fmt.Errorf("打开文件 %s：%w", path, err)
	}
	// 确保函数返回时关闭文件，避免文件描述符泄漏。
	defer f.Close()

	// Scanner 默认按行切分文本；每成功扫描一行，计数加一。
	scanner := bufio.NewScanner(f)
	count := 0

	for scanner.Scan() {
		count++
	}

	// 扫描结束不一定代表成功，必须检查 Scanner 保存的读取错误。
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("统计 %s 失败：%w", path, err)
	}

	return count, nil
}

func main() {
	// 至少需要一个文件路径；允许一次传入多个文件。
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法：linecount <文件>...")
		os.Exit(1)
	}

	// 记录是否有任意文件处理失败，便于处理完所有参数后统一返回非零状态。
	hasError := false

	for _, path := range os.Args[1:] {
		count, err := countLines(path)

		if err != nil {
			// errors.Is 可以识别被 fmt.Errorf("%w") 包装过的系统错误。
			switch {
			case errors.Is(err, os.ErrNotExist):
				fmt.Fprintf(os.Stderr, "错误：%s 不存在\n", path)
			case errors.Is(err, os.ErrPermission):
				fmt.Fprintf(os.Stderr, "错误：没有权限读取 %s\n", path)
			default:
				fmt.Fprintf(os.Stderr, "错误：%v\n", err)
			}

			hasError = true
			continue
		}

		fmt.Printf("%s：%d 行\n", path, count)
	}

	if hasError {
		os.Exit(1)
	}
}

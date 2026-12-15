package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

func countLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("打开文件 %s：%w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	count := 0

	for scanner.Scan() {
		count++
	}

	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("统计 %s 失败：%w", path, err)
	}

	return count, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法：linecount <文件>...")
		os.Exit(1)
	}

	hasError := false

	for _, path := range os.Args[1:] {
		count, err := countLines(path)

		if err != nil {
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

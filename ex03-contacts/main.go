// 通讯录 可增删查改通讯录信息
//
// 用法：
//
//	go run .
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/y37092/go-learning/ex03-contacts/contacts"
)

func main() {
	// 创建通讯录实例，并用 Scanner 按行读取终端输入。
	book := contacts.New()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			// Scan 返回 false 表示输入结束或读取出错，需要区分这两种情况。
			fmt.Println()
			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "读取输入失败："+err.Error())
				os.Exit(1)
			}
			break
		}

		// Fields 会按空白字符拆分命令和参数，并忽略多余空格。
		parts := strings.Fields(scanner.Text())
		if len(parts) == 0 {
			continue
		}

		// 根据命令名称分派操作；每个分支先检查参数数量，再调用通讯录方法。
		switch parts[0] {
		case "add":
			if len(parts) != 3 {
				fmt.Fprintln(os.Stderr, "用法：add <姓名> <电话>")
				continue
			}
			if err := book.Add(parts[1], parts[2]); err != nil {
				fmt.Fprintln(os.Stderr, "错误："+err.Error())
				continue
			}
			fmt.Println("已添加：" + parts[1])

		case "get":
			if len(parts) != 2 {
				fmt.Fprintln(os.Stderr, "用法：get <姓名>")
				continue
			}
			c, err := book.Get(parts[1])
			if err != nil {
				fmt.Fprintln(os.Stderr, "错误："+err.Error())
				continue
			}
			fmt.Printf("%-10s %s\n", c.Name, c.Phone)

		case "del":
			if len(parts) != 2 {
				fmt.Fprintln(os.Stderr, "用法：del <姓名>")
				continue
			}
			if err := book.Delete(parts[1]); err != nil {
				fmt.Fprintln(os.Stderr, "错误："+err.Error())
				continue
			}
			fmt.Println("已删除：" + parts[1])

		case "list":
			// List 已按姓名排序，因此这里可以直接按顺序展示联系人。
			for _, c := range book.List() {
				fmt.Printf("%-10s %s\n", c.Name, c.Phone)
			}

		case "update":
			if len(parts) != 3 {
				fmt.Fprintln(os.Stderr, "用法：update <姓名> <新电话>")
				continue
			}
			if err := book.Update(parts[1], parts[2]); err != nil {
				fmt.Fprintln(os.Stderr, "错误："+err.Error())
				continue
			}
			fmt.Println("已更新：" + parts[1])

		case "exit":
			// exit 直接结束主函数，停止交互循环。
			fmt.Println("再见")
			return

		default:
			fmt.Fprintln(os.Stderr, "错误：未知命令 "+parts[0])
		}
	}
}

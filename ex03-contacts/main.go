package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/y37092/go-learning/ex03-contacts/contacts"
)

func main() {
	book := contacts.New()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print(">")
		if !scanner.Scan() {
			fmt.Println()
			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "读取输入失败："+err.Error())
				os.Exit(1)
			}
			break
		}

		parts := strings.Fields(scanner.Text())
		if len(parts) == 0 {
			continue
		}

		switch parts[0] {
		case "add":
			if len(parts) != 3 {
				fmt.Println("用法：add <姓名> <电话>")
				continue
			}
			if err := book.Add(parts[1], parts[2]); err != nil {
				fmt.Fprintln(os.Stderr, "错误："+err.Error())
				continue
			}
			fmt.Println("已添加：" + parts[1])

		case "get":
			if len(parts) != 2 {
				fmt.Println("用法：get <姓名>")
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
				fmt.Println("用法：del <姓名>")
				continue
			}
			if err := book.Delete(parts[1]); err != nil {
				fmt.Fprintln(os.Stderr, "错误："+err.Error())
				continue
			}
			fmt.Println("已删除：" + parts[1])

		case "list":
			for _, c := range book.List() {
				fmt.Printf("%-10s %s\n", c.Name, c.Phone)
			}

		case "update":
			if len(parts) != 3 {
				fmt.Println("用法：update <姓名> <新电话>")
				continue
			}
			if err := book.Update(parts[1], parts[2]); err != nil {
				fmt.Fprintln(os.Stderr, "错误："+err.Error())
				continue
			}
			fmt.Println("已更新：" + parts[1])

		case "exit":
			fmt.Println("再见")
			return

		default:
			fmt.Fprintln(os.Stderr, "错误：未知命令 "+parts[0])
		}
	}
}

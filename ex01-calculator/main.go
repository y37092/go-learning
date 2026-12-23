// 命令行计算器
//
// 用法：
//
//	go run . <数字> <运算符> <数字>
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	// 程序需要接收三个参数：第一个数字、运算符、第二个数字。
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "用法：calc <数字> <运算符> <数字>")
		os.Exit(1)
	}

	// os.Args[0] 是程序名，因此从下标 1 开始读取用户参数。
	arg1 := os.Args[1]
	op := os.Args[2]
	arg2 := os.Args[3]

	num1, err := strconv.ParseFloat(arg1, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：%s 不是合法的数字\n", arg1)
		os.Exit(1)
	}

	num2, err := strconv.ParseFloat(arg2, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：%s 不是合法的数字\n", arg2)
		os.Exit(1)
	}

	switch op {
	case "+":
		fmt.Println(num1 + num2)
	case "-":
		fmt.Println(num1 - num2)
	case "*", "x":
		fmt.Println(num1 * num2)
	case "/":
		if num2 == 0 {
			fmt.Fprintln(os.Stderr, "错误：除数不能为零")
			os.Exit(1)
		}
		fmt.Println(num1 / num2)
	default:
		fmt.Fprintln(os.Stderr, "错误：未知运算符")
		os.Exit(1)
	}
}

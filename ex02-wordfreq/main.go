// 词频统计
//
// 用法：
//
//	go run . [数量]
package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// WordFreq 保存一个单词及其在文本中出现的次数。
type WordFreq struct {
	Word  string
	Count int
}

func main() {
	// 默认不限制输出数量；传入正整数参数时，只显示出现频率最高的 N 个单词。
	limit := -1
	if len(os.Args) > 1 {
		n, err := strconv.Atoi(os.Args[1])
		if err == nil && n > 0 {
			limit = n
		} else {
			fmt.Fprintln(os.Stderr, "无效的参数，请输入一个正整数")
			os.Exit(1)
		}
	}

	// 从当前工作目录读取 input.txt，后续统计都基于文件中的文本。
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "读取文件失败：", err)
		os.Exit(1)
	}
	text := string(data)

	// 统一转换为小写，使 Hello 和 hello 被视为同一个单词。
	text = strings.ToLower(text)

	// 以“非 Unicode 字母”作为分隔符，去掉空格、标点和数字等字符。
	words := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r)
	})

	// 使用 map 累加每个单词的出现次数；不存在的键初始值为 0。
	counts := make(map[string]int)
	for _, word := range words {
		counts[word]++
	}

	// 将 map 转换为切片，便于按出现次数进行排序。
	freqList := make([]WordFreq, 0, len(counts))
	for word, count := range counts {
		freqList = append(freqList, WordFreq{Word: word, Count: count})
	}

	// 优先按出现次数降序排列；次数相同时按单词字典序排列，保证结果稳定。
	sort.Slice(freqList, func(i, j int) bool {
		if freqList[i].Count != freqList[j].Count {
			return freqList[i].Count > freqList[j].Count
		}
		return freqList[i].Word < freqList[j].Word
	})

	// 根据 limit 截取结果；-1 表示保留全部单词。
	outputList := freqList
	if limit != -1 && limit < len(freqList) {
		outputList = freqList[:limit]
	}

	// 按对齐的两列输出单词及其出现次数。
	for _, item := range outputList {
		fmt.Printf("%-10s %d\n", item.Word, item.Count)
	}
}

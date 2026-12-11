package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type WordFreq struct {
	Word  string
	Count int
}

func main() {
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

	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "读取文件失败：", err)
		os.Exit(1)
	}
	text := string(data)

	text = strings.ToLower(text)
	words := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r)
	})

	counts := make(map[string]int)
	for _, word := range words {
		counts[word]++
	}

	freqList := make([]WordFreq, 0, len(counts))
	for word, count := range counts {
		freqList = append(freqList, WordFreq{Word: word, Count: count})
	}

	sort.Slice(freqList, func(i, j int) bool {
		if freqList[i].Count != freqList[j].Count {
			return freqList[i].Count > freqList[j].Count
		}
		return freqList[i].Word < freqList[j].Word
	})

	outputList := freqList
	if limit != -1 && limit < len(freqList) {
		outputList = freqList[:limit]
	}

	for _, item := range outputList {
		fmt.Printf("%-10s %d\n", item.Word, item.Count)
	}
}

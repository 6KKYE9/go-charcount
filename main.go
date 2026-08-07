package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"go-charcount/internal/charcount"
)

func main() {
	byChar := flag.Bool("c", false, "按字符统计频次")
	byWord := flag.Bool("w", false, "按单词统计频次")
	byLine := flag.Bool("l", false, "每行字符数")
	statsOnly := flag.Bool("stats", false, "只看汇总")
	topN := flag.Int("top", 0, "只显示前 N 个")
	flag.Usage = usage
	flag.Parse()

	// 没给具体统计维度时默认显示汇总 + 字符频次
	all := !*byChar && !*byWord && !*byLine && !*statsOnly

	in := io.Reader(os.Stdin)
	if args := flag.Args(); len(args) > 0 {
		f, err := os.Open(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "打不开文件:", err)
			os.Exit(1)
		}
		defer f.Close()
		in = f
	}

	b, err := io.ReadAll(in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "读输入失败:", err)
		os.Exit(1)
	}
	text := string(b)

	if *statsOnly || all {
		c, w, l, bl := charcount.Stats(text)
		fmt.Printf("字符 %d  单词 %d  行 %d  空行 %d\n", c, w, l, bl)
	}

	if *byChar || all {
		items := charcount.ByChar(text)
		items = top(items, *topN)
		fmt.Println("\n字符频次:")
		for _, e := range items {
			if e.Key == " " {
				fmt.Printf("  (空格)  %d\n", e.Count)
			} else if e.Key == "\t" {
				fmt.Printf("  (制表)  %d\n", e.Count)
			} else {
				fmt.Printf("  %s  %d\n", e.Key, e.Count)
			}
		}
	}

	if *byWord {
		items := charcount.ByWord(text)
		items = top(items, *topN)
		fmt.Println("\n单词频次:")
		for _, e := range items {
			fmt.Printf("  %s  %d\n", e.Key, e.Count)
		}
	}

	if *byLine {
		fmt.Println("\n每行字符数:")
		for i, ln := range charcount.ByLine(text) {
			fmt.Printf("  %d: %d\n", i+1, ln)
		}
	}
}

func top(entries []charcount.Entry, n int) []charcount.Entry {
	if n <= 0 || n >= len(entries) {
		return entries
	}
	return entries[:n]
}

func usage() {
	fmt.Fprint(os.Stderr, `go-charcount — 统计文本里的字符和单词频次

用法:
  go-charcount [选项] [文件]      不给文件就读标准输入

选项:
  -c          只统计字符频次
  -w          只统计单词频次
  -l          只显示每行字符数
  -stats      只要汇总（字符数/单词数/行数/空行数）
  -top N      只显示频次最高的前 N 个

例子:
  go-charcount README.md               默认显示汇总+字符频次
  go-charcount -c -w -top 10 data.txt  字符和单词各取 top 10
  go-charcount -stats novel.txt        只要汇总
`)
}

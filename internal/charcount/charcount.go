package charcount

import (
	"sort"
	"strings"
)

// 统计中没必要区分大小写之类的，多一层 map 反而慢。
type Entry struct {
	Key   string
	Count int
}

// ByChar 返回字符频次，按出现次数降序。
// 每行末不用单独加计数器的换行符和回车。
func ByChar(text string) []Entry {
	m := map[rune]int{}
	for _, r := range text {
		if r == '\n' || r == '\r' {
			continue
		}
		m[r]++
	}
	return sortMap(m)
}

// ByWord 返回单词频次。单词用空白和标点切开。
// 连续几个单词之间可能有多个标点，不该出空词。
func ByWord(text string) []Entry {
	m := map[string]int{}
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			m[string(cur)]++
			cur = nil
		}
	}
	for _, r := range text {
		if isSep(r) {
			flush()
			continue
		}
		cur = append(cur, r)
	}
	flush()
	return sortMap(m)
}

// ByLine 返回每行长度计数（字符数）。
func ByLine(text string) []int {
	// 去掉末尾换行再 Split，不然后面会多一个空行
	text = strings.TrimRight(text, "\r\n")
	if text == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	out := make([]int, len(lines))
	for i, line := range lines {
		line = strings.TrimRight(line, "\r")
		out[i] = len([]rune(line))
	}
	return out
}

// Stats 基本统计：字符数/单词数/行数/空行数。
func Stats(text string) (chars, words, lines, blanks int) {
	rs := []rune(text)
	chars = len(rs)

	inWord := false
	lineHasContent := false

	for _, r := range rs {
		if r == '\r' {
			continue
		}
		if r == '\n' {
			lines++
			if !lineHasContent {
				blanks++
			}
			lineHasContent = false
			inWord = false
			continue
		}
		lineHasContent = true
		if isSep(r) {
			inWord = false
			continue
		}
		if !inWord {
			words++
			inWord = true
		}
	}
	// 最后一行没被 \n 收掉
	if text != "" && !strings.HasSuffix(text, "\n") && !strings.HasSuffix(text, "\r\n") {
		lines++
		if !lineHasContent {
			blanks++
		}
	}
	return
}

func isSep(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' ||
		(r >= 0x2000 && r <= 0x206F) || // 常规标点和空白
		(r >= 0xFF00 && r <= 0xFFEF) || // 中文全角标点：，。！等
		strings.ContainsRune(".,!?;:\"'`()[]{}<>|&@#$%^*+-=/\\", r)
}

func sortMap[T comparable](m map[T]int) []Entry {
	out := make([]Entry, 0, len(m))
	for k, v := range m {
		out = append(out, Entry{Key: anyToStr(k), Count: v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Key < out[j].Key
	})
	return out
}

func anyToStr(v any) string {
	switch x := v.(type) {
	case rune:
		return string(x)
	case string:
		return x
	}
	return ""
}

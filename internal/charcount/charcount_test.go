package charcount

import (
	"testing"
)

func TestByCharBasic(t *testing.T) {
	got := ByChar("aab")
	if got[0].Key != "a" || got[0].Count != 2 {
		t.Fatalf("a 应出现 2 次排第一: %+v", got)
	}
	if got[1].Key != "b" || got[1].Count != 1 {
		t.Fatalf("b 应出现 1 次排第二: %+v", got)
	}
}

// 换行回车不能被统计进去
func TestByCharExcludesNewlines(t *testing.T) {
	got := ByChar("a\nb\r\nc")
	for _, e := range got {
		if e.Key == "\n" || e.Key == "\r" {
			t.Fatal("换行符不应被统计")
		}
	}
}

func TestByCharEmpty(t *testing.T) {
	if got := ByChar(""); len(got) != 0 {
		t.Fatal("空字符串应无统计")
	}
}

func TestByWord(t *testing.T) {
	got := ByWord("hello world hello")
	if got[0].Key != "hello" || got[0].Count != 2 {
		t.Fatalf("hello 应出现 2 次: %+v", got)
	}
}

// 连续标点不应产生空词
func TestByWordConsecutivePunct(t *testing.T) {
	got := ByWord("a,,b..c")
	count := 0
	for _, e := range got {
		if e.Key == "" {
			t.Fatal("连续标点不应产生空词")
		}
		if e.Key != "" {
			count++
		}
	}
	if count != 3 {
		t.Fatalf("应有 3 个词，实际 %d", count)
	}
}

func TestByLine(t *testing.T) {
	got := ByLine("你好\nhello world\n")
	if len(got) != 2 {
		t.Fatalf("应 2 行，实际 %d 行", len(got))
	}
	// 你好 是 2 个字符
	if got[0] != 2 {
		t.Fatalf("第一行应 2 个字符，实际 %d", got[0])
	}
	if got[1] != 11 {
		t.Fatalf("第二行应 11 个字符，实际 %d", got[1])
	}
}

func TestByLineEmpty(t *testing.T) {
	if got := ByLine(""); len(got) != 0 {
		t.Fatal("空文本应无行")
	}
}

func TestStats(t *testing.T) {
	c, w, l, b := Stats("hello world\n\ngoodbye\n")
	if c != 21 {
		t.Fatalf("字符数应为 21（含空格和换行），实际 %d", c)
	}
	if w != 3 {
		t.Fatalf("单词数应为 3，实际 %d", w)
	}
	if l != 3 {
		t.Fatalf("行数应为 3，实际 %d", l)
	}
	if b != 1 {
		t.Fatalf("空行数应为 1，实际 %d", b)
	}
}

func TestStatsEmpty(t *testing.T) {
	c, w, l, b := Stats("")
	if c != 0 || w != 0 || l != 0 || b != 0 {
		t.Fatalf("空文本应全零: c=%d w=%d l=%d b=%d", c, w, l, b)
	}
}

func TestStatsOnlyNewline(t *testing.T) {
	_, _, l, b := Stats("\n\n")
	// 只用换行的文本：字符统计忽略 \r\n，但有字符位置，行数对就行
	if l != 2 {
		t.Fatalf("两个换行应 2 行，实际 %d", l)
	}
	if b != 2 {
		t.Fatalf("全空行应全算，实际 %d 空行", b)
	}
}

// 出现次数相同时按字母序排
func TestSameCountSort(t *testing.T) {
	got := ByChar("abcabc")
	keys := make([]string, len(got))
	for i, e := range got {
		keys[i] = e.Key
	}
	// 三个出现次数相同，按 key 字母序
	if keys[0] != "a" || keys[1] != "b" || keys[2] != "c" {
		t.Fatalf("同频应按字母序: %v", keys)
	}
}

// 中文标点也不该被当单词字符
func TestByWordChinese(t *testing.T) {
	got := ByWord("你好，世界！你好")
	if got[0].Key != "你好" || got[0].Count != 2 {
		t.Fatalf("中文断词结果不对: %+v", got)
	}
}

func TestCRLFLines(t *testing.T) {
	got := ByLine("a\r\nb\r\nc\r\n")
	if len(got) != 3 {
		t.Fatalf("CRLF 行数不对: %d", len(got))
	}
}

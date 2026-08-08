# go-charcount

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

统计文本里的字符频次、单词频次、每行长度。零依赖。

## 装

```
go build -o go-charcount .
```

## 用

```
go-charcount README.md                      # 默认显示汇总 + 字符频次
go-charcount -c -w -top 10 novel.txt        # 字符和单词各 top 10
go-charcount -stats novel.txt               # 只要汇总
go-charcount -l data.txt                    # 逐行显示字符数
cat text.txt | go-charcount -w              # 管道
```

## 选项

| 选项 | 说明 |
|---|---|
| `-c` | 只统计字符频次 |
| `-w` | 只统计单词频次 |
| `-l` | 逐行显示字符数 |
| `-stats` | 只要汇总：字符数/单词数/行数/空行数 |
| `-top N` | 只显示频次最高的前 N 个 |

## 说明

- 默认（不给任何选项）显示汇总 + 字符频次。
- 换行和回车不计入字符统计。
- 连续标点不会产生空单词。
- 中文标点（，。！等）也会当分隔符。
- 频次相同时按字母序排。

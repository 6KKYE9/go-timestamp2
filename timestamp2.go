package timestamp2

import (
	"fmt"
	"strconv"
	"time"
)

// Convert 把输入字符串尝试解析成时间戳或时间，返回多种格式的展开。
// 支持：
//   - 10 位秒级时间戳
//   - 13 位毫秒级时间戳
//   - RFC3339 / 2006-01-02 15:04:05 这类可读时间
//
// 解析失败返回错误，不猜。
func Convert(in string) (string, error) {
	in = trim(in)
	if n, err := strconv.ParseInt(in, 10, 64); err == nil {
		var t time.Time
		switch {
		case n >= 1e12: // 毫秒
			t = time.UnixMilli(n).UTC()
		default: // 秒
			t = time.Unix(n, 0).UTC()
		}
		return format(t), nil
	}
	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, in); err == nil {
			return format(t.UTC()) + fmt.Sprintf("\n  秒级时间戳: %d", t.Unix()), nil
		}
	}
	return "", fmt.Errorf("cannot parse %q as timestamp or time", in)
}

func format(t time.Time) string {
	return fmt.Sprintf("UTC:      %s\n本地:     %s\n秒级:     %d\n毫秒级:   %d",
		t.Format(time.RFC3339),
		t.Local().Format("2006-01-02 15:04:05"),
		t.Unix(),
		t.UnixMilli())
}

func trim(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\r' || s[start] == '\n') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\r' || s[end-1] == '\n') {
		end--
	}
	return s[start:end]
}

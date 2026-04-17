package util

import (
	"strings"
	"time"
)

func LargeThan10min(curT, checkT time.Time) bool {
	if curT.Sub(checkT) > 10*time.Minute {
		return true
	}
	return false
}

// ClearSymbol 清除 symbol 中的 USDT 后缀，用于匹配
func ClearSymbol(symbol string) string {
	return strings.Replace(symbol, "USDT", "", 1)
}

// FormatDate 将时间戳（秒）转换为日期字符串 "2006-01-02"
func FormatDate(timestamp int64) string {
	if timestamp <= 0 {
		return ""
	}
	return time.Unix(timestamp, 0).Format("2006-01-02")
}

// IsWithinDays 检查时间戳是否在指定天数范围内（从当前时间往前）
func IsWithinDays(timestamp int64, days int) bool {
	if timestamp <= 0 {
		return false
	}
	cutoffTime := time.Now().AddDate(0, 0, -days).Unix()
	return timestamp >= cutoffTime
}

// CompareDateStrings 比较两个日期字符串（格式：2006-01-02），返回 true 表示 date1 > date2
func CompareDateStrings(date1, date2 string) bool {
	if date1 == "" && date2 == "" {
		return false
	}
	if date1 == "" {
		return false
	}
	if date2 == "" {
		return true
	}
	return date1 > date2
}

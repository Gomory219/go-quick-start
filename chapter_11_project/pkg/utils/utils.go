// Package utils 提供通用工具函数
//
// pkg/ 目录存放可以被外部导入的公共包
// 与 internal/ 不同，这里的包可以被任何项目导入
package utils

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// FormatDuration 格式化时间持续时间为易读的字符串
// 例如：1500ms → 1.50s, 500ms → 500ms
func FormatDuration(d time.Duration) string {
	if d >= time.Second {
		return fmt.Sprintf("%.2fs", d.Seconds())
	}
	return fmt.Sprintf("%dms", d.Milliseconds())
}

// IsValidURL 检查字符串是否是有效的 URL
func IsValidURL(s string) bool {
	if s == "" {
		return false
	}

	// 添加默认协议（如果缺少）
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		s = "https://" + s
	}

	u, err := url.Parse(s)
	return err == nil && u.Scheme != "" && u.Host != ""
}

// NormalizeURL 规范化 URL
func NormalizeURL(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	// 添加默认协议
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		s = "https://" + s
	}

	return s
}

// ParseConcurrency 解析并发数参数
func ParseConcurrency(s string, defaultValue int) int {
	if s == "" {
		return defaultValue
	}

	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil {
		return defaultValue
	}

	if n <= 0 {
		return 1
	}
	if n > 100 {
		return 100
	}

	return n
}

// ParseTimeout 解析超时时间参数
func ParseTimeout(s string, defaultValue time.Duration) time.Duration {
	if s == "" {
		return defaultValue
	}

	d, err := time.ParseDuration(s)
	if err != nil {
		return defaultValue
	}

	if d <= 0 {
		return defaultValue
	}

	return d
}

// GetStatusCodeText 返回状态码的文本描述
func GetStatusCodeText(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "OK"
	case code >= 300 && code < 400:
		return "Redirect"
	case code >= 400 && code < 500:
		return "Client Error"
	case code >= 500:
		return "Server Error"
	default:
		return "Unknown"
	}
}

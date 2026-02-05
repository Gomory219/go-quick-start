// Package public 演示普通（非 internal）包的使用
//
// 这个包可以被任何地方导入，因为它不在 internal 目录下
// 注意：这个包在 internal/public/ 目录下，但父目录是 internal
// 所以只有 internal 的父目录可以导入这个包

package public

import (
    "fmt"
    "strconv"
)

// Helper 提供公共辅助函数
type Helper struct {
    Name string
    count int // 私有字段
}

// NewHelper 创建新的 Helper
func NewHelper(name string) *Helper {
    return &Helper{
        Name:  name,
        count: 0,
    }
}

// Increment 增加计数
func (h *Helper) Increment() {
    h.count++
}

// GetCount 获取当前计数
func (h *Helper) GetCount() int {
    return h.count
}

// FormatInt 格式化整数
func FormatInt(n int) string {
    return strconv.Itoa(n)
}

// FormatFloat 格式化浮点数
func FormatFloat(f float64) string {
    return fmt.Sprintf("%.2f", f)
}

// ReverseString 反转字符串
func ReverseString(s string) string {
    runes := []rune(s)
    for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
        runes[i], runes[j] = runes[j], runes[i]
    }
    return string(runes)
}

// IsEven 判断是否为偶数
func IsEven(n int) bool {
    return n%2 == 0
}

// IsOdd 判断是否为奇数
func IsOdd(n int) bool {
    return n%2 != 0
}

// Min 返回两个数中较小的
func Min(a, b int) int {
    if a < b {
        return a
    }
    return b
}

// Max 返回两个数中较大的
func Max(a, b int) int {
    if a > b {
        return a
    }
    return b
}

// Sum 计算切片的和
func Sum(numbers []int) int {
    total := 0
    for _, n := range numbers {
        total += n
    }
    return total
}

// Average 计算切片的平均值
func Average(numbers []int) float64 {
    if len(numbers) == 0 {
        return 0
    }
    return float64(Sum(numbers)) / float64(len(numbers))
}

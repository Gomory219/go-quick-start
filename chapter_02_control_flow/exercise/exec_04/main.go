package main

import (
	"fmt"
	"strings"
)

// 练习4：range 遍历

// 题目描述：
// 编写一个函数，统计一个字符串中每个字符出现的次数，返回一个 map。
// 要求：
// 1. 使用 for range 遍历字符串
// 2. 返回 map[rune]int，key 是字符，value 是出现次数
// 3. 忽略空格字符

// TODO: 实现 countCharacters 函数
func countCharacters(s string) map[rune]int {
	// 在这里实现你的代码
	// 提示：
	// - 使用 for range 遍历字符串（返回 rune）
	// - 创建 map[rune]int
	// - 忽略空格：r != ' '
	// - 累加计数：result[r]++
	var countMap map[rune]int = make(map[rune]int)
	for _, value := range s {
		if _, ok := countMap[value]; !ok {
			countMap[value] = 0
		}
		countMap[value] += 1
	}
	return countMap
}

func main() {
	fmt.Println("=== 练习4：range 遍历 ===")

	// 测试用例
	testCases := []struct {
		input    string
		expected map[rune]int
	}{
		{
			"hello",
			map[rune]int{'h': 1, 'e': 1, 'l': 2, 'o': 1},
		},
		{
			"go go",
			map[rune]int{'g': 2, 'o': 2},
		},
	}

	for _, tc := range testCases {
		result := countCharacters(tc.input)
		status := "✅"

		// 简单验证：检查结果不为空
		if len(result) == 0 {
			status = "❌"
		} else {
			// 验证关键字符
			for char, expectedCount := range tc.expected {
				if result[char] != expectedCount {
					status = "❌"
					break
				}
			}
		}

			// 格式化结果，将 rune 转换为字符
		fmt.Printf("%s 输入: '%s' -> 结果: %s\n", status, tc.input, formatResult(result))
	}
}

// formatResult 将 map[rune]int 格式化为可读字符串
func formatResult(m map[rune]int) string {
	var parts []string
	for char, count := range m {
		parts = append(parts, fmt.Sprintf("'%c': %d", char, count))
	}
	if len(parts) == 0 {
		return "{}"
	}
	return "{" + fmt.Sprintf("%s", strings.Join(parts, ", ")) + "}"
}

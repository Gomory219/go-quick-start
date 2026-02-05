package main

import (
	"fmt"
	"strconv"
)

// 练习3：错误处理

// 题目描述：
// 编写一个函数，解析用户输入的字符串为整数，并进行验证。
// 要求：
// 1. 函数签名：func parseAndValidate(input string, min, max int) (int, error)
// 2. 如果解析失败，返回错误
// 3. 如果数值不在 [min, max] 范围内，返回错误
// 4. 使用 fmt.Errorf 创建错误消息

// TODO: 实现 parseAndValidate 函数
func parseAndValidate(input string, min, max int) (int, error) {
	// 在这里实现你的代码
	// 提示：
	// - 使用 strconv.Atoi 解析字符串
	// - 检查解析错误
	// - 检查范围：value < min || value > max
	// - 使用 fmt.Errorf("消息: %v", err) 包装错误
	num, err := strconv.Atoi(input)
	if err != nil {
		err = fmt.Errorf("消息: %v", err)
	}
	if num > max || num < min {
		err = fmt.Errorf("超出范围")
	}
	return num, err
}

func main() {
	fmt.Println("=== 练习3：错误处理 ===")

	testCases := []struct {
		input    string
		min      int
		max      int
		expected int
		hasError bool
		errMsg   string
	}{
		{"42", 0, 100, 42, false, ""},
		{"abc", 0, 100, 0, true, "解析失败"},
		{"150", 0, 100, 0, true, "超出范围"},
		{"-10", 0, 100, 0, true, "超出范围"},
	}

	for _, tc := range testCases {
		result, err := parseAndValidate(tc.input, tc.min, tc.max)
		status := "✅"

		if tc.hasError {
			if err == nil {
				status = "❌"
			} else {
				fmt.Printf("   错误: %v\n", err)
			}
		} else {
			if err != nil {
				status = "❌"
			} else if result != tc.expected {
				status = "❌"
			}
		}

		fmt.Printf("%s 输入: '%s', 范围: [%d, %d] -> %d\n",
			status, tc.input, tc.min, tc.max, result)
		if !tc.hasError && err == nil {
			fmt.Printf("   成功: %d\n", result)
		}
	}
}

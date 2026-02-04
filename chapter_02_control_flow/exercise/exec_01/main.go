package main

import (
	"fmt"
)

// 练习1：if 条件语句
// 题目描述：
// 编写一个函数，根据用户的年龄和是否有驾照，判断是否可以开车。
// 要求：
// 1. 年龄必须 >= 18
// 2. 必须有驾照
// 3. 使用 if 的初始化语句风格
// 4. 返回一个描述性的字符串

// TODO: 实现 canDrive 函数
func canDrive(age int, hasLicense bool) string {
	// 在这里实现你的代码
	// 提示：
	// - 使用 if 的初始化语句检查条件
	// - 返回描述性的字符串，如 "可以开车"、"年龄不够"、"没有驾照"
	if age < 18 {
		return "年龄不够"
	} else if hasLicense == false {
		return "没有驾照"
	}
	return "可以开车"
}

func main() {
	fmt.Println("=== 练习1：if 条件语句 ===")

	// 测试用例
	testCases := []struct {
		age        int
		hasLicense bool
		expected   string
	}{
		{25, true, "可以开车"},
		{17, true, "年龄不够"},
		{25, false, "没有驾照"},
		{16, false, "年龄不够"},
	}

	for _, tc := range testCases {
		result := canDrive(tc.age, tc.hasLicense)
		status := "✅"
		if result != tc.expected {
			status = "❌"
		}
		fmt.Printf("%s 年龄=%d, 驾照=%v -> %s (期望: %s)\n",
			status, tc.age, tc.hasLicense, result, tc.expected)
	}
}

package main

import (
	"fmt"
)

// 练习3：类型断言

// 题目描述：
// 编写一个函数，处理不同类型的输入并格式化输出。
// 要求：
// 1. 函数签名：func formatValue(v interface{}) string
// 2. 使用类型 switch 处理以下类型：
//    - int: 格式化为 "整数: 42"
//    - string: 格式化为 "字符串: 'hello'"
//    - bool: 格式化为 "布尔: true"
//    - []int: 格式化为 "数组: [1, 2, 3]"
//    - 其他: 格式化为 "未知类型: <类型名>"

// TODO: 实现 formatValue 函数
func formatValue(v interface{}) string {
	// 在这里实现
	// 提示：使用类型 switch
	switch i := v.(type) {
	case int:
		return fmt.Sprintf("整数: %v", i)
	case string:
		return fmt.Sprintf("字符串: %v", i)
	case bool:
		return fmt.Sprintf("布尔: %v", i)
	case []int:
		return fmt.Sprintf("数组: %v", i)
	default:
		return fmt.Sprintf("未知类型: %T", i)
	}
}

func main() {
	fmt.Println("=== 练习3：类型断言 ===")

	values := []interface{}{
		42,
		"hello",
		true,
		[]int{1, 2, 3},
		3.14,
	}

	for _, v := range values {
		fmt.Println(formatValue(v))
	}
}

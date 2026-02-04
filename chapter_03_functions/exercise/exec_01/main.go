package main

import "fmt"

// 练习1：基本函数

// 题目描述：
// 编写一个函数，计算两个数的最大公约数（GCD）。
// 要求：
// 1. 函数签名：func gcd(a, b int) int
// 2. 使用欧几里得算法
// 3. 处理边界情况（a 或 b 为 0）

// TODO: 实现 gcd 函数
func gcd(a, b int) int {
	// 在这里实现你的代码
	// 提示：
	// - 欧几里得算法：gcd(a, b) = gcd(b, a % b)
	// - 基准情况：如果 b == 0，返回 a
	// - 处理负数（取绝对值）
	return 0
}

func main() {
	fmt.Println("=== 练习1：基本函数 ===")

	testCases := []struct {
		a        int
		b        int
		expected int
	}{
		{48, 18, 6},
		{100, 25, 25},
		{17, 13, 1},
		{0, 5, 5},
		{10, 0, 10},
	}

	for _, tc := range testCases {
		result := gcd(tc.a, tc.b)
		status := "✅"
		if result != tc.expected {
			status = "❌"
		}
		fmt.Printf("%s gcd(%d, %d) = %d (期望: %d)\n",
			status, tc.a, tc.b, result, tc.expected)
	}
}

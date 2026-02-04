package main

import "fmt"

// 练习2：for 循环

// 题目描述：
// 编写一个函数，计算一个整数切片中所有偶数的和。
// 要求：
// 1. 使用 for range 遍历切片
// 2. 只计算偶数（能被 2 整除）
// 3. 返回总和

// TODO: 实现 sumEvenNumbers 函数
func sumEvenNumbers(numbers []int) int {
	// 在这里实现你的代码
	// 提示：
	// - 使用 for range 遍历 numbers
	// - 判断是否为偶数：num % 2 == 0
	// - 累加偶数
	sum := 0
	for _, value := range numbers {
		if value%2 == 0 {
			sum += value
		}
	}
	return sum
}

func main() {
	fmt.Println("=== 练习2：for 循环 ===")

	// 测试用例
	testCases := []struct {
		numbers  []int
		expected int
	}{
		{[]int{1, 2, 3, 4, 5, 6}, 12}, // 2+4+6=12
		{[]int{10, 20, 30}, 60},       // 10+20+30=60
		{[]int{1, 3, 5}, 0},           // 没有偶数
		{[]int{}, 0},                  // 空切片
	}

	for _, tc := range testCases {
		result := sumEvenNumbers(tc.numbers)
		status := "✅"
		if result != tc.expected {
			status = "❌"
		}
		fmt.Printf("%s 输入: %v -> 结果: %d (期望: %d)\n",
			status, tc.numbers, result, tc.expected)
	}
}

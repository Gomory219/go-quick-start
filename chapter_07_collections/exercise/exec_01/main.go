package main

import "fmt"

// 练习1：切片操作

// 题目描述：
// 编写函数实现切片的常用操作。
// 要求：
// 1. reverse(s []int) []int：反转切片
// 2. removeDuplicates(s []int) []int：去重
// 3. filter(s []int, fn func(int) bool) []int：过滤

// TODO: 实现 reverse 函数
func reverse(s []int) []int {
	// 在这里实现
	return nil
}

// TODO: 实现 removeDuplicates 函数
func removeDuplicates(s []int) []int {
	// 在这里实现
	// 提示：使用 map 记录已出现的元素
	return nil
}

// TODO: 实现 filter 函数
func filter(s []int, fn func(int) bool) []int {
	// 在这里实现
	// 提示：遍历切片，调用 fn，如果返回 true 则保留
	return nil
}

func main() {
	fmt.Println("=== 练习1：切片操作 ===")

	s := []int{1, 2, 3, 4, 5}
	fmt.Printf("原始: %v\n", s)

	reversed := reverse(s)
	fmt.Printf("反转: %v\n", reversed)

	withDup := []int{1, 2, 2, 3, 3, 4}
	unique := removeDuplicates(withDup)
	fmt.Printf("去重: %v -> %v\n", withDup, unique)

	even := filter(s, func(x int) bool { return x%2 == 0 })
	fmt.Printf("偶数: %v\n", even)
}

package main

import "fmt"

// 练习4：defer

// 题目描述：
// 编写一个函数，模拟资源管理（加锁/释放锁）。
// 要求：
// 1. 函数签名：func withLock(operation func())
// 2. 在操作前"加锁"，操作后"释放锁"（使用 defer）
// 3. 确保即使 operation 发生 panic，锁也会被释放

// TODO: 实现 withLock 函数
func withLock(operation func()) {
	// 在这里实现你的代码
	// 提示：
	// - 打印"加锁"
	// - defer 打印"释放锁"
	// - 调用 operation()
	// - defer 确保即使 panic 也执行
	fmt.Println("加锁")
	defer fmt.Println("释放锁")
	operation()
}

func main() {
	fmt.Println("=== 练习4：defer ===")

	fmt.Println("\n测试1：正常操作")
	withLock(func() {
		fmt.Println("  执行操作...")
	})

	fmt.Println("\n测试2：操作中 panic")
	withLock(func() {
		fmt.Println("  执行操作...")
		panic("操作失败！")
	})
	fmt.Println("测试2完成（如果 defer 正确，这行会执行）")
}

package main

import (
	"fmt"
	"time"
)

// 练习5：综合应用

// 题目描述：
// 编写一个函数，测量另一个函数的执行时间。
// 要求：
// 1. 函数签名：func measureExecution(fn func()) time.Duration
// 2. 使用 time.Now() 记录开始和结束时间
// 3. 使用 defer 确保时间计算正确
// 4. 返回执行时间

// TODO: 实现 measureExecution 函数
func measureExecution(fn func()) (duration time.Duration) {
	// 在这里实现你的代码
	// 提示：
	// - 使用 time.Now() 记录开始时间
	// - defer 中计算结束时间
	// - 使用命名返回值存储 duration
	// - 调用 fn()
	// - 返回时间差：end.Sub(start)
	begin := time.Now()
	defer func() {
		end := time.Now()
		duration = end.Sub(begin)
	}()
	fn()
	return duration
}

func main() {
	fmt.Println("=== 练习5：综合应用 ===")

	// 测试1：快速函数
	duration1 := measureExecution(func() {
		time.Sleep(100 * time.Millisecond)
	})
	fmt.Printf("快速函数执行时间: %v\n", duration1)

	// 测试2：慢速函数
	duration2 := measureExecution(func() {
		time.Sleep(200 * time.Millisecond)
	})
	fmt.Printf("慢速函数执行时间: %v\n", duration2)

	// 验证：duration2 应该大于 duration1
	if duration2 > duration1 {
		fmt.Println("✅ 时间测量正确")
	} else {
		fmt.Println("❌ 时间测量可能有问题")
	}
}

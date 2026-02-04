package main

import "fmt"

func main() {
	fmt.Println("=== 命名返回值示例 ===")

	demonstrateNamedReturn()
	demonstrateBareReturn()
	demonstrateDeferWithNamed()
}

// demonstrateNamedReturn 演示命名返回值
// 命名返回值让代码更清晰，返回值有名字
func demonstrateNamedReturn() {
	fmt.Println("\n--- 命名返回值 ---")

	// 命名返回值：返回值有名字
	sum, product := calculate(10, 5)
	fmt.Printf("calculate(10, 5): sum=%d, product=%d\n", sum, product)

	// 对比：非命名返回值
	sum2, product2 := calculateWithoutNamed(10, 5)
	fmt.Printf("calculateWithoutNamed(10, 5): sum=%d, product=%d\n", sum2, product2)
}

// calculate 使用命名返回值
// (sum int, product int) 是命名返回值
func calculate(x, y int) (sum int, product int) {
	// 直接赋值给命名返回值，不需要声明
	sum = x + y
	product = x * y
	// 可以显式返回
	return sum, product
	// 或者裸返回：return（自动返回 sum 和 product）
}

// calculateWithoutNamed 非命名返回值（对比）
func calculateWithoutNamed(x, y int) (int, int) {
	sum := x + y
	product := x * y
	return sum, product
}

// demonstrateBareReturn 演示裸返回（bare return）
// 裸返回：return 语句不写返回值，自动返回命名返回值
func demonstrateBareReturn() {
	fmt.Println("\n--- 裸返回 ---")

	result := divideWithCheck(10, 2)
	fmt.Printf("divideWithCheck(10, 2) = %.2f\n", result)

	result2 := divideWithCheck(10, 0)
	fmt.Printf("divideWithCheck(10, 0) = %.2f\n", result2)
}

// divideWithCheck 使用裸返回
// ⚠️ 注意：命名返回值会被初始化为零值
func divideWithCheck(a, b float64) (result float64) {
	// result 已经被初始化为 0.0
	if b == 0 {
		// 可以直接 return，返回 result（0.0）
		return
	}
	result = a / b
	return  // 裸返回，返回 result
}

// demonstrateDeferWithNamed 演示 defer 中使用命名返回值
// defer 可以修改命名返回值，这是 defer 的强大特性
func demonstrateDeferWithNamed() {
	fmt.Println("\n--- defer 修改命名返回值 ---")

	// defer 可以修改返回值
	result := incrementWithDefer(5)
	fmt.Printf("incrementWithDefer(5) = %d\n", result)
	// 输出：6（defer 修改了返回值）

	// 实际应用：记录函数执行时间
	duration := measureTime(func() {
		// 模拟耗时操作
		for i := 0; i < 1000000; i++ {
		}
	})
	fmt.Printf("执行耗时: %d 纳秒\n", duration)
}

// incrementWithDefer 演示 defer 修改返回值
func incrementWithDefer(x int) (result int) {
	result = x
	defer func() {
		result++  // defer 中修改返回值
	}()
	return result  // 返回时 result 还是 x，但 defer 执行后会变成 x+1
}

// measureTime 测量函数执行时间
func measureTime(fn func()) (duration int64) {
	// 简化版本，实际应该用 time 包
	defer func() {
		// 这里可以记录结束时间并计算差值
		duration = 100  // 模拟值
	}()
	fn()
	return
}

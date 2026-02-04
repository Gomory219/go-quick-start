package main

import "fmt"

func main() {
	fmt.Println("=== goto 语句示例（不推荐使用）===")

	demonstrateGoto()
	demonstrateGotoAlternative()
}

// demonstrateGoto 演示 goto 的基本用法
// ⚠️ 警告：goto 在生产代码中不推荐使用
// 这里仅作介绍，实际开发中应避免使用
func demonstrateGoto() {
	fmt.Println("\n--- goto 基本用法 ---")

	// 示例1：使用 goto 跳出嵌套循环
	fmt.Println("示例1：跳出嵌套循环")
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				fmt.Printf("  找到目标 (%d, %d)，跳出\n", i, j)
				goto outer  // 跳出到 outer 标签
			}
			fmt.Printf("  (%d, %d)\n", i, j)
		}
	}
outer:  // 标签
	fmt.Println("  外层循环外")

	// 示例2：错误处理跳转
	fmt.Println("\n示例2：错误处理跳转")
	if err := simulateError(true); err != nil {
		fmt.Printf("  错误: %v，跳转到清理\n", err)
		goto cleanup
	}
	fmt.Println("  正常流程")
cleanup:
	fmt.Println("  清理资源")

	// ⚠️ 为什么不推荐 goto：
	// 1. 降低代码可读性
	// 2. 难以追踪执行流程
	// 3. 容易产生"面条代码"
	// 4. 现代编程实践不推荐
}

// simulateError 模拟错误
func simulateError(shouldError bool) error {
	if shouldError {
		return fmt.Errorf("模拟错误")
	}
	return nil
}

// demonstrateGotoAlternative 演示 goto 的替代方案
// 这些替代方案更符合 Go 的编程哲学
func demonstrateGotoAlternative() {
	fmt.Println("\n--- goto 的替代方案 ---")

	// 替代方案1：使用函数返回（推荐）
	fmt.Println("方案1：使用函数返回")
	if !breakNestedLoopWithFunction() {
		fmt.Println("  使用函数成功跳出嵌套循环")
	}

	// 替代方案2：使用标志变量
	fmt.Println("方案2：使用标志变量")
	shouldBreak := false
	for i := 0; i < 3 && !shouldBreak; i++ {
		for j := 0; j < 3 && !shouldBreak; j++ {
			if i == 1 && j == 1 {
					shouldBreak = true
					break
			}
			fmt.Printf("  (%d, %d)\n", i, j)
		}
	}

	// 替代方案3：重构代码结构
	fmt.Println("方案3：重构代码结构")
	found := findTarget()
	if found {
		fmt.Println("  找到目标")
	}

	// 总结：
	// - 优先使用函数返回
	// - 使用标志变量
	// - 重构代码结构
	// - 避免使用 goto
}

// breakNestedLoopWithFunction 演示用函数替代 goto
func breakNestedLoopWithFunction() bool {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				return true  // 函数返回，自然跳出所有循环
			}
		}
	}
	return false
}

// findTarget 演示重构代码结构
func findTarget() bool {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				return true
			}
		}
	}
	return false
}
